package p46

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p45"
	"math"
	"unsafe"
)

func Fn106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, F, G, j, i, H, I, J, k, f, K, L, N int32
	var O, P, Q, R, S, l, n, T, U, V, W int32
	var c, X, Y, o, p, Z, aa, ab, ac, ad, ae, q, af, ag, ah, r int64
	var ai, aj, ak, al, am, an, g, ao, ap, s, aq, ar, as, at, d, t int64
	var au, av, aw, ax, u, ay, az, aA, v, aB, aC, aD, w int64
	var x, y, aE, aF, z, aG, aH, h, A, e, B, aI, aJ float64
	_ = P
	C = m.G0
	b = C - 4496
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+384)) < 131073 {
		goto e
	}
	Fn937(m, b+384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Fn2649(m, b+2448, b+256, 87736, 1406816)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	x = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = x
	if base.I32_wrap_i64(o) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	z = base.F64_convert_i32_u(l1)
	k = G
i:
	f = k + l1
	aG = *(*float64)(unsafe.Add(a, uint32(f)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aG
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	Fn2649(m, b+336, b+160, 70904, 1407032)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	Fn2649(m, b+2448, b+144, 69568, 1407104)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	an = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aH
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 33030144 <= uint32(b+2448) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+2448)) < 131073 {
		goto g
	}
	Fn937(m, b+2448)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	P = base.B2i32(g != 1)
	if g != 1 {
		goto h
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto h
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	s = 1
	Q = Fn2630(m, b+128, 97184, 3)
	a = m.M
	if Q == 0 {
		goto j
	}
	d = s
	e = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	B = *(*float64)(unsafe.Add(a, uint32(b)+336))
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if t != 1 {
		goto k
	}
	if d != 1 {
		goto b
	}
	if base.F64_ne(B, e) != 0 {
		goto b
	}
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 4496
	return
a:
	return
l:
	Fn2538(m, 42, 67144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = y
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	i = j + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+448)))
	aE = *(*float64)(unsafe.Add(a, uint32(i)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aE
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	Fn2649(m, b+320, b+240, 87736, 1406888)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	Fn1565(m, b+304, b+224, 70640, b+208, 1406960, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(i)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aF
	q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn104(m, b+2448, l1, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	z = y
	k = j
	goto i
h:
	if g != 1 {
		d = g
		e = h
		goto c
	}
	if base.F64_ne(h, float64(1)) != 0 {
		d = g
		e = h
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	S = Fn2630(m, b+96, 109832, 13)
	a = m.M
	if S == 0 {
		d = g
		e = h
		goto c
	}
	d = 1
	e = float64(0)
	goto c
j:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	R = Fn2630(m, b+112, 109568, 4)
	a = m.M
	if R != 0 {
		goto m
	}
	A = float64(0)
n:
	d = s
	e = A
	goto c
m:
	A = float64(2)
	goto n
b:
	u = int64(*(*uint8)(unsafe.Add(a, uint32(f)+416)))
	aI = *(*float64)(unsafe.Add(a, uint32(f)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	Fn104(m, b+2448, l1, b+48, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = z
	v = int64(*(*uint8)(unsafe.Add(a, uint32(f)+432)))
	aJ = *(*float64)(unsafe.Add(a, uint32(f)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn104(m, b+2448, l1, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
k:
	l = base.I32_wrap_i64(d)
	n = base.I32_wrap_i64(t)
	if n&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if n != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(B) != base.I32_trunc_sat_f64_u(e) {
		goto b
	}
	goto d
p:
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	T = Fn2631(m, b+80, b+64)
	a = m.M
	if T != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, s, t, X, Y, Z, aa, ab, ac, u, e, ad, ae, c, v int32
	var k, af, ag, ah, w, ai, aj, ak, x, y, al, am, z, l, n, g int32
	var A, an, ao, B, ap, C, aq, D, E, F, ar, as, at, au, av, aw int32
	var ax, ay, az, G, H, o, I, J, aA, p, aB int32
	var f, h, aC, aD, K, aE, aF, aG, L, d, N, O, aH, aI, aJ, aK int64
	var aL, P, Q, aM, j, aN, aO, q, aP, aQ, aR, aS, R, S, aT, aU int64
	var aV, aW, aX, aY int64
	var i, T, aZ, a0, a1, r, a2, U, V, a3 float64
	_, _, _, _, _ = ak, am, an, au, aw
	W = m.G0
	b = W - 2352
	m.G0 = b
	s = -1
	t = 0
o:
	if s == 1 {
		F = t
		goto f
	}
	if 33030144 <= uint32(b+288) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+288)) < 131073 {
		goto g
	}
	Fn937(m, b+288)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = i
	if 1 < uint64(h+-1) {
		goto p
	}
	T = float64(0)
	if base.F64_gt(i, T)|base.F64_lt(i, T) != 1 {
		goto d
	}
	r = i
	j = h
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l1))) = r
	if base.I32_wrap_i64(j) != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
i:
	m.G0 = b + 2352
	return
s:
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+160))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*float64)(unsafe.Add(a, uint32(l0))) = a3
	goto i
a:
	az = int32(m.ExcTag)
	aX = int64(m.ExcVals[0])
	m.ExcPending = 0
	if az == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return
f:
	if F != 0 {
		goto v
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn2649(m, b+192, b+40, 95176, 1170656)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = a2
	if 1 < uint64(q+-1) {
		goto w
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+272))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto e
	}
j:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = av + -1
	goto i
q:
	ak = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = x + 1
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	if x < al {
		C = y
		goto k
	}
	am = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if z <= l {
		A = l
		goto x
	}
	n = l
y:
	if n != 0 {
		goto z
	}
	g = 8
A:
	if g < z {
		n = g
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = g
	A = g
x:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	B = Fn933(m, ao, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = B
	if B != 0 {
		goto B
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = Fn1394(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	Fn2649(m, b+256, b+120, 81856, 1060856)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch u {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 33:
		goto I
	case 67:
		goto l
	default:
	}
	if u == 195 {
		goto l
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665148671816368128
b:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	ai = Fn2630(m, b+88, 2584, 9)
	a = m.M
	if ai != 0 {
		goto r
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = 4680361514698276864
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn1544(m, b+224, b+72, -1925467671)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	r = a1
	j = aM
	goto h
p:
	if h == 0 {
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	Z = Fn2524(m, b+136)
	a = m.M
	if Z != 0 {
		r = i
		j = h
		goto h
	}
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4642648265865560064
	goto b
I:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	e = b + 240
	ad = 0
	ae = m.G0
	c = ae - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b+104)))
	k = v + base.I32_trunc_sat_f64_u(aZ)
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if af == ad {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ag != 0 {
		goto K
	}
J:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
c:
	O = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	aH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	w = base.I32_wrap_i64(O)
	if w == 33 {
		goto L
	}
	if w != 6 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
m:
	m.G0 = c + 48
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679489052221636608
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665131079630323712
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4657900691166068736
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679487952710008832
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4658340495817179136
	goto b
K:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(v+ah)))
	if d == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Fn2519(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto m
L:
	aI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a0))
	goto m
k:
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	D = aq + C*164 + -164
	E = b + 156
	if E == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	F = 0
	goto f
B:
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	C = ap
	goto k
z:
	g = n << 1
	goto A
N:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = ax + -1
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn2649(m, b+160, b+56, 88072, 1170800)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto s
e:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn2649(m, b+176, b+8, 88072, 1170728)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	goto j
w:
	if q == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	as = Fn2524(m, b+24)
	a = m.M
	if as != 0 {
		goto j
	}
	goto e
t:
	G = int32(aX)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 156
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if J == 0 {
		goto n
	}
	if I == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if aA == I {
		goto O
	}
	p = 0
P:
	if p != 0 {
		goto Q
	}
	Fn21(m, o, H)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	s = p
	t = H
	goto o
n:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	p = J
	goto P
}
func Fn154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, K, L, d int32
	var N, f, O, g, h, P, Q, R, S, T, i, U, j, k, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae int32
	var c, l, n, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, o, p, e, q, r, at, au, s, av, aw, ax, ay, az, aA, aB int64
	var t, aC, aD, u, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, v int64
	var a0, a1, a2, a3, a4, w, x float64
	y = m.G0
	b = y - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+592)) < 131073 {
		goto e
	}
	Fn937(m, b+592)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto h
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	Fn1565(m, b+480, b+384, 106936, b+368, 1322360, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	Fn2649(m, b+480, b+352, 107064, 1322432)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if E != 7 {
		goto i
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto b
	}
i:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	Fn2649(m, b+576, b+336, 70032, 1322504)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if G != 1 {
		goto j
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = am
k:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_add(a1, float64(1))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto l
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	Fn1565(m, b+480, b+304, 70032, b+288, 1322576, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	Fn1020(m, b+560, b+272, b+256, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	d = L + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = a2
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	N = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == N {
		goto c
	}
	if uint32(l1) < uint32(f) {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	g = int32(uint32(l1) >> 5)
	h = O + g&134217472 + g&224
	at = *(*int64)(unsafe.Add(a, uint32(h)))
	au = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(au^-1) == 0 {
		goto c
	}
m:
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(l1)>>9)))) = uint8(Q)
c:
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a3
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	Fn1747(m, b+480, b+224, b+208, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = 0
	T = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	if i == T {
		goto f
	}
	if uint32(l1) < uint32(i) {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	j = int32(uint32(l1) >> 5)
	k = U + j&134217472 + j&224
	aA = *(*int64)(unsafe.Add(a, uint32(k)))
	aB = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aB^-1) == 0 {
		goto f
	}
n:
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(l1)>>9)))) = uint8(W)
f:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a4
	if t != 6 {
		goto o
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn1541(m, b+400, b+112)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(u+-1) {
		goto p
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+400))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto d
	}
g:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn1727(m, b+480, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2640
	return
a:
	return
l:
	Fn2538(m, 42, 67144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2538(m, 42, 67144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	Fn1023(m, b+480, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
o:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	Fn2649(m, b+496, b+176, 67064, 1478816)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	Fn1716(m, b+480, b+160, b+144, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
d:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	Fn2649(m, b+512, b+80, 67064, 1324304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn1716(m, b+480, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
p:
	if u == 0 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	X = Fn2524(m, b+96)
	a = m.M
	if X == 0 {
		goto g
	}
	goto d
	goto d
}
func Fn155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, ac, ad, c, r, h, ae, af, s, t, ag, ah, ai, aj int32
	var ak, al, u, v, am, w, x, an, ao, ap int32
	var d, y, aq, ar, z, as, at, A, au, av, aw, B, ax, ay, C, az int64
	var aA, D, aB, aC, E, F, G, H, I, aD, aE, aF, J int64
	var i, j, K, L, aG, e, N, l, O, aH, aI, aJ, n, o, P, Q float64
	var aK, f, R, p, S, T, aL, g, U, q, V, W, k, X, aM, Y float64
	var Z, aN, aO, aP float64
	aa = m.G0
	b = aa - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+304)) < 131073 {
		goto e
	}
	Fn937(m, b+304)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ad + l1
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = i
	y = base.I64_extend_i32_u(h) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	j = base.F64_convert_i32_u(l1)
	if uint32(r) < uint32((h+-1)&255) {
		goto i
	}
	K = float64(0)
	if base.F64_gt(i, K)|base.F64_lt(i, K) != 1 {
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = i
	if uint32((h+-1)&255) < 2 {
		o = i
		goto f
	}
	if h&255 == 0 {
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	aj = Fn2524(m, b+144)
	a = m.M
	if aj == 0 {
		goto d
	}
g:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	Q = *(*float64)(unsafe.Add(a, uint32(c)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Q
	if B == 1 {
		f = Q
		goto k
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn1035(m, b+2352, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	f = aK
k:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
m:
	if v&134217727 != 0 {
		k = float64(0)
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = j
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	T = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = T
	if C == 1 {
		g = T
		goto o
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	Fn1035(m, b+2352, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	g = aL
o:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
q:
	if x&134217727 != 0 {
		goto r
	}
	W = float64(1)
s:
	k = W
n:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	X = float64(0)
	if base.F64_gt(k, X)|base.F64_lt(k, X) != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	aM = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.B2i32(an == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aM) == 0))
t:
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(D+-1) {
		goto u
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto b
	}
h:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2368
	return
a:
	return
d:
	ak = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = j
	goto g
f:
	P = float64(0)
	if base.F64_gt(o, P)|base.F64_lt(o, P) == 1 {
		goto g
	}
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = j
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	L = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = L
	if z == 1 {
		e = L
		goto v
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn1035(m, b+2352, b+128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	e = aG
v:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	if ag != 1 {
		goto y
	}
	aH = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	if base.F64_eq(aH, base.F64_convert_i32_u(t&4194048)) != 0 {
		n = float64(0)
		goto z
	}
y:
	aI = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = j
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn2649(m, b+208, b+112, 70904, 1364768)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+208))
	n = base.F64_convert_i32_u(base.B2i32(ai != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aJ) != 0))
z:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = n
	o = n
	goto f
i:
	if h&255 == 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	ae = Fn2524(m, b+160)
	a = m.M
	if ae != 0 {
		goto j
	}
	goto c
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		s = 0
		goto A
	}
	N = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), N)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto B
	}
	O = l
C:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
A:
	t = s
	goto x
B:
	O = base.F64_add(l, N)
	goto C
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		u = 0
		goto D
	}
	R = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), R)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto E
	}
	S = p
F:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
D:
	v = u
	goto m
E:
	S = base.F64_add(p, R)
	goto F
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		w = 0
		goto G
	}
	U = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto H
	}
	V = q
I:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
G:
	x = w
	goto q
H:
	V = base.F64_add(q, U)
	goto I
r:
	W = float64(0)
	goto s
b:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	aN = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	aO = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aN
	aP = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aP
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	aF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn153(m, b+2352, l1, b+48, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
u:
	if D == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	ao = Fn2524(m, b+64)
	a = m.M
	if ao != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, d, e, N, k, O, P, l, Q, R, n, S, T int32
	var U, g, V, W, X, Y, o, Z, aa, ab, p, ac, ad, q, ae, af int32
	var ag, ah, ai int32
	var c, r, s, t, aj, ak, u, al, am, v, an, w, ao, ap, h, aq int64
	var ar, as, at, au, x, av, i, aw, ax, y, ay, z, A, B, C, D int64
	var az, aA, aB, aC, f, aD, aE, aF, aG, E int64
	var aH, aI, aJ, aK, F, G, H, aL, j, I, aM, aN float64
	J = m.G0
	b = J - 2496
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+432)) < 131073 {
		goto d
	}
	Fn937(m, b+432)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	k = d + N
	aH = *(*float64)(unsafe.Add(a, uint32(k)+8))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aH
	if r == c {
		goto g
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	Fn1565(m, b+2480, b+224, 107008, b+208, 1330856, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	l = d + P
	aI = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aI
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn2649(m, b+2480, b+192, 70032, 1330928)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if am != 1 {
		goto b
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.F64_ne(aJ, float64(0)) != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	n = d + R
	aK = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aK
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn2649(m, b+384, b+176, 106936, 1331000)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(w+-1) {
		goto h
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+384))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	o = d + Y
	aL = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aL
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	Fn2649(m, b+2480, b+96, 107064, 1331144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = j
	if 1 < uint64(i+-1) {
		goto i
	}
	I = float64(0)
	if base.F64_gt(j, I)|base.F64_lt(j, I) == 1 {
		goto f
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto j
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
k:
	m.G0 = b + 2496
	return
a:
	return
l:
	Fn2538(m, 42, 67144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2538(m, 42, 67144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	g = d + U
	H = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l1)
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	Fn2649(m, b+304, b+144, 106936, 1331072)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn154(m, b+368, W, b+128, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
h:
	if w == 0 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	T = Fn2524(m, b+160)
	a = m.M
	if T == 0 {
		goto c
	}
	goto e
f:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	p = d + ab
	aM = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aM
	y = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	Fn2649(m, b+272, b+64, 107064, 1331216)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = z
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	q = d + ad
	B = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	aN = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aN
	if B == 0 {
		goto l
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1565(m, b+272, b+48, 107064, b+32, 1331288, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn1727(m, b+272, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
i:
	if i == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	aa = Fn2524(m, b+80)
	a = m.M
	if aa == 0 {
		goto b
	}
	goto f
j:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto k
}
func Fn209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, ay, b, F, j, G, az, aA, H, I, r, k, aB, aC, aD, aE int32
	var e, aF, J, aG, K, aH, aI, L, N, aJ, aK, O, s, t, h, P int32
	var aL, aM, Q, aN, R, aO, S, T, c, U, aP, aQ, aR, aS, V, aT int32
	var aU, u, W, aV, X, Y, v, l, aW, aX, aY, aZ, n, a0, a1, o int32
	var Z, aa, ab, ac, f, a2, ad, a3, a4, d, a5, i, w, ae, x, a6 int32
	var a7, a8, y, z, A, a9, ba, af, ag, bb, bc, bd, be, bf, bg, bh int32
	var ah, bi, ai, bj, aj, ak, bk, bl, bm, bn, bo, al, bp, am, bq, br int32
	var an, ao, B, ap, aq, bs, C, bt, bu int32
	var g, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, ar, as, bH int64
	var at, bI, bJ, bK, p, bL, bM, bN, bO, bP, bQ, au, bR, bS, bT, bU int64
	var av, q, bV, bW, bX, bY, aw int64
	var bZ, ax, b0, b1, D, b2, b3 float64
	_, _, _, _, _ = aI, aK, aL, bd, bf
	E = 0
	ay = m.G0
	b = ay - 2528
	m.G0 = b
	F = -1
	j = E
	G = E
i:
	if F == 1 {
		c = j
		U = G
		goto c
	}
	if 33030144 <= uint32(b+464) {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(az-(b+464)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = j
	Fn937(m, b+464)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	H = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[21]))))
	r = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	if uint32(aB) <= uint32(k) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))) = k + I
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	aD = 37
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(aD)
	e = k
k:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aF+e))) = 0
	J = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aG + e + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(J)
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH+e)+4)) = 1
	aI = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = L + 1
	*(*int32)(unsafe.Add(a, _consts[2])) = N
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if L < aJ {
		R = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = e
	aK = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	if O <= s {
		P = s
		goto l
	}
	t = s
m:
	if t != 0 {
		goto n
	}
	h = 8
o:
	if h < O {
		t = h
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = h
	P = h
l:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = Fn933(m, aM, P*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = Q
	if Q != 0 {
		goto p
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 2528
	return
f:
	goto q
a:
	br = int32(m.ExcTag)
	bY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if br == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
c:
	if U != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn2649(m, b+448, b+168, 91448, 1149416)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn2649(m, b+432, b+152, 4392, 1149488)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	Fn2649(m, b+384, b+136, 90664, 1149560)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	Fn2649(m, b+368, b+120, 87584, 1149632)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ax = float64(0)
	V = 7
	bE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if bE != 1 {
		u = V
		D = ax
		goto g
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_ne(b0, float64(1)) != 0 {
		u = V
		D = ax
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn2649(m, b+352, b+104, 87656, 1149704)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	u = aU
	D = b1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	W = b + 400
	aV = 2
	X = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[21]))))
	v = X * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	if uint32(aW) <= uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))) = l + Y
	aX = *(*int32)(unsafe.Add(a, _consts[24]))
	aY = 7
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(l)>>4)))) = uint8(aY)
	n = l
v:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(n)
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	o = a1 + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aV)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a0)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	Z = n + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto w
	}
	ab = aa
x:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	f = ac + base.I32_trunc_sat_f64_u(b2)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = D
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bZ
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a2)
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	if ad != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	a3 = 0
	a4 = m.G0
	d = a4 - 32
	m.G0 = d
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[27])))
	w = Fn2609(m, i, i)
	a = m.M
	ae = i << 3
	if ae == a3 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+a6, x+91512, ae)
z:
	if i < 1 {
		goto A
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 91512
	z = a7
	A = a8
B:
	ar = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if ar&-8796093022208 != -1618481116086272 {
		af = A
		goto C
	}
	a9 = Fn2618(m, base.I32_wrap_i64(ar))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(a9)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	bH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bH
	Fn2615(m, w, z, d)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	af = ba
C:
	ag = z + 1
	if i != ag {
		y = y + 8
		z = ag
		A = af
		goto B
	}
A:
	m.G0 = d + 32
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	Fn1490(m, b+320, b+88, 1059992, b+72)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
D:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	bN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	Fn1723(m, b+288, b+56, b+40, b+24, b+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = be + -1
	goto f
j:
	aE = Fn2540(m, I, 37)
	a = m.M
	e = aE
	goto k
e:
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	S = aO + R*164 + -164
	T = b + 252
	if T == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	c = e
	U = 0
	goto c
p:
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	R = aN
	goto e
n:
	h = t << 1
	goto o
E:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = bg + -1
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bh + c
	b3 = *(*float64)(unsafe.Add(a, _consts[28]))
	*(*float64)(unsafe.Add(a, uint32(ah)+8)) = b3
	au = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*uint8)(unsafe.Add(a, uint32(ah)+16)) = uint8(au)
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bi = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	if ai == bi {
		goto b
	}
	if uint32(c) < uint32(ai) {
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = int32(uint32(c) >> 5)
	ak = bj + aj&134217472 + aj&224
	bR = *(*int64)(unsafe.Add(a, uint32(ak)))
	bS = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if bR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bS^-1) == 0 {
		goto b
	}
F:
	bk = *(*int32)(unsafe.Add(a, _consts[9]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(c)>>9)))) = uint8(bl)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bT = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bU
	Fn2649(m, b+448, b+232, 67208, 1149776)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[32]))
	al = Fn2518(m, bn, 6)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	am = al + bp
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(am))) = bo + 505
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(al)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	bX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	Fn1716(m, b+256, b+216, b+200, b+184)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto f
u:
	aZ = Fn2540(m, Y, 7)
	a = m.M
	n = aZ
	goto v
w:
	ab = Z
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ad)
	goto D
r:
	an = int32(bY)
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = b + 252
	aq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aq == 0 {
		goto h
	}
	if ap == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if bs == ap {
		goto G
	}
	C = 0
H:
	if C != 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(b)+2524))
		F = C
		j = bt
		G = ao
		goto i
	}
	Fn21(m, B, ao)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	C = aq
	goto H
}
func Fn213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, i, n, g, h, G, H, I int32
	var J, K, L, o, d, N, O, P, p, Q, R, S, T, U int32
	var f, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, q, ag, ah, r int64
	var s, ai, aj, ak, al, am, an, e, ao, j, t, ap, aq, k, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, u int64
	var aL, aM, aN, aO, aP, c, v, w, aQ, x, aR, l float64
	_ = G
	y = m.G0
	b = y - 2416
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+336)) < 131073 {
		goto e
	}
	Fn937(m, b+336)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn2649(m, b+2400, b+256, 87584, 1194560)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if X != 1 {
		goto k
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_eq(aL, float64(5)) != 0 {
		goto f
	}
k:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	Fn2649(m, b+2400, b+240, 87584, 1194632)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if aa != 1 {
		goto l
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_eq(aM, float64(27)) != 0 {
		goto f
	}
l:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	Fn2649(m, b+2400, b+224, 87584, 1194704)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if ad != 1 {
		goto b
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.F64_ne(aN, float64(6)) != 0 {
		goto b
	}
f:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn2649(m, b+2400, b+208, 87624, 1194776)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+2408))
	if F != 7 {
		goto b
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		goto b
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = base.I32_trunc_sat_f64_u(aP)
	q = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if q != 7 {
		goto m
	}
	if i == 0 {
		goto b
	}
m:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	g = n + i
	h = base.I32_wrap_i64(q)
	G = base.B2i32(h != 72)
	c = float64(0)
n:
	if h != 72 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	w = base.F64_convert_i32_u(H)
p:
	if base.F64_lt(c, w) != 0 {
		goto g
	}
b:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2416
	return
a:
	return
g:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn2649(m, b+320, b+144, 87656, 1195928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	if h != 72 {
		goto q
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	d = base.I32_trunc_sat_f64_u(c)
r:
	if 2147483646 < uint32(d) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(N) <= uint32(d) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) <= uint32(d) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(n+P+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto s
	}
	k = 1
	l = base.F64_reinterpret_i64(e)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = l
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn873(m, b+2400, l1, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto n
t:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	J = Fn2643(m, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != -1 {
		goto b
	}
	goto g
o:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn1724(m, b+2400, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = v
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = s
	if r != s {
		goto t
	}
	w = v
	goto p
q:
	if h&-129 != 67 {
		goto u
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn1120(m, b+2400, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	goto d
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto v
	}
	o = 0
w:
	d = o
	goto r
v:
	o = -1
	goto w
i:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn1717(m, b+288, b+64, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(i)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn1617(m, b+2400, b+32, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	k = aq
	l = aR
	goto j
s:
	if e&4398046511104 == 0 {
		goto x
	}
	p = b + 2400
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	j = ao
	x = aQ
y:
	if base.I32_wrap_i64(j) != 0 {
		k = j
		l = x
		goto j
	}
	goto c
x:
	j = int64(uint64(e)>>43) & 255
	x = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto y
u:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	Fn1717(m, b+2400, b+128, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	goto d
}
func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, S, i, g, T, n, s, t, o, j, U, V, W int32
	var X, h, Y, u, k, v, w, Z, x, aa, y, z, ab, ac, A, l int32
	var ad, ae, af, ag, ah, ai, aj, B, e, ak, al, am, C, an, ao, ap int32
	var aq, ar, as int32
	var d, at, au, av, aw, D, E, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, F, f, aP, p, G, aQ, aR int64
	var q, aS, aT, aU, aV, H, I, J, K, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4 int64
	var L, c, N, a5, O, a6, r, a7 float64
	P = m.G0
	b = P - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+368)) < 131073 {
		goto d
	}
	Fn937(m, b+368)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	S = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	g = i + l1
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))))
	L = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_extend_i32_u(n)
	s = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[21]))))
	o = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if uint32(U) <= uint32(j) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))) = j + t
	V = *(*int32)(unsafe.Add(a, _consts[24]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(j)>>4)))) = uint8(W)
	h = j
l:
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	k = u + h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	v = h + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	base.MemoryFill(m, u+v, int32(0), int32(32))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(i+h))) = w
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = base.F64_convert_i32_u(h)
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))) = uint8(Z)
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	if x == w {
		goto e
	}
	if uint32(l1) < uint32(x) {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	y = int32(uint32(l1) >> 5)
	z = aa + y&134217472 + y&224
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	au = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(au^-1) == 0 {
		goto e
	}
m:
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l1)>>9)))) = uint8(ac)
e:
	A = base.I32_trunc_sat_f64_u(L)
	l = i + A
	c = float64(0)
n:
	if n == 72 {
		goto o
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn1724(m, b+2432, b+240)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = N
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = E
	if D != E {
		goto p
	}
	if base.F64_lt(c, N) != 0 {
		goto f
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto q
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
r:
	m.G0 = b + 2448
	return
a:
	return
k:
	X = Fn2540(m, t, 72)
	a = m.M
	h = X
	goto l
b:
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn2649(m, b+320, b+80, 91784, 1152728)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn2649(m, b+2432, b+64, 91896, 1152800)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a7
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	Fn2649(m, b+272, b+48, 91800, 1152872)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn1716(m, b+2432, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto n
s:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(c)
t:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ak) <= uint32(e) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(al) <= uint32(e) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+am+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto u
	}
	r = base.F64_reinterpret_i64(f)
	q = 1
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = r
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(c, base.F64_convert_i32_u(ai)) != 0 {
		goto s
	}
	goto g
f:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if n&127 != 67 {
		goto v
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	Fn1120(m, b+2432, b+160, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	goto b
p:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	ae = Fn2643(m, b+224, b+208)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto g
	}
	goto f
v:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn1717(m, b+2432, b+192, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	goto b
q:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto r
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto w
	}
	B = 0
x:
	e = B
	goto t
w:
	B = -1
	goto x
i:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	Fn1717(m, b+304, b+128, b+112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(A)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn1617(m, b+2432, b+96, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	r = a6
	q = aR
	goto j
u:
	if f&4398046511104 == 0 {
		goto y
	}
	C = b + 2432
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	O = a5
	p = aP
z:
	if base.I32_wrap_i64(p) != 0 {
		r = O
		q = p
		goto j
	}
	goto c
y:
	O = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto z
}
func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, F, d, G, H, g, f, I, J, c, i, h, K int32
	var L, N, j, O, k, P, Q, R, S, T, U, V, W, X int32
	var l, n, Y, o, p, q, r, Z, aa, ab, ac, ad, ae, af, ag, s int64
	var e, t, u, ah, ai, aj, ak, al, am, an, v, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, w, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, x int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, y, z, a7, A, B, a8 float64
	C = m.G0
	b = C - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+576)) < 131073 {
		goto d
	}
	Fn937(m, b+576)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	d = F + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aZ
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	Fn2649(m, b+528, b+416, 81944, 1284632)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a0
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	ad = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	Fn2476(m, b+464, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a4
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(g)
	if g != 33 {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	f = b + 448
	I = 0
	J = m.G0
	c = J - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(b+320)))
	h = i + base.I32_trunc_sat_f64_u(a5)
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == I {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if L != 0 {
		goto j
	}
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	j = base.I32_wrap_i64(u)
	if j == 33 {
		goto k
	}
	if j != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
e:
	m.G0 = c + 48
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	O = Fn2630(m, b+304, 7648, 8)
	a = m.M
	z = base.F64_convert_i32_s(O)
m:
	a7 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a7
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(k) & 255
	if base.F64_eq(z, float64(0)) != 0 {
		goto n
	}
	if k&255 != 6 {
		goto o
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn1541(m, b+432, b+144)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(v+-1) {
		goto p
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+432))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto f
	}
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn1716(m, b+512, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto q
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
r:
	m.G0 = b + 2624
	return
a:
	return
h:
	if g == 6 {
		goto s
	}
	y = float64(0)
t:
	z = y
	goto m
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+N)))
	if e == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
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
	goto e
k:
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a6))
	goto e
s:
	y = float64(1)
	goto t
n:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	Fn2649(m, b+464, b+288, 103016, 1284776)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a8
	w = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	Fn1716(m, b+544, b+272, b+256, b+240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
o:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn2649(m, b+480, b+224, 67064, 1477808)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn1723(m, b+464, b+208, b+192, b+176, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
f:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn2649(m, b+496, b+112, 67064, 1284704)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn1723(m, b+512, b+96, b+80, b+64, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
p:
	if v == 0 {
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	P = Fn2524(m, b+128)
	a = m.M
	if P == 0 {
		goto g
	}
	goto f
q:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto r
}
func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var W, a, X, Y, Z, aa, ab, n, o, p, ac, q, r, s, ad, ae int32
	var t, af, ag, u, v, w, ah, x, y, z, ai, aj, ak, al, am int32
	var c, A, B, an, ao, ap, aq, ar, C, as, at, D, au, av, aw, ax int64
	var ay, h, E, F, G, az, aA, H, aB, aC, aD, aE, aF, I, aG, aH int64
	var aI, aJ, aK, aL, aM, J, K, aN, aO, aP, aQ, L int64
	var d, N, i, O, e, P, j, Q, aR, R, f, S, k, T, g, U float64
	var l, V float64
	W = m.G0
	a = W - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto b
	}
	X = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(X-(a+448)) < 131073 {
		goto b
	}
	Fn937(m, a+448)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if Z == 0 {
		goto d
	}
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = A
	B = 4680772732047065088
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = B
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	Fn1173(m, a+400, a+256, a+240, -1595575382)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if ap == 1 {
		n = a + 400
		goto e
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ar
	Fn1035(m, a+336, a+224)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = a + 336
e:
	d = *(*float64)(unsafe.Add(b, uint32(n)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if C == 1 {
		q = l3
		goto h
	}
	as = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = at
	Fn1035(m, a+320, a+208)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = a + 320
h:
	e = *(*float64)(unsafe.Add(b, uint32(q)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
j:
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = D
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_s(s | p)
	au = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = D
	Fn1565(m, a+432, a+192, 87840, a+176, 1418552, 1)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ay
	Fn2649(m, a+336, a+160, 87624, 1418624)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = h
	E = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = E
	F = h & 4294967295
	if F != 7 {
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 2
	aR = *(*float64)(unsafe.Add(b, uint32(a)+416))
	t = base.I32_trunc_sat_f64_u(aR)
	if t != 0 {
		goto l
	}
	R = float64(0)
m:
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = R
	if t != 0 {
		goto c
	}
n:
	aL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aM
	Fn2649(m, a+336, a+48, 4488, 1418768)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = J
	aN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aQ
	Fn480(m, a+336, a+32, a+16, a)
	b = m.M
	ak = m.ExcPending
	if ak == 0 {
		L = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(b, uint32(l0))) = L
		m.G0 = a + 2496
		return
	}
a:
	return
o:
	Fn2538(m, 42, 67144)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2538(m, 42, 67144)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto p
	}
	N = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), N)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto q
	}
	O = i
r:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
p:
	p = o
	goto g
q:
	O = base.F64_add(i, N)
	goto r
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto s
	}
	P = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), P)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto t
	}
	Q = j
u:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
s:
	s = r
	goto j
t:
	Q = base.F64_add(j, P)
	goto u
c:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = G
	az = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aA
	H = 4680772732047065088
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = G
	Fn1173(m, a+384, a+144, a+128, -1595575382)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if aB == 1 {
		u = a + 384
		goto v
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aD
	Fn1035(m, a+320, a+112)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = a + 320
v:
	f = *(*float64)(unsafe.Add(b, uint32(u)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
x:
	if C == 1 {
		x = l3
		goto y
	}
	aE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aF
	Fn1035(m, a+272, a+96)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = a + 272
y:
	g = *(*float64)(unsafe.Add(b, uint32(x)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
A:
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_s(z | w)
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = I
	aG = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	aI = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aI
	Fn1565(m, a+336, a+80, 87840, a+64, 1418696, 1)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aK
	goto n
k:
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4607182418800017408
	if F == 0 {
		goto o
	}
	goto c
l:
	R = float64(1)
	goto m
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		v = 0
		goto B
	}
	S = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), S)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto C
	}
	T = k
D:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
B:
	w = v
	goto x
C:
	T = base.F64_add(k, S)
	goto D
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		y = 0
		goto E
	}
	U = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto F
	}
	V = l
G:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
E:
	z = y
	goto A
F:
	V = base.F64_add(l, U)
	goto G
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, ar, i, x, q, as, at, y, z, A, r, j, au, av int32
	var aw, ax, f, ay, B, k, C, D, az, E, aA, s, F, G, aB, aC int32
	var H, aD, aE, aF, aG, aH, I, J, K, aI, aJ, aK, aL, L, N, O int32
	var t, l, aM, aN, aO, h, n, P, aP, Q, aQ, u, R, S, aR, aS int32
	var T, aT, aU, aV, aW, aX int32
	var c, aY, aZ, a0, a1, a2, a3, a4, a5, U, V, W, X, Y, o, Z int64
	var a6, a7, a8, a9, aa, ab, ba, bb, bc, bd, be, ac, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, ad, ae, af, ag, ah, p, ai int64
	var aj, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, ak int64
	var v, al, am, d, g, an, w, ao, e float64
	ap = m.G0
	b = ap - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+496)) < 131073 {
		goto e
	}
	Fn937(m, b+496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	x = i + l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	v = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto l
	}
	al = float64(0)
	if base.F64_gt(v, al)|base.F64_lt(v, al) == 1 {
		goto f
	}
b:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 2560
	return
a:
	return
m:
	Fn2538(m, 42, 67144)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2538(m, 42, 67144)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	Fn2649(m, b+480, b+304, 87592, 1112264)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+480))
	y = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if y == 72 {
		goto o
	}
	if y != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto g
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	z = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[21]))))
	r = z * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	if uint32(au) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))) = j + A
	av = *(*int32)(unsafe.Add(a, _consts[24]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(j)>>4)))) = uint8(aw)
	f = j
q:
	ay = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	k = B + f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	C = f + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, B+C, int32(0), int32(32))
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	D = b + 176
	d = *(*float64)(unsafe.Add(a, uint32(D)))
	U = *(*int64)(unsafe.Add(a, uint32(D)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto c
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto s
	}
	X = W
t:
	o = X
h:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aC + f
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	if o == 0 {
		goto u
	}
	Z = o
v:
	*(*int64)(unsafe.Add(a, uint32(H+aB)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(i+f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(f)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if aD == 0 {
		goto n
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	Fn1565(m, b+432, b+160, 87592, b+144, 1112336, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto m
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	Fn1173(m, b+400, b+128, b+112, -1554927784)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if bc == 1 {
		I = b + 400
		goto w
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Fn1035(m, b+2544, b+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	I = b + 2544
w:
	g = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
y:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(K | 16)
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn1565(m, b+416, b+80, 32952, b+64, 1112408, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	if q&255 == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	as = Fn2524(m, b+320)
	a = m.M
	if as == 0 {
		goto b
	}
	goto f
g:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	Fn2649(m, b+384, b+48, 67336, 1468952)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn1716(m, b+464, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(am))+12))
	if aJ == 0 {
		goto z
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	Fn2649(m, b+416, b+288, 67336, 1112480)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	Fn1716(m, b+448, b+272, b+256, b+240)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
A:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bw
	goto b
p:
	ax = Fn2540(m, A, 72)
	a = m.M
	f = ax
	goto q
c:
	o = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
r:
	if base.F64_ge(d, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
C:
	o = base.I64_extend_i32_u(G) | -2212217395085312
	goto h
s:
	X = 9221120237041090560
	goto t
i:
	az = 0
	E = Fn2518(m, az, 4)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	s = E + aA
	Y = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(d, float64(0))
	if uint64(Y) < 4294967296 {
		goto D
	}
	F = 2
E:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	G = E
	goto C
D:
	F = 1
	goto E
u:
	Z = -2243003720663040
	goto v
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		J = 0
		goto F
	}
	an = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), an)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto G
	}
	ao = w
H:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
F:
	K = J
	goto y
G:
	ao = base.F64_add(w, an)
	goto H
z:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	N = 72
	O = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[21]))))
	t = L * 12
	l = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	if uint32(aM) <= uint32(l) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22]))) = l + O
	aN = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(l)>>4)))) = uint8(N)
	h = l
J:
	n = i + h
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	P = b + 224
	e = *(*float64)(unsafe.Add(a, uint32(P)))
	ad = *(*int64)(unsafe.Add(a, uint32(P)+8))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto d
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto K
	}
	af = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(af) {
		goto L
	}
	ag = af
M:
	p = ag
j:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	T = aS + h
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	if p == 0 {
		goto N
	}
	ai = p
O:
	*(*int64)(unsafe.Add(a, uint32(T+aR)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(h)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	Fn1170(m, b+448, b+208, b+192)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto A
I:
	aO = Fn2540(m, O, N)
	a = m.M
	h = aO
	goto J
d:
	p = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
K:
	if base.F64_ge(e, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
P:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
Q:
	p = base.I64_extend_i32_u(S) | -2212217395085312
	goto j
L:
	ag = 9221120237041090560
	goto M
k:
	aP = 0
	Q = Fn2518(m, aP, 4)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Q + aQ
	ah = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(e, float64(0))
	if uint64(ah) < 4294967296 {
		goto R
	}
	R = 2
S:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	S = Q
	goto Q
R:
	R = 1
	goto S
N:
	ai = -2243003720663040
	goto O
}
func Fn592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, C, g, aq, ar, D, as, E, F, u, h, at, au int32
	var av, aw, i, ax, ay, j, G, H, I, az, k, l, aA, aB, aC, aD int32
	var J, aE, K, L, v, n, aF, aG, aH, aI, o, aJ, aK, p, N, O int32
	var P, e, Q, R, aL, aM, d, aN, f, w, S, x, aO, aP, aQ, y int32
	var z, A, aR, aS, T, U, aT, aU, aV int32
	var c, B, aW, q, V, aX, aY, aZ, r, a0, a1, a2, a3, a4, a5, W int64
	var a6, X, a7, a8, Y, a9, ba, bb, bc, Z, bd, be, bf, aa, ab, bg int64
	var ac, bh, bi, bj, s, ad, ae, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, t, bv, bw, bx, by, bz int64
	var af, bA, bB, bC, bD, ag, bE, ah, ai, aj, ak, al, am, bF, bG float64
	an = m.G0
	b = an - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+528)) < 131073 {
		goto d
	}
	Fn937(m, b+528)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if B == c {
		goto e
	}
	if B != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto e
	}
h:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	g = C + l1
	bA = *(*float64)(unsafe.Add(a, uint32(g)+72))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	bB = *(*float64)(unsafe.Add(a, uint32(g)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bB
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bA
	V = int64(*(*uint8)(unsafe.Add(a, uint32(g)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	Fn1716(m, b+464, b+320, b+304, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	Fn1716(m, b+416, b+272, b+256, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = C
	ag = bC
	W = a4
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = W
	*(*float64)(unsafe.Add(a, uint32(l4))) = ag
	l = k + l1
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	bE = *(*float64)(unsafe.Add(a, uint32(l)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bE
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(X+-1) {
		goto j
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto c
	}
a:
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	bF = *(*float64)(unsafe.Add(a, uint32(l)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bF
	J = b + 448
	aE = 2
	K = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[21]))))
	v = K * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	if uint32(aF) <= uint32(n) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))) = n + L
	aG = *(*int32)(unsafe.Add(a, _consts[24]))
	aH = 7
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(n)>>4)))) = uint8(aH)
	o = n
l:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(o)
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aK + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(aE)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aJ)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	N = o + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto m
	}
	P = O
n:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	bG = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = k + base.I32_trunc_sat_f64_u(bG)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(B)
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = af
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	if R != 0 {
		goto o
	}
	aL = 0
	aM = m.G0
	d = aM - 32
	m.G0 = d
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
	w = Fn2609(m, f, f)
	a = m.M
	S = f << 3
	if S == aL {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+aO, x+106448, S)
p:
	if f < 1 {
		goto q
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 106448
	z = aP
	A = aQ
r:
	aa = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if aa&-8796093022208 != -1618481116086272 {
		T = A
		goto s
	}
	aR = Fn2618(m, base.I32_wrap_i64(aa))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aR)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	bg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	Fn2615(m, w, z, d)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	T = aS
s:
	U = z + 1
	if f != U {
		y = y + 8
		z = U
		A = T
		goto r
	}
q:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(w)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	Fn1490(m, b+416, b+160, 1069208, b+144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
t:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	bk = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bo = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	Fn2476(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
u:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn1723(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		m.G0 = b + 2576
		return
	}
b:
	return
e:
	D = b + 480
	as = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[21]))))
	u = E * 12
	h = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	at = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	if uint32(at) <= uint32(h) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))) = h + F
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	av = 7
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(av)
	i = h
w:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(i)
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ay + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(as)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	G = i + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto x
	}
	I = H
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+480))
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	k = az
	ag = bD
	W = a5
	goto i
v:
	aw = Fn2540(m, F, 7)
	a = m.M
	i = aw
	goto w
x:
	I = G
	goto y
f:
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bt
	goto u
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(Y+-1) {
		goto z
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto g
	}
	goto a
j:
	if X == 0 {
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	aA = Fn2524(m, b+224)
	a = m.M
	if aA != 0 {
		goto a
	}
	goto c
g:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	Fn2649(m, b+496, b+192, 106416, 1317104)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(Z+-1) {
		goto A
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+496))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto a
	}
	goto f
z:
	if Y == 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	aB = Fn2524(m, b+208)
	a = m.M
	if aB == 0 {
		goto a
	}
	goto g
A:
	if Z == 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	aD = Fn2524(m, b+176)
	a = m.M
	if aD != 0 {
		goto f
	}
	goto a
k:
	aI = Fn2540(m, L, 7)
	a = m.M
	o = aI
	goto l
m:
	P = N
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(R)
	goto t
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var am, b, an, ao, g, u, h, ap, aq, ar, H, as, at, au, av, aw int32
	var I, ax, i, ay, J, K, n, L, az, aA, v, aB, aC, aD, o, N int32
	var aE, O, P, w, p, aF, aG, aH, aI, q, aJ, aK, r, Q, R, S int32
	var c, aL, T, aM, aN, d, aO, k, x, U, y, aP, aQ, aR, z, A int32
	var B, aS, aT, V, W, aU, aV, C, D, E int32
	var s, X, l, aW, Y, Z, aX, f, aY, F, aa, aZ, a0, e, ab, a1 int64
	var a2, a3, a4, ac, a5, a6, ad, a7, a8, ae, af, a9, ba, bb, bc, bd int64
	var be, bf, ag, ah, bg, ai, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br int64
	var aj, bs, bt, bu, ak, bv, j, bw, G, al, bx, by, t, bz, bA, bB float64
	var bC, bD float64
	am = m.G0
	b = am - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+320)) < 131073 {
		goto h
	}
	Fn937(m, b+320)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	aj = float64(0)
	X = 7
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(l7)))
	u = base.I32_trunc_sat_f64_u(bs)
	h = g + u
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 4 <= uint32(ap) {
		goto l
	}
	e = X
	j = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = j
	i = g + l1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	bw = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	J = 7
	if e == 0 {
		t = aj
		o = J
		goto e
	}
	K = base.I32_trunc_sat_f64_u(j)
	if e != 7 {
		goto m
	}
	if K == 0 {
		t = aj
		o = J
		goto e
	}
m:
	G = *(*float64)(unsafe.Add(a, uint32(i)+40))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = G
	al = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ab != 1 {
		goto n
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(al, G) != 0 {
		goto b
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	bx = *(*float64)(unsafe.Add(a, uint32(i)+40))
	t = bx
	o = aA
e:
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	bz = *(*float64)(unsafe.Add(a, uint32(l6)))
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = b + 272
	aE = 5
	O = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[21]))))
	w = O * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	if uint32(aF) <= uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22]))) = p + P
	aG = *(*int32)(unsafe.Add(a, _consts[24]))
	aH = 7
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(p)>>4)))) = uint8(aH)
	q = p
p:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(q)
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aK + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aE)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aJ)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Q = q + 16
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto q
	}
	S = R
r:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = S
	bB = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(bB)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bw
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bA
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(be)
	bC = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bC
	bf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bd)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bz
	aL = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aL)
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	if T != 0 {
		goto s
	}
	aM = 0
	aN = m.G0
	d = aN - 32
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[43])))
	x = Fn2609(m, k, k)
	a = m.M
	U = k << 3
	if U == aM {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+aP, y+72552, U)
t:
	if k < 1 {
		goto u
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 72552
	A = aQ
	B = aR
v:
	ag = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ag&-8796093022208 != -1618481116086272 {
		V = B
		goto w
	}
	aS = Fn2618(m, base.I32_wrap_i64(ag))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aS)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	bg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	Fn2615(m, x, A, d)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aT
w:
	W = A + 1
	if k != W {
		z = z + 8
		A = W
		B = V
		goto v
	}
u:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(x)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	bh = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn1490(m, b+2368, b+48, 1054808, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
x:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto y
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	C = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto j
	}
	if D&2147483519 == 67 {
		goto j
	}
	bD = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bD) != 0) != 0 {
		E = C
		goto z
	}
j:
	E = b
z:
	bo = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
A:
	m.G0 = b + 2384
	return
a:
	return
l:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aq) < 4 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+ar)+24))
	if l == 0 {
		goto k
	}
	if uint64(l) <= 18444492273895866367 {
		goto f
	}
	if l&4398046511104 == 0 {
		goto B
	}
	H = b + 2368
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2376)))
	Y = aW
C:
	if Y != 0 {
		goto f
	}
k:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(u)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn1617(m, b+2368, b+176, 3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if at != 0 {
		goto f
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(bt) == 0 {
		e = X
		j = float64(0)
		goto c
	}
f:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(au) < 4 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(av) < 4 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+aw)+24))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	e = 1
	j = base.F64_reinterpret_i64(f)
	goto c
B:
	Y = int64(uint64(l)>>43) & 255
	goto C
d:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn1617(m, b+2368, b+160, 3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	e = a0
	j = bv
	goto c
D:
	if f&4398046511104 == 0 {
		goto E
	}
	I = b + 2368
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	F = aY
	ak = bu
F:
	if base.I32_wrap_i64(F) != 0 {
		e = F
		j = ak
		goto c
	}
	goto d
E:
	F = int64(uint64(f)>>43) & 255
	ak = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto F
b:
	v = base.I32_wrap_i64(e)
	if v < 6 {
		goto g
	}
	if base.B2i32(v == 7)&base.B2i32(K == 0) != 0 {
		goto g
	}
	if v|128 == 195 {
		goto g
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	Fn1161(m, b+288, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
G:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	Fn1202(m, b+2368, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2376)))
	by = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	t = by
	o = aD
	goto e
n:
	L = base.I32_wrap_i64(ab)
	if L&-129 != 67 {
		goto H
	}
	if n&127 == 67 {
		goto I
	}
H:
	if L != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(al) == base.I32_trunc_sat_f64_u(G) {
		goto i
	}
	goto b
I:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	az = Fn2631(m, b+144, b+128)
	a = m.M
	if az == 0 {
		goto b
	}
	goto i
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	goto G
o:
	aI = Fn2540(m, P, 7)
	a = m.M
	q = aI
	goto p
q:
	S = Q
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(T)
	goto x
y:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto A
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ao, b, ap, aq, ar, I, as, J, K, t, g, at, au, av, aw, h int32
	var ax, ay, i, L, N, O, u, j, az, P, aA, aB, d, aC, f, v int32
	var Q, w, aD, aE, aF, x, y, z, aG, aH, R, S, aI, T, U, V int32
	var aJ, W, X, A, k, aK, aL, aM, aN, l, aO, aP, n, Y, Z, aa int32
	var aQ, c, ab, o, aR, p, B, aS, ac, ad, ae, aT, aU, aV, af, q int32
	var aW, r, C, aX, ag, ah, ai, aY, aZ, a0, a1, D, E, F, a2 int32
	var e, a3, a4, a5, aj, ak, a6, al, a7, a8, a9, ba, bb, bc, s, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, am, an, G, H, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW float64
	ao = m.G0
	b = ao - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+400)) < 131073 {
		goto b
	}
	Fn937(m, b+400)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	ar = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ar != 1 {
		goto f
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	I = b + 352
	as = 2
	J = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[21]))))
	t = J * 12
	g = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	at = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	if uint32(at) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22]))) = g + K
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	av = 7
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(g)>>4)))) = uint8(av)
	h = g
h:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(h)
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ay + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(as)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	L = h + 16
	N = 2147483647
	if uint32(L) < uint32(N) {
		goto i
	}
	O = N
j:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = u + base.I32_trunc_sat_f64_u(bP)
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(a5)
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bQ
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(az)
	P = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	if P != 0 {
		goto k
	}
	aA = 0
	aB = m.G0
	d = aB - 32
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[45])))
	v = Fn2609(m, f, f)
	a = m.M
	Q = f << 3
	if Q == aA {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*int32)(unsafe.Add(a, uint32(w+v)+4))
	base.MemoryCopy(m, w+aD, w+102880, Q)
l:
	if f < 1 {
		goto m
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	x = 102880
	y = aE
	z = aF
n:
	aj = *(*int64)(unsafe.Add(a, uint32(z+x)))
	if aj&-8796093022208 != -1618481116086272 {
		R = z
		goto o
	}
	aG = Fn2618(m, base.I32_wrap_i64(aj))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aG)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ak
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a6
	Fn2615(m, v, y, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aH
o:
	S = y + 1
	if f != S {
		x = x + 8
		y = S
		z = R
		goto n
	}
m:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(v)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	Fn1490(m, b+288, b+192, 1066472, b+176)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
p:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	c = u
q:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bk
	ab = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bl == 7 {
		goto r
	}
	o = ab
s:
	if o == 0 {
		p = ab
		goto t
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aR
t:
	if p == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[46])))
	if int32(uint32(B)>>16) != p {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ac = c + aS
	ad = B & 65535
	ae = ad << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	bT = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bT
u:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	aU = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if aU == 0 {
		goto v
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	Fn1565(m, b+288, b+144, 83056, b+128, 1282616, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	af = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l3)))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bx == 7 {
		goto w
	}
	q = af
x:
	if q == 0 {
		r = af
		goto y
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = aW
y:
	if r == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[47])))
	if int32(uint32(C)>>16) != r {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ag = c + aX
	ah = C & 65535
	ai = ah << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	bV = *(*float64)(unsafe.Add(a, uint32(ag+ai+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bV
z:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn2649(m, b+288, b+96, 102832, 1282760)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	bB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	Fn1723(m, b+320, b+80, b+64, b+48, b+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a1 == 0 {
		goto A
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	D = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto e
	}
	if E&2147483519 == 67 {
		goto e
	}
	bW = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bW) != 0) != 0 {
		F = D
		goto B
	}
e:
	F = b
B:
	bL = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
C:
	m.G0 = b + 2448
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = T + l1
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1136)))
	bR = *(*float64)(unsafe.Add(a, uint32(U)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	V = b + 336
	aJ = 2
	W = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[21]))))
	A = W * 12
	k = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	if uint32(aK) <= uint32(k) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22]))) = k + X
	aL = *(*int32)(unsafe.Add(a, _consts[24]))
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(k)>>4)))) = uint8(aM)
	l = k
E:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(l)
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aP + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(aJ)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	Y = l + 16
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto F
	}
	aa = Z
G:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	bd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	Fn1723(m, b+384, b+256, b+240, b+224, b+208)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = T
	goto q
g:
	aw = Fn2540(m, K, 7)
	a = m.M
	h = aw
	goto h
i:
	O = L
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(P)
	goto p
D:
	aN = Fn2540(m, X, 7)
	a = m.M
	l = aN
	goto E
F:
	aa = Y
	goto G
r:
	o = base.I32_trunc_sat_f64_u(bS)
	goto s
c:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	Fn1559(m, b+288, b+160, 98952, 1282544)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto u
v:
	Fn2538(m, 42, 67144)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	q = base.I32_trunc_sat_f64_u(bU)
	goto x
d:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	Fn1559(m, b+288, b+112, 98936, 1282688)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto z
A:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	goto C
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, Z, c, aa, q, ab, ac, ad, ae, r, af, s, t int32
	var ag, ah, ai, u, aj, ak, al, am, v, an, w, x, ao, ap, aq, y int32
	var ar, as, at, au, z, av, A, B, aw, ax, ay, az, aA int32
	var d, g, aB, h, aC, aD, aE, aF, C, aG, e, aH, aI, aJ, aK, aL int64
	var D, aM, f, aN, aO, aP, aQ, aR, E, F, aS, aT, G, H, aU, aV int64
	var aW, aX, I int64
	var i, aY, J, j, K, L, k, N, aZ, O, l, P, Q, n, R, a0 float64
	var S, o, T, U, p, V, a1, a2, a3, a4 float64
	W = m.G0
	b = W - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+192)) < 131073 {
		goto e
	}
	Fn937(m, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Z + l1
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	i = base.F64_convert_i32_u(l1)
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	if g == 7 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	aY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	K = aY
m:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	aB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	Fn421(m, b+176, l1, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = L
	if 2 <= uint64(h+-1) {
		goto n
	}
	k = L
o:
	N = float64(0)
	if base.F64_gt(k, N)|base.F64_lt(k, N) == 1 {
		goto f
	}
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	if ai == 7 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	P = aZ
q:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = P
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	Fn421(m, b+2240, l1, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = Q
	if 2 <= uint64(e+-1) {
		goto r
	}
	n = Q
s:
	R = float64(0)
	if base.F64_gt(n, R)|base.F64_lt(n, R) == 1 {
		goto g
	}
c:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	if aq == 7 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	T = a0
u:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = T
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	aM = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn421(m, b+2240, l1, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	U = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = U
	if 2 <= uint64(f+-1) {
		goto v
	}
	p = U
w:
	V = float64(0)
	if base.F64_gt(p, V)|base.F64_lt(p, V) == 1 {
		goto h
	}
d:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = a2
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	aS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn1734(m, b+2240, b+48, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = a4
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	aU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn1734(m, b+2240, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto x
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
y:
	m.G0 = b + 2256
	return
a:
	return
f:
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	ae = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if r == ae {
		goto i
	}
	if uint32(l1) < uint32(r) {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	s = int32(uint32(l1) >> 5)
	t = af + s&134217472 + s&224
	aE = *(*int64)(unsafe.Add(a, uint32(t)))
	aF = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aF^-1) == 0 {
		goto i
	}
z:
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(l1)>>9)))) = uint8(ah)
i:
	goto b
n:
	if h == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	ac = Fn2524(m, b+128)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto f
l:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	J = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	q = base.I32_trunc_sat_f64_u(J)
	if q != 0 {
		goto A
	}
	j = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	if q == 0 {
		k = j
		goto o
	}
	K = J
	goto m
A:
	j = float64(1)
	goto B
g:
	al = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	am = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if v == am {
		goto j
	}
	if uint32(l1) < uint32(v) {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(l1) >> 5)
	x = an + w&134217472 + w&224
	aK = *(*int64)(unsafe.Add(a, uint32(x)))
	aL = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aL^-1) == 0 {
		goto j
	}
C:
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(l1)>>9)))) = uint8(ap)
j:
	goto c
r:
	if e == 0 {
		goto c
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	ak = Fn2524(m, b+96)
	a = m.M
	if ak == 0 {
		goto c
	}
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	O = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	u = base.I32_trunc_sat_f64_u(O)
	if u != 0 {
		goto D
	}
	l = float64(0)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = l
	if u == 0 {
		n = l
		goto s
	}
	P = O
	goto q
D:
	l = float64(1)
	goto E
h:
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	au = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	if z == au {
		goto k
	}
	if uint32(l1) < uint32(z) {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	A = int32(uint32(l1) >> 5)
	B = av + A&134217472 + A&224
	aQ = *(*int64)(unsafe.Add(a, uint32(B)))
	aR = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if aQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aR^-1) == 0 {
		goto k
	}
F:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(l1)>>9)))) = uint8(ax)
k:
	goto d
v:
	if f == 0 {
		goto d
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	as = Fn2524(m, b+64)
	a = m.M
	if as == 0 {
		goto d
	}
	goto h
t:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	S = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	y = base.I32_trunc_sat_f64_u(S)
	if y != 0 {
		goto G
	}
	o = float64(0)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	if y == 0 {
		p = o
		goto w
	}
	T = S
	goto u
G:
	o = float64(1)
	goto H
x:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto y
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, b, O, P, r, Q, s, t, j, f, R, S, T, U, g, V int32
	var W, h, u, v, w, k, c, X, Y, x, Z, aa, d, ab, e, l int32
	var y, n, ac, ad, ae, o, p, q, af, ag, z, A, ah, i, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, B, C, aG, D, aH, aI, aJ, E int64
	var aK, F, aL, G, aM, aN, aO, aP, aQ, aR, H, I, aS, aT, J, K int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, L float64
	N = m.G0
	b = N - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+352)) < 131073 {
		goto b
	}
	Fn937(m, b+352)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	bi = *(*float64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = b + 304
	Q = 5
	s = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[21]))))
	j = s * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if uint32(R) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = f + t
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(f)>>4)))) = uint8(T)
	g = f
g:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(g)
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	h = W + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	u = g + 16
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto h
	}
	w = v
i:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+304))
	c = k + base.I32_trunc_sat_f64_u(bk)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bj
	bl = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bl
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aE)
	bm = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bm
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aF)
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bi
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	Y = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	x = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	if x != 0 {
		goto j
	}
	Z = 0
	aa = m.G0
	d = aa - 32
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	l = Fn2609(m, e, e)
	a = m.M
	y = e << 3
	if y == Z {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(n+l)+4))
	base.MemoryCopy(m, n+ac, n+88736, y)
k:
	if e < 1 {
		goto l
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 88736
	p = ad
	q = ae
m:
	B = *(*int64)(unsafe.Add(a, uint32(q+o)))
	if B&-8796093022208 != -1618481116086272 {
		z = q
		goto n
	}
	af = Fn2618(m, base.I32_wrap_i64(B))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(af)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	Fn2615(m, l, p, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ag
n:
	A = p + 1
	if e != A {
		o = o + 8
		p = A
		q = z
		goto m
	}
l:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	Fn1490(m, b+272, b+256, 1058552, b+240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
o:
	i = k + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2736)))
	bn = *(*float64)(unsafe.Add(a, uint32(i)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	Fn2649(m, b+320, b+224, 87760, 1134584)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = F
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aL
	if base.I32_wrap_i64(F) != 7 {
		goto c
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		goto c
	}
	Fn684(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l1)
	G = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	bp = *(*float64)(unsafe.Add(a, uint32(i)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bp
	if G == 0 {
		goto p
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	Fn1565(m, b+272, b+208, 87760, b+192, 1134656, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	Fn2649(m, b+272, b+176, 88776, 1134728)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+272))
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l4))) = L
	I = H & 4294967295
	if I != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(L) != 0 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn1565(m, b+272, b+48, 4208, b+32, 1058696, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	an = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if an == 0 {
		goto q
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn1565(m, b+272, b+16, 88776, b, 1134800, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	m.G0 = b + 2400
	return
a:
	return
f:
	U = Fn2540(m, t, 7)
	a = m.M
	g = U
	goto g
h:
	w = u
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto o
r:
	Fn2538(m, 42, 67144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2538(m, 42, 67144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2538(m, 42, 67144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2538(m, 42, 67144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn2649(m, b+336, b+160, 4208, 1134872)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if I == 0 {
		goto s
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	Fn1565(m, b+272, b+144, 4208, b+128, 1134944, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn1565(m, b+272, b+112, 4208, b+96, 1058768, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as == 0 {
		goto r
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	Fn1565(m, b+272, b+80, 88776, b+64, 1135016, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aD, b, aE, aF, aG, v, w, q, i, aH, aI, aJ, aK, g, aL, x int32
	var j, y, z, aM, A, aN, r, B, C, aO, aP, D, aQ, aR, E, F int32
	var aS, aT, aU, aV, aW, G, H, I, s, k, aX, aY, aZ, h, l, J int32
	var a0, K, a1, t, L, N, a2, a3, O, P, a4, Q, a5, u, R, S int32
	var a6, T, a7, a8, a9 int32
	var c, ba, bb, U, V, W, X, Y, n, Z, aa, bc, bd, be, bf, ab int64
	var ac, bg, bh, ad, bi, bj, bk, bl, ae, af, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, ag, ah, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var ai, aj, ak, al, am, o, an, bG, bH, ao, ap, aq, ar, as, p, at int64
	var au, av, aw, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ax int64
	var ay, d, bT, az, bU, aA, aB, e, f, aC float64
	aD = m.G0
	b = aD - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aE-(b+560)) < 131073 {
		goto e
	}
	Fn937(m, b+560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	ay = *(*float64)(unsafe.Add(a, uint32(l6)))
	aG = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	switch aG {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
f:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[21]))))
	q = v * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	if uint32(aH) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))) = i + w
	aI = *(*int32)(unsafe.Add(a, _consts[24]))
	aJ = 72
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(i)>>4)))) = uint8(aJ)
	g = i
s:
	aL = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	j = x + g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	y = g + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, x+y, int32(0), int32(32))
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bb
	z = b + 368
	d = *(*float64)(unsafe.Add(a, uint32(z)))
	U = *(*int64)(unsafe.Add(a, uint32(z)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto b
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto u
	}
	X = W
v:
	n = X
g:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aP + g
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	if n == 0 {
		goto w
	}
	Z = n
x:
	*(*int64)(unsafe.Add(a, uint32(D+aO)+16)) = Z
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g+aQ))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(g)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	bc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	Fn1736(m, b+464, b+352, b+336)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+464))
	az = bT
	ab = bf
y:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ab
	*(*float64)(unsafe.Add(a, uint32(l6))) = az
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(F)+3184)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	bU = *(*float64)(unsafe.Add(a, uint32(F)+3176))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bU
	if ac != 6 {
		goto z
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	Fn1541(m, b+448, b+224)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(ad+-1) {
		goto A
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
i:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	H = 72
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[21]))))
	s = G * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	if uint32(aX) <= uint32(k) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))) = k + I
	aY = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(k)>>4)))) = uint8(H)
	h = k
C:
	l = E + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	J = b + 96
	e = *(*float64)(unsafe.Add(a, uint32(J)))
	ai = *(*int64)(unsafe.Add(a, uint32(J)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto c
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	ak = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ak) {
		goto E
	}
	al = ak
F:
	o = al
j:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a3 + h
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	if o == 0 {
		goto G
	}
	an = o
H:
	*(*int64)(unsafe.Add(a, uint32(O+a2)+16)) = an
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	P = b + 80
	f = *(*float64)(unsafe.Add(a, uint32(P)))
	ao = *(*int64)(unsafe.Add(a, uint32(P)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto d
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	aq = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aq) {
		goto J
	}
	ar = aq
K:
	p = ar
k:
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = a6 + h
	*(*int32)(unsafe.Add(a, uint32(T))) = 2
	if p == 0 {
		goto L
	}
	at = p
M:
	*(*int64)(unsafe.Add(a, uint32(T+8)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(h)
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	bI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	bK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	Fn1172(m, b+512, b+64, b+48, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
N:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bM
O:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	aC = float64(4)
	Fn696(m, b+464, l1, aC, aC, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 0 {
		goto P
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
Q:
	m.G0 = b + 2608
	return
a:
	return
l:
	az = float64(0)
	ab = 7
	goto y
p:
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		goto l
	}
	goto f
q:
	if base.I32_trunc_sat_f64_u(ay) != 0 {
		goto f
	}
	goto l
r:
	aK = Fn2540(m, w, 72)
	a = m.M
	g = aK
	goto s
b:
	n = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
R:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
S:
	n = base.I64_extend_i32_u(C) | -2212217395085312
	goto g
u:
	X = 9221120237041090560
	goto v
m:
	aM = 0
	A = Fn2518(m, aM, 4)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	r = A + aN
	Y = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(Y) < 4294967296 {
		goto T
	}
	B = 2
U:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	C = A
	goto S
T:
	B = 1
	goto U
w:
	Z = -2243003720663040
	goto x
z:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	Fn2649(m, b+480, b+320, 70448, 1477160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	Fn2476(m, b+528, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto O
h:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	Fn2649(m, b+496, b+192, 70448, 1273112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	Fn2476(m, b+512, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto N
A:
	if ad == 0 {
		goto i
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	aS = Fn2524(m, b+208)
	a = m.M
	if aS == 0 {
		goto i
	}
	goto h
B:
	aZ = Fn2540(m, I, H)
	a = m.M
	h = aZ
	goto C
c:
	o = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
D:
	if base.F64_ge(e, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
V:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
W:
	o = base.I64_extend_i32_u(N) | -2212217395085312
	goto j
E:
	al = 9221120237041090560
	goto F
n:
	a0 = 0
	K = Fn2518(m, a0, 4)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = K + a1
	am = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(am) < 4294967296 {
		goto X
	}
	L = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	N = K
	goto W
X:
	L = 1
	goto Y
G:
	an = -2243003720663040
	goto H
d:
	p = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
Z:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aa:
	p = base.I64_extend_i32_u(S) | -2212217395085312
	goto k
J:
	ar = 9221120237041090560
	goto K
o:
	a4 = 0
	Q = Fn2518(m, a4, 4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Q + a5
	as = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(f, float64(0))
	if uint64(as) < 4294967296 {
		goto ab
	}
	R = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	S = Q
	goto aa
ab:
	R = 1
	goto ac
L:
	at = -2243003720663040
	goto M
P:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto Q
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, ah, ai, c, aj, q, r, ak, s, t, al, am, an int32
	var ao, ap, aq, ar, u, v, w, as, x, y, z, at, au, A, B, av int32
	var C, D, E, aw, ax, ay, az int32
	var F, G, aA, aB, H, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var I, J, aN, aO, K, aP, aQ, aR, L, aS, aT, N, aU, aV, aW, O int64
	var aX, aY, aZ, a0, a1, a2 int64
	var a3, P, a4, d, Q, j, R, S, a5, e, T, k, U, a6, a7, g float64
	var V, l, W, h, X, n, Y, Z, a8, f, aa, o, ab, i, ac, p float64
	var ad float64
	ae = m.G0
	b = ae - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+336)) < 131073 {
		goto b
	}
	Fn937(m, b+336)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = F
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ah != 0 {
		goto d
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto e
	}
d:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ai + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	P = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = P
	if G == 1 {
		d = P
		goto f
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn1035(m, b+288, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	d = a4
f:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	if r&1073741824 == 0 {
		goto c
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	S = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = S
	if H == 1 {
		e = S
		goto i
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn1035(m, b+288, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	e = a5
i:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
k:
	if t&261930 != 0 {
		goto c
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto l
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1565(m, b+288, b+16, 87736, b, 1263104, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*float64)(unsafe.Add(a, uint32(l0))) = a6
m:
	m.G0 = b + 2384
	return
a:
	return
n:
	Fn2538(m, 42, 67144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2538(m, 42, 67144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2538(m, 42, 67144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto o
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn1565(m, b+288, b+176, 87736, b+160, 1263176, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn580(m, l2, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a7
	if I == 0 {
		goto n
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	K = 4680772732047065088
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn1173(m, b+304, b+144, b+128, -1595575382)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if aP == 1 {
		u = b + 304
		goto p
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	Fn1035(m, b+240, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	u = b + 240
p:
	g = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
r:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if L == 1 {
		x = l2
		goto s
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn1035(m, b+224, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = b + 224
s:
	h = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
u:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(z | w)
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn1565(m, b+288, b+80, 87840, b+64, 1263392, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	Z = *(*float64)(unsafe.Add(a, uint32(c)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Z
	if O == 1 {
		f = Z
		goto v
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	Fn1035(m, b+288, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = a8
v:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
x:
	if L == 1 {
		C = l2
		goto y
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn1035(m, b+240, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	C = b + 240
y:
	i = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
A:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2608)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(c)+2600)) = base.F64_convert_i32_s(E | B)
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	goto m
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		q = 0
		goto B
	}
	Q = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Q)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto C
	}
	R = j
D:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
B:
	r = q
	goto h
C:
	R = base.F64_add(j, Q)
	goto D
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		s = 0
		goto E
	}
	T = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), T)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto F
	}
	U = k
G:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
E:
	t = s
	goto k
F:
	U = base.F64_add(k, T)
	goto G
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		v = 0
		goto H
	}
	V = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), V)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto I
	}
	W = l
J:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
H:
	w = v
	goto r
I:
	W = base.F64_add(l, V)
	goto J
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		y = 0
		goto K
	}
	X = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), X)), h)
	if base.F64_lt(n, float64(0)) != 0 {
		goto L
	}
	Y = n
M:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
K:
	z = y
	goto u
L:
	Y = base.F64_add(n, X)
	goto M
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		A = 0
		goto N
	}
	aa = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aa)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto O
	}
	ab = o
P:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
N:
	B = A
	goto x
O:
	ab = base.F64_add(o, aa)
	goto P
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		D = 0
		goto Q
	}
	ac = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ac)), i)
	if base.F64_lt(p, float64(0)) != 0 {
		goto R
	}
	ad = p
S:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
Q:
	E = D
	goto A
R:
	ad = base.F64_add(p, ac)
	goto S
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aC, b, aD, aE, aF, v, w, q, i, aG, aH, aI, aJ, g, aK, x int32
	var j, y, z, aL, A, aM, r, B, C, aN, aO, D, aP, aQ, E, F int32
	var aR, aS, aT, aU, aV, G, H, I, s, k, aW, aX, aY, h, l, J int32
	var aZ, K, a0, t, L, N, a1, a2, O, P, a3, Q, a4, u, R, S int32
	var a5, T, a6, a7, a8 int32
	var c, a9, ba, U, V, W, X, Y, n, Z, aa, bb, bc, bd, be, ab int64
	var ac, bf, bg, ad, bh, bi, bj, bk, ae, af, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, ag, ah, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var ai, aj, ak, al, am, o, an, bF, bG, ao, ap, aq, ar, as, p, at int64
	var au, av, aw, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ax int64
	var ay, d, bS, az, bT, aA, aB, e, f float64
	aC = m.G0
	b = aC - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aD-(b+560)) < 131073 {
		goto e
	}
	Fn937(m, b+560)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	ay = *(*float64)(unsafe.Add(a, uint32(l6)))
	aF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	switch aF {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
f:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[21]))))
	q = v * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	if uint32(aG) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))) = i + w
	aH = *(*int32)(unsafe.Add(a, _consts[24]))
	aI = 72
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(i)>>4)))) = uint8(aI)
	g = i
s:
	aK = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	j = x + g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	y = g + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, x+y, int32(0), int32(32))
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	z = b + 368
	d = *(*float64)(unsafe.Add(a, uint32(z)))
	U = *(*int64)(unsafe.Add(a, uint32(z)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto b
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto u
	}
	X = W
v:
	n = X
g:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aO + g
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	if n == 0 {
		goto w
	}
	Z = n
x:
	*(*int64)(unsafe.Add(a, uint32(D+aN)+16)) = Z
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g+aP))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(g)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	bb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	Fn1736(m, b+464, b+352, b+336)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	az = bS
	ab = be
y:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ab
	*(*float64)(unsafe.Add(a, uint32(l6))) = az
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(F)+3184)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	bT = *(*float64)(unsafe.Add(a, uint32(F)+3176))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bT
	if ac != 6 {
		goto z
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	Fn1541(m, b+448, b+224)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(ad+-1) {
		goto A
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
i:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	H = 72
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[21]))))
	s = G * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	if uint32(aW) <= uint32(k) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))) = k + I
	aX = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(k)>>4)))) = uint8(H)
	h = k
C:
	l = E + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	J = b + 96
	e = *(*float64)(unsafe.Add(a, uint32(J)))
	ai = *(*int64)(unsafe.Add(a, uint32(J)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto c
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	ak = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ak) {
		goto E
	}
	al = ak
F:
	o = al
j:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a2 + h
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	if o == 0 {
		goto G
	}
	an = o
H:
	*(*int64)(unsafe.Add(a, uint32(O+a1)+16)) = an
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	P = b + 80
	f = *(*float64)(unsafe.Add(a, uint32(P)))
	ao = *(*int64)(unsafe.Add(a, uint32(P)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto d
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	aq = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aq) {
		goto J
	}
	ar = aq
K:
	p = ar
k:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = a5 + h
	*(*int32)(unsafe.Add(a, uint32(T))) = 2
	if p == 0 {
		goto L
	}
	at = p
M:
	*(*int64)(unsafe.Add(a, uint32(T+8)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(h)
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	bH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	Fn1172(m, b+512, b+64, b+48, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
N:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
O:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn695(m, b+464, l1, float64(4.194308e+06), float64(4), b+16, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 0 {
		goto P
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
Q:
	m.G0 = b + 2608
	return
a:
	return
l:
	az = float64(0)
	ab = 7
	goto y
p:
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		goto l
	}
	goto f
q:
	if base.I32_trunc_sat_f64_u(ay) != 0 {
		goto f
	}
	goto l
r:
	aJ = Fn2540(m, w, 72)
	a = m.M
	g = aJ
	goto s
b:
	n = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
R:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
S:
	n = base.I64_extend_i32_u(C) | -2212217395085312
	goto g
u:
	X = 9221120237041090560
	goto v
m:
	aL = 0
	A = Fn2518(m, aL, 4)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	r = A + aM
	Y = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(Y) < 4294967296 {
		goto T
	}
	B = 2
U:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	C = A
	goto S
T:
	B = 1
	goto U
w:
	Z = -2243003720663040
	goto x
z:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	Fn2649(m, b+480, b+320, 70448, 1469384)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	Fn2476(m, b+528, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto O
h:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	Fn2649(m, b+496, b+192, 70448, 1135304)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	Fn2476(m, b+512, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto N
A:
	if ad == 0 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	aR = Fn2524(m, b+208)
	a = m.M
	if aR == 0 {
		goto i
	}
	goto h
B:
	aY = Fn2540(m, I, H)
	a = m.M
	h = aY
	goto C
c:
	o = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
D:
	if base.F64_ge(e, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
V:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
W:
	o = base.I64_extend_i32_u(N) | -2212217395085312
	goto j
E:
	al = 9221120237041090560
	goto F
n:
	aZ = 0
	K = Fn2518(m, aZ, 4)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = K + a0
	am = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(am) < 4294967296 {
		goto X
	}
	L = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	N = K
	goto W
X:
	L = 1
	goto Y
G:
	an = -2243003720663040
	goto H
d:
	p = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
Z:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aa:
	p = base.I64_extend_i32_u(S) | -2212217395085312
	goto k
J:
	ar = 9221120237041090560
	goto K
o:
	a3 = 0
	Q = Fn2518(m, a3, 4)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Q + a4
	as = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(f, float64(0))
	if uint64(as) < 4294967296 {
		goto ab
	}
	R = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	S = Q
	goto aa
ab:
	R = 1
	goto ac
L:
	at = -2243003720663040
	goto M
P:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto Q
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, y, z, g, A, h, i, B, C, D, E, F int32
	var G, H, e, I, J, K, L, N, O, P, Q, R int32
	var c, S, T, j, U, V, k, l, W, X, Y, Z, n, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, o, p, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var q, aQ, r, aR, d, s, f, t, aS float64
	u = m.G0
	b = u - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+480)) < 131073 {
		goto b
	}
	Fn937(m, b+480)
	a = m.M
	w = m.ExcPending
	if w != 0 {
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
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	Fn2649(m, b+448, b+336, 87760, 1148048)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	q = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = q
	if base.I32_wrap_i64(j) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2528
	return
a:
	return
f:
	Fn2538(m, 42, 67144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2538(m, 42, 67144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2538(m, 42, 67144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2538(m, 42, 67144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	Fn2649(m, b+448, b+320, 91376, 1148120)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aQ
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	g = z + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	r = *(*float64)(unsafe.Add(a, uint32(g)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = r
	if l == 1 {
		d = r
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	Fn1035(m, b+368, b+304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+368))
	d = aR
j:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	if i&2 == 0 {
		goto m
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	Fn2649(m, b+432, b+288, 69712, 1148192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if n != 7 {
		goto e
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == 0 {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	Fn1565(m, b+416, b+192, 4208, b+176, 1148264, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = b + 416
n:
	aq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	if base.I32_wrap_i64(k) == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	Fn1565(m, b+368, b+160, 69712, b+144, 1148552, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	Fn734(m, l3, l1, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	Fn453(m, b+368, l1, b+112, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto d
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		h = 0
		goto o
	}
	s = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), s)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto p
	}
	t = f
q:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
o:
	i = h
	goto l
p:
	t = base.F64_add(f, s)
	goto q
m:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	Fn237(m, b+368, l1, b+64, b+48, b+32, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn734(m, l0, l1, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
e:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	Fn2649(m, b+400, b+272, 4208, 1148336)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if F == 0 {
		goto h
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn1565(m, b+368, b+256, 4208, b+240, 1148408, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	Fn1565(m, b+384, b+224, 4208, b+208, 1148480, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = b + 384
	goto n
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, g, ab, v, ac, w, x, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, j, h, ao, d, y, z, ap, n, aq int32
	var ar, as, at, au, av, k, i, aw, e, A, B, ax, o, ay, az, l int32
	var aA, f, C, D, aB, p, aC, aD, E, aE, F, G, aF, aG int32
	var c, aH, aI, aJ, aK, aL, aM, q, aN, aO, aP, aQ, r, aR, aS, aT int64
	var aU, aV, aW, aX, aY, s, H, aZ, a0, I, a1, a2, a3, a4, a5, a6 int64
	var a7, J, K, a8, a9, ba, bb, L, bc, bd, be, bf, t, N, bg, bh int64
	var O, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, P, bs, bt, bu, bv int64
	var Q, bw, bx, by, bz, bA, bB, bC int64
	var u, R, bD, S, bE, bF, bG, bH, bI, bJ, T, U, bK, bL, bM, bN float64
	var bO, V, bP, bQ, bR, bS float64
	_ = aj
	W = m.G0
	b = W - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+464)) < 131073 {
		goto g
	}
	Fn937(m, b+464)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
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
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = u
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	g = aa + l1
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	ab = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = uint8(ab)
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	if v == Z {
		goto h
	}
	if uint32(l1) < uint32(v) {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	w = int32(uint32(l1) >> 5)
	x = ac + w&134217472 + w&224
	aH = *(*int64)(unsafe.Add(a, uint32(x)))
	aI = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aI^-1) == 0 {
		goto h
	}
p:
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(l1)>>9)))) = uint8(ae)
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	Fn372(m, b+336, l1, b+288)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if q != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto i
	}
q:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	Fn772(m, b+432, b+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ah != 7 {
		goto r
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		goto b
	}
r:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn2649(m, b+448, b+256, 87584, 1157768)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+448))
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	aj = base.B2i32(r != 1)
	if r != 1 {
		goto j
	}
	if base.F64_ne(S, float64(13)) != 0 {
		goto j
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn773(m, l2, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al != 7 {
		goto s
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		goto b
	}
s:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
c:
	m.G0 = b + 2512
	return
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
l:
	aD = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	if E == aD {
		goto m
	}
	if uint32(l1) < uint32(E) {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	F = int32(uint32(l1) >> 5)
	G = aE + F&134217472 + F&224
	bB = *(*int64)(unsafe.Add(a, uint32(G)))
	bC = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if bB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bC^-1) == 0 {
		goto m
	}
t:
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(l1)>>9)))) = uint8(aG)
m:
	goto k
i:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = R
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto k
	}
	goto l
b:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = u
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = 0
	goto l
j:
	if r != 1 {
		goto n
	}
	if base.F64_ne(S, float64(31)) != 0 {
		goto n
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	Fn774(m, l2, b+224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an != 7 {
		goto u
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		goto b
	}
u:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto c
n:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	H = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	j = b + 208
	h = b + 192
	ao = m.G0
	d = ao - 32
	m.G0 = d
	I = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if I != s {
		goto v
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bG = *(*float64)(unsafe.Add(a, uint32(j)))
	bH = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(a1 == 1) & base.F64_eq(bG, bH)
d:
	m.G0 = d + 32
	if n == 0 {
		goto w
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	Fn2649(m, b+336, b+176, 87656, 1158560)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn2649(m, b+416, b+160, 70904, 1158632)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	Fn2649(m, b+400, b+144, 87736, 1158704)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	Fn2649(m, b+384, b+128, 93872, 1158776)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(L+-1) {
		goto x
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+384))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto o
	}
	goto b
w:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	l = b + 16
	aA = m.G0
	f = aA - 32
	m.G0 = f
	Q = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if Q != 1 {
		goto y
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(l)))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)))
	p = base.B2i32(bw == 1) & base.F64_eq(bP, bQ)
e:
	m.G0 = f + 32
	if p != 0 {
		goto i
	}
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = base.I32_wrap_i64(I)
	if z&-129 != 67 {
		goto z
	}
	if y&-129 == 67 {
		a2 = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
		a3 = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
		a4 = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(d))) = a4
		a5 = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = a5
		ap = Fn2631(m, d+16, d)
		a = m.M
		n = ap
		goto d
	}
z:
	if z != y {
		n = 0
		goto d
	}
	bI = *(*float64)(unsafe.Add(a, uint32(j)))
	bJ = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(base.I32_trunc_sat_f64_u(bI) == base.I32_trunc_sat_f64_u(bJ))
	goto d
o:
	be = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	Fn2649(m, b+368, b+96, 87584, 1158848)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	N = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	k = b + 80
	i = b + 64
	aw = m.G0
	e = aw - 32
	m.G0 = e
	O = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if O != t {
		goto A
	}
	bi = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bK = *(*float64)(unsafe.Add(a, uint32(k)))
	bL = *(*float64)(unsafe.Add(a, uint32(i)))
	o = base.B2i32(bi == 1) & base.F64_eq(bK, bL)
f:
	m.G0 = e + 32
	if o != 0 {
		goto B
	}
	V = float64(0)
	P = 7
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	goto c
x:
	if L == 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	au = Fn2524(m, b+112)
	a = m.M
	if au == 0 {
		goto b
	}
	goto o
B:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	Fn2649(m, b+352, b+48, 87656, 1158920)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	Fn2649(m, b+336, b+32, 72488, 1158992)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+344))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+336))
	V = bO
	P = br
	goto C
A:
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = base.I32_wrap_i64(O)
	if B&-129 != 67 {
		goto D
	}
	if A&-129 == 67 {
		bj = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bj
		bk = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bk
		bl = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bl
		bm = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bm
		ax = Fn2631(m, e+16, e)
		a = m.M
		o = ax
		goto f
	}
D:
	if B != A {
		o = 0
		goto f
	}
	bM = *(*float64)(unsafe.Add(a, uint32(k)))
	bN = *(*float64)(unsafe.Add(a, uint32(i)))
	o = base.B2i32(base.I32_trunc_sat_f64_u(bM) == base.I32_trunc_sat_f64_u(bN))
	goto f
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = base.I32_wrap_i64(Q)
	if D&-129 != 67 {
		goto E
	}
	if C&-129 == 67 {
		bx = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = bx
		by = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = by
		bz = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(f))) = bz
		bA = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = bA
		aB = Fn2631(m, f+16, f)
		a = m.M
		p = aB
		goto e
	}
E:
	if D != C {
		p = 0
		goto e
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l)))
	bS = *(*float64)(unsafe.Add(a, uint32(b)))
	p = base.B2i32(base.I32_trunc_sat_f64_u(bR) == base.I32_trunc_sat_f64_u(bS))
	goto e
}
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, x, ad, ae, af, y, b, c, ag, z, ah, ai, A, j, aj, ak int32
	var B, C, al, d, k, am, e, an, ao, D, E, ap, F, l, aq, G int32
	var ar, as, n, H, I, o, J, at, f, g, au, K, av, aw, L, p int32
	var ax, ay, N, O, az, h, q, aA, i, aB, aC, P, Q, aD, R, r int32
	var aE, aF, aG, s, S, T, aH, U, t, aI, V, W, aJ, X, u, aK int32
	var aL, Y, v, aM, Z, aa, aN, ab, w int32
	_, _, _, _, _, _, _, _, _, _, _ = ai, ak, am, ao, aw, ay, aA, aC, aE, aH, aK
	ac = 0
	x = *(*int32)(unsafe.Add(a, _consts[66]))
	if x == ac {
		goto a
	}
	if l1 == 4 {
		goto a
	}
	if l1 == 67 {
		goto a
	}
	if l1 == 195 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(l0) < uint32(ad) {
		goto d
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[67]))
	y = af + int32(uint32(l0)>>3)&536870910
	if l2 == ae {
		goto e
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	if b == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[68]))
	z = ag + b<<2
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if ah == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	aj = *(*int32)(unsafe.Add(a, _consts[71]))
	if j != aj {
		d = A
		k = j
		goto f
	}
	ak = 0
	B = j<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[71])) = B
	C = Fn933(m, A, B<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[69])) = C
	al = *(*int32)(unsafe.Add(a, _consts[70]))
	d = C
	k = al
f:
	am = 0
	e = k + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = e
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = c
	an = *(*int32)(unsafe.Add(a, _consts[71]))
	if e != an {
		F = d
		l = e
		goto g
	}
	ao = 0
	D = e<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[71])) = D
	E = Fn933(m, d, D<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[69])) = E
	ap = *(*int32)(unsafe.Add(a, _consts[70]))
	F = E
	l = ap
g:
	*(*int32)(unsafe.Add(a, _consts[70])) = l + 1
	*(*int32)(unsafe.Add(a, uint32(F+l<<2))) = b
b:
	return
h:
	aH = 33776152
	U = *(*int32)(unsafe.Add(a, _consts[72]))
	t = *(*int32)(unsafe.Add(a, _consts[73]))
	aI = *(*int32)(unsafe.Add(a, _consts[74]))
	if t != aI {
		X = U
		u = t
		goto i
	}
	V = t<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[74])) = V
	W = Fn933(m, U, V<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[72])) = W
	aJ = *(*int32)(unsafe.Add(a, _consts[73]))
	X = W
	u = aJ
i:
	*(*int32)(unsafe.Add(a, _consts[73])) = u + 1
	*(*int32)(unsafe.Add(a, uint32(X+u<<2))) = l0
	aK = 33776152
	aL = *(*int32)(unsafe.Add(a, _consts[66]))
	Y = *(*int32)(unsafe.Add(a, _consts[72]))
	v = *(*int32)(unsafe.Add(a, _consts[73]))
	aM = *(*int32)(unsafe.Add(a, _consts[74]))
	if v != aM {
		ab = Y
		w = v
		goto j
	}
	Z = v<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[74])) = Z
	aa = Fn933(m, Y, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[72])) = aa
	aN = *(*int32)(unsafe.Add(a, _consts[73]))
	ab = aa
	w = aN
j:
	*(*int32)(unsafe.Add(a, _consts[73])) = w + 1
	*(*int32)(unsafe.Add(a, uint32(ab+w<<2))) = aL
	return
a:
	return
d:
	if l1 == 6 {
		goto a
	}
	if l2 == 0 {
		goto h
	}
	aq = 0
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	if G == aq {
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[72]))
	n = 4
	H = ar
	I = G
	o = as
k:
	J = o + n
	at = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	if at != l0 {
		s = I
		S = o
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[66]))
	if f == g {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[68]))
	K = au + f<<2
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if av == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	aw = 0
	L = *(*int32)(unsafe.Add(a, _consts[69]))
	p = *(*int32)(unsafe.Add(a, _consts[70]))
	ax = *(*int32)(unsafe.Add(a, _consts[71]))
	if p != ax {
		h = L
		q = p
		goto m
	}
	ay = 0
	N = p<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[71])) = N
	O = Fn933(m, L, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[69])) = O
	az = *(*int32)(unsafe.Add(a, _consts[70]))
	h = O
	q = az
m:
	aA = 0
	i = q + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = i
	*(*int32)(unsafe.Add(a, uint32(h+q<<2))) = g
	aB = *(*int32)(unsafe.Add(a, _consts[71]))
	if i != aB {
		R = h
		r = i
		goto n
	}
	aC = 0
	P = i<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[71])) = P
	Q = Fn933(m, h, P<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[69])) = Q
	aD = *(*int32)(unsafe.Add(a, _consts[70]))
	R = Q
	r = aD
n:
	*(*int32)(unsafe.Add(a, _consts[70])) = r + 1
	*(*int32)(unsafe.Add(a, uint32(R+r<<2))) = f
c:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[73]))
	aG = *(*int32)(unsafe.Add(a, _consts[72]))
	s = aF
	S = aG
l:
	T = H + 2
	if uint32(T) < uint32(s) {
		n = n + 8
		H = T
		I = s
		o = S
		goto k
	}
	goto a
e:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(x)
	return
}
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, t, X, Y, h, i, Z, e, u, j, v, aa, ab, k, w int32
	var ac, ad, x, y, z, l, f, ae, af, ag, g, n, A, B, C, ah int32
	var o, D, ai, aj, ak, E, p, al, am, q, F, an, c, ao, ap int32
	var r, s, d, aq, ar, as, at, au, av, G, H, aw, ax, I, J, ay int64
	var az, aA, aB, aC, aD, K, L, aE, aF, N, aG, aH, aI, aJ, O, aK int64
	var aL, P, Q, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, R, S, aY, T, U, V, aZ float64
	W = m.G0
	b = W - 368
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto n
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = base.I32_trunc_sat_f64_u(aU)
	if r != 7 {
		goto f
	}
	if t != 0 {
		goto f
	}
n:
	X = Fn1394(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(X)
g:
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aW)
	if base.B2i32(G != 6)|base.B2i32(e != 57592) != 1 {
		goto h
	}
	u = 0
	if base.B2i32(G != 0)|base.B2i32(e != u) == u {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aX) != v) == v {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(H+-1) {
		goto o
	}
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		c = l2
		goto a
	}
	if e != 57592 {
		goto i
	}
	c = l2
a:
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	m.G0 = b + 368
	return
h:
	Fn2538(m, 42, 41096)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2538(m, 42, 5200)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = base.I32_wrap_i64(r)
	if h < 6 {
		goto k
	}
	if base.B2i32(t == 0)&base.B2i32(h == 7) != 0 {
		goto k
	}
	if h|128 != 195 {
		goto g
	}
k:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto j
	}
	if s != 7 {
		goto p
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto j
	}
p:
	i = base.I32_wrap_i64(s)
	if uint32(i+-1) < 2 {
		goto l
	}
	if i == 195 {
		goto l
	}
	if i != 67 {
		goto q
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	Fn1399(m, b+320, b+256, b+240, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
r:
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l2))) = av
	goto g
b:
	return
q:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	goto r
c:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	y = 7
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[21]))))
	l = x * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	if uint32(ae) <= uint32(f) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22]))) = f + z
	af = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(f)>>4)))) = uint8(y)
	g = f
t:
	n = ad + g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 281474976841728
	A = g + 16
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto u
	}
	C = B
v:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(g)
	K = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn1173(m, b+352, b+208, b+192, 132808088)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	T = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = T
	o = base.I32_wrap_i64(N)
	if o&-129 == 67 {
		goto m
	}
	if o < 6 {
		goto m
	}
	D = 0
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(T) == D) == D {
		goto w
	}
m:
	ai = Fn1355(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(ai)
w:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn1182(m, b+352, b+176, b+160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(O+-1) {
		goto x
	}
	E = b + 304
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		c = E
		goto a
	}
	if e != 57592 {
		goto d
	}
	c = E
	goto a
i:
	I = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn1173(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		c = l2
		goto a
	}
	if k < 6 {
		c = l2
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+352))
	w = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aY) != w) == w {
		c = l2
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn1182(m, b+320, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = l2
	goto a
o:
	if H == 0 {
		c = l2
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	aa = Fn2524(m, b+64)
	a = m.M
	if aa == 0 {
		c = l2
		goto a
	}
	if e == 57592 {
		c = l2
		goto a
	}
	goto i
s:
	ag = Fn2540(m, z, y)
	a = m.M
	g = ag
	goto t
u:
	C = A
	goto v
d:
	P = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn1173(m, b+352, b+128, b+112, 132808088)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if q&-129 == 67 {
		goto e
	}
	if q < 6 {
		goto e
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	F = 0
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aZ) != F) == F {
		goto e
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	Fn1182(m, b+320, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
e:
	c = b + 304
	goto a
x:
	p = b + 304
	if O == 0 {
		c = p
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	al = Fn2524(m, b+144)
	a = m.M
	if al == 0 {
		c = p
		goto a
	}
	if e == 57592 {
		c = p
		goto a
	}
	goto d
	goto d
}
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, w, D, al, E, am, r, h, F, j, s, k, an, G, H int32
	var I, J, x, y, K, L, t, ao, ap, aq, ar, as, z, N, at, au int32
	var av, O, P, Q, A, u, aw, ax, ay, B, az, aA, C, R, aB int32
	var l, aC, g, aD, v, S, aE, e, T, U, aF, aG, f, V, W, aH float64
	var aI, c float64
	var i, X, Y, aJ, aK, n, aL, aM, Z, aa, aN, aO, aP, aQ, o, ab int64
	var aR, aS, p, ac, ad, aT, aU, aV, aW, aX, aY, ae, af, ag, ah, aZ int64
	var a0, q, ai, aj, a1, a2, a3, a4, a5, a6, d int64
	ak = m.G0
	b = ak - 272
	m.G0 = b
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	w = base.I32_wrap_i64(i)
	if w&-129 == 67 {
		g = l
		n = i
		goto c
	}
	if w < 6 {
		g = l
		n = i
		goto c
	}
	D = 0
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(l) != D) == D {
		g = l
		n = i
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	X = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn1161(m, b+224, b+192, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+224))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	g = aC
	n = aK
c:
	E = base.I32_wrap_i64(n)
	if E != 4 {
		goto i
	}
	if base.F64_lt(g, float64(2.251799813685248e+15)) != 0 {
		e = g
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	r = am + base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = 2
	j = r + 4 + h<<(uint(F)%32)
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if h != F {
		goto j
	}
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	v = base.F64_convert_i64_u(base.I64_extend_i32_u(s)<<32 | aL)
g:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if ao != 0 {
		goto k
	}
	S = v
l:
	e = S
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq != 0 {
		goto m
	}
	o = 1
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(o) < uint64(ab+-1) {
		goto n
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto h
	}
	c = e
	d = o
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 272
	return
b:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = g
	if E != 1 {
		goto o
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
p:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aE
	goto f
j:
	if !(3 <= uint32(h)) {
		v = base.F64_convert_i32_u(s)
		goto g
	}
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	Z = base.I64_extend_i32_u(s)<<32 | aM
	k = base.I32_clz(s)
	if k != 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	H = an
	aa = Z
r:
	I = H << (uint(k) % 32)
	J = base.B2i32(I != 0)
	if h == 3 {
		t = J
		goto d
	}
	if I != 0 {
		t = J
		goto d
	}
	x = r + 8
	y = 3
s:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	L = base.B2i32(K != 0)
	if K != 0 {
		t = L
		goto d
	}
	if base.B2i32(uint32(h+-1) <= uint32(y)) == 0 {
		x = x + 4
		y = y + 1
		goto s
	}
	t = L
d:
	aD = Fn904(m, base.F64_convert_i64_u(aa|base.I64_extend_i32_u(t)), h<<5-k+-64)
	a = m.M
	v = aD
	goto g
q:
	G = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	H = G
	aa = Z<<(uint(base.I64_extend_i32_u(k))%64) | base.I64_extend_i32_u(int32(uint32(G)>>(uint(32-k)%32)))
	goto r
k:
	S = base.F64_neg(v)
	goto l
o:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	Fn1023(m, b+240, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto p
m:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = 1
	O = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	P = 35
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(av)%32))+uint32(_consts[21]))))
	A = O * 12
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	aw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	if uint32(aw) <= uint32(u) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22]))) = u + Q
	ax = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(u)>>4)))) = uint8(P)
	B = u
u:
	ae = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ae) {
		goto v
	}
	af = ae
w:
	*(*int64)(unsafe.Add(a, uint32(au+B))) = af
	f = base.F64_convert_i32_u(B)
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ag+-1) {
		goto x
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto e
	}
	c = f
	d = 35
	goto a
h:
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aF) == 57608 {
		c = e
		d = o
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = e
	ac = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1173(m, b+256, b+48, b+32, 132808088)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if z&-129 == 67 {
		c = e
		d = p
		goto a
	}
	if z < 6 {
		c = e
		d = p
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+256))
	N = 0
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aG) != N) == N {
		c = e
		d = p
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn1182(m, b+224, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	c = e
	d = p
	goto a
n:
	if ab == 0 {
		c = e
		d = o
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	ar = Fn2524(m, b+64)
	a = m.M
	if ar == 0 {
		c = e
		d = o
		goto a
	}
	goto h
t:
	ay = Fn2540(m, Q, P)
	a = m.M
	B = ay
	goto u
v:
	af = 9221120237041090560
	goto w
e:
	q = 35
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aH) == 57608 {
		c = f
		d = q
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 35
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = f
	ai = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn1173(m, b+256, b+128, b+112, 132808088)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if C&-129 == 67 {
		c = f
		d = q
		goto a
	}
	if C < 6 {
		c = f
		d = q
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+256))
	R = 0
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aI) != R) == R {
		c = f
		d = q
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn1182(m, b+224, b+96, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	c = f
	d = q
	goto a
x:
	ah = 35
	if ag == 0 {
		c = f
		d = ah
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	az = Fn2524(m, b+144)
	a = m.M
	if az == 0 {
		c = f
		d = ah
		goto a
	}
	goto e
	goto e
}
func Fn1057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, n, o, R, S, T, U, p, q, r, V, W, X, Y, f, s int64
	var Z, aa, ab, t, ac, ad, u, v, w, ae, af, ag, ah, ai, g, x int64
	var aj, ak, al, y, am, an, ao, ap int64
	var aq, b, z, A, ar, as, at, B, C, D, au, av, aw, E, F, G int32
	var H, k, d, ax, e, ay, I, i, az, aA, aB, J, aC, K, aD, L int32
	var j, aE, aF, aG, N, aH, O, l, aI int32
	var aJ, aK, aL, aM, P, h, aN, Q float64
	_ = ay
	c = 0
	aq = m.G0
	b = aq - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	z = Fn2644(m, b+192, b+176)
	a = m.M
	if z != 2 {
		B = z
		goto k
	}
	if o == 2 {
		goto a
	}
	if o&4294967167 != 67 {
		goto a
	}
	A = base.I32_trunc_sat_f64_u(aJ)
	if A == 0 {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(as+A)))
	B = base.B2i32(at == ar)
k:
	if B == 0 {
		goto a
	}
l:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
h:
	m.G0 = b + 336
	return
a:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	C = Fn2644(m, b+160, b+144)
	a = m.M
	if C != 2 {
		E = C
		goto m
	}
	if r == 2 {
		goto b
	}
	if r&4294967167 != 67 {
		goto b
	}
	D = base.I32_trunc_sat_f64_u(aK)
	if D == 0 {
		goto n
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+D)))
	E = base.B2i32(aw == au)
m:
	if E == 0 {
		goto b
	}
n:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = base.I32_trunc_sat_f64_u(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(F)
	G = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = base.I32_trunc_sat_f64_u(aM)
	P = base.F64_convert_i32_u(H)
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + F
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == G {
		goto o
	}
	e = G
	h = float64(0)
p:
	ay = base.B2i32(-1 < e)
	if -1 < e {
		i = e
		goto q
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto r
	}
	I = 0
s:
	i = I
q:
	if 2147483646 < uint32(i) {
		goto i
	}
	if base.F64_ne(h, base.F64_convert_i32_u(i)) != 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(az) <= uint32(i) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(i) {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+aB+i<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
u:
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	K = Fn2644(m, b+96, b+80)
	a = m.M
	if K == 2 {
		goto v
	}
	if K != 0 {
		goto w
	}
v:
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn1635(m, b+224, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aN, float64(0)) != 0 {
		goto x
	}
w:
	if -1 < e {
		j = e
		goto y
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto z
	}
	L = 0
A:
	j = L
y:
	if 2147483646 < uint32(j) {
		goto j
	}
	if base.F64_ne(h, base.F64_convert_i32_u(j)) != 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aE) <= uint32(j) {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aF) <= uint32(j) {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int64)(unsafe.Add(a, uint32(k+aG+j<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
C:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn2623(m, b+320, H, b)
	a = m.M
x:
	O = e + 1
	if O < e {
		goto D
	}
	l = O
E:
	Q = base.F64_convert_i32_s(l)
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(Q, base.F64_convert_i32_u(aI)) != 0 {
		e = l
		h = Q
		goto p
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
	goto h
r:
	I = -1
	goto s
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	goto d
i:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	Fn1155(m, b+272, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	goto u
t:
	if f&4398046511104 != 0 {
		J = b + 320
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
e:
	return
z:
	L = -1
	goto A
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	goto g
j:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = h
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn1155(m, b+256, b+32, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	goto C
B:
	if g&4398046511104 != 0 {
		N = b + 320
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
D:
	l = 2147483647
	goto E
}
func Fn1071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, b, c, aD, j, L, N, x, k, aE, aF, aG, l, h, aH, aI int32
	var aJ, O, P, y, n, aK, aL, aM, o, i, aN, aO, aP, Q, R, S int32
	var z, p, aQ, aR, aS, f, e, q, T, A, U, V, r, B, aT, W int32
	var X, Y, Z, C, aa, D, aU, E, ab, F, ac, ad, ae, s, G, aV int32
	var af, ag, ah, ai, aj, H, ak, aW, I, al, J, am, aX, aY int32
	var g, aZ, a0, a1, a2, t, an, a3, a4, a5, u, ao, a6, a7, a8 int64
	var v, ap, aq, ar, as, at, a9, au, av, aw, d, ax, ay, az, aA, K float64
	var w, ba, aB float64
	_, _ = aW, aY
	aC = m.G0
	b = aC - 224
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = 1
	j = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	L = 195
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(aD)%32))+uint32(_consts[21]))))
	x = j * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	if uint32(aE) <= uint32(k) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22]))) = k + N
	aF = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(k)>>4)))) = uint8(L)
	l = k
d:
	h = c + l
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	ap = base.F64_add(base.F64_floor(base.F64_div(v, float64(8.64e+07))), float64(4))
	aq = float64(7)
	ar = base.F64_add(base.F64_mul(base.F64_sub(ap, base.F64_mul(base.F64_floor(base.F64_div(ap, aq)), aq)), float64(3)), float64(30448))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ar))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aH)
	as = float64(1)
	at = base.F64_add(ar, as)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(at))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(at, as)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+6))) = uint8(aJ)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn1152(m, b+208, b+112)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	O = 195
	P = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[21]))))
	y = j * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	if uint32(aK) <= uint32(n) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22]))) = n + P
	aL = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(n)>>4)))) = uint8(O)
	o = n
f:
	i = c + o
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	au = base.F64_add(base.F64_mul(a9, float64(3)), float64(30480))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(au))+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(aN)
	av = float64(1)
	aw = base.F64_add(au, av)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aw))+4)))
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(aw, av)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(i+6))) = uint8(aP)
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	Fn1149(m, b+208, b+96)
	a = m.M
	d = base.F64_add(base.F64_floor(base.F64_div(v, float64(3.1556952e+10))), float64(1970))
	ax = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(ax, v) == 0 {
		goto g
	}
	w = base.F64_add(d, float64(-1))
a:
	ba = *(*float64)(unsafe.Add(a, uint32(b)+208))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	R = 195
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[21]))))
	z = Q * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23])))
	if uint32(aQ) <= uint32(p) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22]))) = p + S
	aR = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(p)>>4)))) = uint8(R)
	f = p
i:
	e = c + f
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	aB = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aB
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q < 1 {
		goto j
	}
	T = 2147483647
	if uint32(l) < uint32(T) {
		goto k
	}
	A = T
l:
	U = 2147483647
	if uint32(f) < uint32(U) {
		goto m
	}
	V = U
n:
	r = V
	B = A
o:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+B))))
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(aT)
	W = r + 1
	if W < r {
		goto p
	}
	X = W
q:
	Y = B + 1
	if Y < q+A {
		r = X
		B = Y
		goto o
	}
j:
	Z = 0
	if Z < q {
		goto r
	}
	C = Z
s:
	aa = 1
	D = C + aa
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	aU = 32
	*(*uint8)(unsafe.Add(a, uint32(e+C)+4)) = uint8(aU)
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E < aa {
		goto t
	}
	ab = 2147483647
	if uint32(o) < uint32(ab) {
		goto u
	}
	F = ab
v:
	ac = D + f
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto w
	}
	ae = ad
x:
	s = ae
	G = F
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+G))))
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(aV)
	af = s + 1
	if af < s {
		goto z
	}
	ag = af
A:
	ah = G + 1
	if ah < E+F {
		s = ag
		G = ah
		goto y
	}
t:
	ai = E + D
	aj = 0
	if aj < ai {
		goto B
	}
	H = aj
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	ak = 32
	*(*uint8)(unsafe.Add(a, uint32(e+H)+4)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ba
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	an = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	aW = Fn1121(m, b+80, b+64, b+48)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(e+I)+4)) = uint8(ak)
	al = -1
	if al < I {
		goto D
	}
	J = al
E:
	am = J + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if base.F64_lt(w, float64(0)) == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 2
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(e+am)+4)) = uint8(aX)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_abs(w)
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	ao = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	aY = Fn1121(m, b+32, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 224
	return
c:
	aG = Fn2540(m, N, L)
	a = m.M
	l = aG
	goto d
e:
	aM = Fn2540(m, P, O)
	a = m.M
	o = aM
	goto f
g:
	ay = float64(366)
	az = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, az)), az)), float64(0)) != 0 {
		K = ay
		goto b
	}
	aA = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, aA)), aA)), float64(0)) != 0 {
		goto G
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		K = ay
		goto b
	}
G:
	K = float64(365)
b:
	if base.F64_le(base.F64_add(base.F64_mul(K, float64(8.64e+07)), ax), v) == 0 {
		w = d
		goto a
	}
	w = base.F64_add(d, float64(1))
	goto a
h:
	aS = Fn2540(m, S, R)
	a = m.M
	f = aS
	goto i
k:
	A = l
	goto l
m:
	V = f
	goto n
p:
	X = 2147483647
	goto q
r:
	C = q
	goto s
u:
	F = o
	goto v
w:
	ae = ac
	goto x
z:
	ag = 2147483647
	goto A
B:
	H = ai
	goto C
D:
	J = I
	goto E
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, n, ae, af, ag, ah, o, ai, aj, ak, al, p, am, an, ao, ap int64
	var aq, ar, as, at, au, av, A, f, aw, ax int64
	var ay, b, q, az, aA, B, aB, aC, C, D, aD, aE, E, aF, aG, aH int32
	var aI, aJ, aK int32
	var r, aL, aM, F, G, H, s, aN, aO, I, J, K, t, aP, aQ, L float64
	var N, O, P, aR, aS, c, u, Q, R, g, aT, aU, d, v, S, T float64
	var h, aV, aW, e, w, U, V, k, W, X, l, Y, x, Z, i, aa float64
	var ab, ac, y, ad, aX, z float64
	j = 0
	ay = m.G0
	b = ay - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	q = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != q {
		B = q
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	if n != 1 {
		goto g
	}
	F = r
	G = r
h:
	H = base.F64_sub(G, F)
	B = base.F64_ne(H, H)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		C = q
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	if o != 1 {
		goto j
	}
	I = s
	J = s
k:
	K = base.F64_sub(J, I)
	C = base.F64_ne(K, K)
i:
	D = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != D {
		E = D
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	if p != 1 {
		goto m
	}
	L = t
	N = t
n:
	O = base.F64_sub(N, L)
	E = base.F64_ne(O, O)
l:
	P = math.Float64frombits(uint64(0x7ff8000000000000))
	if C|B|E != 0 {
		z = P
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF != 1 {
		goto o
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aR
p:
	u = float64(0)
	if base.F64_gt(c, u)|base.F64_lt(c, u) != 1 {
		g = u
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto q
	}
	g = c
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH != 1 {
		goto r
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aT
s:
	v = float64(0)
	if base.F64_gt(d, v)|base.F64_lt(d, v) != 1 {
		h = v
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	h = d
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ != 1 {
		goto u
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = aV
v:
	w = float64(0)
	if base.F64_gt(e, w)|base.F64_lt(e, w) != 1 {
		k = w
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	k = e
d:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	W = base.F64_div(h, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	X = base.F64_floor(W)
	l = base.F64_add(g, X)
	Y = base.F64_sub(l, l)
	if base.F64_ne(Y, Y) != 0 {
		z = P
		goto e
	}
	x = base.F64_add(h, base.F64_mul(X, float64(-12)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	if base.F64_gt(x, float64(1)) != 0 {
		goto x
	}
	Z = float64(10)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Z
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn2641(m, b+240, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	if base.F64_le(x, float64(1)) != 0 {
		goto z
	}
	i = l
A:
	if base.F64_ge(i, float64(0)) != 0 {
		goto B
	}
	aa = base.F64_add(i, float64(-399))
C:
	ab = float64(400)
	ac = base.F64_trunc(base.F64_div(aa, ab))
	y = base.F64_sub(i, base.F64_mul(ac, ab))
	ad = base.F64_mul(y, float64(0.25))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ad
	aX = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = base.F64_add(base.F64_add(k, base.F64_add(base.F64_add(base.F64_mul(ac, float64(146097)), base.F64_add(base.F64_trunc(base.F64_div(base.F64_add(base.F64_mul(aX, float64(153)), float64(2)), float64(5))), base.F64_sub(base.F64_add(base.F64_mul(y, float64(365)), base.F64_trunc(ad)), base.F64_trunc(base.F64_div(y, float64(100)))))), float64(-719468))), float64(-1))
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 256
	return
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn1035(m, b+240, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	aL = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn1035(m, b+224, b+144)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		aM = *(*float64)(unsafe.Add(a, uint32(b)+224))
		F = aM
		G = aL
		goto h
	}
a:
	return
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn1035(m, b+240, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	aN = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn1035(m, b+224, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	I = aO
	J = aN
	goto k
m:
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn1035(m, b+240, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aP = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn1035(m, b+224, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	L = aQ
	N = aP
	goto n
o:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn1023(m, b+240, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = aS
	goto p
q:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		g = Q
		goto b
	}
	g = R
	goto b
r:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn1023(m, b+240, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = aU
	goto s
t:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto c
	}
	h = T
	goto c
u:
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn1023(m, b+240, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aW
	goto v
w:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		k = U
		goto d
	}
	k = V
	goto d
x:
	Z = float64(-2)
	goto y
z:
	i = base.F64_add(l, float64(-1))
	goto A
B:
	aa = i
	goto C
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, e, an, ao, H, ap, aq, I, ar, as, at, au, J, K, av, aw int64
	var ax, f, L, ay, az, aA, aB, aC, aD, aE, N, aF, aG, aH, O int64
	var aI, b, aJ, aK, P, aL, Q, R, aM, aN, aO, q, r, g, aP, aQ int32
	var S, aR, aS, k, aT, T, aU, U, aV, s, V, t, W, X, Y, aW int32
	var Z, l, aa, u, ab, aX, v, aY, aZ, a0, a1, ac, ad, a2, a3, a4 int32
	var ae, a5, n, h, o, w, x, y, af, ag, a6, a7, z, d, p, A int32
	var B, C, ah, ai, a8, a9, D, aj, ba, bb, bc, bd, be, bf int32
	var bg, bh, ak, al, bi, E, i, bj, F, bk, am, c, G, bl, bm, bn float64
	_ = aZ
	j = 0
	aI = m.G0
	b = aI - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	aJ = Fn2642(m, b+176, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	H = 4746794007244308480
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	aK = Fn2642(m, b+144, b+128)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = base.I32_wrap_i64(I)
	if I != e {
		goto n
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = bg
o:
	al = base.F64_trunc(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = al
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Q = Fn2644(m, b+96, b+80)
	a = m.M
	if Q != 2 {
		q = Q
		goto e
	}
	if K == 2 {
		goto d
	}
	if K&4294967167 != 67 {
		goto d
	}
	if base.F64_ne(al, float64(0)) != 0 {
		goto d
	}
	R = base.I32_trunc_sat_f64_u(bi)
	if R != 0 {
		goto p
	}
	q = 1
e:
	r = 1
	if base.B2i32(aK < r)&(base.B2i32(uint32(aJ) < 2)&base.B2i32(P == r))^r|base.B2i32(q == 0) != 0 {
		goto d
	}
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 72 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aP + base.I32_trunc_sat_f64_u(E) + 12
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a5 != 0 {
		G = i
		goto f
	}
b:
	n = base.I32_trunc_sat_f64_u(E)
	if base.F64_gt(i, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto g
	}
	h = base.I32_trunc_sat_f64_u(i)
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	w = o + n
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(x) <= uint32(h) {
		z = o
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(y) <= uint32(h) {
		z = o
		goto h
	}
	if uint32(x) < uint32(y) {
		goto s
	}
	af = y
t:
	ag = (af - h) << 3
	if ag == 0 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	base.MemoryFill(m, o+a6+h<<3, int32(0), ag)
u:
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = a7
h:
	*(*int32)(unsafe.Add(a, uint32(z+n))) = h
c:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 256
	return
n:
	if P != 1 {
		goto v
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
w:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+240))
	ak = bh
	goto o
v:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn1023(m, b+240, b+112)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		goto w
	}
a:
	return
x:
	Fn2538(m, 42, 3272)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aj = Fn1537(m, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if aj == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+aj)+16)))
	if bc&8 != 0 {
		goto i
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(bl, float64(0)) != 0 {
		goto c
	}
	Fn2538(m, 42, 3088)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if L != 1 {
		goto y
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	bk = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = bk
j:
	if base.F64_gt(c, float64(4.294967295e+09)) != 0 {
		goto k
	}
	if base.F64_lt(c, float64(0)) != 0 {
		goto k
	}
	if base.F64_eq(base.F64_trunc(c), c) != 0 {
		G = c
		goto f
	}
k:
	Fn2538(m, 45, 3064)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+R)))
	q = base.B2i32(aO == aM)
	goto e
q:
	aQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[76]))
	if S == aQ {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&28)+uint32(_consts[77])))
	if int32(uint32(aR)>>(uint(g)%32))&1 == 0 {
		goto b
	}
	aS = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(k+S)))
	if aT == aS {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[78]))
	if T != 0 {
		U = T
		goto z
	}
	Fn1256(m, b+240)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[78]))
	U = aU
z:
	aV = *(*int32)(unsafe.Add(a, _consts[79]))
	s = base.I32_trunc_sat_f64_u(E)
	V = 2147483647
	if uint32(s) < uint32(V) {
		goto A
	}
	t = V
B:
	W = (int32(uint32(t)>>16) ^ t) * 2146121005
	X = (aV + -1) & (int32(uint32(W)>>15) ^ g ^ W)
	Y = *(*int32)(unsafe.Add(a, uint32(k+U+X<<2)))
	if Y == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[76]))
	Z = Y
	l = aW
	aa = X
C:
	u = k + l + Z<<4
	f = *(*int64)(unsafe.Add(a, uint32(u+-8)))
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	v = l
	F = base.F64_reinterpret_i64(f)
l:
	if base.I32_trunc_sat_f64_u(F) != s {
		goto E
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	if g == aY {
		ae = u
		goto r
	}
E:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[78]))
	a1 = *(*int32)(unsafe.Add(a, _consts[79]))
	ac = (a1 + -1) & (aa + 1)
	ad = *(*int32)(unsafe.Add(a, uint32(k+a0+ac<<2)))
	if ad != 0 {
		Z = ad
		l = v
		aa = ac
		goto C
	}
	goto b
A:
	t = s
	goto B
D:
	if f&4398046511104 != 0 {
		ab = b + 240
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		aX = *(*int32)(unsafe.Add(a, _consts[76]))
		bj = *(*float64)(unsafe.Add(a, uint32(b)+240))
		v = aX
		F = bj
		goto l
	}
	v = l
	F = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto l
y:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn1023(m, b+240, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if L != 7 {
		c = am
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn1023(m, b+240, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = am
	goto j
g:
	if base.F64_gt(i, float64(0)) != 0 {
		goto F
	}
	d = 0
G:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	A = p + n
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) <= uint32(d) {
		D = p
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(C) <= uint32(d) {
		D = p
		goto m
	}
	if uint32(B) < uint32(C) {
		goto H
	}
	ah = C
I:
	ai = (ah - d) << 3
	if ai == 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	base.MemoryFill(m, p+a8+d<<3, int32(0), ai)
J:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	D = a9
m:
	*(*int32)(unsafe.Add(a, uint32(D+n))) = d
	goto c
s:
	af = x
	goto t
F:
	d = -1
	goto G
H:
	ah = B
	goto I
i:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = G
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn1191(m, b+240, b+16, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(bm, G) != 0 {
		goto c
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(bn, float64(0)) != 0 {
		goto x
	}
	goto c
	goto c
}
func Fn1134(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bD, r, z, aq, ar, bE, bF, bG, H, bH, k, as, A, i, l, at int32
	var c, bI, bJ, au, bK, av, aw, j, ax, ay, az, bL, n, s, bM, bN int32
	var bO, I, bP, aA, J, B, bQ, bR, aB, bS, bT, bU, bV, aC, aD, K int32
	var C, bW, bX, bY, aE, bZ, o, t, b0, b1, b2, L, b3, aF, N, D int32
	var b4, b5, aG, b6, b7, b8, b9, E, b, aH, g, ca, cb, aI, cc, aJ int32
	var aK, h, O, cd, aL, aM, aN, u, ce, cf, cg, aO, aP, P, Q, aQ int32
	var aR, R, ch, aS, aT, S, ci, aU, aV, T, cj, aW, aX, U, ck, aY int32
	var V, W, cl, aZ, a0, cm, X, a1, a2, v, a3, a4, Y, a5, Z, w int32
	var a6, aa, p int32
	var a7, cn, co, a8, ab, cp, cq, a9, ba, ac, bb, ad, bc, bd, F, be int64
	var bf, bg, cr, cs, ct, bh, ae, cu, cv, bi, bj, af, bk, ag, bl, bm int64
	var G, bn, bo, bp, cw int64
	var cx, cy, bq, cz, br, x, ah, d, bs, ai, bt, bu, bv, aj, e, ak float64
	var f, bw, al, bx, by, bz, am, an, bA, ao, ap, y, bB, bC, q float64
	_, _, _, _, _, _ = bN, bS, bV, b1, b6, b9
	bD = m.G0
	r = bD - 16
	m.G0 = r
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	z = base.I32_wrap_i64(a7)
	if z == 9 {
		goto t
	}
	if z&-129 == 67 {
		goto a
	}
	if z < 6 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = base.I32_trunc_sat_f64_u(cx)
	ar = 0
	if base.B2i32(a7&4294967295 != 7)|base.B2i32(aq != ar) == ar {
		goto a
	}
	Fn1446(m, r, 9)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if z != bF {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(r)))
	if aq != base.I32_trunc_sat_f64_u(cy) {
		goto a
	}
	p = 195
	q = float64(41136)
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(p) & 255
	m.G0 = r + 16
	return
t:
	H = 195
	bq = float64(41136)
	bH = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = k + base.I32_trunc_sat_f64_u(cz)
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	if A == bH {
		p = H
		q = bq
		goto b
	}
	i = k + A
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		p = H
		q = bq
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+22)))
	br = base.F64_convert_i32_s(A)
	if 1 <= l {
		goto u
	}
	p = at
	q = br
	goto b
a:
	Fn2538(m, 42, 41144)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return
u:
	x = base.F64_convert_i32_u(A)
	c = 0
v:
	if c < 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = base.F64_convert_i32_s(bI)
	if base.F64_lt(base.F64_convert_i32_u(c), ah) == 0 {
		goto w
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+c)+4)))
	j = bJ
i:
	if 91 < j {
		goto x
	}
	switch j + -10 {
	case 0, 3:
		goto j
	case 1, 2:
		w = c
		goto c
	default:
	}
	if j != 47 {
		w = c
		goto c
	}
j:
	ax = l * 6
	ay = ax + 8
	if uint32(ay) < 8193 {
		goto y
	}
	az = 195
	bL = m.G0
	n = bL - 32
	m.G0 = n
	s = ay
k:
	bM = *(*int32)(unsafe.Add(a, _consts[7]))
	if bM != 0 {
		goto z
	}
	Fn2542(m)
	a = m.M
	goto k
A:
	p = at
	q = br
	goto b
h:
	aj = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(aj, float64(0)) != 0 {
		goto B
	}
	av = 2147483647
C:
	if base.F64_ne(aj, aj) != 0 {
		goto D
	}
	aw = av
E:
	j = aw
	goto i
w:
	d = base.F64_convert_i32_s(c)
	if base.F64_gt(ah, d) == 0 {
		goto F
	}
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) != 0 {
		bu = d
		goto G
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		au = 0
		goto H
	}
	bs = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), bs)), d)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto I
	}
	bt = ai
J:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
H:
	bu = base.F64_convert_i32_s(au)
G:
	bv = base.F64_add(bu, x)
K:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bv))+4)))
	j = bK
	goto i
F:
	if base.F64_le(ah, d) != 0 {
		goto h
	}
	bv = base.F64_add(x, d)
	goto K
I:
	bt = base.F64_add(ai, bs)
	goto J
B:
	av = -2147483648
	goto C
D:
	aw = 0
	goto E
c:
	a6 = w + 1
	if a6 < w {
		goto L
	}
	aa = a6
M:
	if aa < l {
		c = aa
		goto v
	}
	goto A
x:
	if j == 92 {
		goto N
	}
	if 2 <= uint32(j+-8232) {
		w = c
		goto c
	}
	goto j
N:
	w = c + 1
	goto c
e:
	b = k + E
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	g = aH
	e = float64(0)
O:
	if g < 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = base.F64_convert_i32_s(ca)
	if base.F64_lt(base.F64_convert_i32_u(g), ak) == 0 {
		goto P
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+g)+4)))
	h = cb
m:
	switch h + -91 {
	case 0:
		ap = float64(1)
		goto f
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
	if h != 47 {
		goto n
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = 12124
	*(*uint16)(unsafe.Add(a, uint32(b+R)+4)) = uint16(ch)
	aS = -2
	if aS < R {
		goto S
	}
	aT = aS
T:
	y = e
	v = aT + 2
d:
	a3 = g
	bB = y
	a4 = v
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	Y = a3
	bC = bB
V:
	a5 = Y + 1
	if a5 < Y {
		goto W
	}
	Z = a5
X:
	if Z < l {
		g = Z
		e = bC
		goto O
	}
	p = H
	q = base.F64_convert_i32_u(E)
	goto b
y:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+15)>>3))+uint32(_consts[80]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[21]))))
	K = aC * 12
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
	if uint32(bW) <= uint32(C) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22]))) = C + aD
	bX = *(*int32)(unsafe.Add(a, _consts[24]))
	bY = 195
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(C)>>4)))) = uint8(bY)
	E = C
	goto e
Z:
	E = aB
	goto e
aa:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	cr = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cr) >> 20)
	bU = *(*int32)(unsafe.Add(a, _consts[83]))
	bV = Fn2512(m, bU, 33561962, n)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = n + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22]))) = B + aA
	bR = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(B)>>4)))) = uint8(az)
	aB = B
	goto o
z:
	bN = 0
	cn = *(*int64)(unsafe.Add(a, _consts[84]))
	co = *(*int64)(unsafe.Add(a, _consts[85]))
	a8 = cn + co
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	cp = *(*int64)(unsafe.Add(a, _consts[87]))
	if cp < 51 {
		ad = ab
		goto ac
	}
	cq = *(*int64)(unsafe.Add(a, _consts[88]))
	a9 = cq << 1
	ba = 134217728
	if a9 < ba {
		goto ad
	}
	ac = ba
ae:
	if ab < ac {
		goto af
	}
	bb = ab
ag:
	ad = bb
ac:
	bc = 134217728
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bd) < uint64(bc) {
		goto ah
	}
	F = 0
ai:
	be = 1048576
	if uint64(be) < uint64(F) {
		goto aj
	}
	bf = be
ak:
	if uint64(F) < uint64(ad) {
		goto al
	}
	bg = ad
am:
	if a8 < bg {
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, a8)
	a = m.M
an:
	if uint32(s) < 8193 {
		goto ao
	}
	bO = Fn2562(m, s, az)
	a = m.M
	aB = bO
	goto o
ad:
	ac = a9
	goto ae
af:
	bb = ac
	goto ag
ah:
	F = int64(uint64(bc-bd) >> 2)
	goto ai
aj:
	bf = F
	goto ak
al:
	bg = bf
	goto am
ao:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[80]))))
	bP = Fn2560(m, I)
	a = m.M
	if bP == 0 {
		goto aa
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[21]))))
	J = I * 12
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
	if uint32(bQ) <= uint32(B) {
		s = aA
		goto k
	}
	goto ab
Y:
	aE = 195
	bZ = m.G0
	o = bZ - 32
	m.G0 = o
	t = aD
p:
	b0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b0 != 0 {
		goto ap
	}
	Fn2542(m)
	a = m.M
	goto p
aq:
	E = aG
	goto e
ar:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = b7
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	cw = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cw) >> 20)
	b8 = *(*int32)(unsafe.Add(a, _consts[83]))
	b9 = Fn2512(m, b8, 33561962, o)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = o + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22]))) = D + aF
	b5 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(D)>>4)))) = uint8(aE)
	aG = D
	goto q
ap:
	b1 = 0
	cs = *(*int64)(unsafe.Add(a, _consts[84]))
	ct = *(*int64)(unsafe.Add(a, _consts[85]))
	bh = cs + ct
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	cu = *(*int64)(unsafe.Add(a, _consts[87]))
	if cu < 51 {
		ag = ae
		goto at
	}
	cv = *(*int64)(unsafe.Add(a, _consts[88]))
	bi = cv << 1
	bj = 134217728
	if bi < bj {
		goto au
	}
	af = bj
av:
	if ae < af {
		goto aw
	}
	bk = ae
ax:
	ag = bk
at:
	bl = 134217728
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bm) < uint64(bl) {
		goto ay
	}
	G = 0
az:
	bn = 1048576
	if uint64(bn) < uint64(G) {
		goto aA
	}
	bo = bn
aB:
	if uint64(G) < uint64(ag) {
		goto aC
	}
	bp = ag
aD:
	if bh < bp {
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, bh)
	a = m.M
aE:
	if uint32(t) < 8193 {
		goto aF
	}
	b2 = Fn2562(m, t, aE)
	a = m.M
	aG = b2
	goto q
au:
	af = bi
	goto av
aw:
	bk = af
	goto ax
ay:
	G = int64(uint64(bl-bm) >> 2)
	goto az
aA:
	bo = G
	goto aB
aC:
	bp = bo
	goto aD
aF:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[80]))))
	b3 = Fn2560(m, L)
	a = m.M
	if b3 == 0 {
		goto ar
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[21]))))
	N = L * 12
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	if uint32(b4) <= uint32(D) {
		t = aF
		goto p
	}
	goto as
l:
	am = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(am, float64(0)) != 0 {
		goto aG
	}
	aJ = 2147483647
aH:
	if base.F64_ne(am, am) != 0 {
		goto aI
	}
	aK = aJ
aJ:
	h = aK
	goto m
P:
	f = base.F64_convert_i32_s(g)
	if base.F64_gt(ak, f) == 0 {
		goto aK
	}
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) != 0 {
		by = f
		goto aL
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aI = 0
		goto aM
	}
	bw = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bw)), f)
	if base.F64_lt(al, float64(0)) != 0 {
		goto aN
	}
	bx = al
aO:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bx))
aM:
	by = base.F64_convert_i32_s(aI)
aL:
	bz = base.F64_add(by, x)
aP:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bz))+4)))
	h = cc
	goto m
aK:
	if base.F64_le(ak, f) != 0 {
		goto l
	}
	bz = base.F64_add(x, f)
	goto aP
aN:
	bx = base.F64_add(al, bw)
	goto aO
aG:
	aJ = -2147483648
	goto aH
aI:
	aK = 0
	goto aJ
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(b+X)+4)) = uint8(h)
	a1 = -1
	if a1 < X {
		goto aQ
	}
	a2 = a1
aR:
	y = ap
	v = a2 + 1
	goto d
R:
	ap = float64(0)
	goto f
Q:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = 92
	*(*uint8)(unsafe.Add(a, uint32(b+O)+4)) = uint8(cd)
	aL = -1
	if aL < O {
		goto aS
	}
	aM = aL
aT:
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + aN
	u = g + aN
	if l <= u {
		Y = u
		bC = e
		goto V
	}
	if g < -1 {
		goto r
	}
	an = base.F64_convert_i32_s(u)
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = base.F64_convert_i32_s(ce)
	if base.F64_lt(an, bA) == 0 {
		goto aU
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i+u)+4)))
	P = cf
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(b+Q)+4)) = uint8(P)
	aQ = -1
	if aQ < Q {
		goto aV
	}
	aR = aQ
aW:
	a3 = u
	bB = e
	a4 = aR + 1
	goto U
aS:
	aM = O
	goto aT
r:
	ao = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(ao, float64(0)) != 0 {
		goto aX
	}
	aO = 2147483647
aY:
	if base.F64_ne(ao, ao) != 0 {
		goto aZ
	}
	aP = aO
a0:
	P = aP
	goto s
aU:
	if base.F64_ge(an, bA) != 0 {
		goto r
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(base.F64_add(an, x)))+4)))
	P = cg
	goto s
aX:
	aO = -2147483648
	goto aY
aZ:
	aP = 0
	goto a0
aV:
	aR = Q
	goto aW
n:
	switch h + -10 {
	case 0:
		goto a1
	default:
	case 3:
		goto a2
	}
	if h&-2 == 8232 {
		goto a3
	}
	ap = e
	goto f
S:
	aT = R
	goto T
a2:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = 29276
	*(*uint16)(unsafe.Add(a, uint32(b+T)+4)) = uint16(cj)
	aW = -2
	if aW < T {
		goto a4
	}
	aX = aW
a5:
	y = e
	v = aX + 2
	goto d
a1:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	ci = 28252
	*(*uint16)(unsafe.Add(a, uint32(b+S)+4)) = uint16(ci)
	aU = -2
	if aU < S {
		goto a6
	}
	aV = aU
a7:
	y = e
	v = aV + 2
	goto d
a6:
	aV = S
	goto a7
a4:
	aX = T
	goto a5
a3:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = 30044
	*(*uint16)(unsafe.Add(a, uint32(b+U)+4)) = uint16(ck)
	aY = -2
	if aY < U {
		goto a8
	}
	V = aY
a9:
	W = b + V
	cl = 50
	*(*uint8)(unsafe.Add(a, uint32(W+8))) = uint8(cl)
	if h == 8232 {
		goto ba
	}
	aZ = 57
bb:
	*(*uint8)(unsafe.Add(a, uint32(W+9))) = uint8(aZ)
	a0 = 6
	cm = 12338
	*(*uint16)(unsafe.Add(a, uint32(W+a0))) = uint16(cm)
	y = e
	v = V + a0
	goto d
a8:
	V = U
	goto a9
ba:
	aZ = 56
	goto bb
aQ:
	a2 = X
	goto aR
W:
	Z = 2147483647
	goto X
L:
	aa = 2147483647
	goto M
}
func Fn1236(m *base.Module) int32 {
	a := m.M
	var ak, al, b, am, p, C, an, ao, ap, aq, ar, as, g, at, au, u int32
	var av, aw, ax, ay, az, aA, v, i, D, aB, aC, aD, k, aE, aF, E int32
	var aG, aH, aI, F, aJ, d, G, aK, aL, H, j, aM, f, e, w, I int32
	var J, aN, K, L, aO, aP, aQ, aR, aS, aT, aU, aV, aW, N, q, l int32
	var aX, x, aY, aZ, a0, a1, a2, a3, a4, a5, O, P, Q, a6, r, R int32
	var a7, s, a8, a9, y, n, t, ba, bb, z, S, bc, T, bd, U, be int32
	var bf, bg, bh, bi, bj, h, bk, bl, A, bm, bn, bo, bp, bq, br, B int32
	var o, bs, bt, bu, c, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL float64
	var V, bM, bN, bO, bP, bQ, bR, bS float64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ak, an, aq, av, ay, aB, aD, aF, aI, aM, aR, aU, a0, a3, a7, bd
	_, _, _, _, _ = be, bh, bm, bp, bs
	ak = 0
	al = m.G0
	b = al - 240
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, _consts[89]))
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	C = *(*int32)(unsafe.Add(a, _consts[91]))
	if C <= p {
		g = -1
		goto e
	}
	bw = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto k
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, _consts[93]))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(bx)+p<<1)+4)))
	g = ap
e:
	*(*int32)(unsafe.Add(a, _consts[94])) = 1
	if g&-1024 != 55296 {
		i = g
		goto c
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[89]))
	if au&144 == at {
		i = g
		goto c
	}
	u = p + 1
	if C <= u {
		i = g
		goto c
	}
	bz = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto l
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, _consts[93]))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(bA)+u<<1)+4)))
	v = ax
m:
	if v&64512 != 56320 {
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 2
	i = g<<10 + v + -56613888
c:
	D = *(*int32)(unsafe.Add(a, _consts[90]))
	if i == 92 {
		goto n
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[90])) = aC + D
	c = i
a:
	m.G0 = b + 240
	return c
k:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, _consts[93]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(by)+p)+4)))
	g = as
	goto e
l:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, _consts[93]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+base.I32_trunc_sat_f64_u(bB)+u)+4)))
	v = aA
	goto m
o:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = 4673738056652554240
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn1208(m, w, b+32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aD = 0
	k = D + 1
	*(*int32)(unsafe.Add(a, _consts[90])) = k
	aE = *(*int32)(unsafe.Add(a, _consts[91]))
	if aE <= k {
		goto p
	}
	bC = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bC, float64(0)) != 0 {
		goto q
	}
	aF = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*float64)(unsafe.Add(a, _consts[93]))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(bD)+k<<1)+4)))
	d = aG
	G = E
r:
	aK = Fn1634(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK <= -1 {
		goto s
	}
	c = -2
	goto a
q:
	aI = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, _consts[93]))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(bE)+k)+4)))
	d = aJ
	G = F
	goto r
p:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = 4665509311630278656
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn1208(m, k, b+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
s:
	H = 1
	j = int32(uint32(am)>>4) & H
	aM = 0
	f = *(*int32)(unsafe.Add(a, _consts[90]))
	e = f + H
	*(*int32)(unsafe.Add(a, _consts[90])) = e
	w = 8
	switch d + -98 {
	case 0:
		c = w
		goto a
	case 1:
		goto t
	default:
	case 4:
		goto u
	case 12:
		goto v
	case 16:
		goto w
	case 18:
		goto x
	case 19:
		goto y
	case 20:
		goto z
	case 22:
		goto A
	}
	if d&65528 != 48 {
		goto B
	}
	if j == 0 {
		goto C
	}
	if d != 48 {
		Q = w
		goto D
	}
	x = 0
	aY = *(*int32)(unsafe.Add(a, _consts[91]))
	if aY <= e {
		c = x
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[91]))
	if aZ <= e {
		O = -1
		goto f
	}
	bI = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto E
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, _consts[93]))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(bJ)+e<<1)+4)))
	P = a2
F:
	if uint32(P+-58) < 4294967286 {
		c = x
		goto a
	}
	Q = x
D:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = 4673839211722309632
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1208(m, Q, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aP = *(*int32)(unsafe.Add(a, _consts[91]))
	if aP <= e {
		l = -1
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[91]))
	if aQ <= e {
		N = -1
		goto h
	}
	bF = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bF, float64(0)) != 0 {
		goto G
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, _consts[93]))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(bG)+e<<1)+4)))
	q = aT
H:
	if uint32(q&-33+-91) < 4294967270 {
		l = q
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = f + 2
	c = q & 31
	goto a
y:
	K = Fn1631(m, 117)
	a = m.M
	if -1 < K {
		c = K
		goto a
	}
	L = 117
	if j == 0 {
		c = L
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = 4673716066419998720
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn1208(m, L, b+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	I = Fn1631(m, 120)
	a = m.M
	if -1 < I {
		c = I
		goto a
	}
	J = 120
	if j == 0 {
		c = J
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = 4673705071303720960
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn1208(m, J, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c = 12
	goto a
z:
	c = 11
	goto a
x:
	c = 9
	goto a
w:
	c = 13
	goto a
v:
	c = 10
	goto a
g:
	if j != 0 {
		goto I
	}
	if l == 95 {
		goto J
	}
	if uint32(l+-58) < 4294967286 {
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, _consts[90])) = f + 2
	c = l & 31
	goto a
h:
	q = N
	goto H
G:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, _consts[93]))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(bH)+e)+4)))
	N = aW
	goto h
K:
	*(*int32)(unsafe.Add(a, _consts[90])) = f
	c = 92
	goto a
I:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = 4673727061536276480
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn1208(m, l, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if d&65534 != 56 {
		goto L
	}
	if j == 0 {
		c = d
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = 4673839211722309632
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	Fn1208(m, d, b+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	r = d + -48
	R = *(*int32)(unsafe.Add(a, _consts[91]))
	if R <= e {
		c = r
		goto a
	}
	a7 = 0
	bL = *(*float64)(unsafe.Add(a, _consts[93]))
	s = G + base.I32_trunc_sat_f64_u(bL)
	V = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(V, float64(0)) != 0 {
		goto M
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(s+e<<1)+4)))
	y = a8
N:
	if uint32(y+-56) < 4294967288 {
		c = r
		goto a
	}
	n = y + r<<3 + -48
	if 255 < uint32(n) {
		c = r
		goto a
	}
	t = f + 2
	*(*int32)(unsafe.Add(a, _consts[90])) = t
	if t < R {
		goto O
	}
	c = n
	goto a
f:
	P = O
	goto F
E:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, _consts[93]))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+base.I32_trunc_sat_f64_u(bK)+e)+4)))
	O = a5
	goto f
M:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s+e)+4)))
	y = a9
	goto N
O:
	if base.F64_ne(V, float64(0)) != 0 {
		goto P
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(s+t)+4)))
	z = ba
Q:
	if 4294967288 <= uint32(z+-56) {
		goto R
	}
	c = n
	goto a
P:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(s+t<<1)+4)))
	z = bb
	goto Q
R:
	S = z + n<<3 + -48
	if 255 < uint32(S) {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = f + 3
	c = S
	goto a
L:
	if j == 0 {
		goto i
	}
	T = b + 128
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u((base.B2i32(uint32(d+-123) < 3) | (base.B2i32(d == 93) | (base.B2i32(d == 91) | (base.B2i32(d&-2 == 40) | (base.B2i32(d == 63) | (base.B2i32(d == 43) | (base.B2i32(d&-5 == 42) | (base.B2i32(d == 36) | base.B2i32(d&-3 == 92))))))))) & 1)
	if d&65533 == 45 {
		goto i
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto o
	}
i:
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = f
	U = *(*int32)(unsafe.Add(a, _consts[91]))
	if U <= f {
		h = -1
		goto j
	}
	bN = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bN, float64(0)) != 0 {
		goto S
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, _consts[93]))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf+base.I32_trunc_sat_f64_u(bO)+f<<1)+4)))
	h = bg
j:
	*(*int32)(unsafe.Add(a, _consts[94])) = 1
	if h&-1024 != 55296 {
		o = h
		goto d
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[89]))
	if bl&144 == bk {
		o = h
		goto d
	}
	A = f + 1
	if U <= A {
		o = h
		goto d
	}
	bQ = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bQ, float64(0)) != 0 {
		goto T
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, _consts[93]))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(bR)+A<<1)+4)))
	B = bo
U:
	if B&64512 != 56320 {
		o = h
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 2
	o = h<<10 + B + -56613888
d:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[94]))
	bu = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = bt + bu
	c = o
	goto a
S:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, _consts[93]))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(bP)+f)+4)))
	h = bj
	goto j
T:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, _consts[93]))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+base.I32_trunc_sat_f64_u(bS)+A)+4)))
	B = br
	goto U
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, u, n, d, N, O, P, Q, v, w, R, S, h, x, T, U int64
	var V, y, W, X, Y, Z, z, aa, ab, ac, ad, A, B, ae, af, ag int64
	var ah int64
	var ai, b, aj, o, ak, al, am, an, C, g, ao, ap, D, aq, p, ar int32
	var as, at, au int32
	var av, E, i, aw, ax, f, q, F, G, r, j, k, H, l, I, s float64
	var t, J, K, L, c float64
	_ = ao
	e = 0
	ai = m.G0
	b = ai - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj != 0 {
		goto k
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l3))) = u
k:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto g
	}
	if n != 7 {
		goto l
	}
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto g
	}
l:
	o = base.I32_wrap_i64(n)
	if uint32(o+-1) < 2 {
		goto h
	}
	if o == 195 {
		goto h
	}
	if o != 67 {
		goto m
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn1399(m, b+240, b+224, b+208, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
n:
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn1156(m, b+320, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	E = float64(0)
	i = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_eq(i, E) != 0 {
		c = E
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am != 1 {
		goto o
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = aw
p:
	q = float64(0)
	if base.F64_gt(f, q)|base.F64_lt(f, q) != 1 {
		j = q
		goto e
	}
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		r = f
		goto q
	}
	F = float64(0)
	G = base.F64_trunc(f)
	if base.F64_eq(G, F) != 0 {
		j = F
		goto e
	}
	r = G
q:
	if base.F64_ne(r, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		j = r
		goto e
	}
	c = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 336
	return
g:
	Fn2538(m, 42, 5200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	goto n
b:
	return
o:
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn1023(m, b+320, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = ax
	goto p
e:
	if base.F64_eq(j, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto r
	}
	k = j
s:
	if base.F64_lt(k, float64(0)) == 0 {
		l = k
		goto i
	}
	H = base.F64_add(i, k)
	if base.F64_lt(H, float64(0)) == 0 {
		l = H
		goto i
	}
	l = float64(0)
i:
	I = float64(0)
	if base.F64_lt(l, i) == 0 {
		c = I
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = base.I32_trunc_sat_f64_u(s)
	g = base.I32_wrap_i64(h)
	ao = base.B2i32(g&-129 == 67)
	t = l
t:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn1158(m, b+256, b+144, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if y != 1 {
		goto u
	}
	if h != 1 {
		goto c
	}
	if base.F64_ne(J, s) != 0 {
		goto c
	}
	c = float64(1)
	goto a
r:
	k = float64(0)
	goto s
v:
	c = I
	goto a
c:
	K = *(*float64)(unsafe.Add(a, uint32(b)+256))
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if z != 1 {
		goto w
	}
	if h != 1 {
		goto f
	}
	if base.F64_ne(K, s) != 0 {
		goto f
	}
	c = float64(1)
	goto a
u:
	D = base.I32_wrap_i64(y)
	if D&-129 != 67 {
		goto x
	}
	if g&-129 == 67 {
		goto y
	}
x:
	if D != g {
		goto c
	}
	if base.I32_trunc_sat_f64_u(J) != C {
		goto c
	}
	c = float64(1)
	goto a
y:
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aq = Fn2631(m, b+112, b+96)
	a = m.M
	if aq == 0 {
		goto c
	}
	c = float64(1)
	goto a
d:
	L = base.F64_add(t, float64(1))
	if base.F64_lt(L, i) != 0 {
		t = L
		goto t
	}
	goto v
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	as = Fn2644(m, b+48, b+32)
	a = m.M
	if as&-3 != 0 {
		goto d
	}
	if h&4294967295 != 1 {
		goto d
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	at = Fn2644(m, b+16, b)
	a = m.M
	if at&-3 != 0 {
		goto d
	}
	c = float64(1)
	goto a
w:
	p = base.I32_wrap_i64(z)
	if p&-129 != 67 {
		goto z
	}
	if g&-129 == 67 {
		goto A
	}
z:
	if p != g {
		goto j
	}
	if base.I32_trunc_sat_f64_u(K) == C {
		c = float64(1)
		goto a
	}
j:
	if p != 1 {
		goto d
	}
	goto f
A:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ar = Fn2631(m, b+80, b+64)
	a = m.M
	if ar == 0 {
		goto j
	}
	c = float64(1)
	goto a
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, i, c, O, P, Q, R, S, T, p, q, U, V, W, X, r int64
	var s, Y, Z, aa, ab, t, u, v, w, ac, ad, x, y, z, A, ae int64
	var af, j, B, C, ag, ah, ai, e, aj, ak, al, am, D, E, an, ao int64
	var ap, aq, F int64
	var ar, b, k, as, at, au, av, G, H, I, l, f, aw, ax, ay, g int32
	var n, J, K, L, az, aA, aB, aC, aD, N, aE, aF, aG, aH int32
	var aI, aJ, aK, o, aL, h float64
	d = 0
	ar = m.G0
	b = ar - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == d {
		goto c
	}
	if i != 7 {
		goto f
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto c
	}
f:
	k = base.I32_wrap_i64(i)
	if uint32(k+-1) < 2 {
		goto d
	}
	if k == 195 {
		goto d
	}
	if k != 67 {
		goto g
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn1399(m, b+432, b+320, b+304, b+288)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at == 6 {
		goto i
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(aJ, float64(0)) != 0 {
		goto j
	}
	Fn2538(m, 42, 41528)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2538(m, 42, 41496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2538(m, 42, 5200)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	goto h
a:
	return
i:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	H = 7
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[21]))))
	l = G * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	if uint32(aw) <= uint32(f) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22]))) = f + I
	ax = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(f)>>4)))) = uint8(H)
	g = f
l:
	n = av + g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 281474976841728
	J = g + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto m
	}
	L = K
n:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(g)
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto o
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn1176(m, b+512, b+224, b+208, b+192, 1512546099)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
p:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn1176(m, b+512, b+176, b+160, b+144, -2091850227)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn1176(m, b+512, b+128, b+112, b+96, 378559351)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 7 {
		e = j
		h = o
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		e = j
		h = o
		goto e
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	C = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn1161(m, b+496, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	e = ai
	h = aL
e:
	N = base.I32_wrap_i64(e)
	if N != 5 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = h
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1174(m, b+512, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 528
	return
k:
	ay = Fn2540(m, I, H)
	a = m.M
	g = ay
	goto l
m:
	L = J
	goto n
o:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	Fn1176(m, b+512, b+272, b+256, b+240, -1892672149)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = h
	if N&-129 == 67 {
		aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn1016(m, b+496, b+48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, ah, ai, aj, ak, v, e, w, x, y, al, am, z, f, A, B int64
	var C, D, E, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, F, G, aB, aC, aD, aE, aF, aG, H, I, aH, aI, n, aJ, J int64
	var aK, aL, aM, aN, K, L, aO, aP, aQ, aR, aS, aT int64
	var aU, b, aV, h, o, aW, c, N, aX, O, p, aY, aZ, a0, a1, a2 int32
	var a3, i, q, a4, d, P, a5, Q, r, a6, a7, a8, a9, ba, bb, bc int32
	var R, S, T, s, j, bd, be, bf, k, t, U, V, W, bg, bh, bi int32
	var X, Y, bj, Z, bk, bl, aa, ab, bm, l, bn, u, ac, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, ad, ae, af, ag, bx float64
	g = 0
	aU = m.G0
	b = aU - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV != 0 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ai
i:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	h = b + 432
	o = b + 320
	aW = m.G0
	c = aW - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if N == 6 {
		goto j
	}
	if N != 33 {
		goto k
	}
	aX = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*float64)(unsafe.Add(a, uint32(o)))
	p = O + base.I32_trunc_sat_f64_u(br)
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if aY == aX {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aZ != 0 {
		goto m
	}
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
d:
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	Fn1255(m, h, c)
	a = m.M
g:
	m.G0 = c + 48
	bt = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(bt, float64(0)) != 0 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	i = b + 432
	q = b + 304
	a4 = m.G0
	d = a4 - 48
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if P == 6 {
		goto o
	}
	if P != 33 {
		goto p
	}
	a5 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(q)))
	r = Q + base.I32_trunc_sat_f64_u(bu)
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a6 == a5 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a7 != 0 {
		goto r
	}
q:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
e:
	B = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	Fn1255(m, i, d)
	a = m.M
h:
	m.G0 = d + 48
	bw = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	R = 7
	S = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[21]))))
	s = S * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	if uint32(bd) <= uint32(j) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))) = j + T
	be = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(j)>>4)))) = uint8(R)
	k = j
u:
	t = bc + k
	*(*int64)(unsafe.Add(a, uint32(t))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	U = k + 16
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto v
	}
	W = V
w:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = W
	D = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(k)
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	Fn1173(m, b+416, b+288, b+272, 132808088)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	Fn1182(m, b+368, b+256, b+240)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Fn2483(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if G != 1 {
		goto x
	}
	if F != 1 {
		goto c
	}
	if base.F64_ne(ad, ae) != 0 {
		goto c
	}
b:
	m.G0 = b + 448
	return
j:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(bs))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[95]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(a3)>>4) & 1)
	goto g
k:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto g
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(O+a0)))
	if e == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
s:
	Fn2538(m, 42, 38160)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2538(m, 42, 38128)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, uint32(q)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+base.I32_trunc_sat_f64_u(bv))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[95]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(bb)>>4) & 1)
	goto h
p:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(Q+a8)))
	if f == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn2519(m, d+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
t:
	bf = Fn2540(m, T, R)
	a = m.M
	k = bf
	goto u
v:
	W = U
	goto w
a:
	return
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	Fn1285(m, b+432, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	I = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn1173(m, b+368, b+112, b+96, 132808088)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	af = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+416))
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if J != 1 {
		goto y
	}
	l = base.B2i32(n == 1) & base.F64_eq(af, ag)
f:
	if base.B2i32(Z != 33)&base.B2i32(uint32(Z+-8) < 4294967294)|l != 1 {
		goto b
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	L = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn1173(m, b+400, b+48, b+32, 132808088)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if u&-129 == 67 {
		goto b
	}
	if u < 6 {
		goto b
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ac = 0
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != ac) == ac {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn1167(m, b+368, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
x:
	X = base.I32_wrap_i64(F)
	Y = base.I32_wrap_i64(G)
	if Y&-129 != 67 {
		goto z
	}
	if X&-129 == 67 {
		goto A
	}
z:
	if Y != X {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ad) != base.I32_trunc_sat_f64_u(ae) {
		goto c
	}
	goto b
A:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	bj = Fn2631(m, b+160, b+144)
	a = m.M
	if bj != 0 {
		goto b
	}
	goto c
y:
	aa = base.I32_wrap_i64(n)
	ab = base.I32_wrap_i64(J)
	if ab&-129 != 67 {
		goto B
	}
	if aa&-129 == 67 {
		aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
		bm = Fn2631(m, b+80, b+64)
		a = m.M
		l = base.B2i32(bm != 0)
		goto f
	}
B:
	if ab != aa {
		l = 0
		goto f
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(af) == base.I32_trunc_sat_f64_u(ag))
	goto f
}
func Fn1385(m *base.Module) int32 {
	b := m.M
	var S, a, g, T, h, i, j, e, d, U, V, W, c, f, k, l int32
	var n, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o int32
	var p, q, r, s, t, ak, u, v, w, x, al, am, y, z, A, B int64
	var an, ao, C, D, E, F, ap, aq, G, H, I, J, ar, as, K, L int64
	var N, at, au, av, aw, ax, O, P, ay, az, aA, aB, Q, R, aC, aD int64
	var aE, aF int64
	S = m.G0
	a = S - 704
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[97]))
	if g != 0 {
		o = g
		goto b
	}
	T = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[98])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[21]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[22])))
	U = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[23])))
	if uint32(U) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[22]))) = d + j
	V = *(*int32)(unsafe.Add(b, _consts[24]))
	*(*uint8)(unsafe.Add(b, uint32(V+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = T + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977759232
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[97])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(c)
	p = 4675418110419795968
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	q = 4678927751535656960
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	ak = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = q
	Fn1346(m, a+688, a+384, a+368, a+352, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = v
	w = 4678926652024029184
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	al = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = am
	Fn1346(m, a+688, a+336, a+320, a+304, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	A = 4678928851047284736
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = B
	an = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ao
	Fn1346(m, a+688, a+288, a+272, a+256, 10)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 4676225151954583552
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	E = 4678925552512401408
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	ap = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aq
	Fn1346(m, a+688, a+240, a+224, a+208, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = H
	I = 4678929950558912512
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	ar = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = as
	Fn1346(m, a+688, a+192, a+176, a+160, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4625196817309499392
	ac = *(*int32)(unsafe.Add(b, _consts[99]))
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[99])) = 1
	K = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	Fn1163(m, a+688, a+144)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = 4644477853214179328
	ae = Fn1385(m)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(ae)
	N = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	at = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ax
	Fn1550(m, a+624, a+128, a+112, a+96, 0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = O
	P = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = P
	ay = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	Fn1346(m, a+688, a+80, a+64, a+48, 10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Q = 4674655049350119424
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = R
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	aC = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aD
	aE = *(*int64)(unsafe.Add(b, _consts[100]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aE
	aF = *(*int64)(unsafe.Add(b, _consts[101]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aF
	Fn1346(m, a+688, a+32, a+16, a, 2)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[97]))
	o = aj
b:
	m.G0 = a + 704
	return o
c:
	W = Fn2540(m, j, i)
	b = m.M
	c = W
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, f, G, av, H, aw, ax, ay, az, I, J, aA, aB, o, K, aC int64
	var aD, L, aE, aF, aG, N, aH, aI, aJ, aK, aL, O, P, aM, aN, Q int64
	var c, R, S, aO, aP, aQ, aR int64
	var aS, b, u, aT, d, v, aU, w, g, T, U, V, W, p, X, aV int32
	var aW, Y, Z, h, x, aX, aa, aY, ab, ac, aZ, ad, q, a0, y, z int32
	var r, ae, af, a1, s, A, t, a2, ag, i, ah, ai, a3, aj, ak, a4 int32
	var al, B, a5, a6, am, C, an, ao, j, ap, a7, a8, D, E, F, a9 int32
	var aq, ba, e, ar, as, at, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var k, bk, l, au, bl float64
	n = 0
	aS = m.G0
	b = aS - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	u = Fn1394(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(u)
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	Fn1538(m, b+448, b+272)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	v = d + u
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aU * 20
	g = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = w + g
	if base.I32_wrap_i64(f) != 5 {
		goto h
	}
	if w < 1 {
		goto b
	}
	U = base.I32_trunc_sat_f64_u(k)
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto i
	}
	W = V
j:
	p = g
k:
	X = d + p
	aV = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if aV != W {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(X+18))))
	if aW&255 == 5 {
		e = p
		goto c
	}
l:
	Y = p + 20
	if Y < T {
		p = Y
		goto k
	}
b:
	bb = Fn1394(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(bb)
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	Fn1124(m, b+448, b+160, b+144)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(bl, float64(0)) != 0 {
		goto m
	}
	be = Fn1394(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(be)
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn1155(m, b+384, b+128, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
d:
	m.G0 = b + 464
	return
m:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	P = 4674505515768741888
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn1202(m, b+384, b+96, b+80)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	S = 4678155894372958208
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn1026(m, b+336, b+64, b+48, b+32, b+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn2536(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if e == 0 {
		goto b
	}
	ar = d + e
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+16)))
	if as&1 != 0 {
		goto b
	}
	at = int32(uint32(as) >> 8)
	o = base.I64_extend_i32_u(at)
	au = *(*float64)(unsafe.Add(a, uint32(ar)+8))
	if at != 58 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	Fn2628(m, b+448, b+176)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto d
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if Z&8 != 0 {
		goto o
	}
	if w < 1 {
		goto b
	}
	h = g
p:
	x = d + h
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if aX != l2 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if aa == base.I32_trunc_sat_f64_u(k) {
		e = h
		goto c
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	aY = Fn2631(m, b+208, b+192)
	a = m.M
	if aY != 0 {
		e = h
		goto c
	}
q:
	ab = h + 20
	if ab < T {
		h = ab
		goto p
	}
	goto b
i:
	W = U
	goto j
o:
	if Z&32 == 0 {
		goto r
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	ac = b + 448
	aZ = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(b+256)))
	q = ad + base.I32_trunc_sat_f64_u(bk)
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	y = ad + a0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	r = z & 31
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = int32(1) << (uint(z) % 32)
	if af < 16 {
		s = aZ
		goto e
	}
	if 15 < uint32(r) {
		goto s
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(r) % 32))
t:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto f
	}
	s = base.I32_trunc_sat_f64_s(l)
e:
	A = int32(int64(y) + int64(int32(20)<<(uint(z)%32)))
	if s == 0 {
		goto u
	}
	base.MemoryFill(m, A, int32(0), s)
u:
	if ae < 1 {
		goto v
	}
	t = 0
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(y+t*20)))
	ag = a2
x:
	i = ag & int32(int64(int32(2)<<(uint(r)%32))+int64(int32(-1)))
	if af < 32769 {
		goto y
	}
	ah = 2
	ai = A + int32(uint32(i)>>(uint(ah)%32))*20 + i<<(uint(ah)%32)&12
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a3 != 0 {
		goto g
	}
	aj = t + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	B = aj
z:
	if B != ae {
		t = B
		goto w
	}
v:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = I
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	a6 = a5 & 223
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(a6)
r:
	am = d + g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	an = int32(int64(am) + int64(int32(20)<<(uint(C)%32)))
	ao = l2
A:
	j = ao & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if int32(1)<<(uint(C)%32) < 32769 {
		goto B
	}
	ap = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(an+int32(uint32(j)>>(uint(ap)%32))*20+j<<(uint(ap)%32)&12)))
	D = a7
C:
	if D == 0 {
		goto b
	}
	E = g + -20 + D*20
	F = d + E
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a9 != l2 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aq == base.I32_trunc_sat_f64_u(k) {
		e = E
		goto c
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	ba = Fn2631(m, b+240, b+224)
	a = m.M
	if ba != 0 {
		e = E
		goto c
	}
D:
	ao = j + 1
	goto A
f:
	a1 = Fn2527(m, l)
	a = m.M
	s = a1
	goto e
s:
	l = base.F64_convert_i32_s(int32(10) << (uint(r) % 32))
	goto t
E:
	al = t + 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(al)
	B = al
	goto z
g:
	ag = i + 1
	goto x
y:
	ak = A + i>>3*20 + i<<1&14
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if a4 == 0 {
		goto E
	}
	goto g
B:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(an+j>>3*20+j<<1&14))))
	D = a8
	goto C
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = au
	goto d
}
func Fn1549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ck, cl, l, f, c, b, A, cm, ae, aT, n, B, aU, P, cn, o int32
	var C, co, cp, cq, af, cr, Q, ag, p, cs, ct, cu, cv, cw, ah, cx int32
	var cy, cz, cA, aV, R, ai, q, cB, cC, cD, cE, cF, r, D, cG, cH int32
	var cI, aj, cJ, S, ak, s, cK, cL, cM, cN, cO, al, cP, cQ, cR, cS int32
	var E, aW, d, aX, aY, aZ, a0, a1, F, G, a2, a3, cT, a4, cU, a5 int32
	var a6, cV, a7, a8, cW, cX, cY, a9, g, am, an, cZ, ao, ba, ap, h int32
	var t, c0, c1, aq, c2, bb, bc, ar, bd, H, be, bf, bg, bh, bi, c3 int32
	var bj, bk, I, bl, bm, as, at, c4, u, J, c5, c6, c7, au, c8, T int32
	var av, v, c9, da, db, dc, dd, aw, de, df, dg, dh, bn, U, ax, w int32
	var di, dj, dk, dl, dm, x, K, dn, do, dp, ay, dq, V, az, y, dr int32
	var ds, dt, du, dv, aA, dw, dx, dy, dz, L, bo, e, bp, dA, bq, dB int32
	var dC, dD, dE, br, bs, dF, bt, W, dG, aB, aC, X, bu, bv, dH, Y int32
	var aD, Z, dI, bw, N, bx, by, dJ, bz, bA, dK, bB, aE, dL, dM, dN int32
	var bC, bD, dO, bE, bF, dP, dQ, dR, bG, bH, dS, dT, aF, dU, dV, dW int32
	var aG, dX, dY, bI, dZ, d0, d1, i, z int32
	var d2, d3, j, k, d4, O float64
	var d5, d6, bJ, aH, d7, d8, bK, bL, aI, bM, aJ, bN, bO, aa, bP, bQ int64
	var bR, d9, ea, eb, bS, aK, ec, ed, bT, bU, aL, bV, aM, bW, bX, ab int64
	var bY, bZ, b0, ee, ef, eg, eh, ei, ej, ek, b1, aN, el, em, b2, b3 int64
	var aO, b4, aP, b5, b6, ac, b7, b8, b9, en, eo, ep, ca, aQ, eq, er int64
	var cb, cc, aR, cd, aS, ce, cf, ad, cg, ch, ci, es, et, eu, cj, ev int64
	var ew int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cp, cx, cA, cH, cP, cS, c6, de, dh, do, dw, dz
	ck = 0
	cl = m.G0
	l = cl - 32
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.I32_trunc_sat_f64_u(d2)
	b = f + c
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if cm == ck {
		goto v
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if l1 <= ae {
		z = A
		goto b
	}
	if ae != 0 {
		goto w
	}
	aT = 1
x:
	n = aT
y:
	if n < l1 {
		n = n << 1
		goto y
	}
	if 8 < uint32(n) {
		goto z
	}
	B = n
A:
	aU = 9
	if uint32(B) < uint32(aU) {
		goto B
	}
	P = B * aU
C:
	if uint32(P) < 8193 {
		goto D
	}
	cn = m.G0
	o = cn - 32
	m.G0 = o
	C = P
j:
	co = *(*int32)(unsafe.Add(a, _consts[7]))
	if co != 0 {
		goto E
	}
	Fn2542(m)
	a = m.M
	goto j
b:
	m.G0 = l + 32
	return z
a:
	z = i
	goto b
k:
	dS = 7
	dT = *(*int32)(unsafe.Add(a, _consts[102]))
	aF = int32(uint32(c) >> 13)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aF))))
	switch dU + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
c:
	i = bH
	goto a
v:
	g = f + A
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	if l1 <= int32(1)<<(uint(am)%32) {
		z = A
		goto b
	}
	an = am & 31
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -1 < cZ {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao < 1 {
		H = 0
		goto I
	}
	ba = 0
	ap = ba
	h = g
	t = ba
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if c0 != 0 {
		goto K
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+18))))
	if c1&255 == 5 {
		ar = t
		goto L
	}
K:
	if ap == t {
		goto M
	}
	eh = *(*int64)(unsafe.Add(a, uint32(h)))
	ei = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aq = g + t*20
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = c2
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(aq))) = eh
M:
	bb = t + 1
	if bb < t {
		goto N
	}
	bc = bb
O:
	ar = bc
L:
	bd = ap + 1
	if ao != bd {
		ap = bd
		h = h + 20
		t = ar
		goto J
	}
	H = ar
I:
	be = (ao - H) * 20
	if be == 0 {
		goto P
	}
	base.MemoryFill(m, g+H*20, int32(0), be)
P:
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bg = bf & 127
	if bf&8 != 0 {
		goto Q
	}
	j = base.F64_convert_i32_u(bg)
R:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto l
	}
	bj = base.I32_trunc_sat_f64_s(j)
	bk = H
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bj)
	if bk<<2 <= int32(3)<<(uint(an)%32) {
		z = A
		goto b
	}
H:
	I = int32(2) << (uint(an) % 32)
	if I < 16 {
		as = 0
		goto m
	}
	if 32768 < uint32(I) {
		goto T
	}
	k = base.F64_convert_i32_u(I * 5)
U:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto n
	}
	as = base.I32_trunc_sat_f64_s(k)
m:
	at = int32(int64(as) + int64(int32(40)<<(uint(an)%32)))
	if uint32(at) < 8193 {
		goto V
	}
	c4 = m.G0
	u = c4 - 32
	m.G0 = u
	J = at
o:
	c5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if c5 != 0 {
		goto W
	}
	Fn2542(m)
	a = m.M
	goto o
w:
	aT = ae
	goto x
d:
	aW = 2147483647
	if uint32(E) < uint32(aW) {
		goto X
	}
	d = aW
Y:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aX == 0 {
		goto Z
	}
	aY = f + A
	aZ = 8
	a0 = f + d
	a1 = 0
	F = a1
	G = a1
aa:
	a2 = G & -8
	d3 = *(*float64)(unsafe.Add(a, uint32(aY+aZ+a2+F)))
	*(*float64)(unsafe.Add(a, uint32(a0+aZ+a2+F))) = d3
	a3 = F & -64
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aY+a3+G))))
	*(*uint8)(unsafe.Add(a, uint32(a0+a3+G))) = uint8(cT)
	a4 = F + 8
	if aX<<3 != a4 {
		F = a4
		G = G + 1
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(B)
	if c == 0 {
		i = d
		goto a
	}
	cU = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a5 == cU {
		i = d
		goto a
	}
	a6 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(a5) {
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	a7 = int32(uint32(c) >> 5)
	a8 = cV + a7&134217472 + a7&224
	ef = *(*int64)(unsafe.Add(a, uint32(a8)))
	eg = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	if ef&(int64(1)<<(uint(base.I64_extend_i32_u(a6))%64))&(eg^-1) == 0 {
		goto ac
	}
ab:
	cW = *(*int32)(unsafe.Add(a, _consts[9]))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(c)>>9)))) = uint8(cX)
ac:
	cY = *(*int32)(unsafe.Add(a, _consts[24]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cY+a6))))
	if a9 == 7 {
		i = d
		goto a
	}
	if a9 != 246 {
		bH = d
		goto k
	}
	z = d
	goto b
D:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[80]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[21]))))
	ai = aV * 12
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	if uint32(cB) <= uint32(q) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22]))) = q + R
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[24]))
	cE = 254
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(q)>>4)))) = uint8(cE)
	if R == cC {
		E = q
		goto d
	}
	base.MemoryFill(m, f+q, int32(0), R)
	E = q
	goto d
z:
	B = (n + 7) & 2147483640
	goto A
B:
	P = B<<3 + 8
	goto C
ae:
	E = ah
	goto d
af:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	d9 = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(d9) >> 20)
	cz = *(*int32)(unsafe.Add(a, _consts[83]))
	cA = Fn2512(m, cz, 33561962, o)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = o + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22]))) = p + Q
	ct = *(*int32)(unsafe.Add(a, _consts[24]))
	cu = -2
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(p)>>4)))) = uint8(cu)
	if Q == 0 {
		ah = p
		goto f
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cw+p, cv, Q)
	ah = p
	goto f
E:
	cp = 0
	d5 = *(*int64)(unsafe.Add(a, _consts[84]))
	d6 = *(*int64)(unsafe.Add(a, _consts[85]))
	bJ = d5 + d6
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	d7 = *(*int64)(unsafe.Add(a, _consts[87]))
	if d7 < 51 {
		aJ = aH
		goto ah
	}
	d8 = *(*int64)(unsafe.Add(a, _consts[88]))
	bK = d8 << 1
	bL = 134217728
	if bK < bL {
		goto ai
	}
	aI = bL
aj:
	if aH < aI {
		goto ak
	}
	bM = aH
al:
	aJ = bM
ah:
	bN = 134217728
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bO) < uint64(bN) {
		goto am
	}
	aa = 0
an:
	bP = 1048576
	if uint64(bP) < uint64(aa) {
		goto ao
	}
	bQ = bP
ap:
	if uint64(aa) < uint64(aJ) {
		goto aq
	}
	bR = aJ
ar:
	if bJ < bR {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, bJ)
	a = m.M
as:
	if uint32(C) < 8193 {
		goto at
	}
	cq = Fn2562(m, C, 0)
	a = m.M
	ah = cq
	goto f
ai:
	aI = bK
	goto aj
ak:
	bM = aI
	goto al
am:
	aa = int64(uint64(bN-bO) >> 2)
	goto an
ao:
	bQ = aa
	goto ap
aq:
	bR = bQ
	goto ar
at:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[80]))))
	cr = Fn2560(m, af)
	a = m.M
	if cr == 0 {
		goto af
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[21]))))
	ag = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[23])))
	if uint32(cs) <= uint32(p) {
		C = Q
		goto j
	}
	goto ag
ad:
	cF = m.G0
	r = cF - 32
	m.G0 = r
	D = R
p:
	cG = *(*int32)(unsafe.Add(a, _consts[7]))
	if cG != 0 {
		goto au
	}
	Fn2542(m)
	a = m.M
	goto p
av:
	E = al
	goto d
aw:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	ee = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ee) >> 20)
	cR = *(*int32)(unsafe.Add(a, _consts[83]))
	cS = Fn2512(m, cR, 33561962, r)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = r + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22]))) = s + S
	cL = *(*int32)(unsafe.Add(a, _consts[24]))
	cM = -2
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(s)>>4)))) = uint8(cM)
	if S == 0 {
		al = s
		goto g
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cO+s, cN, S)
	al = s
	goto g
au:
	cH = 0
	ea = *(*int64)(unsafe.Add(a, _consts[84]))
	eb = *(*int64)(unsafe.Add(a, _consts[85]))
	bS = ea + eb
	aK = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	ec = *(*int64)(unsafe.Add(a, _consts[87]))
	if ec < 51 {
		aM = aK
		goto ay
	}
	ed = *(*int64)(unsafe.Add(a, _consts[88]))
	bT = ed << 1
	bU = 134217728
	if bT < bU {
		goto az
	}
	aL = bU
aA:
	if aK < aL {
		goto aB
	}
	bV = aK
aC:
	aM = bV
ay:
	bW = 134217728
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bX) < uint64(bW) {
		goto aD
	}
	ab = 0
aE:
	bY = 1048576
	if uint64(bY) < uint64(ab) {
		goto aF
	}
	bZ = bY
aG:
	if uint64(ab) < uint64(aM) {
		goto aH
	}
	b0 = aM
aI:
	if bS < b0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, bS)
	a = m.M
aJ:
	if uint32(D) < 8193 {
		goto aK
	}
	cI = Fn2562(m, D, 0)
	a = m.M
	al = cI
	goto g
az:
	aL = bT
	goto aA
aB:
	bV = aL
	goto aC
aD:
	ab = int64(uint64(bW-bX) >> 2)
	goto aE
aF:
	bZ = ab
	goto aG
aH:
	b0 = bZ
	goto aI
aK:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[80]))))
	cJ = Fn2560(m, aj)
	a = m.M
	if cJ == 0 {
		goto aw
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[21]))))
	ak = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[23])))
	if uint32(cK) <= uint32(s) {
		D = S
		goto p
	}
	goto ax
X:
	d = E
	goto Y
N:
	bc = 2147483647
	goto O
l:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aL
	}
	bh = 2147483647
aM:
	if base.F64_ne(j, j) != 0 {
		goto aN
	}
	bi = bh
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = bi
	bk = c3
	goto S
Q:
	j = base.F64_convert_i32_u(bg | 32)
	goto R
aL:
	bh = -2147483648
	goto aM
aN:
	bi = 0
	goto aO
n:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aP
	}
	bl = 2147483647
aQ:
	if base.F64_ne(k, k) != 0 {
		goto aR
	}
	bm = bl
aS:
	as = bm
	goto m
T:
	k = base.F64_convert_i32_s(I * 10)
	goto U
aP:
	bl = -2147483648
	goto aQ
aR:
	bm = 0
	goto aS
e:
	bo = 2147483647
	if uint32(L) < uint32(bo) {
		goto aT
	}
	e = bo
aU:
	bp = f + e
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	bq = dA * 20
	if bq == 0 {
		goto aV
	}
	base.MemoryCopy(m, bp, g, bq)
aV:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	dC = dB + 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+19)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if I < 16 {
		goto aW
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dE = dD | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dE)
	et = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eu
	br = 16
	bs = l + br
	dF = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = *(*float64)(unsafe.Add(a, uint32(l)))
	W = bt + base.I32_trunc_sat_f64_u(d4)
	dG = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aB = bt + dG
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+19)))
	X = aC & 31
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	bv = int32(1) << (uint(aC) % 32)
	if bv < br {
		Y = dF
		goto q
	}
	if 15 < uint32(X) {
		goto aX
	}
	O = base.F64_convert_i32_u(int32(5) << (uint(X) % 32))
aY:
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto r
	}
	Y = base.I32_trunc_sat_f64_s(O)
q:
	aD = int32(int64(aB) + int64(int32(20)<<(uint(aC)%32)))
	if Y == 0 {
		goto aZ
	}
	base.MemoryFill(m, aD, int32(0), Y)
aZ:
	if bu < 1 {
		goto a0
	}
	Z = 0
a1:
	dI = *(*int32)(unsafe.Add(a, uint32(aB+Z*20)))
	bw = dI
a2:
	N = bw & int32(int64(int32(2)<<(uint(X)%32))+int64(int32(-1)))
	if bv < 32769 {
		goto a3
	}
	bx = 2
	by = aD + int32(uint32(N)>>(uint(bx)%32))*20 + N<<(uint(bx)%32)&12
	dJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if dJ != 0 {
		goto s
	}
	bz = Z + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	aE = bz
a4:
	if aE != bu {
		Z = aE
		goto a1
	}
a0:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(bs))) = cj
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = cj
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	dM = dL & 223
	*(*uint8)(unsafe.Add(a, uint32(W)+4)) = uint8(dM)
aW:
	if c == 0 {
		i = e
		goto a
	}
	dN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	if bC == dN {
		i = e
		goto a
	}
	bD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(bC) {
		goto a5
	}
	dO = *(*int32)(unsafe.Add(a, _consts[8]))
	bE = int32(uint32(c) >> 5)
	bF = dO + bE&134217472 + bE&224
	ev = *(*int64)(unsafe.Add(a, uint32(bF)))
	ew = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	if ev&(int64(1)<<(uint(base.I64_extend_i32_u(bD))%64))&(ew^-1) == 0 {
		goto a6
	}
a5:
	dP = *(*int32)(unsafe.Add(a, _consts[9]))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(c)>>9)))) = uint8(dQ)
a6:
	dR = *(*int32)(unsafe.Add(a, _consts[24]))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dR+bD))))
	if bG == 7 {
		i = e
		goto a
	}
	if bG == 246 {
		z = e
		goto b
	}
	bH = e
	goto k
V:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[80]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[21]))))
	ax = bn * 12
	w = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[22])))
	di = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[23])))
	if uint32(di) <= uint32(w) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[22]))) = w + U
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[24]))
	dl = 254
	*(*uint8)(unsafe.Add(a, uint32(dk+int32(uint32(w)>>4)))) = uint8(dl)
	if U == dj {
		L = w
		goto e
	}
	base.MemoryFill(m, f+w, int32(0), U)
	L = w
	goto e
a8:
	L = aw
	goto e
a9:
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = df
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	en = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(en) >> 20)
	dg = *(*int32)(unsafe.Add(a, _consts[83]))
	dh = Fn2512(m, dg, 33561962, u)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = u + 32
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[22]))) = v + T
	da = *(*int32)(unsafe.Add(a, _consts[24]))
	db = -2
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(v)>>4)))) = uint8(db)
	if T == 0 {
		aw = v
		goto h
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dd+v, dc, T)
	aw = v
	goto h
W:
	c6 = 0
	ej = *(*int64)(unsafe.Add(a, _consts[84]))
	ek = *(*int64)(unsafe.Add(a, _consts[85]))
	b1 = ej + ek
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	el = *(*int64)(unsafe.Add(a, _consts[87]))
	if el < 51 {
		aP = aN
		goto bb
	}
	em = *(*int64)(unsafe.Add(a, _consts[88]))
	b2 = em << 1
	b3 = 134217728
	if b2 < b3 {
		goto bc
	}
	aO = b3
bd:
	if aN < aO {
		goto be
	}
	b4 = aN
bf:
	aP = b4
bb:
	b5 = 134217728
	b6 = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(b6) < uint64(b5) {
		goto bg
	}
	ac = 0
bh:
	b7 = 1048576
	if uint64(b7) < uint64(ac) {
		goto bi
	}
	b8 = b7
bj:
	if uint64(ac) < uint64(aP) {
		goto bk
	}
	b9 = aP
bl:
	if b1 < b9 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, b1)
	a = m.M
bm:
	if uint32(J) < 8193 {
		goto bn
	}
	c7 = Fn2562(m, J, 0)
	a = m.M
	aw = c7
	goto h
bc:
	aO = b2
	goto bd
be:
	b4 = aO
	goto bf
bg:
	ac = int64(uint64(b5-b6) >> 2)
	goto bh
bi:
	b8 = ac
	goto bj
bk:
	b9 = b8
	goto bl
bn:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[80]))))
	c8 = Fn2560(m, au)
	a = m.M
	if c8 == 0 {
		goto a9
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[21]))))
	av = au * 12
	v = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[22])))
	c9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[23])))
	if uint32(c9) <= uint32(v) {
		J = T
		goto o
	}
	goto ba
a7:
	dm = m.G0
	x = dm - 32
	m.G0 = x
	K = U
t:
	dn = *(*int32)(unsafe.Add(a, _consts[7]))
	if dn != 0 {
		goto bo
	}
	Fn2542(m)
	a = m.M
	goto t
bp:
	L = aA
	goto e
bq:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = dx
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	es = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(es) >> 20)
	dy = *(*int32)(unsafe.Add(a, _consts[83]))
	dz = Fn2512(m, dy, 33561962, x)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = x + 32
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[22]))) = y + V
	ds = *(*int32)(unsafe.Add(a, _consts[24]))
	dt = -2
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(y)>>4)))) = uint8(dt)
	if V == 0 {
		aA = y
		goto i
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dv+y, du, V)
	aA = y
	goto i
bo:
	do = 0
	eo = *(*int64)(unsafe.Add(a, _consts[84]))
	ep = *(*int64)(unsafe.Add(a, _consts[85]))
	ca = eo + ep
	aQ = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	eq = *(*int64)(unsafe.Add(a, _consts[87]))
	if eq < 51 {
		aS = aQ
		goto bs
	}
	er = *(*int64)(unsafe.Add(a, _consts[88]))
	cb = er << 1
	cc = 134217728
	if cb < cc {
		goto bt
	}
	aR = cc
bu:
	if aQ < aR {
		goto bv
	}
	cd = aQ
bw:
	aS = cd
bs:
	ce = 134217728
	cf = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(cf) < uint64(ce) {
		goto bx
	}
	ad = 0
by:
	cg = 1048576
	if uint64(cg) < uint64(ad) {
		goto bz
	}
	ch = cg
bA:
	if uint64(ad) < uint64(aS) {
		goto bB
	}
	ci = aS
bC:
	if ca < ci {
		goto bD
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, ca)
	a = m.M
bD:
	if uint32(K) < 8193 {
		goto bE
	}
	dp = Fn2562(m, K, 0)
	a = m.M
	aA = dp
	goto i
bt:
	aR = cb
	goto bu
bv:
	cd = aR
	goto bw
bx:
	ad = int64(uint64(ce-cf) >> 2)
	goto by
bz:
	ch = ad
	goto bA
bB:
	ci = ch
	goto bC
bE:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[80]))))
	dq = Fn2560(m, ay)
	a = m.M
	if dq == 0 {
		goto bq
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[21]))))
	az = ay * 12
	y = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[22])))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[23])))
	if uint32(dr) <= uint32(y) {
		K = V
		goto t
	}
	goto br
aT:
	e = L
	goto aU
r:
	dH = Fn2527(m, O)
	a = m.M
	Y = dH
	goto q
aX:
	O = base.F64_convert_i32_s(int32(10) << (uint(X) % 32))
	goto aY
bF:
	bB = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(bA))) = uint16(bB)
	aE = bB
	goto a4
s:
	bw = N + 1
	goto a2
a3:
	bA = aD + N>>3*20 + N<<1&14
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if dK == 0 {
		goto bF
	}
	goto s
u:
	d1 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(c)>>4)))) = uint8(dS)
	goto c
G:
	if c&8191 != 0 {
		goto c
	}
	goto u
F:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[103]))
	aG = dW + aF*12
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	if dX&8 == dV {
		bI = aF
		goto bG
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bI = dY
bG:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	d0 = base.I32_rem_u_s(c-bI<<13, dZ)
	if d0 == 0 {
		goto u
	}
	goto c
	goto c
}
func Fn1589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, j, c, k, l, Q, R, S, v, T, U, n, o, V, W int32
	var X, w, Y, Z, aa, p, ab, ac, ad, q, ae, af int32
	var x, r, ag, f, y, s, ah, g, z, A float64
	var t, d, B, C, ai, aj, D, E, ak, al, am, h, u, e, F, G int64
	var an, ao, H, I, ap, aq, ar, i, J, K, as, at, au, av, aw, ax int64
	var L, N, ay, az, aA, aB, aC, aD, O int64
	P = m.G0
	b = P - 384
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = x
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(k)
	switch k + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	default:
	}
	if k == 195 {
		goto d
	}
j:
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn1155(m, b+352, b+208, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+360)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+352))
	f = ag
	h = am
b:
	if base.I32_wrap_i64(h) != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(n)
	switch n + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	default:
	}
	if n == 195 {
		goto g
	}
l:
	F = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn1155(m, b+352, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+360)))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = ah
	i = ar
c:
	if base.I32_wrap_i64(i) != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(p)
	if p == 72 {
		goto n
	}
	if p == 0 {
		goto o
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn1160(m, b+352, b+96, b+80, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
p:
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = A
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(q)
	if q == 72 {
		goto q
	}
	if q == 0 {
		goto r
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn1160(m, b+352, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
s:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 384
	return
d:
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	Fn1120(m, b+352, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
k:
	r = float64(0)
	t = 0
	l = j + base.I32_trunc_sat_f64_u(x)
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(Q) < 2 {
		f = r
		h = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(R) < 2 {
		f = r
		h = t
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+S)+8))
	if d == 0 {
		f = r
		h = t
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		f = base.F64_reinterpret_i64(d)
		h = 1
		goto b
	}
	if d&4398046511104 != 0 {
		v = b + 352
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto e
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto b
a:
	return
g:
	H = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn1120(m, b+352, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
f:
	Fn2538(m, 42, 31384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = float64(0)
	u = 0
	o = j + base.I32_trunc_sat_f64_u(y)
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(V) < 3 {
		g = s
		i = u
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(W) < 3 {
		g = s
		i = u
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+X)+16))
	if e == 0 {
		g = s
		i = u
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		g = base.F64_reinterpret_i64(e)
		i = 1
		goto c
	}
	if e&4398046511104 != 0 {
		w = b + 352
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto h
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	i = int64(uint64(e)>>43) & 255
	goto c
o:
	Fn2538(m, 42, 42720)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	Fn2615(m, base.I32_trunc_sat_f64_u(z), 1, b+112)
	a = m.M
	goto p
i:
	Fn2538(m, 42, 31432)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2538(m, 42, 42720)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	Fn2615(m, base.I32_trunc_sat_f64_u(A), 2, b+48)
	a = m.M
	goto s
}
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, V, W, p, q, r, s, c, t, u, d, X, Y int32
	var Z, aa, v, ab, ac, ad, o, w, x, y, z, ae, af, ag int32
	var ah, ai, e, A, B, C, D, E, F, G float64
	var H, f, aj, ak, al, I, g, am, an, ao, J, K, h, ap, aq, L int64
	var N, i, ar, as, O, j, at, au, av, P, k, aw, ax, ay, Q, l int64
	var az, aA, aB, R, n, aC, aD, aE int64
	_ = W
	S = m.G0
	b = S - 464
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 6 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ah) != 57656 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[104]))
	switch U {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	W = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, _consts[105]))
	q = base.I32_trunc_sat_f64_u(ai)
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto f
	}
	s = r
g:
	c = p + s
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, _consts[106]))
	e = *(*float64)(unsafe.Add(a, _consts[107]))
	switch l2 {
	case 0:
		goto h
	default:
		w = l2
	case 10:
		goto i
	case 11:
		goto j
	case 12:
		goto k
	}
l:
	x = c + w<<3
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y == -1 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if z != -1 {
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 464
	return
c:
	Fn2538(m, 42, 44344)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	Fn2538(m, 42, 44416)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	s = q
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	v = base.I32_trunc_sat_f64_u(e)
	ab = *(*int32)(unsafe.Add(a, uint32(p+v)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	D = base.F64_convert_i32_s(ab)
	E = base.F64_convert_i32_s(t)
	if d != 195 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = D
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	Fn1596(m, l0, b+320, b+304, b+288)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
j:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	C = base.F64_convert_i32_s(u)
	if d != 195 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = C
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn1596(m, l0, b+224, b+208, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
h:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	A = base.F64_convert_i32_s(t)
	B = base.F64_convert_i32_s(u)
	if d != 195 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = A
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn1596(m, l0, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
r:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = A
	I = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn1145(m, l0, b+176, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
q:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	N = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	Fn1145(m, l0, b+272, b+256, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = D
	P = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	Fn1145(m, l0, b+368, b+352, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
o:
	if o < 10 {
		w = o
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	F = base.F64_convert_i32_s(z)
	G = base.F64_convert_i32_s(y)
	if d != 195 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn1596(m, l0, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
s:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = F
	R = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn1145(m, l0, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, bE, b float64
	var an, o, w, x, f, ao, ap, p, h, q, i, aq, j, c, r, y int32
	var z, ar, A, as, B, at, au, av, aw, ax, C, D, ay, E, az, aA int32
	var aB, F, G, aC, H, aD, aE, aF, aG, aH, aI, s, g, I, J, aJ int32
	var K, aK, L, aL, aM, aN, aO, aP, N, O, aQ, P, aR, aS, aT, Q int32
	var R, aU, S, aV, aW, aX, aY, aZ, a0, a1, t, a2, k, l, a3, n int32
	var d, u, T, U, a4, V, a5, W, a6, a7, a8, a9, ba, X, Y, bb int32
	var Z, bc, bd, be, aa, ab, bf, ac, bg, bh, bi, bj, bk, bl, v, ad int32
	var ae, bm, af, bn, ag, bo, bp, bq, br, bs, ah, bt, ai, aj, bu, bv int32
	var bw, ak, al, bx, am, by, bz, bA, bB, bC, bD int32
	e = float64(0)
	an = l2 + -1
	if an < 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bE)
	x = *(*int32)(unsafe.Add(a, uint32(o+w)))
	f = o + 34476
	ao = 2147483647
	if uint32(w) < uint32(ao) {
		goto g
	}
	ap = ao
h:
	p = o + ap
	h = an
i:
	q = h + -1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(p+h<<1)+4)))
	if h != 0 {
		goto j
	}
	j = q
	c = i
c:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = r
	y = r
	z = r
	ar = r
k:
	A = y + 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(f+y))))
	B = int32(int64(as&127<<(uint(z)%32)) | int64(ar))
	if as < 0 {
		y = A
		z = z + 7
		ar = B
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = A
	if B < 1 {
		goto e
	}
	at = 0
	au = A
	av = at
	aw = at
l:
	ax = 0
	C = au
	D = ax
	ay = ax
m:
	E = C + 1
	az = int32(*(*int8)(unsafe.Add(a, uint32(f+C))))
	aA = int32(int64(az&127<<(uint(D)%32)) | int64(ay))
	if az < 0 {
		C = E
		D = D + 7
		ay = aA
		goto m
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = E
	F = E
	G = aB
	aC = aB
n:
	H = F + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	aE = int32(int64(aD&127<<(uint(G)%32)) | int64(aC))
	if aD < 0 {
		F = H
		G = G + 7
		aC = aE
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = H
	aF = aA + aw
	if c < aF {
		goto e
	}
	aG = aE + aF
	if c <= aG {
		goto o
	}
	aH = 1
	aI = av + aH
	if aI != B {
		au = H
		av = aI
		aw = aG + aH
		goto l
	}
e:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = s
	g = o + 34116
	I = s
	J = s
	aJ = s
p:
	K = I + 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g+I))))
	L = int32(int64(aK&127<<(uint(J)%32)) | int64(aJ))
	if aK < 0 {
		I = K
		J = J + 7
		aJ = L
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = K
	if L < 1 {
		b = e
		goto a
	}
	aL = 0
	aM = K
	aN = aL
	aO = aL
q:
	aP = 0
	N = aM
	O = aP
	aQ = aP
r:
	P = N + 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g+N))))
	aS = int32(int64(aR&127<<(uint(O)%32)) | int64(aQ))
	if aR < 0 {
		N = P
		O = O + 7
		aQ = aS
		goto r
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = P
	Q = P
	R = aT
	aU = aT
s:
	S = Q + 1
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g+Q))))
	aW = int32(int64(aV&127<<(uint(R)%32)) | int64(aU))
	if aV < 0 {
		Q = S
		R = R + 7
		aU = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = S
	aX = aS + aO
	if c < aX {
		b = e
		goto a
	}
	aY = aW + aX
	if c <= aY {
		goto t
	}
	aZ = 1
	a0 = aN + aZ
	if a0 != L {
		aM = S
		aN = a0
		aO = aY + aZ
		goto q
	}
	b = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	return
g:
	ap = w
	goto h
u:
	b = e
	goto a
j:
	if i&64512 != 56320 {
		j = q
		c = i
		goto c
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+q<<1)+4)))
	if aq&64512 != 55296 {
		j = q
		c = i
		goto c
	}
	j = h + -2
	c = i + aq<<10 + -56613888
	goto c
o:
	if 0 <= j {
		h = j
		goto i
	}
	goto u
t:
	a1 = l2 + 1
	if x <= a1 {
		goto b
	}
	t = a1
v:
	a2 = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(p+t<<(uint(a2)%32))+4)))
	l = t + a2
	if l < x {
		goto w
	}
	n = l
	d = k
d:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = u
	T = u
	U = u
	a4 = u
x:
	V = T + 1
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	W = int32(int64(a5&127<<(uint(U)%32)) | int64(a4))
	if a5 < 0 {
		T = V
		U = U + 7
		a4 = W
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = V
	if W < 1 {
		goto f
	}
	a6 = 0
	a7 = V
	a8 = a6
	a9 = a6
y:
	ba = 0
	X = a7
	Y = ba
	bb = ba
z:
	Z = X + 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(f+X))))
	bd = int32(int64(bc&127<<(uint(Y)%32)) | int64(bb))
	if bc < 0 {
		X = Z
		Y = Y + 7
		bb = bd
		goto z
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = Z
	aa = Z
	ab = be
	bf = be
A:
	ac = aa + 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(f+aa))))
	bh = int32(int64(bg&127<<(uint(ab)%32)) | int64(bf))
	if bg < 0 {
		aa = ac
		ab = ab + 7
		bf = bh
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = ac
	bi = bd + a9
	if d < bi {
		goto f
	}
	bj = bh + bi
	if d <= bj {
		goto B
	}
	bk = 1
	bl = a8 + bk
	if bl != W {
		a7 = ac
		a8 = bl
		a9 = bj + bk
		goto y
	}
f:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	ad = v
	ae = v
	bm = v
C:
	af = ad + 1
	bn = int32(*(*int8)(unsafe.Add(a, uint32(g+ad))))
	ag = int32(int64(bn&127<<(uint(ae)%32)) | int64(bm))
	if bn < 0 {
		ad = af
		ae = ae + 7
		bm = ag
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = af
	if ag < 1 {
		goto b
	}
	bo = 0
	bp = af
	bq = bo
	br = bo
D:
	bs = 0
	ah = bp
	bt = bs
	ai = bs
E:
	aj = ah + 1
	bu = int32(*(*int8)(unsafe.Add(a, uint32(g+ah))))
	bv = int32(int64(bu&127<<(uint(ai)%32)) | int64(bt))
	if bu < 0 {
		ah = aj
		bt = bv
		ai = ai + 7
		goto E
	}
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = aj
	ak = aj
	al = bw
	bx = bw
F:
	am = ak + 1
	by = int32(*(*int8)(unsafe.Add(a, uint32(g+ak))))
	bz = int32(int64(by&127<<(uint(al)%32)) | int64(bx))
	if by < 0 {
		ak = am
		al = al + 7
		bx = bz
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = am
	bA = bv + br
	if d < bA {
		goto b
	}
	bB = bz + bA
	if d <= bB {
		b = e
		goto a
	}
	bC = 1
	bD = bq + bC
	if bD != ag {
		bp = am
		bq = bD
		br = bB + bC
		goto D
	}
b:
	b = float64(1)
	goto a
w:
	if k&64512 != 55296 {
		n = l
		d = k
		goto d
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p+l<<1)+4)))
	if a3&64512 != 56320 {
		n = l
		d = k
		goto d
	}
	n = t + 2
	d = k<<10 + a3 + -56613888
	goto d
B:
	if n < x {
		t = n
		goto v
	}
	goto b
	goto b
}
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, k, aa, ab, z, ac, ad, A, l, ae, af, B, ag, ah, C int32
	var ai, aj, ak, al, am, an, ao, ap int32
	var n, aq, ar, as, at, o, au, av, aw, ax, p, ay, az, aA, aB, q int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var r, aO, aP, D, E, F, s, aQ, aR, G, H, I, t, aS, aT, J float64
	var K, L, u, aU, aV, N, O, P, aW, aX, c, v, Q, R, g, aY float64
	var aZ, d, w, S, T, h, a0, a1, e, x, U, V, i, a2, a3, f float64
	var y, W, X, j, Y float64
	Z = m.G0
	b = Z - 240
	m.G0 = b
	k = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != k {
		z = k
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	if n != 1 {
		goto g
	}
	D = r
	E = r
h:
	F = base.F64_sub(E, D)
	z = base.F64_ne(F, F)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		A = k
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	if o != 1 {
		goto j
	}
	G = s
	H = s
k:
	I = base.F64_sub(H, G)
	A = base.F64_ne(I, I)
i:
	l = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != l {
		B = l
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	if p != 1 {
		goto m
	}
	J = t
	K = t
n:
	L = base.F64_sub(K, J)
	B = base.F64_ne(L, L)
l:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(q) != 1 {
		C = l
		goto o
	}
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	if q != 1 {
		goto p
	}
	N = u
	O = u
q:
	P = base.F64_sub(O, N)
	C = base.F64_ne(P, P)
o:
	if A|z|B|C != 0 {
		Y = math.Float64frombits(uint64(0x7ff8000000000000))
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 1 {
		goto s
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aW
t:
	v = float64(0)
	if base.F64_gt(c, v)|base.F64_lt(c, v) != 1 {
		g = v
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	g = c
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak != 1 {
		goto v
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aY
w:
	w = float64(0)
	if base.F64_gt(d, w)|base.F64_lt(d, w) != 1 {
		h = w
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto x
	}
	h = d
c:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am != 1 {
		goto y
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = a0
z:
	x = float64(0)
	if base.F64_gt(e, x)|base.F64_lt(e, x) != 1 {
		i = x
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	i = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ao != 1 {
		goto B
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = a2
C:
	y = float64(0)
	if base.F64_gt(f, y)|base.F64_lt(f, y) != 1 {
		j = y
		goto e
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto D
	}
	j = f
e:
	Y = base.F64_add(base.F64_add(base.F64_mul(i, float64(1000)), base.F64_add(base.F64_mul(h, float64(60000)), base.F64_mul(g, float64(3.6e+06)))), j)
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 240
	return
g:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn1035(m, b+224, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1035(m, b+208, b+160)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		aP = *(*float64)(unsafe.Add(a, uint32(b)+208))
		D = aP
		E = aO
		goto h
	}
a:
	return
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn1035(m, b+224, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1035(m, b+208, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+208))
	G = aR
	H = aQ
	goto k
m:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn1035(m, b+224, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1035(m, b+208, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+208))
	J = aT
	K = aS
	goto n
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn1035(m, b+224, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1035(m, b+208, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+208))
	N = aV
	O = aU
	goto q
s:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn1023(m, b+224, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = aX
	goto t
u:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		g = Q
		goto b
	}
	g = R
	goto b
v:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn1023(m, b+224, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = aZ
	goto w
x:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto c
	}
	h = T
	goto c
y:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	Fn1023(m, b+224, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = a1
	goto z
A:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		i = U
		goto d
	}
	i = V
	goto d
B:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn1023(m, b+224, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = a3
	goto C
D:
	W = float64(0)
	X = base.F64_trunc(f)
	if base.F64_eq(X, W) != 0 {
		j = W
		goto e
	}
	j = X
	goto e
}
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, h, i, y, z, A, B int32
	var C, D, E, j, k, F, G, H, f, I, J, K, g, L, N, O int32
	var e, P, Q, l, R, S, T, U, V, W, X, Y, Z, aa, c, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, d, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var n, o, aF, aG float64
	_, _ = J, N
	p = m.G0
	b = p - 2560
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+464)) < 131073 {
		goto c
	}
	Fn937(m, b+464)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s + -12 {
	case 0:
		goto g
	default:
	case 19:
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn2649(m, b+432, b+128, 6280, 1482920)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if C == 6 {
		goto i
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn1715(m, b+384, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
e:
	m.G0 = b + 2560
	return
a:
	return
f:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto e
b:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn1429(m, b+448, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
j:
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561786
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	N = Fn2512(m, L, 33561804, g)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(f))) = 33561786
	I = *(*int32)(unsafe.Add(a, _consts[83]))
	J = Fn2512(m, I, 33561804, f)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	Fn1474(m, l0, b+368, b+352)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
g:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	Fn1541(m, b+400, b+336)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(l+-1) {
		goto l
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+400))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
m:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	Fn2649(m, b+416, b+304, 6280, 1482848)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if v == 6 {
		goto n
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	Fn1715(m, b+384, b+288, b+272, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
o:
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	goto f
l:
	if l == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	t = Fn2524(m, b+320)
	a = m.M
	if t == 0 {
		goto b
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	h = base.I32_trunc_sat_f64_u(aF)
	i = *(*int32)(unsafe.Add(a, uint32(x+h)))
	if 1846 <= uint32(i) {
		goto k
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	y = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[109])))
	m.T0[y].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(h)|4294967296, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
i:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+432))
	j = base.I32_trunc_sat_f64_u(aG)
	k = *(*int32)(unsafe.Add(a, uint32(E+j)))
	if 1846 <= uint32(k) {
		goto j
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	F = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[109])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, h, i, y, z, A, B int32
	var C, D, E, j, k, F, G, H, f, I, J, K, g, L, N, O int32
	var c, P, Q, l, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var d, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var n, o, aR, aS float64
	_, _ = J, N
	p = m.G0
	b = p - 2608
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+528)) < 131073 {
		goto c
	}
	Fn937(m, b+528)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s + -12 {
	case 0:
		goto g
	default:
	case 19:
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn2649(m, b+496, b+144, 6288, 1483352)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if C == 6 {
		goto i
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn1722(m, b+448, b+128, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
e:
	m.G0 = b + 2608
	return
a:
	return
f:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto e
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	Fn1431(m, b+512, b+192, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
j:
	K = m.G0
	g = K - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561786
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	N = Fn2512(m, L, 33561804, g)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(f))) = 33561786
	I = *(*int32)(unsafe.Add(a, _consts[83]))
	J = Fn2512(m, I, 33561804, f)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	Fn1409(m, l0, b+432, b+416, b+400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
g:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	Fn1541(m, b+464, b+384)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(l+-1) {
		goto l
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+464))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
m:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	Fn2649(m, b+480, b+352, 6288, 1483280)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if v == 6 {
		goto n
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	Fn1722(m, b+448, b+336, b+320, b+304, b+288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	goto f
l:
	if l == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	t = Fn2524(m, b+368)
	a = m.M
	if t == 0 {
		goto b
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = base.I32_trunc_sat_f64_u(aR)
	i = *(*int32)(unsafe.Add(a, uint32(x+h)))
	if 1846 <= uint32(i) {
		goto k
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	y = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[109])))
	m.T0[y].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(h)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
i:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+496))
	j = base.I32_trunc_sat_f64_u(aS)
	k = *(*int32)(unsafe.Add(a, uint32(E+j)))
	if 1846 <= uint32(k) {
		goto j
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	F = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[109])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(j)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bx, by, z, c, l, av, e, d, A, aw, bz, bA, ax, bB, ay, R int32
	var bC, bD, bE, r, bF, bG, bH, az, s, bI, bJ, bK, aA, t, bL, bM int32
	var bN, aB, u, bO, bP, bQ, aC, v, bR, bS, bT, aD, w, bU, bV, bW int32
	var aE, aF, g, f, aG, S, bX, T, B, U, V, b, aH, aI, aJ, bY int32
	var n, x, bZ, b0, b1, W, b2, C, X, h, b3, b4, b5, aK, aL, aM int32
	var b6, b7, D, b8, b9, ca, cb, aN, aO, Y, E, cc, cd, ce, o, y int32
	var cf, cg, ch, Z, ci, F, aa, i, cj, ck, cl, aP, aQ, aR, cm, cn int32
	var G, co, cp, cq, cr, j, p, aS, ab, aT, ac, H, I, J, cs, aU int32
	var ct, aV, cu, cv, ad, ae, aW, af, ag, aX, cw, aY, aZ, a0, cx, cy int32
	var ah, a1, a2, q, k, a3, a4, a5, ai, a6, aj, K, L, N, cz, a7 int32
	var cA, a8, cB, cC, ak, al, a9, ba, am, an, bb, cD, bc, cE int32
	var cF, cG float64
	var cH, cI, ao, bd, O, cJ, cK, be, ap, cL, cM, bf, bg, aq, bh, ar int64
	var bi, bj, P, bk, bl, bm, cN, cO, cP, bn, as, cQ, cR, bo, bp, at int64
	var bq, au, br, bs, Q, bt, bu, bv, cS, bw int64
	_, _, _, _, _, _, _ = b0, b8, cb, cg, co, cr, cx
	bx = 0
	by = m.G0
	z = by - 16
	m.G0 = z
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(cF)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.I32_trunc_sat_f64_u(cG)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(av+l)))
	if e != 0 {
		goto p
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
q:
	m.G0 = z + 16
	return
p:
	d = *(*int32)(unsafe.Add(a, uint32(av+c)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = 67
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = base.B2i32(ao == bd) | base.B2i32(O == bd)
	aw = 0
	bz = *(*int32)(unsafe.Add(a, _consts[110]))
	if bz == aw {
		ay = bx
		R = aw
		goto r
	}
	bA = 0
	ax = 8
	bB = *(*int32)(unsafe.Add(a, _consts[111]))
	if bB == c {
		g = ax
		f = bA
		goto a
	}
	ay = 1
	R = ax
r:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[112]))
	if bD == bC {
		r = ay
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, _consts[113]))
	if bE == c {
		goto t
	}
	r = R
s:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[114]))
	if bG == bF {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, _consts[115]))
	if bH == c {
		goto v
	}
	s = r
w:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[116]))
	if bJ == bI {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, _consts[117]))
	if bK != c {
		t = s
		goto h
	}
	g = s
	f = 3
a:
	aG = 0
	S = e + d
	bX = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[110])))
	if uint32(bX) < uint32(S) {
		T = S
		B = g
		U = f
		V = aG
		goto f
	}
	if base.B2i32(ao == 195)&base.B2i32(O == 67) != 0 {
		T = S
		B = g
		U = f
		V = aG
		goto f
	}
	q = c
y:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = k + q + 4
	if A != 0 {
		goto z
	}
	if e == 0 {
		goto A
	}
	base.MemoryCopy(m, a3+d, k+l+4, e)
A:
	bw = 195
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cE+q))) = e + d
	goto q
f:
	if A != 0 {
		goto C
	}
	b = 195
D:
	aH = T<<1 + 16
	aI = aH << (uint(A) % 32)
	aJ = int32(int64(aI) + int64(int32(4)))
	if uint32(aJ) < 8193 {
		goto E
	}
	bY = m.G0
	n = bY - 32
	m.G0 = n
	x = aJ
i:
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	if bZ != 0 {
		goto F
	}
	Fn2542(m)
	a = m.M
	goto i
t:
	g = R
	f = 1
	goto a
u:
	if r == 8 {
		goto G
	}
	az = r
H:
	s = az
	goto w
v:
	g = r
	f = 2
	goto a
G:
	az = 2
	goto H
h:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[118]))
	if bM == bL {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[119]))
	if bN != c {
		u = t
		goto j
	}
	g = t
	f = 4
	goto a
x:
	if s == 8 {
		goto J
	}
	aA = s
K:
	t = aA
	goto h
J:
	aA = 3
	goto K
j:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[120]))
	if bP == bO {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[121]))
	if bQ != c {
		v = u
		goto k
	}
	g = u
	f = 5
	goto a
I:
	if t == 8 {
		goto M
	}
	aB = t
N:
	u = aB
	goto j
M:
	aB = 4
	goto N
k:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[122]))
	if bS == bR {
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, _consts[123]))
	if bT != c {
		w = v
		goto l
	}
	g = v
	f = 6
	goto a
L:
	if u == 8 {
		goto P
	}
	aC = u
Q:
	v = aC
	goto k
P:
	aC = 5
	goto Q
l:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[124]))
	if bV == bU {
		goto R
	}
	bW = *(*int32)(unsafe.Add(a, _consts[125]))
	if bW != c {
		aF = w
		goto m
	}
	g = w
	f = 7
	goto a
O:
	if v == 8 {
		goto S
	}
	aD = v
T:
	w = aD
	goto l
S:
	aD = 6
	goto T
m:
	T = e + d
	B = aF
	U = 8
	V = 1
	goto f
R:
	if w == 8 {
		goto U
	}
	aE = w
V:
	aF = aE
	goto m
U:
	aE = 7
	goto V
C:
	b = 67
	goto D
g:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if ao != 195 {
		goto n
	}
	if O != 67 {
		goto n
	}
	if d == 0 {
		goto b
	}
	aS = d & 3
	if uint32(d) < 4 {
		ae = 0
		goto W
	}
	ab = j
	aT = 0
	ac = c
X:
	H = p + ab
	I = 4
	J = p + ac
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	*(*uint16)(unsafe.Add(a, uint32(H+I))) = uint16(cs)
	aU = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint16)(unsafe.Add(a, uint32(H+aU))) = uint16(ct)
	aV = 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J+aU))))
	*(*uint16)(unsafe.Add(a, uint32(H+aV))) = uint16(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J+7))))
	*(*uint16)(unsafe.Add(a, uint32(H+10))) = uint16(cv)
	ad = aT + I
	if d&-4 != ad {
		ab = ab + aV
		aT = ad
		ac = ac + I
		goto X
	}
	if aS == 0 {
		goto b
	}
	ae = ad
W:
	aW = 4
	af = ae + c + p + aW
	ag = j + ae<<1 + p + aW
	aX = aS
Y:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cw)
	aY = aX + -1
	if aY != 0 {
		af = af + 1
		ag = ag + 2
		aX = aY
		goto Y
	}
b:
	if V == 0 {
		a1 = U
		goto Z
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[126]))
	if B == 8 {
		goto aa
	}
	ah = B
ab:
	*(*int32)(unsafe.Add(a, _consts[126])) = ah
	a1 = ah
Z:
	a2 = a1 << 2
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[110]))) = aH
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[111]))) = j
	q = j
	goto y
E:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aI)+int64(int32(11))))>>3))+uint32(_consts[80]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[21]))))
	Y = aN * 12
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	if uint32(cc) <= uint32(E) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22]))) = E + aO
	cd = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(E)>>4)))) = uint8(b)
	j = E
	goto g
ad:
	j = D
	goto g
ae:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = b9
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	cN = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cN) >> 20)
	ca = *(*int32)(unsafe.Add(a, _consts[83]))
	cb = Fn2512(m, ca, 33561962, n)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = n + 32
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22]))) = h + C
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b == 250 {
		goto ag
	}
	aK = b4
ah:
	if uint32(b) < 196 {
		goto ai
	}
	aL = aK
aj:
	if b != 0 {
		goto ak
	}
	aM = -2
al:
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(h)>>4)))) = uint8(aM)
	if b != 0 {
		D = h
		goto c
	}
	if C == 0 {
		D = h
		goto c
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b7+h, b6, C)
	D = h
	goto c
F:
	b0 = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[84]))
	cK = *(*int64)(unsafe.Add(a, _consts[85]))
	be = cJ + cK
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	cL = *(*int64)(unsafe.Add(a, _consts[87]))
	if cL < 51 {
		ar = ap
		goto am
	}
	cM = *(*int64)(unsafe.Add(a, _consts[88]))
	bf = cM << 1
	bg = 134217728
	if bf < bg {
		goto an
	}
	aq = bg
ao:
	if ap < aq {
		goto ap
	}
	bh = ap
aq:
	ar = bh
am:
	bi = 134217728
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bj) < uint64(bi) {
		goto ar
	}
	P = 0
as:
	bk = 1048576
	if uint64(bk) < uint64(P) {
		goto at
	}
	bl = bk
au:
	if uint64(P) < uint64(ar) {
		goto av
	}
	bm = ar
aw:
	if be < bm {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, be)
	a = m.M
ax:
	if uint32(x) < 8193 {
		goto ay
	}
	b1 = Fn2562(m, x, b)
	a = m.M
	D = b1
	goto c
an:
	aq = bf
	goto ao
ap:
	bh = aq
	goto aq
ar:
	P = int64(uint64(bi-bj) >> 2)
	goto as
at:
	bl = P
	goto au
av:
	bm = bl
	goto aw
ay:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[80]))))
	b2 = Fn2560(m, W)
	a = m.M
	if b2 == 0 {
		goto ae
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[21]))))
	X = W * 12
	h = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23])))
	if uint32(b3) <= uint32(h) {
		x = C
		goto i
	}
	goto af
ag:
	aK = b
	goto ah
ai:
	aL = b
	goto aj
ak:
	aM = aL
	goto al
ac:
	ce = m.G0
	o = ce - 32
	m.G0 = o
	y = aO
o:
	cf = *(*int32)(unsafe.Add(a, _consts[7]))
	if cf != 0 {
		goto az
	}
	Fn2542(m)
	a = m.M
	goto o
aA:
	j = G
	goto g
aB:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	cS = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cS) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[83]))
	cr = Fn2512(m, cq, 33561962, o)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = o + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22]))) = i + F
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[24]))
	if b == 250 {
		goto aD
	}
	aP = ck
aE:
	if uint32(b) < 196 {
		goto aF
	}
	aQ = aP
aG:
	if b != 0 {
		goto aH
	}
	aR = -2
aI:
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(i)>>4)))) = uint8(aR)
	if b != 0 {
		G = i
		goto d
	}
	if F == 0 {
		G = i
		goto d
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cn+i, cm, F)
	G = i
	goto d
az:
	cg = 0
	cO = *(*int64)(unsafe.Add(a, _consts[84]))
	cP = *(*int64)(unsafe.Add(a, _consts[85]))
	bn = cO + cP
	as = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	cQ = *(*int64)(unsafe.Add(a, _consts[87]))
	if cQ < 51 {
		au = as
		goto aJ
	}
	cR = *(*int64)(unsafe.Add(a, _consts[88]))
	bo = cR << 1
	bp = 134217728
	if bo < bp {
		goto aK
	}
	at = bp
aL:
	if as < at {
		goto aM
	}
	bq = as
aN:
	au = bq
aJ:
	br = 134217728
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bs) < uint64(br) {
		goto aO
	}
	Q = 0
aP:
	bt = 1048576
	if uint64(bt) < uint64(Q) {
		goto aQ
	}
	bu = bt
aR:
	if uint64(Q) < uint64(au) {
		goto aS
	}
	bv = au
aT:
	if bn < bv {
		goto aU
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, bn)
	a = m.M
aU:
	if uint32(y) < 8193 {
		goto aV
	}
	ch = Fn2562(m, y, b)
	a = m.M
	G = ch
	goto d
aK:
	at = bo
	goto aL
aM:
	bq = at
	goto aN
aO:
	Q = int64(uint64(br-bs) >> 2)
	goto aP
aQ:
	bu = Q
	goto aR
aS:
	bv = bu
	goto aT
aV:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[80]))))
	ci = Fn2560(m, Z)
	a = m.M
	if ci == 0 {
		goto aB
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[21]))))
	aa = Z * 12
	i = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	if uint32(cj) <= uint32(i) {
		y = F
		goto o
	}
	goto aC
aD:
	aP = b
	goto aE
aF:
	aQ = b
	goto aG
aH:
	aR = aQ
	goto aI
n:
	aZ = d << (uint(A) % 32)
	if aZ == 0 {
		goto b
	}
	a0 = 4
	base.MemoryCopy(m, p+j+a0, p+c+a0, aZ)
	goto b
aa:
	ah = cy
	goto ab
z:
	if O != 67 {
		goto aW
	}
	a4 = e << 1
	if a4 == 0 {
		goto e
	}
	base.MemoryCopy(m, a3+d<<1, k+l+4, a4)
e:
	bw = 67
	goto B
aW:
	a5 = e & 3
	if uint32(e) < 4 {
		al = 0
		goto aX
	}
	ai = q + d<<1
	a6 = 0
	aj = l
aY:
	K = k + ai
	L = 4
	N = k + aj
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(N+L))))
	*(*uint16)(unsafe.Add(a, uint32(K+L))) = uint16(cz)
	a7 = 6
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(N+5))))
	*(*uint16)(unsafe.Add(a, uint32(K+a7))) = uint16(cA)
	a8 = 8
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(N+a7))))
	*(*uint16)(unsafe.Add(a, uint32(K+a8))) = uint16(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N+7))))
	*(*uint16)(unsafe.Add(a, uint32(K+10))) = uint16(cC)
	ak = a6 + L
	if e&-4 != ak {
		ai = ai + a8
		a6 = ak
		aj = aj + L
		goto aY
	}
	if a5 == 0 {
		goto e
	}
	al = ak
aX:
	a9 = 1
	ba = 4
	am = q + al<<(uint(a9)%32) + d<<(uint(a9)%32) + k + ba
	an = al + l + k + ba
	bb = a5
aZ:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cD)
	bc = bb + -1
	if bc != 0 {
		am = am + 2
		an = an + 1
		bb = bc
		goto aZ
	}
	goto e
	goto e
}
func Fn2627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b0, b, g, h, w, b1, b2, b3, b4, e, c, o, aD, aE, b5, i int32
	var p, b6, b7, b8, P, b9, aF, Q, x, ca, cb, aG, cc, cd, ce, cf int32
	var aH, aI, R, y, cg, ch, ci, aJ, cj, j, q, ck, cl, cm, S, cn int32
	var aK, T, z, co, cp, aL, cq, cr, cs, ct, r, cu, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, cv, k, s, cw, cx, cy, U, cz, aU, V, A, cA int32
	var cB, aV, cC, cD, cE, cF, aW, aX, W, B, cG, cH, cI, aY, cJ, l int32
	var t, cK, cL, cM, X, cN, aZ, Y, C, cO, cP, a0, cQ, cR, cS, cT int32
	var d, f, a1, a2, a3, Z, aa, a4, D, E, F, cU, a5, cV, a6, cW int32
	var cX, ab, ac, a7, ad, ae, a8, cY, a9, ba, bb, cZ, bc, af, ag, G int32
	var ah, H, c0, bd, c1, be, c2, c3, ai, aj, bf, bg, ak, al, bh, c4 int32
	var bi, bj, c5, u, c6, I, n, c7, c8, c9, da, db, dc, bk, am, dd int32
	var de, bl, bm, J, df, dg, dh, an, bn, di, ao, dj int32
	var dk, dl float64
	var ap, bo, dm, dn, bp, aq, do, dp, bq, br, ar, bs, as, bt, bu, K int64
	var bv, bw, bx, dq, dr, ds, by, at, dt, du, bz, bA, au, bB, av, bC int64
	var bD, L, bE, bF, bG, dv, dw, dx, bH, aw, dy, dz, bI, bJ, ax, bK int64
	var ay, bL, bM, N, bN, bO, bP, dA, dB, dC, bQ, az, dD, dE, bR, bS int64
	var aA, bT, aB, bU, bV, O, bW, bX, bY, dF, aC, v, bZ, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = b7, cc, cf, cl, cq, ct, cx, cC, cF, cL, cQ, cT, dd
	b0 = m.G0
	b = b0 - 112
	m.G0 = b
	dk = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = base.I32_trunc_sat_f64_u(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	dl = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(dl)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap == 58 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = *(*int32)(unsafe.Add(a, uint32(w+b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(w+b3)))
	if 1023 < uint32(b2+b4) {
		goto q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	e = *(*int32)(unsafe.Add(a, uint32(w+h)))
	c = *(*int32)(unsafe.Add(a, uint32(w+g)))
	o = e + c
	if ap != 195 {
		goto f
	}
	if bo != 195 {
		goto f
	}
	aD = o + 4
	if uint32(aD) < 8193 {
		goto r
	}
	aE = 195
	b5 = m.G0
	i = b5 - 32
	m.G0 = i
	p = aD
g:
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b6 != 0 {
		goto s
	}
	Fn2542(m)
	a = m.M
	goto g
h:
	m.G0 = b + 112
	return
e:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dO
	Fn2626(m, l0, b+16, b)
	a = m.M
	goto h
q:
	c6 = 0
	I = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	n = *(*int32)(unsafe.Add(a, _consts[22]))
	c7 = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(c7) <= uint32(n) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = n + I
	c8 = *(*int32)(unsafe.Add(a, _consts[24]))
	c9 = -2
	*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(n)>>4)))) = uint8(c9)
	if I == 0 {
		bk = n
		goto i
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, db+n, da, I)
	am = n
u:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(am+de)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	bl = 58
	bm = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	J = *(*int32)(unsafe.Add(a, _consts[22]))
	df = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(df) <= uint32(J) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = J + bm
	dg = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(J)>>4)))) = uint8(bl)
	an = J
w:
	bn = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = an + di
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn
	dj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(an)
	bZ = 58
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	dG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	Fn2626(m, b+80, b+48, b+32)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dK
	goto e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	goto h
f:
	aR = o << 1
	aS = aR + 4
	if uint32(aS) < 8193 {
		goto x
	}
	aT = 67
	cv = m.G0
	k = cv - 32
	m.G0 = k
	s = aS
j:
	cw = *(*int32)(unsafe.Add(a, _consts[7]))
	if cw != 0 {
		goto y
	}
	Fn2542(m)
	a = m.M
	goto j
c:
	cu = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = aM + r
	*(*int32)(unsafe.Add(a, uint32(aN))) = o
	if c == cu {
		goto z
	}
	aO = 4
	base.MemoryCopy(m, aN+aO, aM+g+aO, c)
z:
	if e == 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = 4
	base.MemoryCopy(m, aP+r+c+aQ, aP+h+aQ, e)
A:
	v = 195
	u = r
	goto a
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+11)>>3))+uint32(_consts[80]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[21]))))
	R = aH * 12
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[23])))
	if uint32(cg) <= uint32(y) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22]))) = y + aI
	ch = *(*int32)(unsafe.Add(a, _consts[24]))
	ci = 195
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(y)>>4)))) = uint8(ci)
	r = y
	goto c
C:
	r = aG
	goto c
D:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cd
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	dq = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dq) >> 20)
	ce = *(*int32)(unsafe.Add(a, _consts[83]))
	cf = Fn2512(m, ce, 33561962, i)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22]))) = x + aF
	cb = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(x)>>4)))) = uint8(aE)
	aG = x
	goto k
s:
	b7 = 0
	dm = *(*int64)(unsafe.Add(a, _consts[84]))
	dn = *(*int64)(unsafe.Add(a, _consts[85]))
	bp = dm + dn
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	do = *(*int64)(unsafe.Add(a, _consts[87]))
	if do < 51 {
		as = aq
		goto F
	}
	dp = *(*int64)(unsafe.Add(a, _consts[88]))
	bq = dp << 1
	br = 134217728
	if bq < br {
		goto G
	}
	ar = br
H:
	if aq < ar {
		goto I
	}
	bs = aq
J:
	as = bs
F:
	bt = 134217728
	bu = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bu) < uint64(bt) {
		goto K
	}
	K = 0
L:
	bv = 1048576
	if uint64(bv) < uint64(K) {
		goto M
	}
	bw = bv
N:
	if uint64(K) < uint64(as) {
		goto O
	}
	bx = as
P:
	if bp < bx {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, bp)
	a = m.M
Q:
	if uint32(p) < 8193 {
		goto R
	}
	b8 = Fn2562(m, p, aE)
	a = m.M
	aG = b8
	goto k
G:
	ar = bq
	goto H
I:
	bs = ar
	goto J
K:
	K = int64(uint64(bt-bu) >> 2)
	goto L
M:
	bw = K
	goto N
O:
	bx = bw
	goto P
R:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[80]))))
	b9 = Fn2560(m, P)
	a = m.M
	if b9 == 0 {
		goto D
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[21]))))
	Q = P * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
	if uint32(ca) <= uint32(x) {
		p = aF
		goto g
	}
	goto E
B:
	aJ = 195
	cj = m.G0
	j = cj - 32
	m.G0 = j
	q = aI
l:
	ck = *(*int32)(unsafe.Add(a, _consts[7]))
	if ck != 0 {
		goto S
	}
	Fn2542(m)
	a = m.M
	goto l
T:
	r = aL
	goto c
U:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cr
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	dv = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dv) >> 20)
	cs = *(*int32)(unsafe.Add(a, _consts[83]))
	ct = Fn2512(m, cs, 33561962, j)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22]))) = z + aK
	cp = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(z)>>4)))) = uint8(aJ)
	aL = z
	goto m
S:
	cl = 0
	dr = *(*int64)(unsafe.Add(a, _consts[84]))
	ds = *(*int64)(unsafe.Add(a, _consts[85]))
	by = dr + ds
	at = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	dt = *(*int64)(unsafe.Add(a, _consts[87]))
	if dt < 51 {
		av = at
		goto W
	}
	du = *(*int64)(unsafe.Add(a, _consts[88]))
	bz = du << 1
	bA = 134217728
	if bz < bA {
		goto X
	}
	au = bA
Y:
	if at < au {
		goto Z
	}
	bB = at
aa:
	av = bB
W:
	bC = 134217728
	bD = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bD) < uint64(bC) {
		goto ab
	}
	L = 0
ac:
	bE = 1048576
	if uint64(bE) < uint64(L) {
		goto ad
	}
	bF = bE
ae:
	if uint64(L) < uint64(av) {
		goto af
	}
	bG = av
ag:
	if by < bG {
		goto ah
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, by)
	a = m.M
ah:
	if uint32(q) < 8193 {
		goto ai
	}
	cm = Fn2562(m, q, aJ)
	a = m.M
	aL = cm
	goto m
X:
	au = bz
	goto Y
Z:
	bB = au
	goto aa
ab:
	L = int64(uint64(bC-bD) >> 2)
	goto ac
ad:
	bF = L
	goto ae
af:
	bG = bF
	goto ag
ai:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[80]))))
	cn = Fn2560(m, S)
	a = m.M
	if cn == 0 {
		goto U
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[21]))))
	T = S * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	co = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[23])))
	if uint32(co) <= uint32(z) {
		q = aK
		goto l
	}
	goto V
d:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = f + d
	*(*int32)(unsafe.Add(a, uint32(a1))) = o
	a2 = a1 + 4
	if ap != 195 {
		goto aj
	}
	if c == 0 {
		goto b
	}
	a3 = c & 3
	if uint32(c) < 4 {
		ac = 0
		goto ak
	}
	Z = d
	aa = g
	a4 = 0
al:
	D = f + Z
	E = 4
	F = f + aa
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cU)
	a5 = 6
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a5))) = uint16(cV)
	a6 = 8
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(F+a5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a6))) = uint16(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cX)
	ab = a4 + E
	if c&-4 != ab {
		Z = Z + a6
		aa = aa + E
		a4 = ab
		goto al
	}
	if a3 == 0 {
		goto b
	}
	ac = ab
ak:
	a7 = 4
	ad = ac + g + f + a7
	ae = d + ac<<1 + f + a7
	a8 = a3
am:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(cY)
	a9 = a8 + -1
	if a9 != 0 {
		ad = ad + 1
		ae = ae + 2
		a8 = a9
		goto am
	}
b:
	if bo != 195 {
		goto an
	}
	aC = 67
	if e == 0 {
		v = aC
		u = d
		goto a
	}
	bb = e & 3
	cZ = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e) < 4 {
		aj = cZ
		goto ao
	}
	af = 0
	ag = f + c<<1
ap:
	G = ag + d
	ah = 4
	H = bc + h + af
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(H+ah))))
	*(*uint16)(unsafe.Add(a, uint32(G+ah))) = uint16(c0)
	bd = 6
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	*(*uint16)(unsafe.Add(a, uint32(G+bd))) = uint16(c1)
	be = 8
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+bd))))
	*(*uint16)(unsafe.Add(a, uint32(G+be))) = uint16(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	*(*uint16)(unsafe.Add(a, uint32(G+10))) = uint16(c3)
	ai = af + ah
	if e&-4 != ai {
		af = ai
		ag = ag + be
		goto ap
	}
	if bb == 0 {
		v = aC
		u = d
		goto a
	}
	aj = ai
ao:
	bf = 1
	bg = 4
	ak = d + aj<<(uint(bf)%32) + c<<(uint(bf)%32) + f + bg
	al = aj + h + bc + bg
	bh = bb
aq:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(c4)
	bi = bh + -1
	if bi != 0 {
		ak = ak + 2
		al = al + 1
		bh = bi
		goto aq
	}
	v = aC
	u = d
	goto a
x:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR+11)>>3))+uint32(_consts[80]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[21]))))
	W = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	cG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[23])))
	if uint32(cG) <= uint32(B) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22]))) = B + aX
	cH = *(*int32)(unsafe.Add(a, _consts[24]))
	cI = 67
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(B)>>4)))) = uint8(cI)
	d = B
	goto d
as:
	d = aV
	goto d
at:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cD
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	dA = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dA) >> 20)
	cE = *(*int32)(unsafe.Add(a, _consts[83]))
	cF = Fn2512(m, cE, 33561962, k)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = k + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22]))) = A + aU
	cB = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(A)>>4)))) = uint8(aT)
	aV = A
	goto n
y:
	cx = 0
	dw = *(*int64)(unsafe.Add(a, _consts[84]))
	dx = *(*int64)(unsafe.Add(a, _consts[85]))
	bH = dw + dx
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	dy = *(*int64)(unsafe.Add(a, _consts[87]))
	if dy < 51 {
		ay = aw
		goto av
	}
	dz = *(*int64)(unsafe.Add(a, _consts[88]))
	bI = dz << 1
	bJ = 134217728
	if bI < bJ {
		goto aw
	}
	ax = bJ
ax:
	if aw < ax {
		goto ay
	}
	bK = aw
az:
	ay = bK
av:
	bL = 134217728
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bM) < uint64(bL) {
		goto aA
	}
	N = 0
aB:
	bN = 1048576
	if uint64(bN) < uint64(N) {
		goto aC
	}
	bO = bN
aD:
	if uint64(N) < uint64(ay) {
		goto aE
	}
	bP = ay
aF:
	if bH < bP {
		goto aG
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, bH)
	a = m.M
aG:
	if uint32(s) < 8193 {
		goto aH
	}
	cy = Fn2562(m, s, aT)
	a = m.M
	aV = cy
	goto n
aw:
	ax = bI
	goto ax
ay:
	bK = ax
	goto az
aA:
	N = int64(uint64(bL-bM) >> 2)
	goto aB
aC:
	bO = N
	goto aD
aE:
	bP = bO
	goto aF
aH:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[80]))))
	cz = Fn2560(m, U)
	a = m.M
	if cz == 0 {
		goto at
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[21]))))
	V = U * 12
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[23])))
	if uint32(cA) <= uint32(A) {
		s = aU
		goto j
	}
	goto au
ar:
	aY = 67
	cJ = m.G0
	l = cJ - 32
	m.G0 = l
	t = aX
o:
	cK = *(*int32)(unsafe.Add(a, _consts[7]))
	if cK != 0 {
		goto aI
	}
	Fn2542(m)
	a = m.M
	goto o
aJ:
	d = a0
	goto d
aK:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cR
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	dF = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dF) >> 20)
	cS = *(*int32)(unsafe.Add(a, _consts[83]))
	cT = Fn2512(m, cS, 33561962, l)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = l + 32
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22]))) = C + aZ
	cP = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(C)>>4)))) = uint8(aY)
	a0 = C
	goto p
aI:
	cL = 0
	dB = *(*int64)(unsafe.Add(a, _consts[84]))
	dC = *(*int64)(unsafe.Add(a, _consts[85]))
	bQ = dB + dC
	az = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	dD = *(*int64)(unsafe.Add(a, _consts[87]))
	if dD < 51 {
		aB = az
		goto aM
	}
	dE = *(*int64)(unsafe.Add(a, _consts[88]))
	bR = dE << 1
	bS = 134217728
	if bR < bS {
		goto aN
	}
	aA = bS
aO:
	if az < aA {
		goto aP
	}
	bT = az
aQ:
	aB = bT
aM:
	bU = 134217728
	bV = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	if uint64(bV) < uint64(bU) {
		goto aR
	}
	O = 0
aS:
	bW = 1048576
	if uint64(bW) < uint64(O) {
		goto aT
	}
	bX = bW
aU:
	if uint64(O) < uint64(aB) {
		goto aV
	}
	bY = aB
aW:
	if bQ < bY {
		goto aX
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn2561(m, bQ)
	a = m.M
aX:
	if uint32(t) < 8193 {
		goto aY
	}
	cM = Fn2562(m, t, aY)
	a = m.M
	a0 = cM
	goto p
aN:
	aA = bR
	goto aO
aP:
	bT = aA
	goto aQ
aR:
	O = int64(uint64(bU-bV) >> 2)
	goto aS
aT:
	bX = O
	goto aU
aV:
	bY = bX
	goto aW
aY:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[80]))))
	cN = Fn2560(m, X)
	a = m.M
	if cN == 0 {
		goto aK
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[21]))))
	Y = X * 12
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	if uint32(cO) <= uint32(C) {
		t = aZ
		goto o
	}
	goto aL
aj:
	ba = c << 1
	if ba == 0 {
		goto b
	}
	base.MemoryCopy(m, a2, f+g+4, ba)
	goto b
an:
	bj = e << 1
	if bj == 0 {
		goto aZ
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a2+c<<1, c5+h+4, bj)
aZ:
	v = 67
	u = d
	goto a
i:
	am = bk
	goto u
t:
	dc = Fn2540(m, I, c6)
	a = m.M
	bk = dc
	goto i
v:
	dh = Fn2540(m, bm, bl)
	a = m.M
	an = dh
	goto w
}
func Fn2690(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var bd, b, az, aA, aB, aC, aD, aE, l, J, aF, n, K, aG, o, d int32
	var aH, e, aI, aJ, aK int32
	var aL, p, j, k, aM, aN, q, aO, r, aP, aQ, aR, L, N, aS, be int64
	var O, P, Q, aT, aU, R, S, bf, bg, T, v, w, U, V, W, aV int64
	var aW, x, c, y, aX, z, X, A, Y, aY, B, C, aZ, Z, a0, D int64
	var aa, ab, E, a1, ac, F, ad, ae, a2, af, a3, ag, ah, a4, ai, aj int64
	var ak, al, G, am, an, H, f, g, h, i, a5, ao, ap, a6, aq, ar int64
	var a7, as, at, a8, au, av, bh, bi, bj, bk, bl, bm, bn, bo, s, I int64
	var aw, a9, ax, ba, ay, bb, bc, t, u int64
	bd = m.G0
	b = bd - 96
	m.G0 = b
	aL = 281474976710655
	p = l4 & aL
	j = (l4 ^ l2) & int64(-9223372036854775807-1)
	k = l2 & aL
	aM = int64(uint64(k) >> 32)
	aN = 48
	az = 32767
	aA = base.I32_wrap_i64(int64(uint64(l4)>>(uint(aN)%64))) & az
	aB = base.I32_wrap_i64(int64(uint64(l2)>>(uint(aN)%64))) & az
	if uint32(aB+-32767) < 4294934530 {
		goto l
	}
	if 4294934530 <= uint32(aA+-32767) {
		v = l1
		w = l3
		U = p
		V = k
		W = aM
		K = 0
		goto c
	}
l:
	q = l2 & 9223372036854775807
	aO = 9223090561878065152
	if q == aO {
		goto m
	}
	aC = base.B2i32(uint64(q) < uint64(aO))
n:
	if aC != 0 {
		goto o
	}
	t = l1
	u = l2 | 140737488355328
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	m.G0 = b + 96
	return
d:
	ba = int64(-9223372036854775807 - 1)
	if I == ba {
		goto p
	}
	aK = base.B2i32(uint64(ba) < uint64(I))
q:
	ay = aw + base.I64_extend_i32_u(aK)
	bb = base.I64_extend_i32_u(base.B2i32(ax|(I^int64(-9223372036854775807-1)) == 0)) & ay & 1
	bc = bb + ay
	t = bc
	u = a9 + base.I64_extend_i32_u(base.B2i32(uint64(ay) < uint64(aw))) + base.I64_extend_i32_u(base.B2i32(uint64(bc) < uint64(bb))) | j
	goto b
a:
	t = 0
	u = s
	goto b
c:
	aV = 15
	aW = w << (uint(aV) % 64)
	x = aW & 4294934528
	c = 32
	y = int64(uint64(v) >> (uint(c) % 64))
	aX = x * y
	z = int64(uint64(aW) >> (uint(c) % 64))
	X = 4294967295
	A = v & X
	Y = aX + z*A
	aY = Y << (uint(c) % 64)
	B = aY + x*A
	C = V & X
	aZ = C * x
	Z = aZ + z*y
	a0 = U << (uint(aV) % 64)
	D = (int64(uint64(w)>>49) | a0) & X
	aa = Z + D*A
	ab = aa + (int64(uint64(Y)>>(uint(c)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(aX)))<<(uint(c)%64))
	E = W | 65536
	a1 = E * x
	ac = a1 + C*z
	F = int64(uint64(a0)>>(uint(c)%64)) | 2147483648
	ad = ac + F*A
	ae = ad + D*y
	a2 = ab + ae<<(uint(c)%64)
	af = base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(aY))) + a2
	aG = aB + aA + K
	a3 = F * y
	ag = a3 + E*z
	ah = ag + D*C
	a4 = D * E
	ai = a4 + F*C
	aj = ah + ai<<(uint(c)%64)
	ak = aj + (base.I64_extend_i32_u(base.B2i32(uint64(Z) < uint64(aZ))) + base.I64_extend_i32_u(base.B2i32(uint64(aa) < uint64(Z))))
	al = ak + (int64(uint64(ae)>>(uint(c)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(a1)))+base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac)))+base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ad))))<<(uint(c)%64))
	G = al + (base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(aa))) + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(ab))))
	am = base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(a3))) + base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(ag))) + F*E + (base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(a4)))<<(uint(c)%64) | int64(uint64(ai)>>(uint(c)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(ah))) + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj))) + base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(ak))) + base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(al)))
	if am&281474976710656 == 0 {
		goto r
	}
	f = af
	g = G
	h = am
	o = aG + -16382
	i = B
s:
	if o <= 32766 {
		goto t
	}
	s = j | 9223090561878065152
	goto a
o:
	r = l4 & 9223372036854775807
	aP = 9223090561878065152
	if r == aP {
		goto u
	}
	aD = base.B2i32(uint64(r) < uint64(aP))
v:
	if aD != 0 {
		goto w
	}
	t = l3
	u = l4 | 140737488355328
	goto b
m:
	aC = base.B2i32(l1 == 0)
	goto n
w:
	if l1|(q^9223090561878065152) != 0 {
		goto x
	}
	if base.B2i32(l3|r == 0) == 0 {
		goto y
	}
	s = 9223231299366420480
	goto a
u:
	aD = base.B2i32(l3 == 0)
	goto v
z:
	T = 0
	if base.B2i32(l1|q == T) == 0 {
		goto A
	}
	t = T
	u = 9223231299366420480
	goto b
e:
	if 281474976710656 <= uint64(r) {
		v = O
		w = l3
		U = p
		V = P
		W = Q
		K = J
		goto c
	}
	aF = b + 64
	if p != 0 {
		goto B
	}
	aT = base.I64_clz(l3) + 64
C:
	n = (base.I32_wrap_i64(aT) + -15) & 255
	if n <= 63 {
		goto D
	}
	R = 0
	S = l3 << (uint(base.I64_extend_i32_u(n)) % 64)
f:
	*(*int64)(unsafe.Add(a, uint32(aF))) = R
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = S
	bf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	v = O
	w = bg
	U = bf
	V = P
	W = Q
	K = J - n + 1
	goto c
E:
	aE = b + 80
	if k != 0 {
		goto F
	}
	aQ = base.I64_clz(l1) + 64
G:
	l = (base.I32_wrap_i64(aQ) + -15) & 255
	if l <= 63 {
		goto H
	}
	L = 0
	N = l1 << (uint(base.I64_extend_i32_u(l)) % 64)
g:
	*(*int64)(unsafe.Add(a, uint32(aE))) = L
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	be = *(*int64)(unsafe.Add(a, uint32(b)+80))
	O = be
	P = aS
	Q = int64(uint64(aS) >> 32)
	J = 1 - l
	goto e
y:
	s = j | 9223090561878065152
	goto a
x:
	if l3|(r^9223090561878065152) == 0 {
		goto z
	}
	if l1|q == 0 {
		s = j
		goto a
	}
	if l3|r == 0 {
		s = j
		goto a
	}
	if uint64(q) < 281474976710656 {
		goto E
	}
	O = l1
	P = k
	Q = aM
	J = 0
	goto e
F:
	aQ = base.I64_clz(k)
	goto G
H:
	if l == 0 {
		L = l1
		N = k
		goto g
	}
	aR = base.I64_extend_i32_u(l)
	L = l1 << (uint(aR) % 64)
	N = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-l))%64)) | k<<(uint(aR)%64)
	goto g
B:
	aT = base.I64_clz(p)
	goto C
D:
	if n == 0 {
		R = l3
		S = p
		goto f
	}
	aU = base.I64_extend_i32_u(n)
	R = l3 << (uint(aU) % 64)
	S = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(0-n))%64)) | p<<(uint(aU)%64)
	goto f
A:
	t = T
	u = j | 9223090561878065152
	goto b
r:
	an = 63
	H = 1
	f = int64(uint64(B)>>(uint(an)%64)) | af<<(uint(H)%64)
	g = G<<(uint(H)%64) | int64(uint64(af)>>(uint(an)%64))
	h = am<<(uint(H)%64) | int64(uint64(G)>>(uint(an)%64))
	o = aG + -16383
	i = B << (uint(H) % 64)
	goto s
t:
	if !(o < 1) {
		I = f
		aw = g
		a9 = base.I64_extend_i32_u(o)<<48 | h&281474976710655
		ax = i
		goto d
	}
	d = 1 - o
	if 127 < uint32(d) {
		s = j
		goto a
	}
	aH = b + 48
	e = (o + -1) & 127
	if e <= 63 {
		goto I
	}
	ao = 0
	ap = g << (uint(base.I64_extend_i32_u(e)) % 64)
h:
	*(*int64)(unsafe.Add(a, uint32(aH))) = ao
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = ap
	aI = b + 16
	if d <= 63 {
		goto J
	}
	aq = int64(uint64(f) >> (uint(base.I64_extend_i32_u(d)) % 64))
	ar = 0
i:
	*(*int64)(unsafe.Add(a, uint32(aI))) = aq
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = ar
	aJ = b + 32
	if d <= 63 {
		goto K
	}
	as = int64(uint64(h) >> (uint(base.I64_extend_i32_u(d)) % 64))
	at = 0
j:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = as
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = at
	if e <= 63 {
		goto L
	}
	au = 0
	av = i << (uint(base.I64_extend_i32_u(e)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	bh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	I = bl | bm
	aw = bo
	a9 = bn
	ax = bh | bi | base.I64_extend_i32_u(base.B2i32(bj|bk != 0))
	goto d
I:
	if e == 0 {
		ao = g
		ap = h
		goto h
	}
	a5 = base.I64_extend_i32_u(e)
	ao = g << (uint(a5) % 64)
	ap = int64(uint64(g)>>(uint(base.I64_extend_i32_u(0-e))%64)) | h<<(uint(a5)%64)
	goto h
J:
	if d == 0 {
		aq = i
		ar = f
		goto i
	}
	a6 = base.I64_extend_i32_u(d)
	aq = f<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(i)>>(uint(a6)%64))
	ar = int64(uint64(f) >> (uint(a6) % 64))
	goto i
K:
	if d == 0 {
		as = g
		at = h
		goto j
	}
	a7 = base.I64_extend_i32_u(d)
	as = h<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(g)>>(uint(a7)%64))
	at = int64(uint64(h) >> (uint(a7) % 64))
	goto j
L:
	if e == 0 {
		au = i
		av = f
		goto k
	}
	a8 = base.I64_extend_i32_u(e)
	au = i << (uint(a8) % 64)
	av = int64(uint64(i)>>(uint(base.I64_extend_i32_u(0-e))%64)) | f<<(uint(a8)%64)
	goto k
p:
	aK = base.B2i32(ax != 0)
	goto q
}
