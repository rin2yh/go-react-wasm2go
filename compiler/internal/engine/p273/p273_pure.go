package p273

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p272"
	"math"
	"unsafe"
)

func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 872680)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 5926488)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 887528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6046152)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, d, f, e, J, K, p, i, L, N, O, P, q int32
	var r, j, Q, s, R, g, k, S, T, t, u, U, v, l, V, W int32
	var X, Y, Z, aa, ab, ac, ad int32
	var c, w, ae, af, ag, ah, ai, aj, ak, x, y, al, am, an, z, h int64
	var ao, ap, aq, ar, as, at, au, av, aw, A, B, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, n, C, o, D, aQ, E, aR, F, aS, aT float64
	G = m.G0
	b = G - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+384)) < 131073 {
		goto f
	}
	Fn8678(m, b+384)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 1)
	a = m.M
	e = d + f
	aP = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aP
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto j
	}
	Fn10056(m, f)
	a = m.M
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(d+J)))
	p = d + K
	i = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	n = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto k
	}
	C = float64(0)
	if base.F64_gt(n, C)|base.F64_lt(n, C) == 1 {
		goto g
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(d+P)))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(q)
	r = d + q
	j = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	o = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto l
	}
	D = float64(0)
	if base.F64_gt(o, D)|base.F64_lt(o, D) == 1 {
		goto h
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if B != 1 {
		goto m
	}
	if A != 1 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_ne(aS, F) != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto n
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2448
	return
b:
	return
g:
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = Fn10113(m, N+2608, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(O)
	goto d
k:
	if i&255 == 0 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	L = Fn10003(m, b+240)
	a = m.M
	if L == 0 {
		goto d
	}
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(d+s)))
	g = d + R
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	aQ = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aQ
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if k == 0 {
		goto p
	}
	E = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if k != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto i
	}
p:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	t = s
q:
	u = d + t
	aR = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aR
	z = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn9933(m, b+2432, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	goto e
l:
	if j&255 == 0 {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Q = Fn10003(m, b+224)
	a = m.M
	if Q == 0 {
		goto e
	}
	goto h
i:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = E
	y = base.I64_extend_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	Fn10157(m, b+272, b+208, 130592, 3685632)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	t = T
	goto q
r:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+376))
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = Fn10113(m, Z+2609, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aa)
	if X == Y {
		goto r
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn9166(m, b+2432, b+48, 2904, b+32, 3685704, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto c
m:
	v = base.I32_wrap_i64(A)
	l = base.I32_wrap_i64(B)
	if l&-129 != 67 {
		goto s
	}
	if v&-129 == 67 {
		goto t
	}
s:
	if l != v {
		goto a
	}
	if l != 4 {
		goto u
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	V = Fn10146(m, b+112, b+96)
	a = m.M
	if V != 0 {
		goto a
	}
	goto c
t:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	W = Fn10130(m, b+80, b+64)
	a = m.M
	if W != 0 {
		goto c
	}
	goto a
u:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(aT) != base.I32_trunc_sat_f64_u(F) {
		goto a
	}
	goto c
n:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto o
}
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 310384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 3634800)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, n, c, o, e, H, f, l, I, p, q, r, J int32
	var K, L, g, N, s, O, P, Q, h, R, t, S, T, U, i, j int32
	var u, v, V, W, k, X, w, Y, Z, aa int32
	var d, x, ab, ac, ad, ae, y, af, ag, ah, z, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, A, as, at, au, av, aw, B, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, C, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var D, aP, aQ, aR, aS, aT, aU, aV, aW, aX float64
	E = m.G0
	b = E - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	o = c + l1
	D = *(*float64)(unsafe.Add(a, uint32(o)+8))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = D
	if x == 7 {
		goto d
	}
	e = n
e:
	if e == 0 {
		f = n
		goto f
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = H
f:
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(l)>>16) != f {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + I
	q = l & 65535
	r = q << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	aP = *(*float64)(unsafe.Add(a, uint32(p+r+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aP
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	if base.I32_wrap_i64(y) != 72 {
		goto h
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	K = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aQ))+12))
	if K == 0 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	Fn10157(m, b+400, b+160, 111680, 4084872)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+384, 2)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+384))
	g = c + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aR
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(N)
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if s != 0 {
		goto j
	}
	O = Fn10115(m, 456704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(O)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn9394(m, b+2496, b+144, 2270688, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
k:
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn9870(m, b+416, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
m:
	m.G0 = b + 2512
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(D)
	goto e
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	Fn9162(m, b+352, b+272, 268120, 4084800)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
h:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	Fn10157(m, b+2496, b+256, 111680, 6232056)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aV
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+368, 2)
	a = m.M
	aX = *(*float64)(unsafe.Add(a, uint32(b)+368))
	k = c + base.I32_trunc_sat_f64_u(aX)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = aW
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(X)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if w != 0 {
		goto n
	}
	Y = Fn10115(m, 904744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	Fn9394(m, b+2496, b+240, 4084944, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
o:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	Fn9870(m, l0, b+208, b+192, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
i:
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+400, 2)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+400))
	h = c + base.I32_trunc_sat_f64_u(aU)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aT
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if t != 0 {
		goto p
	}
	S = Fn10115(m, 456728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(S)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn9394(m, b+2496, b+64, 2270760, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
q:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	i = Fn10049(m, U, 72)
	a = m.M
	j = c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	u = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	Fn10109(m, i, v, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(i)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn9301(m, b+416, b+u, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
j:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto k
p:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(t)
	goto q
n:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(w)
	goto o
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 731544)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 5502552)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 893312)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6089496)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn1195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, q, c, e, U, f, n, V, r, s, t, W, X int32
	var Y, Z, g, u, h, aa, i, o, ab, v, w, x, ac, ad, ae, af int32
	var y, j, ag, k, p, ah, z, A, B, ai, aj, ak int32
	var d, al, am, an, ao, C, D, ap, aq, ar, as, E, at, au, av, aw int64
	var ax, ay, az, F, G, l, aA, aB, H, aC, aD, I, J, aE, aF, aG int64
	var aH, aI, aJ, aK, K, L, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, N, O, aV, aW, aX, P, Q, aY, aZ, a0 float64
	R = m.G0
	b = R - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+432)) < 131073 {
		goto f
	}
	Fn8678(m, b+432)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if al == 7 {
		goto j
	}
	e = q
k:
	if e == 0 {
		f = q
		goto l
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = U
l:
	if f == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[9])))
	if int32(uint32(n)>>16) != f {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + V
	s = n & 65535
	t = s << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	aU = *(*float64)(unsafe.Add(a, uint32(r+t+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aU
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	Fn10157(m, b+400, b+240, 105512, 4151112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn9881(m, b+320, b+224, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(E+-1) {
		goto n
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+320))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto b
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto o
	}
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	Fn10004(m, l0, b+96, b+80)
	a = m.M
d:
	m.G0 = b + 2480
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(aT)
	goto k
g:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	Fn9162(m, b+336, b+256, 428544, 4151040)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
e:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	aY = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aY
	y = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aH == 7 {
		goto p
	}
	j = y
q:
	if j == 0 {
		k = y
		goto r
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ag
r:
	if k == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[10])))
	if int32(uint32(p)>>16) != k {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	z = c + ah
	A = p & 65535
	B = A << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	a0 = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a0
s:
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn9889(m, b+352, b+48, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto t
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
b:
	g = c + l1
	av = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	aV = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aV
	u = 0
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aw == 7 {
		goto u
	}
	h = u
v:
	if h == 0 {
		i = u
		goto w
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aa
w:
	if i == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[11])))
	if int32(uint32(o)>>16) != i {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	v = c + ab
	w = o & 65535
	x = w << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	aX = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aX
x:
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	Fn9870(m, b+304, b+160, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(H+-1) {
		goto y
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto c
	}
	goto e
n:
	if E == 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Z = Fn10003(m, b+192)
	a = m.M
	if Z != 0 {
		goto c
	}
	goto b
u:
	h = base.I32_trunc_sat_f64_u(aW)
	goto v
i:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	Fn9162(m, b+336, b+176, 430904, 4151184)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto x
y:
	if H == 0 {
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	ae = Fn10003(m, b+112)
	a = m.M
	if ae == 0 {
		goto e
	}
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
p:
	j = base.I32_trunc_sat_f64_u(aZ)
	goto q
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn9162(m, b+336, b+64, 130592, 4151256)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
t:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto d
}
func Fn1502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, d, e, L, N, O, n, f, p, P, Q, R, S int32
	var o, g, q, T, U, r, h, s, V, W, X, i, j, t, u, Y int32
	var c, Z, aa, v, ab, w, ac, k, x, y, ad, ae, af, z, ag, ah int64
	var ai, A, aj, ak, l, B, C, al, am, an, D, ao, ap, aq, ar, E int64
	var as, at, au, av, aw, ax, ay, F, az, aA, aB int64
	var aC, aD, aE, G, aF, aG, H, aH float64
	I = m.G0
	b = I - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+656)) < 131073 {
		goto b
	}
	Fn8678(m, b+656)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	Fn9120(m, b+640, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	aC = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	Z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	Fn9881(m, b+592, b+304, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aD
	w = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	Fn10157(m, b+560, b+272, 129440, 2711472)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	x = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	Fn9870(m, b+544, b+256, b+240, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+544))
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	n = 2
	Fn9120(m, b+544, n)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = d + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aE
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if p != 0 {
		goto c
	}
	P = Fn10115(m, 135360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(P)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	Fn9394(m, b+400, b+208, 2110992, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	aF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aF
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+552))
	Fn10157(m, b+512, b+176, 129072, 2711544)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	B = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn9870(m, b+400, b+160, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+400))
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	o = 2
	Fn9120(m, b+496, o)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = d + base.I32_trunc_sat_f64_u(H)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aG
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if q != 0 {
		goto e
	}
	T = Fn10115(m, 135392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(T)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn9394(m, b+400, b+112, 2111064, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	r = 2
	Fn9120(m, b+480, r)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = d + base.I32_trunc_sat_f64_u(aH)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = H
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = G
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if s != 0 {
		goto g
	}
	V = Fn10115(m, 135440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(V)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn9394(m, b+400, b+80, 2111136, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	i = Fn10049(m, X, 72)
	a = m.M
	j = d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	t = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn10109(m, i, u, b+48)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn10109(m, i, 1, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(i)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn9309(m, l0, b+t, b)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = b + 2704
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto h
}
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, e, d, B, C, D, E, F, G, f, g, j, H int32
	var I, J, K, L, N, O, P, Q, R, S int32
	var c, k, l, T, U, V, W, n, o, p, q, X, Y, Z, aa, ab int64
	var ac, r, ad, ae, af, s, t, ag, ah, ai, aj, ak, al, h, am, an int64
	var u, v, i, ao, ap, aq, ar, w, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, x int64
	var aH, aI, aJ, aK, aL, aM float64
	y = m.G0
	b = y - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	aH = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	aI = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	Fn9876(m, b+592, b+432, b+416, b+400, b+384)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if C != 72 {
		goto e
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+592))
	D = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aJ))+12))
	if D == 0 {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	Fn10157(m, b+560, b+304, 111680, 5853912)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	Fn9870(m, b+496, b+288, b+272, b+256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	Fn9881(m, b+496, b+192, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aK
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	aL = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aL
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	ao = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	ar = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn9876(m, b+496, b+160, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = as
	if base.I32_wrap_i64(w) != 72 {
		goto g
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+592))
	N = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aM))+12))
	if N == 0 {
		goto h
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn10157(m, b+576, b+48, 212544, 5853984)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	Fn9881(m, b+496, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2688
	return
a:
	return
e:
	s = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	Fn10157(m, b+528, b+368, 111680, 6312984)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	Fn9870(m, b+496, b+352, b+336, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
f:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	f = Fn10049(m, G, 72)
	a = m.M
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	j = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	Fn10109(m, f, j, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(f)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	ad = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	Fn9301(m, b+496, b+224, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
g:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	Fn10157(m, b+544, b+96, 212544, 6313056)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	Fn9881(m, b+496, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
h:
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn8734(m, b+496, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 873280)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 5940384)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 245792)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 2959008)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 893360)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6090360)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var B, a, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W int32
	var c, X, Y, Z, aa, ab, ac, f, ad, ae, af, ag, g, h, ah, ai int64
	var i, aj, ak, al, am, j, k, an, ao, l, ap, aq, ar, as, n, o int64
	var at, au, av, aw, p, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, q, r, d, e, aJ, aK, aL, aM, s int64
	var t, u, v, w, x, y, z, A float64
	B = m.G0
	a = B - 2592
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto g
	}
	C = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(C-(a+544)) < 131073 {
		goto g
	}
	Fn8678(m, a+544)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = Y
	Fn10157(m, a+528, a+384, 217608, 3704856)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ac
	Fn9881(m, a+448, a+368, a+352)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if 1 < uint64(f+-1) {
		goto i
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+448))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto d
	}
b:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(l0))) = s
	m.G0 = a + 2592
	return
a:
	return
d:
	af = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ag
	Fn10157(m, a+432, a+320, 104480, 3704928)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	ah = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ai
	Fn9881(m, a+416, a+304, a+288)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(i+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+416))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto e
	}
	goto b
i:
	if f == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ae
	G = Fn10003(m, a+336)
	b = m.M
	if G != 0 {
		goto b
	}
	goto d
e:
	al = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = am
	Fn10157(m, a+432, a+256, 101464, 3705000)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ao
	Fn9881(m, a+400, a+240, a+224)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(l+-1) {
		goto k
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+400))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto f
	}
	goto b
j:
	if i == 0 {
		goto e
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ak
	J = Fn10003(m, a+272)
	b = m.M
	if J != 0 {
		goto b
	}
	goto e
f:
	ar = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = as
	Fn10157(m, a+432, a+192, 268120, 3705072)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	Fn10157(m, a+512, a+176, 433000, 3705144)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aw
	Fn9881(m, a+496, a+160, a+144)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(p+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+496))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto c
	}
h:
	q = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	Fn10157(m, a+432, a+48, 433072, 3705360)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	aL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aM
	Fn9870(m, a+432, a+32, a+16, a)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	if l == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aq
	N = Fn10003(m, a+208)
	b = m.M
	if N != 0 {
		goto b
	}
	goto f
c:
	az = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aA
	Fn10157(m, a+480, a+112, 268120, 3705216)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aC
	Fn10157(m, a+464, a+96, 433024, 3705288)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aG
	Fn9881(m, a+432, a+80, a+64)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aI
	goto h
l:
	if p == 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ay
	R = Fn10003(m, a+128)
	b = m.M
	if R != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 885128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6028368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn3490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 872744)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 5938872)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn3999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 893408)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6095616)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn4123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, q, c, e, T, f, k, U, r, s, t, V, W int32
	var X, u, g, Y, h, l, Z, v, w, x, aa, ab, ac, y, i, ad int32
	var j, n, ae, z, A, B, af, ag, C, ah, ai, aj, ak int32
	var d, al, am, an, ao, o, p, D, E, ap, aq, F, ar, as, at, au int64
	var av, aw, G, H, ax, ay, az, aA, aB, aC, aD, aE, I, J, aF, aG int64
	var aH, aI, K, aJ, aK, aL, L, N, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, O, P, aW, aX, aY, aZ, a0 float64
	Q = m.G0
	b = Q - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto i
	}
	e = q
j:
	if e == 0 {
		f = q
		goto k
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = T
k:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[17])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + U
	s = k & 65535
	t = s << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	aV = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aV
l:
	o = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	D = 4638637247447433216
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	Fn9870(m, b+368, b+288, b+272, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(F+-1) {
		goto m
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+368))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto d
	}
e:
	C = c + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a0
	K = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	Fn10157(m, b+448, b+96, 376, 3185016)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn8763(m, b+336, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	N = 4688548890595557376
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn9218(m, b+416, b+64, b+48, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn9881(m, l0, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
n:
	m.G0 = b + 2528
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(aU)
	goto j
c:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn9162(m, b+384, b+304, 267832, 3184800)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
d:
	u = 0
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto o
	}
	g = u
p:
	if g == 0 {
		h = u
		goto q
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Y
q:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + Z
	w = l & 65535
	x = w << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	aX = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aX
r:
	G = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	Fn9881(m, b+432, b+208, b+192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn9907(m, b+384, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 0
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto s
	}
	i = y
t:
	if i == 0 {
		j = y
		goto u
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ad
u:
	if j == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[19])))
	if int32(uint32(n)>>16) != j {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + ae
	A = n & 65535
	B = A << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	aZ = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aZ
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	Fn9870(m, l0, b+144, b+128, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
m:
	if F == 0 {
		goto e
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	X = Fn10003(m, b+240)
	a = m.M
	if X == 0 {
		goto e
	}
	goto d
o:
	g = base.I32_trunc_sat_f64_u(aW)
	goto p
f:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	Fn9162(m, b+384, b+224, 244960, 3184872)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(aY)
	goto t
g:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	Fn9162(m, b+384, b+160, 279608, 3184944)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 893728)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6099648)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn4261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 262672)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 2989392)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 296656)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 3373872)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn4368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, u, c, d, X, e, l, Y, v, w, x, Z int32
	var aa, y, f, ab, g, n, ac, z, A, B, ad, ae, af, ag, C, h int32
	var ah, i, o, ai, D, E, F, aj, ak, G, j, al, k, p, am, H int32
	var I, J, an, ao, ap int32
	var aq, ar, as, at, au, av, q, r, K, L, aw, ax, ay, az, aA, aB int64
	var aC, aD, N, O, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, P, Q int64
	var aO, aP, aQ, aR, aS, aT, s, t, R, S, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5 float64
	T = m.G0
	b = T - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn9907(m, b+368, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as == 7 {
		goto h
	}
	d = u
i:
	if d == 0 {
		e = u
		goto j
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = X
j:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[20])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	v = c + Y
	w = l & 65535
	x = w << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	aZ = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aZ
k:
	q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	K = 4637581716284768256
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	Fn9870(m, b+368, b+240, b+224, b+208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	y = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto l
	}
	f = y
m:
	if f == 0 {
		g = y
		goto n
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ab
n:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	z = c + ac
	A = n & 65535
	B = A << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	a1 = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a1
o:
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn9881(m, b+336, b+176, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if af == 0 {
		goto p
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn9166(m, b+304, b+144, 127912, b+128, 3131880, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK == 7 {
		goto q
	}
	h = C
r:
	if h == 0 {
		i = C
		goto s
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ah
s:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[22])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + ai
	E = o & 65535
	F = E << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	a3 = *(*float64)(unsafe.Add(a, uint32(D+F+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a3
t:
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	Fn9881(m, b+304, b+96, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 7 {
		goto u
	}
	j = G
v:
	if j == 0 {
		k = G
		goto w
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = al
w:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[23])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + am
	I = p & 65535
	J = I << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	a5 = *(*float64)(unsafe.Add(a, uint32(H+J+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a5
g:
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	R = 4681594616988827648
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(aY)
	goto i
c:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	Fn9162(m, b+368, b+256, 267928, 3131736)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
l:
	f = base.I32_trunc_sat_f64_u(a0)
	goto m
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn9162(m, b+304, b+192, 277704, 3131808)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
p:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h = base.I32_trunc_sat_f64_u(a2)
	goto r
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn9162(m, b+304, b+112, 268064, 3131952)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto t
u:
	j = base.I32_trunc_sat_f64_u(a4)
	goto v
f:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	Fn9162(m, b+304, b+64, 245008, 3132024)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 289616)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 3274368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn4457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 894064)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6104544)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn4535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, j, e, f, C, D, k, E, F, l, G, H int32
	var I, J, K, L, N, O, P, Q, R, d int32
	var c, n, o, p, S, T, q, U, V, i, W, X, Y, Z, aa, ab int64
	var ac, ad, g, ae, af, ag, ah, ai, aj, ak, al, r, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, h, aE int64
	var aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, s, t, u, v, aO, w, x float64
	y = m.G0
	b = y - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+512)) < 131073 {
		goto e
	}
	Fn8678(m, b+512)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, B, 2)
	a = m.M
	f = j + e
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aM
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aN
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(p+-1) {
		goto l
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto f
	}
	d = l1
b:
	aK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	m.G0 = b + 2560
	return
a:
	return
f:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(q+-1) {
		goto m
	}
	u = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto g
	}
	d = l1
	goto b
l:
	if p == 0 {
		d = l1
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	C = Fn10003(m, b+336)
	a = m.M
	if C == 0 {
		d = l1
		goto b
	}
	goto f
g:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto h
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = base.I32_trunc_sat_f64_u(aO)
	if i != 7 {
		goto n
	}
	if k == 0 {
		goto h
	}
n:
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = Fn10113(m, E+1096, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(F)
	l = base.I32_wrap_i64(i)
	if l == 81 {
		goto o
	}
	if l != 72 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(j+k)+12))
	if G == 0 {
		goto q
	}
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn10157(m, b+448, b+160, 97256, 2903424)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn9870(m, b+464, b+144, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
r:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	d = b + 480
	goto b
m:
	if q == 0 {
		d = l1
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	D = Fn10003(m, b+320)
	a = m.M
	if D == 0 {
		d = l1
		goto b
	}
	goto g
i:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	d = b + 480
	goto b
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	Fn9106(m, b+432, b+208, b+192, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
h:
	Fn10017(m, 42, 97192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	Fn10157(m, b+416, b+48, 97256, 6192672)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	Fn9870(m, b+480, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = b + 480
	goto b
o:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	Fn8778(m, b+368, b+304)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(r+-1) {
		goto s
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+368))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto d
	}
	goto c
q:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	Fn8733(m, b+464, b+96, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto r
d:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	Fn10157(m, b+400, b+272, 97256, 6192600)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	Fn9870(m, b+432, b+256, b+240, b+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
s:
	if r == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	K = Fn10003(m, b+288)
	a = m.M
	if K == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn4809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 262136)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 2987520)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn4817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, f, H, h, c, I, J, K, L, N, O, i, d int32
	var P, j, Q, R, S, T, U, V, W, X, Y int32
	var e, k, Z, aa, l, ab, ac, n, ad, ae, o, af, ag, p, q, ah int64
	var r, ai, s, aj, ak, al, t, u, v, am, w, an, ao, x, ap, aq int64
	var ar, as, at, au, av, aw, y int64
	var ax, ay, az, aA, aB, aC, g, z, aD, A, B, aE, aF, C, D, aG float64
	var aH float64
	E = m.G0
	b = E - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	f = Fn10114(m, l1, 5)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k == e {
		goto d
	}
	if k != 7 {
		goto g
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto d
	}
g:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn10157(m, b+288, b+224, 242744, 2957928)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+288))
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + f
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ay
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn10157(m, b+288, b+208, 125304, 2958000)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+288))
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = az
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto i
	}
	Fn10056(m, f)
	a = m.M
i:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	Fn10157(m, b+288, b+192, 242760, 2958072)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+288))
	o = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aA
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto j
	}
	Fn10056(m, f)
	a = m.M
j:
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn10157(m, b+288, b+176, 242776, 2958144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+288))
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aB
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto k
	}
	Fn10056(m, f)
	a = m.M
k:
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aC
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	L = Fn10129(m, b+160, 236216, 13)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	g = base.F64_convert_i32_s(L)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = g
	z = float64(0)
	if base.F64_gt(g, z)|base.F64_lt(g, z) != 0 {
		B = g
		goto l
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aD
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	N = Fn10129(m, b+144, 236240, 19)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	A = base.F64_convert_i32_s(N)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = A
	B = A
l:
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = B
	i = 6
	Fn9120(m, b+352, i)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = h + base.I32_trunc_sat_f64_u(aE)
	P = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(d)+18)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4687583656825323520
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4687582282435788800
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4687585031214858240
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4687587505116020736
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4687589154383462400
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4687590528772997120
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	if j != 0 {
		goto m
	}
	Q = Fn10115(m, 243352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Q)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn9394(m, b+288, b+128, 2201208, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
n:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	u = *(*int64)(unsafe.Add(a, uint32(b)+352))
	aF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aF
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn9290(m, b+320, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(w+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
b:
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = Fn10113(m, W+1333, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	m.G0 = b + 2416
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto n
e:
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	aG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aG
	if x != 1 {
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9290(m, b+288, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aH
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto b
	}
	Fn10056(m, f)
	a = m.M
	goto b
o:
	if w == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	T = Fn10003(m, b+64)
	a = m.M
	if T == 0 {
		goto b
	}
	goto e
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	Fn9290(m, b+288, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, Z, t, c, e, aa, i, o, ab, u, v, w, ac int32
	var ad, p, x, g, j, ae, d, y, af, ag, ah, ai, aj, ak, z, al int32
	var A, am, k, q, an, B, C, D, ao, ap, E, h, aq, l, r, ar int32
	var F, G, H, I, as, at, au, av int32
	var f, J, aw, ax, n, K, ay, az, aA, aB, L, aC, aD, aE, aF, aG int64
	var N, aH, aI, aJ, aK, aL, aM, aN, aO, O, P, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, Q, aY, aZ, a0, a1, a2, a3 int64
	var R, S, s, a4, a5, T, U, V, a6, a7 float64
	W = m.G0
	b = W - 2448
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(J+-1) {
		goto l
	}
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 267528)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(n) == 0 {
		goto m
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = s
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if n == 7 {
		goto n
	}
	e = t
o:
	if e == 0 {
		i = t
		goto p
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	i = aa
p:
	if i == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[25])))
	if int32(uint32(o)>>16) != i {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + ab
	v = o & 65535
	w = v << 3
	*(*int64)(unsafe.Add(a, uint32(u+w+o&65528)+8)) = 0
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))) = uint8(ac)
q:
	p = Fn10106(m, 0, 2)
	a = m.M
	x = c + l1
	a4 = *(*float64)(unsafe.Add(a, uint32(x)+760))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a4
	L = int64(*(*uint8)(unsafe.Add(a, uint32(x)+768)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	g = b + 288
	j = b + 200
	ae = m.G0
	d = ae - 48
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if y == 6 {
		goto r
	}
	if y != 33 {
		goto s
	}
	aD = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aE
	Fn8721(m, d+32, d+16)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	Fn8779(m, g, d)
	a = m.M
g:
	m.G0 = d + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(N+-1) {
		goto t
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+288))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if J == 0 {
		goto e
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Z = Fn10003(m, b+248)
	a = m.M
	if Z == 0 {
		goto e
	}
	goto d
m:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e = base.I32_trunc_sat_f64_u(s)
	goto o
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn9166(m, b+2432, b+232, 221424, b+216, 3075432, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*float64)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(a5))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ah)>>4) & 1)
	goto g
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto g
h:
	Fn9120(m, b+320, 2)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	Fn10157(m, b+304, b+168, 376, 3075504)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	Fn9306(m, b+2432, b+152, b+136)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = -2251799813685248
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	aP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	z = 0
	Fn9895(m, b+272, b+120, b+104, b+88, z, b+264)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	A = 0
	Fn10112(m, p, A, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+p))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 72
	V = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = V
	if e == A {
		k = z
		goto u
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	k = am
u:
	if k == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[26])))
	if int32(uint32(q)>>16) != k {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + an
	C = q & 65535
	D = C << 3
	*(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8)) = V
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))) = uint8(ao)
	Fn10056(m, e)
	a = m.M
v:
	E = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aX == 7 {
		goto w
	}
	h = E
x:
	if h == 0 {
		l = E
		goto y
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	l = aq
y:
	if l == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[27])))
	if int32(uint32(r)>>16) != l {
		goto k
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	F = c + ar
	G = r & 65535
	H = 3
	I = G << (uint(H) % 32)
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(F+I+r&65528)+8)) = a7
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < uint32(H) {
		goto b
	}
	Fn10056(m, h)
	a = m.M
b:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	m.G0 = b + 2448
	return
t:
	if N == 0 {
		goto i
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	ai = Fn10003(m, b+184)
	a = m.M
	if ai == 0 {
		goto i
	}
	goto h
j:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn9166(m, b+2432, b+56, 97064, b+40, 3075576, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto v
w:
	h = base.I32_trunc_sat_f64_u(a6)
	goto x
k:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	Fn9166(m, b+2432, b+24, 221424, b+8, 3075648, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 883760)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6005472)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 885040)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6025704)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn5322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, K, L, h, d, e, N int32
	var f, g, O, i, j, k, P, Q, R, S, l, T, U, V, W int32
	var c, n, X, Y, Z, aa, o, ab, ac, p, ad, ae, af, ag, q, r int64
	var ah, ai, s, t, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, u, aB, aC, aD, v, w, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP int64
	var x, y, aQ, z, A, aR, aS, aT float64
	B = m.G0
	b = B - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+496)) < 131073 {
		goto d
	}
	Fn8678(m, b+496)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(n+-1) {
		goto j
	}
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	Fn10157(m, b+448, b+256, 97528, 3198552)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	L = Fn10129(m, b+240, 102184, 18)
	a = m.M
	if L == 0 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto l
	}
	e = h
m:
	if e == 0 {
		f = h
		goto n
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = N
n:
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[28])))
	if int32(uint32(g)>>16) != f {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + O
	j = g & 65535
	k = j << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	aS = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aS
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn10157(m, b+416, b+208, 133880, 3198696)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	Fn9876(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	m.G0 = b + 2544
	return
a:
	return
e:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	Fn10157(m, b+480, b+336, 207456, 3198336)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if o == 0 {
		goto b
	}
	if o != 7 {
		goto o
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto b
	}
o:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	Fn10157(m, b+464, b+320, 244688, 3198408)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(p+-1) {
		goto p
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+464))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto b
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
j:
	if n == 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	E = Fn10003(m, b+352)
	a = m.M
	if E == 0 {
		goto c
	}
	goto e
b:
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	Fn10157(m, b+448, b+288, 97528, 3198480)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	J = Fn10129(m, b+272, 102344, 23)
	a = m.M
	if J == 0 {
		goto c
	}
	goto i
p:
	if p == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	H = Fn10003(m, b+304)
	a = m.M
	if H != 0 {
		goto i
	}
	goto b
k:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	l = S + l1
	aT = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aT
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn10157(m, b+432, b+128, 376, 3198768)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn8763(m, b+384, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = 4687669693610196992
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn9218(m, b+416, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
l:
	e = base.I32_trunc_sat_f64_u(aR)
	goto m
f:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	Fn9162(m, b+400, b+224, 245336, 3198624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 292688)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 3276096)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 269024)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 3079608)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn6742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 893512)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6096480)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn6779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 894000)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6103680)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn6826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 270264)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 3096744)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn7136(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var y, a, z, A, B, c, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S int32
	var g, T, h, U, d, V, W, X, Y, Z, aa, i, ab, j, k, ac int64
	var ad, ae, af, ag, l, ah, n, o, e, ai, aj, ak, al, p, am, q int64
	var r, s, t, an, ao, u, ap, v, aq, ar, w, as, f, at, au, av int64
	var aw, ax, ay, x int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI float64
	_ = E
	y = m.G0
	a = y - 2736
	m.G0 = a
	if 33030144 <= uint32(a+688) {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(z-(a+688)) < 131073 {
		goto b
	}
	Fn8678(m, a+688)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = g
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	c = B + l1
	T = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	az = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = T
	aA = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = aA
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = h
	U = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = U
	Fn10157(m, a+624, a+416, 127168, 5450136)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, _consts[3]))
	E = Fn10113(m, D+7278, l1)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	V = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	X = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aa
	Fn7124(m, a+672, a+400, F, a+384, a+368, a+352, a+336)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aB
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	ab = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ab
	Fn10157(m, a+656, a+320, 711600, 5450208)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = j
	k = 4687712299685773312
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	ac = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = af
	Fn9870(m, a+512, a+304, a+288, a+272)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ag = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	aC = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ag
	aD = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = aD
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	ah = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ah
	Fn10157(m, a+512, a+256, 97168, 5450280)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = o
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	ai = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	ak = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	Fn7124(m, a+512, a+240, K, a+224, a+208, a+192, a+176)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aE
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = p
	am = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = am
	Fn10157(m, a+512, a+160, 711600, 5450352)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = r
	s = 4687712299685773312
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q
	an = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ao
	Fn9870(m, a+512, a+144, a+128, a+112)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aF
	u = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = u
	ap = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ap
	Fn10157(m, a+512, a+96, 134776, 5450424)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = v
	aq = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aq
	if base.I32_wrap_i64(v) != 7 {
		goto c
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+656))
	if base.I32_trunc_sat_f64_u(aG) == 0 {
		goto d
	}
c:
	ar = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	aH = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ar
	aI = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aI
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	as = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = as
	Fn10157(m, a+576, a+80, 134776, 5450496)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f
	R = *(*int32)(unsafe.Add(b, uint32(c)))
	at = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	av = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a))) = ay
	Fn7124(m, a+512, a+64, R, a+48, a+32, a+16, a)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	m.G0 = a + 2736
	return
a:
	return
}
func Fn7229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, e, d, i, F, G, H, I, j, r, k, J, K int32
	var l, L, n, N, O, P, Q, R, f, g, s, S, T, U, V int32
	var c, W, X, Y, Z, t, u, aa, ab, ac, v, ad, ae, af, ag, o int64
	var ah, ai, aj, ak, al, h, p, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, w, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ int64
	var q, x, y, aR, z, A, B, aS float64
	C = m.G0
	b = C - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+448)) < 131073 {
		goto f
	}
	Fn8678(m, b+448)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto h
	}
	x = float64(0)
	if base.F64_gt(q, x)|base.F64_lt(q, x) != 1 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = y
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	aR = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	Fn9900(m, b+416, b+304, b+288)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(v+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+416))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
k:
	h = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if h == 0 {
		goto l
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+416))
	l = base.I32_trunc_sat_f64_u(aS)
	if h != 7 {
		n = l
		p = h
		goto e
	}
	if l != 0 {
		n = l
		p = h
		goto e
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 2512
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto m
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
h:
	if i&255 == 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	F = Fn10003(m, b+320)
	a = m.M
	if F != 0 {
		goto i
	}
	goto c
m:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto b
e:
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	Fn7228(m, b+432, b+208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if base.I32_wrap_i64(p) != 72 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	if O == 0 {
		goto o
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	Fn10157(m, b+384, b+128, 111680, 4392960)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn9870(m, b+400, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
p:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aC
q:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto r
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = y
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	B = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(j)
	if j == 0 {
		goto g
	}
	if j != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto g
	}
s:
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	r = 0
	k = Fn10106(m, r, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+k))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(k)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	Fn9901(m, b+352, b+256, b+240, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = k
	p = o
	goto e
j:
	if v == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	I = Fn10003(m, b+272)
	a = m.M
	if I != 0 {
		goto k
	}
	goto d
g:
	Fn10017(m, 42, 97192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn10157(m, b+368, b+192, 111680, 6248112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn9870(m, b+2496, b+176, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
o:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	f = Fn10049(m, R, 72)
	a = m.M
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn10109(m, f, s, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(f)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	Fn9301(m, b+400, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
r:
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto b
}
func Fn7377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bL, b, bM, bN, bO, bP, bQ, bR, an, bS, bT, ao, ap, I, n, bU int32
	var bV, bW, bX, g, aq, bY, o, p, bZ, b0, b1, ar, b2, b3, as, q int32
	var J, at, au, av, r, aw, ax, ay, az, K, s, t, aA, aB, L, aC int32
	var aD, u, b4, b5, aE, v, N, aF, aG, aH, w, aI, aJ, aK, aL, O int32
	var x, y, aM, aN, P, aO, aP, z, b6, b7, aQ, aR, Q, A, b8, b9 int32
	var ca, cb, h, aS, cc, B, C, cd int32
	var aT, aU, ce, cf, cg, ch, ci, aV, aW, aX, cj, ck, cl, cm, aY, R int64
	var D, cn, co, cp, cq, cr, cs, aZ, a0, a1, ct, cu, cv, cw, cx, cy int64
	var a2, cz, i, S, e, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var T, U, V, W, be, bf, X, Y, E, Z, bg, aa, bh, bi, cA, j int64
	var ab, f, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, ac, ad, ae int64
	var af, bu, bv, ag, ah, F, ai, bw, aj, bx, by, ak, bz, bA, al, bB int64
	var bC, am, bD, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, bE, bF, cK, d, cL, G, bG, bH, k, c, cM, H, bI float64
	var bJ, l, bK float64
	bL = m.G0
	b = bL - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bM-(b+272)) < 131073 {
		goto g
	}
	Fn8678(m, b+272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
g:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4642366790888849408
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aU
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ce != aU {
		goto s
	}
	cH = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ge(cH, float64(232)) != 0 {
		goto h
	}
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(aZ) != 4 {
		goto u
	}
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	a1 = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn9070(m, b+256, 1, b+80, b+64)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
v:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cy
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_div(d, float64(36))
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	cz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	Fn9075(m, b+2320, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.F64_gt(d, float64(0)) == 0 {
		goto d
	}
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(d, base.F64_trunc(d)) != 0 {
		goto d
	}
	b3 = base.I32_rem_s(base.I32_trunc_sat_f64_s(d), int32(36))
	c = base.F64_convert_i32_s(b3)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_div(c, float64(6))
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	cA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cA
	Fn9075(m, b+2320, b+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.F64_gt(c, float64(0)) == 0 {
		goto e
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto e
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto e
	}
	b5 = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(6))
	bK = base.F64_convert_i32_s(b5)
x:
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = 3
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[30]))))
	Q = aQ * 12
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	if uint32(b8) <= uint32(A) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[31]))) = A + aR
	b9 = *(*int32)(unsafe.Add(a, _consts[33]))
	ca = 72
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(A)>>4)))) = uint8(ca)
	h = A
z:
	aS = 0
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	B = cc + h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	C = b6 + h
	by = base.I64_reinterpret_f64(base.F64_mul(base.F64_div(cM, float64(5)), float64(255)))
	if 18444492273895866367 < uint64(by) {
		goto A
	}
	ak = by
B:
	if ak == 0 {
		goto C
	}
	bz = ak
D:
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = bz
	bA = base.I64_reinterpret_f64(base.F64_mul(base.F64_div(cL, float64(5)), float64(255)))
	if 18444492273895866367 < uint64(bA) {
		goto E
	}
	al = bA
F:
	if al == 0 {
		goto G
	}
	bB = al
H:
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bB
	bC = base.I64_reinterpret_f64(base.F64_mul(base.F64_div(bK, float64(5)), float64(255)))
	if 18444492273895866367 < uint64(bC) {
		goto I
	}
	am = bC
J:
	if am == 0 {
		goto K
	}
	bD = am
L:
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = bD
	*(*int32)(unsafe.Add(a, uint32(C))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cd == 0 {
		goto M
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2336
	return
a:
	return
h:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(aV) != 4 {
		goto N
	}
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	aX = 4642366790888849408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	Fn9070(m, b+256, 1, b+160, b+144)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+256))
	bF = cI
O:
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = 3
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[30]))))
	I = ao * 12
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
	bU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	if uint32(bU) <= uint32(n) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31]))) = n + ap
	bV = *(*int32)(unsafe.Add(a, _consts[33]))
	bW = 72
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(n)>>4)))) = uint8(bW)
	g = n
Q:
	aq = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	o = bY + g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	p = bS + g
	aY = base.I64_reinterpret_f64(base.F64_add(base.F64_mul(bF, float64(10)), float64(8)))
	if 18444492273895866367 < uint64(aY) {
		goto R
	}
	R = aY
S:
	if R == 0 {
		goto T
	}
	D = R
U:
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(p))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 72
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 0 {
		goto V
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto f
s:
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ci
	bO = Fn10149(m, b+208, b+192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 1 < uint32(bO) {
		goto t
	}
	goto h
N:
	if aV == 1 {
		an = l3
		goto W
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	Fn9067(m, b+2320, b+176)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	an = b + 2320
W:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	cJ = *(*float64)(unsafe.Add(a, uint32(an)))
	bE = base.F64_add(cJ, float64(-232))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bE
	bF = bE
	goto O
P:
	bX = Fn10019(m, ap, 72)
	a = m.M
	g = bX
	goto Q
R:
	R = 9221120237041090560
	goto S
T:
	D = -2243003720663040
	goto U
V:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	goto f
u:
	if aZ == 1 {
		ar = l3
		goto X
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	Fn9067(m, b+2320, b+96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ar = b + 2320
X:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	cK = *(*float64)(unsafe.Add(a, uint32(ar)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_add(cK, float64(-16))
	goto v
d:
	G = float64(36)
	i = base.I64_reinterpret_f64(G)
	S = i << 1
	if S == 0 {
		goto i
	}
	if base.F64_ne(G, G) != 0 {
		goto i
	}
	e = base.I64_reinterpret_f64(d)
	as = 2047
	q = base.I32_wrap_i64(int64(uint64(e)>>52)) & as
	if q != as {
		goto Y
	}
i:
	bG = base.F64_mul(d, G)
	k = base.F64_div(bG, bG)
b:
	c = k
	goto w
Y:
	a3 = e << 1
	if uint64(S) < uint64(a3) {
		goto Z
	}
	if a3 == S {
		goto aa
	}
	bH = d
ab:
	k = bH
	goto b
Z:
	J = base.I32_wrap_i64(int64(uint64(i)>>52)) & 2047
	if q != 0 {
		goto ac
	}
	at = 0
	a4 = e << 12
	if a4 < 0 {
		r = at
		goto ad
	}
	a5 = a4
	au = at
ae:
	av = au + -1
	a6 = a5 << 1
	if -1 < a6 {
		a5 = a6
		au = av
		goto ae
	}
	r = av
ad:
	a7 = e << (uint(base.I64_extend_i32_u(1-r)) % 64)
	if J != 0 {
		a9 = a7
		aw = r
		goto j
	}
	ba = a7
	ax = r
af:
	bb = i << 12
	if 0 <= bb {
		goto ag
	}
	K = 0
ah:
	T = i << (uint(base.I64_extend_i32_u(1-K)) % 64)
	U = ba
	s = ax
	t = K
ai:
	if s <= t {
		X = U
		L = s
		goto k
	}
	V = U
	aA = s
aj:
	W = V - T
	if W <= -1 {
		be = V
		goto l
	}
	if W != 0 {
		be = W
		goto l
	}
	k = base.F64_mul(d, float64(0))
	goto b
aa:
	bH = base.F64_mul(d, float64(0))
	goto ab
j:
	T = i&4503599627370495 | 4503599627370496
	U = a9
	s = aw
	t = J
	goto ai
ac:
	a8 = e&4503599627370495 | 4503599627370496
	if J == 0 {
		ba = a8
		ax = q
		goto af
	}
	a9 = a8
	aw = q
	goto j
ag:
	bc = bb
	ay = 0
ak:
	az = ay + -1
	bd = bc << 1
	if -1 < bd {
		bc = bd
		ay = az
		goto ak
	}
	K = az
	goto ah
k:
	Y = X - T
	if Y <= -1 {
		E = X
		goto m
	}
	if Y != 0 {
		E = Y
		goto m
	}
	k = base.F64_mul(d, float64(0))
	goto b
al:
	X = bf
	L = t
	goto k
l:
	bf = be << 1
	aB = aA + -1
	if t < aB {
		V = bf
		aA = aB
		goto aj
	}
	goto al
m:
	if 4503599627370495 < uint64(E) {
		aa = E
		u = L
		goto am
	}
	Z = E
	aC = L
an:
	aD = aC + -1
	bg = Z << 1
	if uint64(Z) < 2251799813685248 {
		Z = bg
		aC = aD
		goto an
	}
	aa = bg
	u = aD
am:
	if u <= 0 {
		goto ao
	}
	bh = aa + -4503599627370496 | base.I64_extend_i32_u(u)<<52
ap:
	k = base.F64_reinterpret_i64(bh | e&int64(-9223372036854775807-1))
	goto b
ao:
	bh = int64(uint64(aa) >> (uint(base.I64_extend_i32_u(1-u)) % 64))
	goto ap
e:
	H = float64(6)
	j = base.I64_reinterpret_f64(H)
	ab = j << 1
	if ab == 0 {
		goto n
	}
	if base.F64_ne(H, H) != 0 {
		goto n
	}
	f = base.I64_reinterpret_f64(c)
	aE = 2047
	v = base.I32_wrap_i64(int64(uint64(f)>>52)) & aE
	if v != aE {
		goto aq
	}
n:
	bI = base.F64_mul(c, H)
	l = base.F64_div(bI, bI)
c:
	bK = l
	goto x
aq:
	bj = f << 1
	if uint64(ab) < uint64(bj) {
		goto ar
	}
	if bj == ab {
		goto as
	}
	bJ = c
at:
	l = bJ
	goto c
ar:
	N = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if v != 0 {
		goto au
	}
	aF = 0
	bk = f << 12
	if bk < 0 {
		w = aF
		goto av
	}
	bl = bk
	aG = aF
aw:
	aH = aG + -1
	bm = bl << 1
	if -1 < bm {
		bl = bm
		aG = aH
		goto aw
	}
	w = aH
av:
	bn = f << (uint(base.I64_extend_i32_u(1-w)) % 64)
	if N != 0 {
		bp = bn
		aI = w
		goto o
	}
	bq = bn
	aJ = w
ax:
	br = j << 12
	if 0 <= br {
		goto ay
	}
	O = 0
az:
	ac = j << (uint(base.I64_extend_i32_u(1-O)) % 64)
	ad = bq
	x = aJ
	y = O
aA:
	if x <= y {
		ag = ad
		P = x
		goto p
	}
	ae = ad
	aM = x
aB:
	af = ae - ac
	if af <= -1 {
		bu = ae
		goto q
	}
	if af != 0 {
		bu = af
		goto q
	}
	l = base.F64_mul(c, float64(0))
	goto c
as:
	bJ = base.F64_mul(c, float64(0))
	goto at
o:
	ac = j&4503599627370495 | 4503599627370496
	ad = bp
	x = aI
	y = N
	goto aA
au:
	bo = f&4503599627370495 | 4503599627370496
	if N == 0 {
		bq = bo
		aJ = v
		goto ax
	}
	bp = bo
	aI = v
	goto o
ay:
	bs = br
	aK = 0
aC:
	aL = aK + -1
	bt = bs << 1
	if -1 < bt {
		bs = bt
		aK = aL
		goto aC
	}
	O = aL
	goto az
p:
	ah = ag - ac
	if ah <= -1 {
		F = ag
		goto r
	}
	if ah != 0 {
		F = ah
		goto r
	}
	l = base.F64_mul(c, float64(0))
	goto c
aD:
	ag = bv
	P = y
	goto p
q:
	bv = bu << 1
	aN = aM + -1
	if y < aN {
		ae = bv
		aM = aN
		goto aB
	}
	goto aD
r:
	if 4503599627370495 < uint64(F) {
		aj = F
		z = P
		goto aE
	}
	ai = F
	aO = P
aF:
	aP = aO + -1
	bw = ai << 1
	if uint64(ai) < 2251799813685248 {
		ai = bw
		aO = aP
		goto aF
	}
	aj = bw
	z = aP
aE:
	if z <= 0 {
		goto aG
	}
	bx = aj + -4503599627370496 | base.I64_extend_i32_u(z)<<52
aH:
	l = base.F64_reinterpret_i64(bx | f&int64(-9223372036854775807-1))
	goto c
aG:
	bx = int64(uint64(aj) >> (uint(base.I64_extend_i32_u(1-z)) % 64))
	goto aH
y:
	cb = Fn10019(m, aR, 72)
	a = m.M
	h = cb
	goto z
A:
	ak = 9221120237041090560
	goto B
C:
	bz = -2243003720663040
	goto D
E:
	al = 9221120237041090560
	goto F
G:
	bB = -2243003720663040
	goto H
I:
	am = 9221120237041090560
	goto J
K:
	bD = -2243003720663040
	goto L
M:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	goto f
}
func Fn7444(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, f, g, e, z, A, B, C, D, E, F, G, H int32
	var I, J, K, i, L, N, O, P, Q, j, c, k, l, R, S, T int32
	var d, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, n int64
	var o, h, ai, aj, ak, al, am, an, ao, p, ap, aq, ar, as, q, r int64
	var at, au, av, aw, ax, ay, az, aA, aB, s, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL int64
	var t, u, aM, v, aN, aO, aP, aQ, aR float64
	w = m.G0
	b = w - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+416)) < 131073 {
		goto d
	}
	Fn8678(m, b+416)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 1)
	a = m.M
	e = f + g
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	Fn10157(m, b+400, b+288, 97528, 5397072)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	B = Fn10129(m, b+272, 97848, 23)
	a = m.M
	if B == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	Fn10157(m, b+384, b+256, 214592, 5397144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	Fn10157(m, b+368, b+240, 127048, 5397216)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	Fn10157(m, b+352, b+224, 97528, 5397288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	F = Fn10129(m, b+208, 98232, 14)
	a = m.M
	if F != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10157(m, b+320, b+192, 214592, 5397432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn10157(m, b+320, b+176, 127048, 5397504)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	if 1 < uint64(h+-1) {
		goto e
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+368))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto c
	}
f:
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	Fn7452(m, b+320, b+144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aM
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto b
	}
	Fn10056(m, g)
	a = m.M
b:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	Fn10157(m, b+320, b+128, 217536, 5397576)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	L = Fn10113(m, i+8549, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6
	v = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = v
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn7451(m, b+320, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+320))
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn7451(m, b+320, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+320))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn7451(m, b+320, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+320))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	Q = Fn10113(m, i+8550, 0)
	a = m.M
	j = 5
	Fn9120(m, b+336, j)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = f + base.I32_trunc_sat_f64_u(aQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aB)
	k = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aN
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aO
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aP
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(Q)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if l != 0 {
		goto h
	}
	R = Fn10115(m, 705456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(R)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn9394(m, b+320, b+64, 2465448, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	Fn9870(m, b+320, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
		aR = *(*float64)(unsafe.Add(a, uint32(e)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = aR
		m.G0 = b + 2464
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4607182418800017408
	goto g
e:
	if h == 0 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	I = Fn10003(m, b+160)
	a = m.M
	if I != 0 {
		goto f
	}
	goto c
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto i
}
func Fn8711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, S, k, T, U, V, l, W, X, Y, n, Z, aa int32
	var ab, s, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, t, am, an, ao, ap, u, aq, ar, as, at, v, au, av, aw int64
	var ax, w, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var x, y, z, A, B, C, D, E, aI, aJ, c, o, F, G, g, aK float64
	var aL, d, p, H, I, h, aM, aN, e, q, J, K, i, aO, aP, f float64
	var r, L, N, j, O float64
	P = m.G0
	b = P - 272
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+240))
	y = float64(0)
	k = base.F64_gt(x, y) | base.F64_lt(x, y) ^ 1
f:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
n:
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(u+-1) {
		goto o
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+224))
	A = float64(0)
	l = base.F64_gt(z, A) | base.F64_lt(z, A) ^ 1
g:
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W == 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
q:
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(v+-1) {
		goto r
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+208))
	C = float64(0)
	n = base.F64_gt(B, C) | base.F64_lt(B, C) ^ 1
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if Z == 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
t:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto u
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+192))
	E = float64(0)
	s = base.F64_gt(D, E) | base.F64_lt(D, E) ^ 1
v:
	if k|l|n|s != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != 1 {
		goto w
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aI
x:
	o = float64(0)
	if base.F64_gt(c, o)|base.F64_lt(c, o) != 1 {
		g = o
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto y
	}
	g = c
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae != 1 {
		goto z
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aK
A:
	p = float64(0)
	if base.F64_gt(d, p)|base.F64_lt(d, p) != 1 {
		h = p
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto B
	}
	h = d
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag != 1 {
		goto C
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = aM
D:
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 1 {
		i = q
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto E
	}
	i = e
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ai != 1 {
		goto F
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = aO
G:
	r = float64(0)
	if base.F64_gt(f, r)|base.F64_lt(f, r) != 1 {
		j = r
		goto e
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto H
	}
	j = f
e:
	O = base.F64_add(base.F64_add(base.F64_mul(i, float64(1000)), base.F64_add(base.F64_mul(h, float64(60000)), base.F64_mul(g, float64(3.6e+06)))), j)
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 272
	return
j:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	Fn8709(m, b+240, b+176)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto k
	}
a:
	return
l:
	if base.B2i32(t == 0) != 0 {
		k = 1
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	S = Fn10003(m, b+160)
	a = m.M
	k = base.B2i32(S == 0)
	goto f
m:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	Fn8709(m, b+224, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
o:
	if base.B2i32(u == 0) != 0 {
		l = 1
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	V = Fn10003(m, b+128)
	a = m.M
	l = base.B2i32(V == 0)
	goto g
p:
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	Fn8709(m, b+208, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
r:
	if base.B2i32(v == 0) != 0 {
		n = 1
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	Y = Fn10003(m, b+96)
	a = m.M
	n = base.B2i32(Y == 0)
	goto h
s:
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	Fn8709(m, b+192, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto t
i:
	O = math.Float64frombits(uint64(0x7ff8000000000000))
	goto I
u:
	if w == 0 {
		goto i
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	ab = Fn10003(m, b+64)
	a = m.M
	s = base.B2i32(ab == 0)
	goto v
w:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn9062(m, b+256, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = aJ
	goto x
y:
	F = float64(0)
	G = base.F64_trunc(c)
	if base.F64_eq(G, F) != 0 {
		g = F
		goto b
	}
	g = G
	goto b
z:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn9062(m, b+256, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = aL
	goto A
B:
	H = float64(0)
	I = base.F64_trunc(d)
	if base.F64_eq(I, H) != 0 {
		h = H
		goto c
	}
	h = I
	goto c
C:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9062(m, b+256, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+256))
	e = aN
	goto D
E:
	J = float64(0)
	K = base.F64_trunc(e)
	if base.F64_eq(K, J) != 0 {
		i = J
		goto d
	}
	i = K
	goto d
F:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn9062(m, b+256, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+256))
	f = aP
	goto G
H:
	L = float64(0)
	N = base.F64_trunc(f)
	if base.F64_eq(N, L) != 0 {
		j = L
		goto e
	}
	j = N
	goto e
}
func Fn9215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b3, f, c, av, a9, ba, b4, bb, W, b5, X, Y, bc, J, bd, be int32
	var K, aw, b6, ax, ay, b7, bf, n, Z, q, g, bg, b8, bh, bi, bj int32
	var b9, r, L, ca, cb, cc, az, cd, aa, aA, s, ce, cf, cg, ch, ci int32
	var aB, cj, ck, cl, cm, bk, ab, aC, t, cn, co, cp, cq, cr, u, N int32
	var cs, ct, cu, aD, cv, ac, aE, v, cw, cx, cy, cz, cA, aF, cB, cC int32
	var cD, cE, O, bl, ad, ae, bm, bn, w, aG, bo, bp, cF, bq, br, cG int32
	var bs, af, o, bt, aH, aI, x, ag, ah, bu, bv, h, y, P, e, cH int32
	var cI, d, cJ, ai, bw, cK, aJ, bx, by, bz, cL, z, Q, cM, cN, cO int32
	var aK, cP, aj, aL, A, cQ, cR, cS, cT, cU, aM, cV, cW, cX, cY, bA int32
	var ak, aN, B, cZ, c0, c1, c2, c3, C, R, c4, c5, c6, aO, c7, al int32
	var aP, D, c8, c9, da, db, dc, aQ, dd, de, df, dg, S, bB, am, an int32
	var bC, bD, aR, dh, b, p, di, dj, dk, dl, dm, dn, do, dp, dq, aS int32
	var dr, ds, dt, du, dv, dw, i, dx, bE, bF, bG, bH, dy, E, T, dz int32
	var dA, dB, aT, dC, ao, aU, F, dD, dE, dF, dG, dH, aV, dI, dJ, dK int32
	var dL, bI, ap, aW, G, dM, dN, dO, dP, dQ, H, U, dR, dS, dT, aX int32
	var dU, aq, aY, I, dV, dW, dX, dY, dZ, aZ, d0, d1, d2, d3, V, bJ int32
	var ar, a0, bK, a1, a2, bL, d4, bM, bN, bO, a3, bP, bQ, bR, bS, bT int32
	var a4, a5, a6, bU, a7, bV, as, a8, d5, d6 int32
	var d7, at, d8, au, j, d9 float64
	var ea, eb, ec, bW, ed, ee, bX, ef, eg, eh, ei, bY, ej, ek, el, em int64
	var en, eo, bZ, ep, eq, er, es, b0, et, eu, k, l, ev, ew, b1, ex int64
	var ey, ez, eA, b2, eB, eC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cb, cj, cm, ct, cB, cE, cN, cV, cY, c5, dd, dg, dA, dI, dL, dS
	_, _ = d0, d3
	b3 = m.G0
	f = b3 - 48
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = base.I32_trunc_sat_f64_u(d7)
	a9 = *(*int32)(unsafe.Add(a, uint32(c+av)))
	if a9 != -1 {
		n = a9
		goto I
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eb
	ba = f + 16
	at = float64(0)
	b4 = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = *(*float64)(unsafe.Add(a, uint32(ba)))
	W = bb + base.I32_trunc_sat_f64_u(d8)
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(bb+(b5-X)+-4)))
	if Y < b4 {
		j = at
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if -1 < bc {
		ay = bc
		goto q
	}
	ec = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	J = base.I32_wrap_i64(ec)
	if 83 <= J {
		goto J
	}
	K = 1
g:
	aw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if -1 < aw {
		goto K
	}
	if Y < X {
		j = at
		goto b
	}
	au = base.F64_floor(base.F64_div(base.F64_convert_i32_s(Y-X), base.F64_convert_i32_u(K)))
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ax = base.I32_trunc_sat_f64_s(au)
L:
	if ax < 0 {
		j = at
		goto b
	}
	ay = ax
q:
	j = base.F64_convert_i32_u(ay)
b:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto s
	}
	bf = base.I32_trunc_sat_f64_s(j)
M:
	n = bf
I:
	Z = c + l0
	q = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	bg = n + g + 2
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bg <= b8 {
		w = l0
		goto h
	}
	bh = bg << 1
	bi = bh << (uint(q) % 32)
	bj = int32(int64(bi) + int64(int32(12)))
	if uint32(bj) < 8193 {
		goto N
	}
	b9 = m.G0
	r = b9 - 32
	m.G0 = r
	L = bj
t:
	ca = *(*int32)(unsafe.Add(a, _consts[35]))
	if ca != 0 {
		goto O
	}
	Fn10023(m)
	a = m.M
	goto t
J:
	if !(85 <= uint32(J)) {
		K = 2
		goto g
	}
	if !(87 <= uint32(J)) {
		K = 4
		goto g
	}
	if J == 90 {
		goto P
	}
	bd = 8
Q:
	if J == 89 {
		goto R
	}
	be = bd
S:
	K = be
	goto g
P:
	bd = 4
	goto Q
R:
	be = 2
	goto S
r:
	b6 = Fn10005(m, au)
	a = m.M
	ax = b6
	goto L
K:
	if aw*K+X <= Y {
		ay = aw
		goto q
	}
	j = at
	goto b
s:
	b7 = Fn10005(m, j)
	a = m.M
	bf = b7
	goto M
h:
	if uint32(av) < 2147483647 {
		goto T
	}
	aG = 2147483647
U:
	bo = c + w
	if q == 0 {
		goto V
	}
	bp = 1
	cF = 34
	*(*uint16)(unsafe.Add(a, uint32(bo+g<<(uint(bp)%32))+12)) = uint16(cF)
	bq = g + bp
	if bq < g {
		goto W
	}
	br = bq
X:
	ag = 0
	ah = br
u:
	if n <= ag {
		a7 = w
		bV = q
		as = ah
		goto v
	}
	bu = c + 12
	bv = c + aG
	h = w
	y = ag
	P = q
	e = ah
Y:
	if bW != 67 {
		goto Z
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bv+y<<1)+4)))
	d = cH
aa:
	if uint32(d) < 32 {
		goto i
	}
	if d == 34 {
		goto i
	}
	if d == 92 {
		goto i
	}
	if uint32(d+-57344) <= 4294965247 {
		goto w
	}
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = em
	Fn8914(m, f+32, f, y, d)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto ab
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(f)+32))
	if base.F64_eq(d9, float64(0)) != 0 {
		goto w
	}
i:
	ai = c + h
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	bw = n + 6 + e - y
	cK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bw <= cK {
		aR = h
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bx = bw << 1
	by = bx << (uint(aJ) % 32)
	bz = int32(int64(by) + int64(int32(12)))
	if uint32(bz) < 8193 {
		goto ac
	}
	cL = m.G0
	z = cL - 32
	m.G0 = z
	Q = bz
x:
	cM = *(*int32)(unsafe.Add(a, _consts[35]))
	if cM != 0 {
		goto ad
	}
	Fn10023(m)
	a = m.M
	goto x
c:
	bl = 2147483647
	if uint32(O) < uint32(bl) {
		goto ae
	}
	ad = bl
af:
	ae = c + ad
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	bm = g << (uint(q&31) % 32)
	if bm == 0 {
		w = ad
		goto h
	}
	bn = 12
	base.MemoryCopy(m, ae+bn, Z+bn, bm)
	w = ad
	goto h
N:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bi)+int64(int32(19))))>>3))+uint32(_consts[36]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[30]))))
	aC = bk * 12
	t = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[31])))
	cn = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[32])))
	if uint32(cn) <= uint32(t) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[31]))) = t + ab
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[33]))
	cq = 254
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(t)>>4)))) = uint8(cq)
	if ab == co {
		O = t
		goto c
	}
	base.MemoryFill(m, c+t, int32(0), ab)
	O = t
	goto c
ah:
	O = aB
	goto c
ai:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ck
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	eg = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(eg) >> 20)
	cl = *(*int32)(unsafe.Add(a, _consts[39]))
	cm = Fn9991(m, cl, 33555012, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = r + 32
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[31]))) = s + aa
	cf = *(*int32)(unsafe.Add(a, _consts[33]))
	cg = -2
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(s)>>4)))) = uint8(cg)
	if aa == 0 {
		aB = s
		goto k
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ci+s, ch, aa)
	aB = s
	goto k
O:
	cb = 0
	ed = *(*int64)(unsafe.Add(a, _consts[40]))
	ee = *(*int64)(unsafe.Add(a, _consts[41]))
	bX = ed + ee
	ef = Fn10050(m)
	a = m.M
	if bX < ef {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	Fn10051(m, bX)
	a = m.M
ak:
	if !(uint32(L) < 8193) {
		cc = Fn10052(m, L, 0)
		a = m.M
		aB = cc
		goto k
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[36]))))
	cd = Fn10048(m, az)
	a = m.M
	if cd == 0 {
		goto ai
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[30]))))
	aA = az * 12
	s = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[31])))
	ce = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	if uint32(ce) <= uint32(s) {
		L = aa
		goto t
	}
	goto aj
ag:
	cr = m.G0
	u = cr - 32
	m.G0 = u
	N = ab
y:
	cs = *(*int32)(unsafe.Add(a, _consts[35]))
	if cs != 0 {
		goto al
	}
	Fn10023(m)
	a = m.M
	goto y
am:
	O = aF
	goto c
an:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = cC
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	ek = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(ek) >> 20)
	cD = *(*int32)(unsafe.Add(a, _consts[39]))
	cE = Fn9991(m, cD, 33555012, u)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = u + 32
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[31]))) = v + ac
	cx = *(*int32)(unsafe.Add(a, _consts[33]))
	cy = -2
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(v)>>4)))) = uint8(cy)
	if ac == 0 {
		aF = v
		goto l
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cA+v, cz, ac)
	aF = v
	goto l
al:
	ct = 0
	eh = *(*int64)(unsafe.Add(a, _consts[40]))
	ei = *(*int64)(unsafe.Add(a, _consts[41]))
	bY = eh + ei
	ej = Fn10050(m)
	a = m.M
	if bY < ej {
		goto ap
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	Fn10051(m, bY)
	a = m.M
ap:
	if !(uint32(N) < 8193) {
		cu = Fn10052(m, N, 0)
		a = m.M
		aF = cu
		goto l
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[36]))))
	cv = Fn10048(m, aD)
	a = m.M
	if cv == 0 {
		goto an
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[30]))))
	aE = aD * 12
	v = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[31])))
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[32])))
	if uint32(cw) <= uint32(v) {
		N = ac
		goto y
	}
	goto ao
ae:
	ad = O
	goto af
T:
	aG = av
	goto U
V:
	cG = 34
	*(*uint8)(unsafe.Add(a, uint32(bo+g)+12)) = uint8(cG)
	bs = g + 1
	if bs < g {
		goto aq
	}
	af = bs
ar:
	if bW == 67 {
		ag = 0
		ah = af
		goto u
	}
	if 1 <= n {
		goto as
	}
	x = 0
d:
	ag = x
	ah = x + af
	goto u
W:
	br = 2147483647
	goto X
aq:
	af = 2147483647
	goto ar
as:
	o = 0
at:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aG+c+4+o))))
	aH = bt & 255
	if uint32(aH) < 32 {
		x = o
		goto d
	}
	if aH == 34 {
		x = o
		goto d
	}
	if aH == 92 {
		x = o
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(af+w+c+12+o))) = uint8(bt)
	aI = o + 1
	if aI < n {
		o = aI
		goto at
	}
	x = aI
	goto d
v:
	a8 = c + a7
	if bV == 0 {
		goto au
	}
	d5 = 34
	*(*uint16)(unsafe.Add(a, uint32(a8+as<<1)+12)) = uint16(d5)
av:
	*(*int32)(unsafe.Add(a, uint32(a8))) = as + 1
	m.G0 = f + 48
	return a7
aw:
	a7 = a4
	bV = a5
	as = a6
	goto v
Z:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bv+y)+4)))
	d = cI
	goto aa
z:
	bU = y + 1
	if bU != n {
		h = a4
		y = bU
		P = a5
		e = a6
		goto Y
	}
	goto aw
w:
	if P != 0 {
		goto A
	}
	if uint32(d) < 256 {
		goto A
	}
	bE = c + h
	*(*int32)(unsafe.Add(a, uint32(bE))) = e
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bG = bF << 1
	bH = bG + 12
	if uint32(bH) < 8193 {
		goto ax
	}
	dy = m.G0
	E = dy - 32
	m.G0 = E
	T = bH
B:
	dz = *(*int32)(unsafe.Add(a, _consts[35]))
	if dz != 0 {
		goto ay
	}
	Fn10023(m)
	a = m.M
	goto B
ab:
	return 0
j:
	dh = m.G0
	b = dh - 128
	m.G0 = b
	p = Fn9030(m, aR, 92)
	a = m.M
	switch d + -8 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto C
	case 4:
		goto aC
	case 5:
		goto aD
	default:
	}
	if d == 92 {
		goto aE
	}
	if d != 34 {
		goto C
	}
aE:
	di = Fn9030(m, p, d)
	a = m.M
	i = di
a:
	m.G0 = b + 128
	dx = *(*int32)(unsafe.Add(a, uint32(c+i)))
	a4 = i
	a5 = P
	a6 = dx
	goto z
e:
	bB = 2147483647
	if uint32(S) < uint32(bB) {
		goto aF
	}
	am = bB
aG:
	an = c + am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(an))) = e
	bC = e << (uint(aJ&31) % 32)
	if bC == 0 {
		aR = am
		goto j
	}
	bD = 12
	base.MemoryCopy(m, an+bD, ai+bD, bC)
	aR = am
	goto j
ac:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(by)+int64(int32(19))))>>3))+uint32(_consts[36]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[30]))))
	aN = bA * 12
	B = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[31])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[32])))
	if uint32(cZ) <= uint32(B) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[31]))) = B + ak
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[33]))
	c2 = 254
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(B)>>4)))) = uint8(c2)
	if ak == c0 {
		S = B
		goto e
	}
	base.MemoryFill(m, c+B, int32(0), ak)
	S = B
	goto e
aI:
	S = aM
	goto e
aJ:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = cW
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	eq = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(eq) >> 20)
	cX = *(*int32)(unsafe.Add(a, _consts[39]))
	cY = Fn9991(m, cX, 33555012, z)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = z + 32
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[31]))) = A + aj
	cR = *(*int32)(unsafe.Add(a, _consts[33]))
	cS = -2
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(A)>>4)))) = uint8(cS)
	if aj == 0 {
		aM = A
		goto m
	}
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cU+A, cT, aj)
	aM = A
	goto m
ad:
	cN = 0
	en = *(*int64)(unsafe.Add(a, _consts[40]))
	eo = *(*int64)(unsafe.Add(a, _consts[41]))
	bZ = en + eo
	ep = Fn10050(m)
	a = m.M
	if bZ < ep {
		goto aL
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	Fn10051(m, bZ)
	a = m.M
aL:
	if !(uint32(Q) < 8193) {
		cO = Fn10052(m, Q, 0)
		a = m.M
		aM = cO
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[36]))))
	cP = Fn10048(m, aK)
	a = m.M
	if cP == 0 {
		goto aJ
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[30]))))
	aL = aK * 12
	A = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[31])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[32])))
	if uint32(cQ) <= uint32(A) {
		Q = aj
		goto x
	}
	goto aK
aH:
	c3 = m.G0
	C = c3 - 32
	m.G0 = C
	R = ak
D:
	c4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if c4 != 0 {
		goto aM
	}
	Fn10023(m)
	a = m.M
	goto D
aN:
	S = aQ
	goto e
aO:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = de
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	eu = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(eu) >> 20)
	df = *(*int32)(unsafe.Add(a, _consts[39]))
	dg = Fn9991(m, df, 33555012, C)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = C + 32
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[31]))) = D + al
	c9 = *(*int32)(unsafe.Add(a, _consts[33]))
	da = -2
	*(*uint8)(unsafe.Add(a, uint32(c9+int32(uint32(D)>>4)))) = uint8(da)
	if al == 0 {
		aQ = D
		goto n
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dc+D, db, al)
	aQ = D
	goto n
aM:
	c5 = 0
	er = *(*int64)(unsafe.Add(a, _consts[40]))
	es = *(*int64)(unsafe.Add(a, _consts[41]))
	b0 = er + es
	et = Fn10050(m)
	a = m.M
	if b0 < et {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	Fn10051(m, b0)
	a = m.M
aQ:
	if !(uint32(R) < 8193) {
		c6 = Fn10052(m, R, 0)
		a = m.M
		aQ = c6
		goto n
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[36]))))
	c7 = Fn10048(m, aO)
	a = m.M
	if c7 == 0 {
		goto aO
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[30]))))
	aP = aO * 12
	D = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[31])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[32])))
	if uint32(c8) <= uint32(D) {
		R = al
		goto D
	}
	goto aP
aF:
	am = S
	goto aG
C:
	do = Fn9030(m, p, 117)
	a = m.M
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	dp = Fn9025(m, d>>12, b+48)
	a = m.M
	dq = Fn9030(m, do, dp)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	aS = 15
	dr = Fn9025(m, int32(uint32(d)>>8)&aS, b+32)
	a = m.M
	ds = Fn9030(m, dq, dr)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	dt = Fn9025(m, int32(uint32(d)>>4)&aS, b+16)
	a = m.M
	du = Fn9030(m, ds, dt)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	dv = Fn9025(m, d&aS, b)
	a = m.M
	dw = Fn9030(m, du, dv)
	a = m.M
	i = dw
	goto a
aD:
	dn = Fn9030(m, p, 114)
	a = m.M
	i = dn
	goto a
aC:
	dm = Fn9030(m, p, 102)
	a = m.M
	i = dm
	goto a
aB:
	dl = Fn9030(m, p, 110)
	a = m.M
	i = dl
	goto a
aA:
	dk = Fn9030(m, p, 116)
	a = m.M
	i = dk
	goto a
az:
	dj = Fn9030(m, p, 98)
	a = m.M
	i = dj
	goto a
E:
	bS = e + 1
	if bS < e {
		goto aR
	}
	bT = bS
aS:
	a4 = bQ
	a5 = bR
	a6 = bT
	goto z
F:
	*(*uint16)(unsafe.Add(a, uint32(c+a3+e<<1)+12)) = uint16(d)
	bQ = a3
	bR = bP
	goto E
G:
	a3 = ar
	bP = bO
	goto F
A:
	if P != 0 {
		a3 = h
		bP = P
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(c+h+e)+12)) = uint8(d)
	bQ = h
	bR = 0
	goto E
f:
	bJ = 2147483647
	if uint32(V) < uint32(bJ) {
		goto aT
	}
	ar = bJ
aU:
	a0 = c + ar
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(a0))) = e
	if e < bK {
		bO = 1
		goto G
	}
	a1 = bu + h
	a2 = bu + ar
	bL = e
aV:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(d4)
	bM = 1
	bN = bL + -1
	if bN != 0 {
		a1 = a1 + bM
		a2 = a2 + 2
		bL = bN
		goto aV
	}
	bO = bM
	goto G
ax:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG+19)>>3))+uint32(_consts[36]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[30]))))
	aW = bI * 12
	G = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[31])))
	dM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[32])))
	if uint32(dM) <= uint32(G) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[31]))) = G + ap
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[33]))
	dP = 254
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(G)>>4)))) = uint8(dP)
	if ap == dN {
		V = G
		goto f
	}
	base.MemoryFill(m, c+G, int32(0), ap)
	V = G
	goto f
aX:
	V = aV
	goto f
aY:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = dJ
	*(*int32)(unsafe.Add(a, uint32(E))) = T
	ey = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(ey) >> 20)
	dK = *(*int32)(unsafe.Add(a, _consts[39]))
	dL = Fn9991(m, dK, 33555012, E)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = E + 32
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31]))) = F + ao
	dE = *(*int32)(unsafe.Add(a, _consts[33]))
	dF = -2
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(F)>>4)))) = uint8(dF)
	if ao == 0 {
		aV = F
		goto o
	}
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dH+F, dG, ao)
	aV = F
	goto o
ay:
	dA = 0
	ev = *(*int64)(unsafe.Add(a, _consts[40]))
	ew = *(*int64)(unsafe.Add(a, _consts[41]))
	b1 = ev + ew
	ex = Fn10050(m)
	a = m.M
	if b1 < ex {
		goto a0
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	Fn10051(m, b1)
	a = m.M
a0:
	if !(uint32(T) < 8193) {
		dB = Fn10052(m, T, 0)
		a = m.M
		aV = dB
		goto o
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[36]))))
	dC = Fn10048(m, aT)
	a = m.M
	if dC == 0 {
		goto aY
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[30]))))
	aU = aT * 12
	F = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	dD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	if uint32(dD) <= uint32(F) {
		T = ao
		goto B
	}
	goto aZ
aW:
	dQ = m.G0
	H = dQ - 32
	m.G0 = H
	U = ap
H:
	dR = *(*int32)(unsafe.Add(a, _consts[35]))
	if dR != 0 {
		goto a1
	}
	Fn10023(m)
	a = m.M
	goto H
a2:
	V = aZ
	goto f
a3:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = d1
	*(*int32)(unsafe.Add(a, uint32(H))) = U
	eC = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(eC) >> 20)
	d2 = *(*int32)(unsafe.Add(a, _consts[39]))
	d3 = Fn9991(m, d2, 33555012, H)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = H + 32
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[31]))) = I + aq
	dW = *(*int32)(unsafe.Add(a, _consts[33]))
	dX = -2
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(I)>>4)))) = uint8(dX)
	if aq == 0 {
		aZ = I
		goto p
	}
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dZ+I, dY, aq)
	aZ = I
	goto p
a1:
	dS = 0
	ez = *(*int64)(unsafe.Add(a, _consts[40]))
	eA = *(*int64)(unsafe.Add(a, _consts[41]))
	b2 = ez + eA
	eB = Fn10050(m)
	a = m.M
	if b2 < eB {
		goto a5
	}
	*(*int64)(unsafe.Add(a, _consts[40])) = 0
	Fn10051(m, b2)
	a = m.M
a5:
	if !(uint32(U) < 8193) {
		dT = Fn10052(m, U, 0)
		a = m.M
		aZ = dT
		goto p
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[36]))))
	dU = Fn10048(m, aX)
	a = m.M
	if dU == 0 {
		goto a3
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[30]))))
	aY = aX * 12
	I = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[31])))
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[32])))
	if uint32(dV) <= uint32(I) {
		U = aq
		goto H
	}
	goto a4
aT:
	ar = V
	goto aU
aR:
	bT = 2147483647
	goto aS
au:
	d6 = 34
	*(*uint8)(unsafe.Add(a, uint32(a8+as)+12)) = uint8(d6)
	goto av
}
func Fn10105(m *base.Module, l0 int64) {
	b := m.M
	var e, c, a, f, g, d, h int32
	_ = h
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a))) = l0
	f = *(*int32)(unsafe.Add(b, _consts[39]))
	g = m.G0
	d = g - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	h = Fn9976(m, f, 33555137, a)
	b = m.M
	m.G0 = d + c
	base.Wasm_trap_unreachable()
	for {
	}
}
