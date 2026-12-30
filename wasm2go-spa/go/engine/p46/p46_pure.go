package p46

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p45"
	"math"
	"unsafe"
)

func Fn47(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, W, b, c, h, X, i, o, Y, t, u, v, Z, aa, w, d int32
	var ab, j, p, ac, x, y, z, ad, ae, A, af, B, C, ag, ah, ai int32
	var aj, ak, al, k, am, D, E, an, ao, ap, aq int32
	var l, ar, as, at, au, q, F, G, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, H, I, J, K, f, g, aK, aL, L int64
	var aM, aN, N, n, O, P, Q, R, aO, aP, aQ, aR, aS, S int64
	var aT, aU, aV, aW, T, aX, e, U, r, V, aY float64
	s = 0
	l = 0
	W = m.G0
	b = W - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ar == 7 {
		goto e
	}
	h = s
f:
	if h == 0 {
		i = s
		goto g
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = X
g:
	if i == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[1])))
	if int32(uint32(o)>>16) != i {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	t = c + Y
	u = o & 65535
	v = u << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	aU = *(*float64)(unsafe.Add(a, uint32(t+v+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aU
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	if base.I32_wrap_i64(q) != 7 {
		goto i
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto j
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 0
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	w = 0
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if av == G {
		goto l
	}
	d = w
m:
	if d == 0 {
		j = w
		goto n
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = ab
n:
	if j == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[2])))
	if int32(uint32(p)>>16) != j {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	x = c + ac
	y = p & 65535
	z = y << 3
	*(*int64)(unsafe.Add(a, uint32(x+z+p&65528)+8)) = 0
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))) = uint8(ad)
	ae = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A == ae {
		goto b
	}
	if uint32(d) < uint32(A) {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(uint32(d) >> 5)
	C = af + B&134217472 + B&224
	aw = *(*int64)(unsafe.Add(a, uint32(C)))
	ax = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ax^-1) == 0 {
		goto b
	}
o:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(d)>>9)))) = uint8(ah)
b:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	Fn2612(m, b+384, b+208, 72688, 1306952)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	Fn2612(m, b+480, b+192, 69792, 1307024)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	J = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	Fn714(m, b+480, l1, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = c + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	T = *(*float64)(unsafe.Add(a, uint32(k)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = T
	if L == 1 {
		e = T
		goto p
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn1001(m, b+464, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = aX
p:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	if E&6 != 0 {
		goto s
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn91(m, b+432, l1, b+64, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
s:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	aY = *(*float64)(unsafe.Add(a, uint32(k)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aY
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn1685(m, b+480, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto t
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
u:
	m.G0 = b + 496
	return
e:
	h = base.I32_trunc_sat_f64_u(aT)
	goto f
c:
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	Fn1525(m, b+480, b+256, 105240, 1306808)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto h
	}
a:
	return
k:
	Fn2501(m, 42, 67560)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d = base.I32_trunc_sat_f64_u(aW)
	goto m
d:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	Fn1531(m, b+480, b+240, 105240, b+224, 1306880, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		D = 0
		goto v
	}
	U = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), U)), e)
	if base.F64_lt(r, float64(0)) != 0 {
		goto w
	}
	V = r
x:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
v:
	E = D
	goto r
w:
	V = base.F64_add(r, U)
	goto x
t:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto u
}
func Fn98(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, A, B, i, j, C, D, E, F, G, H, k, I, J, K, l int64
	var L, N, O, P, Q, R, e, S, T, U, V, W, X, n, Y, Z int64
	var aa, ab, o, ac, ad, ae, p, af, ag, ah, q int64
	var ai, b, aj, ak, r, h, al, am, an, s, f, ao, ap, aq, ar, as int32
	var at, t, u, au, av, aw, ax int32
	var v, w, ay, az, x, aA, aB, g, y, d, z, aC, aD float64
	_ = aq
	c = 0
	ai = m.G0
	b = ai - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	Fn2612(m, b+384, b+256, 87936, 1406240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	v = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = v
	if base.I32_wrap_i64(i) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	x = base.F64_convert_i32_u(l1)
	s = ak
g:
	f = s + l1
	aA = *(*float64)(unsafe.Add(a, uint32(f)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aA
	l = int64(*(*uint8)(unsafe.Add(a, uint32(f)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	L = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn2612(m, b+336, b+160, 69792, 1406456)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn2612(m, b+384, b+144, 68448, 1406528)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aB
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = *(*int64)(unsafe.Add(a, uint32(b)+376))
	aq = base.B2i32(e != 1)
	if e != 1 {
		goto f
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto f
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	ar = Fn2593(m, b+128, 97384, 3)
	a = m.M
	if ar == 0 {
		goto h
	}
	d = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = d
	z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if n != 1 {
		goto i
	}
	if e != 1 {
		goto b
	}
	if base.F64_ne(z, d) != 0 {
		goto b
	}
d:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 400
	return
a:
	return
j:
	Fn2501(m, 42, 67560)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = w
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	h = r + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+448)))
	ay = *(*float64)(unsafe.Add(a, uint32(h)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ay
	C = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	Fn2612(m, b+320, b+240, 87936, 1406312)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn1531(m, b+304, b+224, 69528, b+208, 1406384, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(h)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = az
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	Fn96(m, b+384, l1, b+192, b+176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = w
	s = r
	goto g
f:
	if e != 1 {
		d = g
		goto c
	}
	if base.F64_ne(g, float64(1)) != 0 {
		d = g
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	at = Fn2593(m, b+96, 109784, 13)
	a = m.M
	if at == 0 {
		d = g
		goto c
	}
	d = float64(0)
	goto c
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	as = Fn2593(m, b+112, 109520, 4)
	a = m.M
	if as != 0 {
		goto k
	}
	y = float64(0)
l:
	d = y
	goto c
k:
	y = float64(2)
	goto l
b:
	o = int64(*(*uint8)(unsafe.Add(a, uint32(f)+416)))
	aC = *(*float64)(unsafe.Add(a, uint32(f)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn96(m, b+384, l1, b+48, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = x
	p = int64(*(*uint8)(unsafe.Add(a, uint32(f)+432)))
	aD = *(*float64)(unsafe.Add(a, uint32(f)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn96(m, b+384, l1, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
i:
	t = base.I32_wrap_i64(e)
	u = base.I32_wrap_i64(n)
	if u&-129 != 67 {
		goto m
	}
	if t&-129 == 67 {
		goto n
	}
m:
	if u != t {
		goto b
	}
	if base.I32_trunc_sat_f64_u(z) != base.I32_trunc_sat_f64_u(d) {
		goto b
	}
	goto d
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	au = Fn2594(m, b+80, b+64)
	a = m.M
	if au != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, h, A, B, i, C, D, j, k, E, F, l, n, G, H, I int64
	var J, o, p, K, L, N, O, P, Q, R, S, T, U, d, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq int64
	var ar, b, as, c, at, q, au, r, s, av, aw, t, ax, u, ay, v int32
	var w, az, aA, aB, aC, aD, x, aE, aF, aG, aH, aI, aJ, aK, f, aL int32
	var aM, aN, aO, aP int32
	var aQ, g, aR, aS, aT, aU, aV, aW, aX, y, z float64
	e = 0
	ar = m.G0
	b = ar - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	c = as + l1
	aQ = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(c)+2712)) = aQ
	h = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2720)) = uint8(h)
	g = base.F64_convert_i32_u(l1)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto b
	}
	at = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q == at {
		goto b
	}
	if uint32(l1) < uint32(q) {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(uint32(l1) >> 5)
	s = au + r&134217472 + r&224
	A = *(*int64)(unsafe.Add(a, uint32(s)))
	B = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if A&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(B^-1) == 0 {
		goto b
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(l1)>>9)))) = uint8(aw)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = g
	aR = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+2728)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2736)) = uint8(i)
	t = base.I32_wrap_i64(i)
	if uint32(t) < 3 {
		goto h
	}
	ax = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u == ax {
		goto c
	}
	if uint32(l1) < uint32(u) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	v = int32(uint32(l1) >> 5)
	w = ay + v&134217472 + v&224
	C = *(*int64)(unsafe.Add(a, uint32(w)))
	D = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if C&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(D^-1) == 0 {
		goto c
	}
i:
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(l1)>>9)))) = uint8(aA)
c:
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	Fn1531(m, b+416, b+288, 87936, b+272, 1440440, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	Fn1531(m, b+352, b+256, 87960, b+240, 1440512, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	Fn1531(m, b+352, b+224, 88040, b+208, 1440584, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	aS = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aS
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_extend_i32_u(x) & 255
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE != 7 {
		goto j
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aT) == 0 {
		goto k
	}
j:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	Fn2612(m, b+384, b+192, 87936, 1440656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if aG != 7 {
		goto f
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aU) != 0 {
		goto f
	}
k:
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	aV = *(*float64)(unsafe.Add(a, uint32(c)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aV
l:
	if x&255 == 0 {
		goto m
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Fn1531(m, b+352, b+176, 67832, b+160, 1440728, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2800)) = uint8(aI)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn1689(m, l7, b+144, b+128, b+112, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2800)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+2792)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	aX = *(*float64)(unsafe.Add(a, uint32(c)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aX
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_extend_i32_u(f) & 255
	if 1 < uint32((f+-1)&255) {
		goto n
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+400))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto d
	}
e:
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn117(m, b+352, l1, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 432
	return
m:
	Fn2501(m, 42, 67560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2501(m, 42, 67560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if t == 0 {
		goto o
	}
	goto c
a:
	return
f:
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2784)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	aW = *(*float64)(unsafe.Add(a, uint32(c)+2776))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aW
	goto l
d:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn116(m, l7, l1, b+64, b+48, b+32, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
n:
	if f&255 == 0 {
		goto e
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	aL = Fn2487(m, b+80)
	a = m.M
	if aL == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, s, t, X, Y, Z, aa, u, e, ab, ac, c, v, k, ad int32
	var ae, af, w, ag, ah, ai, x, y, aj, ak, z, l, n, g, A, al int32
	var am, B, an, C, ao, D, E, F, ap, aq, ar, as, at, au, av, aw int32
	var ax, G, H, o, I, J, ay, p, az int32
	var f, h, aA, aB, K, aC, aD, aE, L, d, N, O, aF, aG, aH, aI int64
	var aJ, P, Q, aK, j, aL, aM, q, aN, aO, aP, aQ, R, S, aR, aS int64
	var aT, aU, aV, aW int64
	var i, T, aX, aY, aZ, r, a0, U, V, a1 float64
	_, _, _, _, _ = ai, ak, al, as, au
	W = m.G0
	b = W - 304
	m.G0 = b
	s = -1
	t = 0
n:
	if s == 1 {
		F = t
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = i
	if 1 < uint64(h+-1) {
		goto o
	}
	T = float64(0)
	if base.F64_gt(i, T)|base.F64_lt(i, T) != 1 {
		goto d
	}
	r = i
	j = h
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l1))) = r
	if base.I32_wrap_i64(j) != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 304
	return
r:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+160))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*float64)(unsafe.Add(a, uint32(l0))) = a1
	goto h
b:
	ax = int32(m.ExcTag)
	aV = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ax == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
f:
	if F != 0 {
		goto u
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	Fn2612(m, b+192, b+40, 95376, 1171160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = a0
	if 1 < uint64(q+-1) {
		goto v
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+272))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto e
	}
i:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = at + -1
	goto h
p:
	ai = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = x + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = y
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	if x < aj {
		C = y
		goto j
	}
	ak = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	if z <= l {
		A = l
		goto w
	}
	n = l
x:
	if n != 0 {
		goto y
	}
	g = 8
z:
	if g < z {
		n = g
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = g
	A = g
w:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	B = Fn906(m, am, A*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = B
	if B != 0 {
		goto A
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = Fn1360(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	Fn2612(m, b+256, b+120, 82056, 1061072)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch u {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 33:
		goto H
	case 67:
		goto k
	default:
	}
	if u == 195 {
		goto k
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665051914793123840
a:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	ag = Fn2593(m, b+88, 2584, 9)
	a = m.M
	if ag != 0 {
		goto q
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = 4680375258593624064
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn1510(m, b+224, b+72, -1925467671)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	r = aZ
	j = aK
	goto g
o:
	if h == 0 {
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	X = Fn2487(m, b+136)
	a = m.M
	if X != 0 {
		r = i
		j = h
		goto g
	}
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4642648265865560064
	goto a
H:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	e = b + 240
	ab = 0
	ac = m.G0
	c = ac - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b+104)))
	k = v + base.I32_trunc_sat_f64_u(aX)
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad == ab {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ae != 0 {
		goto J
	}
I:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
c:
	O = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	aF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF
	w = base.I32_wrap_i64(O)
	if w == 33 {
		goto K
	}
	if w != 6 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
l:
	m.G0 = c + 48
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679407688361181184
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665034322607079424
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4657900691166068736
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679406588849553408
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4658340495817179136
	goto a
J:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(v+af)))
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
		Fn2482(m, c+32, d)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto l
K:
	aG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aH
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aY = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aY))
	goto l
j:
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	D = ao + C*164 + -164
	E = b + 156
	if E == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	F = 0
	goto f
A:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	C = an
	goto j
y:
	g = n << 1
	goto z
M:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = av + -1
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	Fn2612(m, b+160, b+56, 88272, 1171304)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto r
e:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn2612(m, b+176, b+8, 88272, 1171232)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	goto i
v:
	if q == 0 {
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aq = Fn2487(m, b+24)
	a = m.M
	if aq != 0 {
		goto i
	}
	goto e
s:
	G = int32(aV)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 156
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if J == 0 {
		goto m
	}
	if I == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay == I {
		goto N
	}
	p = 0
O:
	if p != 0 {
		goto P
	}
	Fn20(m, o, H)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	s = p
	t = H
	goto n
m:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	p = J
	goto O
}
func Fn150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, k, l, n, J, K, o, L, N, p, O, q, P, Q, g, R int64
	var S, T, U, V, r, W, h, X, Y, s, Z, t, u, v, w, x int64
	var aa, ab, ac, ad, f, ae, af, ag, ah, y int64
	var ai, b, d, e, aj, z, ak, al, A, am, an, B, ao, ap, aq, i int32
	var ar, as, at, au, C, av, aw, ax, D, ay, az, E, aA, aB, aC, aD int32
	var aE int32
	var aF, aG, aH, aI, F, G, H, aJ, j, I, aK, aL float64
	c = 0
	ai = m.G0
	b = ai - 448
	m.G0 = b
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
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	z = d + aj
	aF = *(*float64)(unsafe.Add(a, uint32(z)+8))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aF
	if k == c {
		goto f
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Fn1531(m, b+432, b+224, 106960, b+208, 1330280, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	A = d + al
	aG = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aG
	o = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	Fn2612(m, b+432, b+192, 68920, 1330352)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if N != 1 {
		goto b
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(aH, float64(0)) != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	B = d + an
	aI = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aI
	p = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	O = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	Fn2612(m, b+384, b+176, 106888, 1330424)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(q+-1) {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+384))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto d
	}
c:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	C = d + au
	aJ = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aJ
	r = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn2612(m, b+432, b+96, 107016, 1330568)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+432))
	h = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = j
	if 1 < uint64(h+-1) {
		goto h
	}
	I = float64(0)
	if base.F64_gt(j, I)|base.F64_lt(j, I) == 1 {
		goto e
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
j:
	m.G0 = b + 448
	return
k:
	Fn2501(m, 42, 67560)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + aq
	H = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l1)
	g = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn2612(m, b+304, b+144, 106888, 1330496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	Fn144(m, b+368, as, b+128, b+112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
g:
	if q == 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	ap = Fn2487(m, b+160)
	a = m.M
	if ap == 0 {
		goto c
	}
	goto d
e:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	D = d + ax
	aK = *(*float64)(unsafe.Add(a, uint32(D)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aK
	s = int64(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	Fn2612(m, b+272, b+64, 107016, 1330640)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	E = d + az
	v = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	aL = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aL
	if v == 0 {
		goto k
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn1531(m, b+272, b+48, 107016, b+32, 1330712, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	Fn1693(m, b+272, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
h:
	if h == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	aw = Fn2487(m, b+80)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto e
i:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto j
}
func Fn171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, D, E, g, F, G, i, H, I, k, J, K, L, N, O, P int64
	var Q, R, o, S, T, U, p, e, q, r, V, W, X, Y, Z, s int64
	var t, aa, ab, ac int64
	var ad, b, ae, af, ag, ah, ai, aj, u, ak, al, am, v, f, w, an int32
	var ao, c, x, l, ap, aq, ar, y, as, at, au, n int32
	var h, z, j, A, B, av, C, aw, ax, ay, az float64
	d = 0
	ad = m.G0
	b = ad - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	Fn2612(m, b+320, b+160, 85032, 1346984)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+320))
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = h
	if 1 < uint64(g+-1) {
		goto k
	}
	z = float64(0)
	if base.F64_gt(h, z)|base.F64_lt(h, z) != 1 {
		goto d
	}
	j = h
	i = g
f:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = j
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn2612(m, b+288, b+128, 85048, 1347056)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	if 1 < uint64(k+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+288))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto e
	}
g:
	if i == 1 {
		C = j
		goto m
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn1001(m, b+208, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+208))
	C = av
m:
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if P == 1 {
		u = b + 320
		goto n
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	Fn1001(m, b+192, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = b + 192
n:
	aw = *(*float64)(unsafe.Add(a, uint32(u)))
	ak = Fn1360(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ak)
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn2612(m, b+256, b+64, 108080, 1070216)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch v {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 33:
		goto u
	case 67:
		goto h
	default:
	}
	if v == 195 {
		goto h
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665051914793123840
b:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	as = Fn2593(m, b+32, 2784, 6)
	a = m.M
	if as != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4607182418800017408
	n = b + 224
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	az = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_mul(base.F64_mul(C, aw), az), float64(0.25))
	m.G0 = b + 336
	return
a:
	return
d:
	j = float64(100)
	i = 1
	goto f
k:
	if g == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	af = Fn2487(m, b+144)
	a = m.M
	if af != 0 {
		j = h
		i = g
		goto f
	}
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4636737291354636288
	goto g
l:
	if k == 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	ah = Fn2487(m, b+112)
	a = m.M
	if ah != 0 {
		goto g
	}
	goto e
h:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4642648265865560064
	goto b
u:
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	f = b + 240
	w = 48
	an = 0
	ao = m.G0
	c = ao - w
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(b+w)))
	l = x + base.I32_trunc_sat_f64_u(ax)
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap == an {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aq != 0 {
		goto x
	}
w:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
c:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	y = base.I32_wrap_i64(r)
	if y == 33 {
		goto y
	}
	if y != 6 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
j:
	m.G0 = c + 48
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679407688361181184
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665034322607079424
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4657900691166068736
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679406588849553408
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4658340495817179136
	goto b
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int64)(unsafe.Add(a, uint32(x+ar)))
	if e == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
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
z:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto j
y:
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	ay = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ay))
	goto j
v:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = 4682163614256201728
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn1510(m, b+224, b+16, -42305111)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if aa == 1 {
		n = b + 224
		goto i
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn1001(m, b+208, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = b + 208
	goto i
}
func Fn193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, ak, b, y, o, z, A, B, p, h, al, am, an, ao, d, ap int32
	var C, aq, D, ar, as, E, F, at, au, G, q, r, g, H, av, aw int32
	var I, ax, J, ay, K, L, c, N, az, aA, aB, aC, O, aD, aE, s int32
	var P, aF, Q, R, t, i, aG, aH, aI, aJ, j, aK, aL, k, S, T int32
	var U, V, e, aM, W, aN, aO, aP, aQ, aR, aS, aT, aU, aV, X, aW int32
	var Y, aX, Z, aa, aY, aZ, a0, a1, a2, a3, a4, a5, ab, ac, u, ad int32
	var ae, a6, v, a7, a8 int32
	var f, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, af, bl, bm int64
	var bn, l, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, ah, n, by int64
	var bz, bA, bB, ai int64
	var bC, aj, bD, bE, w, bF, bG float64
	_, _, _, _, _ = as, au, av, aR, aT
	x = 0
	ak = m.G0
	b = ak - 464
	m.G0 = b
	y = -1
	o = x
	z = x
h:
	if y == 1 {
		c = o
		N = z
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	A = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[10]))))
	p = A * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	if uint32(al) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11]))) = h + B
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	an = 37
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(h)>>4)))) = uint8(an)
	d = h
j:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ap+d))) = 0
	C = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aq + d + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(C)
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ar+d)+4)) = 1
	as = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = E + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = F
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	if E < at {
		J = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = d
	au = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	if G <= q {
		H = q
		goto k
	}
	r = q
l:
	if r != 0 {
		goto m
	}
	g = 8
n:
	if g < G {
		r = g
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = g
	H = g
k:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	I = Fn906(m, aw, H*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = I
	if I != 0 {
		goto o
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 464
	return
e:
	goto p
a:
	a5 = int32(m.ExcTag)
	bB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a5 == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if N != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	Fn2612(m, b+440, b+160, 91648, 1149920)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	Fn2612(m, b+424, b+144, 4392, 1149992)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	Fn2612(m, b+376, b+128, 90864, 1150064)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	bf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+376))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	Fn2612(m, b+360, b+112, 87784, 1150136)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aj = float64(0)
	O = 7
	bi = *(*int64)(unsafe.Add(a, uint32(b)+368))
	if bi != 1 {
		s = O
		w = aj
		goto f
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+360))
	if base.F64_ne(bD, float64(1)) != 0 {
		s = O
		w = aj
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	Fn2612(m, b+344, b+96, 87856, 1150208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+344))
	s = aE
	w = bE
f:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	P = b + 392
	aF = 2
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[10]))))
	t = Q * 12
	i = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	if uint32(aG) <= uint32(i) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11]))) = i + R
	aH = *(*int32)(unsafe.Add(a, _consts[13]))
	aI = 7
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(i)>>4)))) = uint8(aI)
	j = i
u:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(j)
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aL + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	S = j + 16
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto v
	}
	U = T
w:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+392))
	e = V + base.I32_trunc_sat_f64_u(bF)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bC
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aM)
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[15])))
	if W != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	aN = Fn2581(m, 91696)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	bl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn1456(m, b+312, b+80, 1060208, b+64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
y:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	bo = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	bq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn1689(m, b+280, b+48, b+32, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aS + -1
	goto e
i:
	ao = Fn2503(m, B, 37)
	a = m.M
	d = ao
	goto j
d:
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	K = ay + J*164 + -164
	L = b + 244
	if L == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	c = d
	N = 0
	goto c
o:
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	J = ax
	goto d
m:
	g = r << 1
	goto n
z:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aU + -1
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aV + c
	bG = *(*float64)(unsafe.Add(a, _consts[16]))
	*(*float64)(unsafe.Add(a, uint32(X)+8)) = bG
	ag = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	aW = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	if Y == aW {
		goto b
	}
	if uint32(c) < uint32(Y) {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = int32(uint32(c) >> 5)
	aa = aX + Z&134217472 + Z&224
	bu = *(*int64)(unsafe.Add(a, uint32(aa)))
	bv = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bv^-1) == 0 {
		goto b
	}
A:
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(c)>>9)))) = uint8(aZ)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	bw = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	Fn2612(m, b+440, b+224, 70976, 1150280)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	a2 = Fn2579(m, a1+508, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ah = 6
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+408)) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c
	by = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	bA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn1682(m, b+248, b+208, b+192, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
t:
	aJ = Fn2503(m, R, 7)
	a = m.M
	j = aJ
	goto u
v:
	U = S
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(W)
	goto y
q:
	ab = int32(bB)
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	u = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = b + 244
	ae = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ae == 0 {
		goto g
	}
	if ad == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a6 == ad {
		goto B
	}
	v = 0
C:
	if v != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+460))
		y = v
		o = a7
		z = ac
		goto h
	}
	Fn20(m, u, ac)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	v = ae
	goto C
}
func Fn197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, y, z, A, B, C, D, E, F, G, H, I, n, J, K, o int64
	var p, L, N, O, P, Q, R, d, S, i, q, T, U, j, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, r int64
	var ap, b, aq, ar, as, at, au, k, s, g, h, av, aw, ax, ay, az int32
	var aA, t, e, aB, aC, aD, u, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, c, v, w, aO, x, aP, l float64
	_ = av
	f = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	Fn2612(m, b+352, b+256, 87784, 1195064)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if A != 1 {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aJ, float64(5)) != 0 {
		goto e
	}
j:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	Fn2612(m, b+352, b+240, 87784, 1195136)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if D != 1 {
		goto k
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(27)) != 0 {
		goto e
	}
k:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	Fn2612(m, b+352, b+224, 87784, 1195208)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if G != 1 {
		goto b
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_ne(aL, float64(6)) != 0 {
		goto b
	}
e:
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn2612(m, b+352, b+208, 87824, 1195280)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if au != 7 {
		goto b
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		goto b
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = base.I32_trunc_sat_f64_u(aN)
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if n != 7 {
		goto l
	}
	if k == 0 {
		goto b
	}
l:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	g = s + k
	h = base.I32_wrap_i64(n)
	av = base.B2i32(h != 72)
	c = float64(0)
m:
	if h != 72 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	w = base.F64_convert_i32_u(aw)
o:
	if base.F64_lt(c, w) != 0 {
		goto f
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 368
	return
a:
	return
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn2612(m, b+320, b+144, 87856, 1196432)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	if h != 72 {
		goto p
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	e = base.I32_trunc_sat_f64_u(c)
q:
	if 2147483646 < uint32(e) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aB) <= uint32(e) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aC) <= uint32(e) {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(s+aD+e<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto r
	}
	j = 1
	l = base.F64_reinterpret_i64(d)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = l
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn818(m, b+352, l1, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto m
s:
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	ay = Fn2606(m, b+176, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != -1 {
		goto b
	}
	goto f
n:
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn1690(m, b+352, b+192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+352))
	o = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = v
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	if o != p {
		goto s
	}
	w = v
	goto o
p:
	if h&-129 != 67 {
		goto t
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn1086(m, b+352, b+96, b+80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	goto d
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto u
	}
	t = 0
v:
	e = t
	goto q
u:
	t = -1
	goto v
h:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn1683(m, b+288, b+64, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(k)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn1583(m, b+352, b+32, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = U
	l = aP
	goto i
r:
	if d&4398046511104 == 0 {
		goto w
	}
	u = b + 352
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = S
	x = aO
x:
	if base.I32_wrap_i64(i) != 0 {
		j = i
		l = x
		goto i
	}
	goto c
w:
	i = int64(uint64(d)>>43) & 255
	x = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto x
t:
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn1683(m, b+352, b+128, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	goto d
}
func Fn252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, Q, b, i, g, R, n, s, t, o, j, S, T, U, V, h int32
	var W, u, k, v, w, X, x, Y, y, z, Z, aa, A, l, ab, ac int32
	var ad, ae, af, ag, ah, B, e, ai, aj, ak, C, al, am, an, ao, ap int32
	var aq int32
	var d, ar, as, at, au, D, E, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, F, f, aN, p, G, aO, aP int64
	var q, aQ, aR, aS, aT, H, I, J, K, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2 int64
	var L, c, N, a3, O, a4, r, a5 float64
	P = 0
	d = 0
	Q = m.G0
	b = Q - 400
	m.G0 = b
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	g = i + l1
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))))
	L = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_extend_i32_u(n)
	s = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[10]))))
	o = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	S = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	if uint32(S) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11]))) = j + t
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = 72
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(j)>>4)))) = uint8(U)
	h = j
k:
	W = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	k = u + h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	v = h + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	base.MemoryFill(m, u+v, int32(0), int32(32))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(i+h))) = w
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = base.F64_convert_i32_u(h)
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = uint8(X)
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if x == w {
		goto d
	}
	if uint32(l1) < uint32(x) {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	y = int32(uint32(l1) >> 5)
	z = Y + y&134217472 + y&224
	ar = *(*int64)(unsafe.Add(a, uint32(z)))
	as = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(as^-1) == 0 {
		goto d
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(l1)>>9)))) = uint8(aa)
d:
	A = base.I32_trunc_sat_f64_u(L)
	l = i + A
	c = float64(0)
m:
	if n == 72 {
		goto n
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn1690(m, b+384, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+384))
	D = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = N
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	if D != E {
		goto o
	}
	if base.F64_lt(c, N) != 0 {
		goto e
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto p
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
q:
	m.G0 = b + 400
	return
j:
	V = Fn2503(m, t, 72)
	a = m.M
	h = V
	goto k
b:
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn2612(m, b+320, b+80, 91984, 1153232)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn2612(m, b+384, b+64, 92096, 1153304)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a5
	aV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn2612(m, b+272, b+48, 92000, 1153376)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn1682(m, b+384, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto m
r:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	e = base.I32_trunc_sat_f64_u(c)
s:
	if 2147483646 < uint32(e) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ai) <= uint32(e) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aj) <= uint32(e) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+ak+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	r = base.F64_reinterpret_i64(f)
	q = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = r
	goto b
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(c, base.F64_convert_i32_u(ag)) != 0 {
		goto r
	}
	goto f
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = c
	if n&127 != 67 {
		goto u
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn1086(m, b+384, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	goto b
o:
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	ac = Fn2606(m, b+224, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != -1 {
		goto f
	}
	goto e
u:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	Fn1683(m, b+384, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	goto b
p:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto q
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto v
	}
	B = 0
w:
	e = B
	goto s
v:
	B = -1
	goto w
h:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	Fn1683(m, b+304, b+128, b+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(A)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn1583(m, b+384, b+96, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	r = a4
	q = aP
	goto i
t:
	if f&4398046511104 == 0 {
		goto x
	}
	C = b + 384
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	O = a3
	p = aN
y:
	if base.I32_wrap_i64(p) != 0 {
		r = O
		q = p
		goto i
	}
	goto c
x:
	O = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto y
}
func Fn404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var z, A, a, e, d, B, C, f, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, g, T, U int32
	var c, h, V, W, X, i, Y, Z, j, aa, ab, ac, ad, ae, k, af int64
	var ag, ah, l, ai, aj, ak, al, n, am, an, ao, ap, aq, ar, as, o int64
	var at, au, av, p, q, aw, ax, ay, r, az, aA, s, aB, aC, t int64
	var u, aD, v, aE, aF, aG, aH, w, aI, aJ, x, aK, y float64
	z = 0
	c = 0
	A = m.G0
	a = A - 400
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	u = *(*float64)(unsafe.Add(b, uint32(d)+56))
	h = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = u
	if h != 72 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(u))))
	f = z
	v = base.F64_convert_i32_u(B)
i:
	if f != 0 {
		goto c
	}
	if base.F64_ne(v, float64(0)) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 0
j:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aE = *(*float64)(unsafe.Add(b, uint32(l2)))
k:
	E = *(*int32)(unsafe.Add(b, uint32(a)+360))
	if E != 7 {
		goto l
	}
	aF = *(*float64)(unsafe.Add(b, uint32(a)+352))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto b
	}
l:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ae
	Fn2612(m, a+384, a+208, 71024, 1090952)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(a)+392))
	if G != 7 {
		goto d
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		goto d
	}
	aH = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = aH
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	af = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = af
	Fn403(m, a+384, a, a+48)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
m:
	x = *(*float64)(unsafe.Add(b, uint32(d)+56))
	p = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = x
	if p != 72 {
		goto n
	}
	R = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(x))))
	g = 0
	y = base.F64_convert_i32_u(R)
o:
	if g != 0 {
		goto e
	}
	if base.F64_ne(y, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 0
f:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aC
	goto k
h:
	V = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = W
	Fn1690(m, a+384, a+256)
	b = m.M
	C = m.ExcPending
	if C == 0 {
		X = *(*int64)(unsafe.Add(b, uint32(a)+392))
		aD = *(*float64)(unsafe.Add(b, uint32(a)+384))
		f = base.B2i32(X != 1)
		v = aD
		goto i
	}
a:
	return
c:
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = i
	Y = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = Z
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	Fn1683(m, a+272, a+240, a+224)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
b:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(l0))) = t
	m.G0 = a + 400
	return
p:
	Fn2501(m, 42, 67560)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto p
d:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ah
	Fn2612(m, a+384, a+192, 71064, 1091312)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+384))
	l = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = w
	if l != 1 {
		goto g
	}
	if ac != 1 {
		goto g
	}
	if base.F64_le(w, aE) == 0 {
		goto b
	}
r:
	aI = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(l1)
	n = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	am = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = am
	Fn403(m, a+384, a, a+144)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ao
	N = *(*int32)(unsafe.Add(b, uint32(a)+360))
	Fn2612(m, a+304, a+128, 71080, 1091384)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = as
	Fn1531(m, a+384, a+112, 71040, a+96, 1091456, 1)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = aJ
	o = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	at = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = av
	Fn401(m, a+384, a, a+80, a+64)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
g:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = al
	J = Fn2606(m, a+176, a+160)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < J {
		goto b
	}
	goto r
n:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ax
	Fn1690(m, a+384, a+32)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+392))
	aK = *(*float64)(unsafe.Add(b, uint32(a)+384))
	g = base.B2i32(ay != 1)
	y = aK
	goto o
e:
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = r
	az = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aA
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = s
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = r
	Fn1683(m, a+272, a+16, a)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, t, u, v, w, af, x, y, ag, z, A, B, j, ah int32
	var C, D, ai, E, F, aj, G, H, I, ak, J, K, L int32
	var k, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC int64
	var e, N, l, O, aD, aE, c, P, n, Q, R, h, S, o, T, aF float64
	var aG, d, U, p, V, W, i, X, q, Y, f, Z, r, aa, g, ab float64
	var s, ac float64
	ad = m.G0
	b = ad - 144
	m.G0 = b
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if k == 1 {
		t = l1
		goto c
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	Fn1001(m, b+128, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	t = b + 128
c:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
e:
	w = v & 42
	if w == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
a:
	m.G0 = b + 144
	return
b:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto g
	}
	N = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), N)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto h
	}
	O = l
i:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
g:
	v = u
	goto e
h:
	O = base.F64_add(l, N)
	goto i
f:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an != 1 {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aD
k:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
m:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn1001(m, b+112, b+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+112))
	h = base.F64_neg(R)
	if base.F64_lt(base.F64_abs(R), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
o:
	B = A & y
	if base.I32_popcnt(B) != 1 {
		goto p
	}
	j = base.I32_ctz(B)
	switch j {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	default:
	}
	if uint32(j+-8) < 10 {
		goto y
	}
	if uint32(j+-18) < 4 {
		goto z
	}
	switch j + -22 {
	case 0, 1, 2, 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	default:
	}
p:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto a
j:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn1001(m, b+128, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = aE
	goto k
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		x = 0
		goto G
	}
	P = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), P)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto H
	}
	Q = n
I:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
G:
	y = x
	goto m
H:
	Q = base.F64_add(n, P)
	goto I
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto J
	}
	S = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), S)), h)
	if base.F64_lt(o, float64(0)) != 0 {
		goto K
	}
	T = o
L:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
J:
	A = z
	goto o
K:
	T = base.F64_add(o, S)
	goto L
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4737786807993761792
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4733283208366391296
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4728779608739020800
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4724276009111650304
	goto a
A:
	if k == 1 {
		J = l1
		goto M
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn1001(m, b+128, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	J = b + 128
M:
	g = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(L & 62914560)
	goto a
z:
	if k == 1 {
		G = l1
		goto P
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn1001(m, b+128, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	G = b + 128
P:
	f = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(I & 3932160)
	goto a
y:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as != 1 {
		goto S
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = aF
T:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
V:
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1001(m, b+112, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+112))
	i = base.F64_neg(W)
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(F & D)
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4638707616191610880
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4634204016564240384
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4629700416936869888
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4625196817309499392
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4616189618054758400
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
S:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn1001(m, b+128, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = aG
	goto T
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		C = 0
		goto Y
	}
	U = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), U)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto Z
	}
	V = p
aa:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
Y:
	D = C
	goto V
Z:
	V = base.F64_add(p, U)
	goto aa
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		E = 0
		goto ab
	}
	X = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), X)), i)
	if base.F64_lt(q, float64(0)) != 0 {
		goto ac
	}
	Y = q
ad:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
ab:
	F = E
	goto X
ac:
	Y = base.F64_add(q, X)
	goto ad
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		H = 0
		goto ae
	}
	Z = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Z)), f)
	if base.F64_lt(r, float64(0)) != 0 {
		goto af
	}
	aa = r
ag:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
ae:
	I = H
	goto R
af:
	aa = base.F64_add(r, Z)
	goto ag
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		K = 0
		goto ah
	}
	ab = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ab)), g)
	if base.F64_lt(s, float64(0)) != 0 {
		goto ai
	}
	ac = s
aj:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
ah:
	L = K
	goto O
ai:
	ac = base.F64_add(s, ab)
	goto aj
}
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, n, o, W, X, Y, Z, aa, p, ab, ac, q, ad, ae, af, ag int64
	var ah, h, r, s, t, ai, aj, u, ak, al, am, an, ao, v, ap, aq int64
	var ar, as, at, au, av, w, x, aw, ax, ay, az, y int64
	var aA, b, aB, aC, aD, z, A, B, aE, C, D, E, aF, aG, F, aH int32
	var aI, G, H, I, aJ, J, K, L, aK, aL, aM, aN, aO int32
	var d, N, i, O, e, P, j, Q, aP, R, f, S, k, T, g, U float64
	var l, V float64
	c = 0
	aA = m.G0
	b = aA - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto c
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	o = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	Fn1139(m, b+400, b+256, b+240, -1595575382)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if Y == 1 {
		z = b + 400
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	Fn1001(m, b+336, b+224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = b + 336
d:
	d = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if p == 1 {
		C = l3
		goto g
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	Fn1001(m, b+320, b+208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	C = b + 320
g:
	e = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
i:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(E | B)
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	Fn1531(m, b+432, b+192, 88040, b+176, 1417976, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn2612(m, b+336, b+160, 87824, 1418048)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	r = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	s = h & 4294967295
	if s != 7 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	aP = *(*float64)(unsafe.Add(a, uint32(b)+416))
	F = base.I32_trunc_sat_f64_u(aP)
	if F != 0 {
		goto k
	}
	R = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = R
	if F != 0 {
		goto b
	}
m:
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	Fn2612(m, b+336, b+48, 4488, 1418192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn448(m, b+336, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 448
	return
n:
	Fn2501(m, 42, 67560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 67560)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		A = 0
		goto o
	}
	N = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), N)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto p
	}
	O = i
q:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
o:
	B = A
	goto f
p:
	O = base.F64_add(i, N)
	goto q
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		D = 0
		goto r
	}
	P = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), P)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto s
	}
	Q = j
t:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
r:
	E = D
	goto i
s:
	Q = base.F64_add(j, P)
	goto t
b:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	u = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1139(m, b+384, b+144, b+128, -1595575382)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if ak == 1 {
		G = b + 384
		goto u
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn1001(m, b+320, b+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	G = b + 320
u:
	f = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
w:
	if p == 1 {
		J = l3
		goto x
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn1001(m, b+272, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	J = b + 272
x:
	g = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
z:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(L | I)
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	Fn1531(m, b+336, b+80, 88040, b+64, 1418120, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	goto m
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	if s == 0 {
		goto n
	}
	goto b
k:
	R = float64(1)
	goto l
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		H = 0
		goto A
	}
	S = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), S)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto B
	}
	T = k
C:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
A:
	I = H
	goto w
B:
	T = base.F64_add(k, S)
	goto C
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		K = 0
		goto D
	}
	U = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto E
	}
	V = l
F:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
D:
	L = K
	goto z
E:
	V = base.F64_add(l, U)
	goto F
}
func Fn484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, ap, b, I, J, s, t, u, p, aq, k, e, ar, c, K, L int32
	var as, q, at, f, v, w, x, au, N, av, O, P, aw, ax, ay, Q int32
	var R, az, aA, S, y, z, l, T, aB, aC, U, aD, V, aE, W, X int32
	var Y, d, g, h, aF, aG, aH, aI, Z, aJ, aa, aK, ab, ac, aL, aM int32
	var aN, aO, aP, A, B, C, aQ, ad, ae, D, af, ag, aR, E, aS, aT int32
	var aU, aV int32
	var F, n, aW, aX, aY, aZ, G, a0, i, a1, a2 float64
	var ah, j, H, ai, a3, a4, aj, a5, a6, a7, a8, a9, ak, ba, bb, r int64
	var bc, bd, be, bf, al, am, bg, bh, bi, bj, an, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, ao, bt, bu int64
	_, _, _, _ = aq, aA, aB, aH
	o = 0
	ap = m.G0
	b = ap - 240
	m.G0 = b
	I = -1
	J = o
	s = o
	t = o
	F = float64(0)
	u = o
l:
	if I == 1 {
		Y = J
		d = s
		g = t
		i = F
		h = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if j != 1 {
		goto m
	}
	if base.F64_eq(n, float64(1)) != 0 {
		goto a
	}
	if base.F64_eq(n, float64(2)) != 0 {
		goto a
	}
	if base.F64_eq(n, float64(3)) != 0 {
		goto a
	}
	if base.F64_ne(n, float64(4)) != 0 {
		goto c
	}
a:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	f = at + l1
	G = *(*float64)(unsafe.Add(a, uint32(f)+280))
	a0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+280)) = a0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+288)))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+288)) = uint8(ak)
	w = f + 288
	x = f + 280
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	au = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if N == au {
		goto d
	}
	if uint32(l1) < uint32(N) {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	O = int32(uint32(l1) >> 5)
	P = av + O&134217472 + O&224
	ba = *(*int64)(unsafe.Add(a, uint32(P)))
	bb = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if ba&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bb^-1) == 0 {
		goto d
	}
n:
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(l1)>>9)))) = uint8(ax)
d:
	ay = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = Q + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = R
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ay
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	if Q < az {
		V = R
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	aA = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	if S <= y {
		T = y
		goto o
	}
	z = y
p:
	if z != 0 {
		goto q
	}
	l = 8
r:
	if l < S {
		z = l
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = l
	T = l
o:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	U = Fn906(m, aC, T*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[8])) = U
	if U != 0 {
		goto s
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 240
	return
t:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto b
u:
	if an == 0 {
		goto v
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto b
i:
	aQ = int32(m.ExcTag)
	bq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aQ == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
g:
	if Y != 0 {
		goto y
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn1693(m, b+160, b+72, b+56)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto i
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 2
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = aG
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, _consts[6])) = Z + -1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d)
	if uint32(d&255) < 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	aJ = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if aa == aJ {
		goto e
	}
	if uint32(l1) < uint32(aa) {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = int32(uint32(l1) >> 5)
	ac = aK + ab&134217472 + ab&224
	bg = *(*int64)(unsafe.Add(a, uint32(ac)))
	bh = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if bg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bh^-1) == 0 {
		goto e
	}
A:
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(l1)>>9)))) = uint8(aM)
e:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aN != 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	bi = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn2499(m, b+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	ai = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	k = b + 104
	e = b + 88
	ar = m.G0
	c = ar - 32
	m.G0 = c
	aj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if aj != H {
		goto C
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aW = *(*float64)(unsafe.Add(a, uint32(k)))
	aX = *(*float64)(unsafe.Add(a, uint32(e)))
	q = base.B2i32(a5 == 1) & base.F64_eq(aW, aX)
f:
	m.G0 = c + 32
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4613937818241073152
	goto a
m:
	p = base.I32_trunc_sat_f64_u(n)
	aq = base.B2i32(base.I32_wrap_i64(j) != 1)
	if base.I32_wrap_i64(j) != 1 {
		goto D
	}
	if p == 1 {
		goto a
	}
D:
	if base.I32_wrap_i64(j) != 1 {
		goto E
	}
	if p == 2 {
		goto a
	}
E:
	if base.I32_wrap_i64(j) != 1 {
		goto F
	}
	if p == 3 {
		goto a
	}
F:
	if base.I32_wrap_i64(j) != 1 {
		goto c
	}
	if p == 4 {
		goto a
	}
	goto c
C:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = base.I32_wrap_i64(aj)
	if L&-129 != 67 {
		goto G
	}
	if K&-129 == 67 {
		a6 = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = a6
		a7 = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7
		a8 = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c))) = a8
		a9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
		as = Fn2594(m, c+16, c)
		a = m.M
		q = as
		goto f
	}
G:
	if L != K {
		q = 0
		goto f
	}
	aY = *(*float64)(unsafe.Add(a, uint32(k)))
	aZ = *(*float64)(unsafe.Add(a, uint32(e)))
	q = base.B2i32(base.I32_trunc_sat_f64_u(aY) == base.I32_trunc_sat_f64_u(aZ))
	goto f
h:
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	W = aE + V*164 + -164
	X = b + 124
	if X == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = 0
	d = v
	g = w
	i = G
	h = x
	goto g
s:
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	V = aD
	goto h
q:
	l = z << 1
	goto r
H:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	al = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 1
	Z = aI
	goto z
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aP != 2 {
		goto u
	}
	if an == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+219)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	bk = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	A = b + 40
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B < 6 {
		goto j
	}
	if B&2147483519 == 67 {
		goto j
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a1) != 0) != 0 {
		C = A
		goto I
	}
j:
	C = b + 24
I:
	bo = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
w:
	ad = int32(bq)
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = b + 124
	ag = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ag == 0 {
		goto k
	}
	if af == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == af {
		goto J
	}
	E = 0
K:
	if E != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+236))
		a2 = *(*float64)(unsafe.Add(a, uint32(b)+224))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+220))
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+219)))
		I = E
		J = ae
		s = aU
		t = aT
		F = a2
		u = aS
		goto l
	}
	Fn20(m, D, ae)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	E = ag
	goto K
v:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, f, p, k, J, K, q, r, s, l, g, L, N, O, P int32
	var d, Q, t, h, u, R, S, T, U, V, W, v, w, x, X, Y int32
	var Z, aa, ab, i, ac, j, y, ad, ae, af, ag, ah, ai int32
	var c, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, z, A, av int64
	var aw, ax, ay, az, B, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, C, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var D int64
	var n, E, F, e, G, o, H float64
	I = m.G0
	b = I - 512
	m.G0 = b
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	p = f + l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	n = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto f
	}
	E = float64(0)
	if base.F64_gt(n, E)|base.F64_lt(n, E) == 1 {
		goto c
	}
b:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 512
	return
g:
	Fn2501(m, 42, 67560)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 67560)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	Fn2612(m, b+480, b+304, 87792, 1112768)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	q = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if q == 72 {
		goto i
	}
	if q != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(F) != 0 {
		goto d
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao
	r = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[10]))))
	l = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	if uint32(L) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = g + s
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = 72
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(g)>>4)))) = uint8(O)
	d = g
k:
	Q = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	h = t + d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	u = d + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, t+u, int32(0), int32(32))
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn2575(m, d, 0, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(d)
	S = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if S == 0 {
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	Fn1531(m, b+432, b+160, 87792, b+144, 1112840, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto g
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	A = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn1139(m, b+400, b+128, b+112, -1554927784)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if ax == 1 {
		v = b + 400
		goto l
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn1001(m, b+496, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = b + 496
l:
	e = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
n:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_s(x | 16)
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn1531(m, b+416, b+80, 32800, b+64, 1112912, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	if k&255 == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	J = Fn2487(m, b+320)
	a = m.M
	if J == 0 {
		goto b
	}
	goto c
a:
	return
d:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	Fn2612(m, b+384, b+48, 68512, 1468376)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn1682(m, b+464, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
i:
	Y = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(F))+12))
	if Y == 0 {
		goto o
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	Fn2612(m, b+416, b+288, 68512, 1112984)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn1682(m, b+448, b+272, b+256, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	goto b
j:
	P = Fn2503(m, s, 72)
	a = m.M
	d = P
	goto k
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto p
	}
	G = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), G)), e)
	if base.F64_lt(o, float64(0)) != 0 {
		goto q
	}
	H = o
r:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
p:
	x = w
	goto n
q:
	H = base.F64_add(o, G)
	goto r
o:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	i = Fn2481(m, ab, 72)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = f + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn2575(m, i, y, b+224)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(i)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	Fn1136(m, b+448, b+208, b+192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, E, F, G, H, I, J, K, n, L, j, c, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, o, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, g, an, ao, p int64
	var ap, b, aq, ar, q, r, s, as, at, au, h, av, aw, ax, ay, az int32
	var t, aA, aB, aC, u, v, w, aD, aE, aF, aG, aH, aI, aJ int32
	var e, x, k, y, z, aK, f, A, l, B, i, C, D float64
	_, _ = at, aw
	d = 0
	ap = m.G0
	b = ap - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	Fn2612(m, b+368, b+240, 88008, 1216376)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if G == 1 {
		q = b + 368
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	Fn1001(m, b+352, b+224)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = b + 352
d:
	e = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
f:
	if s&1024 == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn2612(m, b+352, b+208, 87840, 1216448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+352))
	n = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l5))) = z
	if base.I32_wrap_i64(n) != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto b
	}
g:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	h = au + l2
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	av = *(*int32)(unsafe.Add(a, _consts[20]))
	aw = Fn2579(m, av+608, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = L
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn539(m, b+256, b+192, l2, b+176, b+160, b+144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn2612(m, b+256, b+128, 87784, 1216520)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+256))
	t = base.B2i32(T == 1) & base.F64_eq(aK, float64(5))
	if t == 1 {
		goto h
	}
	i = base.F64_convert_i32_u(t)
	o = 2
i:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = i
	C = float64(0)
	if base.F64_gt(i, C)|base.F64_lt(i, C) != 1 {
		goto j
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn2612(m, b+320, b+64, 87856, 1216664)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+3920)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(h)+3912)) = 4607182418800017408
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn2612(m, b+304, b+48, 89544, 1216736)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn1693(m, b+256, b+32, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+3920)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(h)+3912)) = 0
j:
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn2612(m, b+256, b, 87808, 1216808)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l5))) = D
	if base.I32_wrap_i64(g) != 7 {
		j = g
		goto c
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		j = g
		goto c
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ == 0 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
l:
	m.G0 = b + 384
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto m
	}
	x = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), x)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto n
	}
	y = k
o:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
m:
	s = r
	goto f
n:
	y = base.F64_add(k, x)
	goto o
h:
	if base.I32_wrap_i64(j) != 9 {
		goto p
	}
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	Fn1099(m, b+336, b+96)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
q:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if aa == 1 {
		u = b + 336
		goto r
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	Fn1001(m, b+256, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = b + 256
r:
	f = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
t:
	i = base.F64_convert_i32_u(w & 1024)
	o = 1
	goto i
p:
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn2612(m, b+256, b+112, 32800, 1216592)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	goto q
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		v = 0
		goto u
	}
	A = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), A)), f)
	if base.F64_lt(l, float64(0)) != 0 {
		goto v
	}
	B = l
w:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
u:
	w = v
	goto t
v:
	B = base.F64_add(l, A)
	goto w
k:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto l
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, j, C, k, l, n, o, D, E, F, G, H, I, J, K, p int64
	var e, q, r, L, N, O, P, Q, R, S, s, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, t, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, u int64
	var aE, b, aF, d, aG, aH, g, f, aI, aJ, c, v, h, aK, aL, aM int32
	var w, aN, x, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, y, z, a5, A, B, a6 float64
	i = 0
	aE = m.G0
	b = aE - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aF + l1
	aX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aX
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	C = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	Fn2612(m, b+528, b+416, 82144, 1285136)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	aY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aY
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	aZ = *(*float64)(unsafe.Add(a, uint32(d)+24))
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aZ
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	D = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	H = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	Fn2439(m, b+464, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a2
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(g)
	if g != 33 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	f = b + 448
	aI = 0
	aJ = m.G0
	c = aJ - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(b+320)))
	h = v + base.I32_trunc_sat_f64_u(a3)
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK == aI {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aL != 0 {
		goto i
	}
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
b:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	w = base.I32_wrap_i64(r)
	if w == 33 {
		goto j
	}
	if w != 6 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
d:
	m.G0 = c + 48
	P = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	aN = Fn2593(m, b+304, 7560, 8)
	a = m.M
	z = base.F64_convert_i32_s(aN)
l:
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a5
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(x) & 255
	if base.F64_eq(z, float64(0)) != 0 {
		goto m
	}
	if x&255 != 6 {
		goto n
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn1507(m, b+432, b+144)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(s+-1) {
		goto o
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+432))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn1682(m, b+512, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
c:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 0 {
		goto p
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
q:
	m.G0 = b + 576
	return
a:
	return
g:
	if g == 6 {
		goto r
	}
	y = float64(0)
s:
	z = y
	goto l
i:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(v+aM)))
	if e == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto d
j:
	N = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a4))
	goto d
r:
	y = float64(1)
	goto s
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	Fn2612(m, b+464, b+288, 103216, 1285280)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a6
	t = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	Fn1682(m, b+544, b+272, b+256, b+240)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	Fn2612(m, b+480, b+224, 67040, 1477232)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	Fn1689(m, b+464, b+208, b+192, b+176, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	Fn2612(m, b+496, b+112, 67040, 1285208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn1689(m, b+512, b+96, b+80, b+64, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
o:
	if s == 0 {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	aO = Fn2487(m, b+128)
	a = m.M
	if aO == 0 {
		goto f
	}
	goto e
p:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto q
}
func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, c, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, g, Y, h, i, Z, aa, ab int32
	var e, ac, ad, ae, af, ag, ah, j float64
	var k, l, ai, aj, n, o, p, q, ak, al, am, an, r, s, t, u int64
	var v, w, x, y, ao, ap, aq, ar, z, A, B, C, D, E, F, G int64
	var as, at, au, av, f, d, aw, ax, ay, az, aA, H int64
	I = m.G0
	b = I - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	c = J + l1
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	k = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	Fn1510(m, b+496, b+304, -731454806)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	Fn2612(m, b+464, b+288, 82144, 1314728)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ac
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	ad = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ad
	o = 4682014080674824192
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	Fn1689(m, b+464, b+272, b+256, b+240, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	Fn1510(m, b+464, b+208, -731454806)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	Fn2612(m, b+464, b+192, 82144, 1314800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ae
	v = *(*int64)(unsafe.Add(a, uint32(b)+472))
	af = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = e
	w = 4682025625546915840
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	Fn1689(m, b+368, b+176, b+160, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = 4682012981163196416
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn1510(m, b+368, b+112, -731454806)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	Fn2612(m, b+368, b+96, 82144, 1314872)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ag
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ah
	E = 4682034421639938048
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn1689(m, b+368, b+80, b+64, b+48, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = e
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if f != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto b
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	Fn1693(m, b+368, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	X = 0
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if g == X {
		goto b
	}
	if uint32(l1) < uint32(g) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	h = int32(uint32(l1) >> 5)
	i = Y + h&134217472 + h&224
	ax = *(*int64)(unsafe.Add(a, uint32(i)))
	ay = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ay^-1) == 0 {
		goto b
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(l1)>>9)))) = uint8(aa)
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
f:
	m.G0 = b + 512
	return
a:
	return
e:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto f
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, ac, ad, ae, B, af, ag, ah, ai, aj, ak, e, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, C, D, r, s, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW int64
	var aX, b, aY, E, aZ, F, G, t, f, a0, a1, a2, a3, g, a4, a5 int32
	var h, H, I, J, u, i, a6, K, a7, a8, a9, L, N, O, ba, P int32
	var Q, v, j, bb, bc, bd, be, k, bf, bg, l, R, S, T, bh, c int32
	var U, n, bi, o, w, bj, V, W, X, bk, bl, bm, Y, p, bn, q int32
	var x, bo, Z, aa, ab, bp, bq, br, bs, y, z, A, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB float64
	d = 0
	aX = m.G0
	b = aX - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aY != 1 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	E = b + 352
	aZ = 2
	F = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[10]))))
	t = F * 12
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	if uint32(a0) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11]))) = f + G
	a1 = *(*int32)(unsafe.Add(a, _consts[13]))
	a2 = 7
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(f)>>4)))) = uint8(a2)
	g = f
g:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(g)
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	h = a5 + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aZ)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	H = g + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto h
	}
	J = I
i:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = u + base.I32_trunc_sat_f64_u(bu)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ae)
	bv = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bv
	a6 = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(a6)
	K = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	if K != 0 {
		goto j
	}
	a7 = Fn2581(m, 103064)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(a7)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	Fn1456(m, b+288, b+192, 1066688, b+176)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
k:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	c = u
l:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l5))) = as
	U = 0
	bx = *(*float64)(unsafe.Add(a, uint32(l3)))
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if at == 7 {
		goto m
	}
	n = U
n:
	if n == 0 {
		o = U
		goto o
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bi
o:
	if o == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[28])))
	if int32(uint32(w)>>16) != o {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	V = c + bj
	W = w & 65535
	X = W << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	by = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = by
p:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	bl = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if bl == 0 {
		goto q
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn1531(m, b+288, b+144, 83256, b+128, 1283120, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	Y = 0
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aF == 7 {
		goto r
	}
	p = Y
s:
	if p == 0 {
		q = Y
		goto t
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bn
t:
	if q == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[29])))
	if int32(uint32(x)>>16) != q {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Z = c + bo
	aa = x & 65535
	ab = aa << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	bA = *(*float64)(unsafe.Add(a, uint32(Z+ab+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bA
u:
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn2612(m, b+288, b+96, 103032, 1283264)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn1689(m, b+320, b+80, b+64, b+48, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs == 0 {
		goto v
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	y = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z < 6 {
		goto d
	}
	if z&2147483519 == 67 {
		goto d
	}
	bB = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bB) != 0) != 0 {
		A = y
		goto w
	}
d:
	A = b
w:
	aT = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
x:
	m.G0 = b + 400
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + l1
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(N)+1136)))
	bw = *(*float64)(unsafe.Add(a, uint32(N)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	O = b + 336
	ba = 2
	P = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[10]))))
	v = P * 12
	j = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	if uint32(bb) <= uint32(j) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11]))) = j + Q
	bc = *(*int32)(unsafe.Add(a, _consts[13]))
	bd = 7
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(j)>>4)))) = uint8(bd)
	k = j
z:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(k)
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	l = bg + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ba)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bf)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	R = k + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto A
	}
	T = S
B:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	Fn1689(m, b+384, b+256, b+240, b+224, b+208)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = L
	goto l
f:
	a3 = Fn2503(m, G, 7)
	a = m.M
	g = a3
	goto g
h:
	J = H
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(K)
	goto k
a:
	return
y:
	be = Fn2503(m, Q, 7)
	a = m.M
	k = be
	goto z
A:
	T = R
	goto B
m:
	n = base.I32_trunc_sat_f64_u(bx)
	goto n
b:
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn1525(m, b+288, b+160, 99152, 1283048)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto p
q:
	Fn2501(m, 42, 67560)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p = base.I32_trunc_sat_f64_u(bz)
	goto s
c:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	Fn1525(m, b+288, b+112, 99136, 1283192)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto u
v:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto x
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, W, h, X, Y, Z, aa, q, ab, e, ac, ad, ae, af, ag int64
	var r, ah, f, ai, aj, ak, al, am, s, t, an, ao, u, v, ap, aq int64
	var ar, as, w int64
	var at, b, au, c, av, x, aw, ax, ay, az, y, aA, z, A, aB, aC int32
	var aD, B, aE, aF, aG, aH, C, aI, D, E, aJ, aK, aL, F, aM, aN int32
	var aO, aP, G, aQ, H, I, aR, aS, aT, aU, aV int32
	var i, aW, J, j, K, L, k, N, aX, O, l, P, Q, n, R, aY float64
	var S, o, T, U, p, V, aZ, a0, a1, a2 float64
	d = 0
	at = m.G0
	b = at - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	c = au + l1
	av = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	i = base.F64_convert_i32_u(l1)
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	if g == 7 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	aW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	K = aW
l:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn45(m, b+176, l1, b+144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = L
	if 2 <= uint64(h+-1) {
		goto m
	}
	k = L
n:
	N = float64(0)
	if base.F64_gt(k, N)|base.F64_lt(k, N) == 1 {
		goto e
	}
b:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	if aD == 7 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	aX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	P = aX
p:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = P
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	Fn45(m, b+192, l1, b+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	if 2 <= uint64(e+-1) {
		goto q
	}
	n = Q
r:
	R = float64(0)
	if base.F64_gt(n, R)|base.F64_lt(n, R) == 1 {
		goto f
	}
c:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	if aL == 7 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	aY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	T = aY
t:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = T
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn45(m, b+192, l1, b+80)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	U = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = U
	if 2 <= uint64(f+-1) {
		goto u
	}
	p = U
v:
	V = float64(0)
	if base.F64_gt(p, V)|base.F64_lt(p, V) == 1 {
		goto g
	}
d:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = a0
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	ao = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn1700(m, b+192, b+48, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = a2
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn1700(m, b+192, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto w
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
x:
	m.G0 = b + 208
	return
e:
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	az = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if y == az {
		goto h
	}
	if uint32(l1) < uint32(y) {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	z = int32(uint32(l1) >> 5)
	A = aA + z&134217472 + z&224
	Z = *(*int64)(unsafe.Add(a, uint32(A)))
	aa = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if Z&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aa^-1) == 0 {
		goto h
	}
y:
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(l1)>>9)))) = uint8(aC)
h:
	goto b
m:
	if h == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	ax = Fn2487(m, b+128)
	a = m.M
	if ax == 0 {
		goto b
	}
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	J = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	x = base.I32_trunc_sat_f64_u(J)
	if x != 0 {
		goto z
	}
	j = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	if x == 0 {
		k = j
		goto n
	}
	K = J
	goto l
z:
	j = float64(1)
	goto A
a:
	return
f:
	aG = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	aH = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if C == aH {
		goto i
	}
	if uint32(l1) < uint32(C) {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	D = int32(uint32(l1) >> 5)
	E = aI + D&134217472 + D&224
	af = *(*int64)(unsafe.Add(a, uint32(E)))
	ag = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ag^-1) == 0 {
		goto i
	}
B:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(l1)>>9)))) = uint8(aK)
i:
	goto c
q:
	if e == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	aF = Fn2487(m, b+96)
	a = m.M
	if aF == 0 {
		goto c
	}
	goto f
o:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	O = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	B = base.I32_trunc_sat_f64_u(O)
	if B != 0 {
		goto C
	}
	l = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = l
	if B == 0 {
		n = l
		goto r
	}
	P = O
	goto p
C:
	l = float64(1)
	goto D
g:
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	aP = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if G == aP {
		goto j
	}
	if uint32(l1) < uint32(G) {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	H = int32(uint32(l1) >> 5)
	I = aQ + H&134217472 + H&224
	al = *(*int64)(unsafe.Add(a, uint32(I)))
	am = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if al&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(am^-1) == 0 {
		goto j
	}
E:
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(l1)>>9)))) = uint8(aS)
j:
	goto d
u:
	if f == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	aN = Fn2487(m, b+64)
	a = m.M
	if aN == 0 {
		goto d
	}
	goto g
s:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	S = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	F = base.I32_trunc_sat_f64_u(S)
	if F != 0 {
		goto F
	}
	o = float64(0)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	if F == 0 {
		p = o
		goto v
	}
	T = S
	goto t
F:
	o = float64(1)
	goto G
w:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto x
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, I, J, j, K, L, N, O, k, l, P, Q, n, R, S, T int64
	var U, o, p, V, W, X, Y, Z, aa, ab, ac, ad, ae, q, r, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, s, t, u, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, v int64
	var aC, b, aD, w, x, i, f, aE, aF, aG, aH, d, aI, y, g, z int32
	var aJ, aK, aL, A, B, aM, aN, aO, aP, aQ, aR, e, aS, h, C, aT int32
	var aU, aV, aW, aX int32
	var D, aY, E, aZ, F, G, H float64
	c = 0
	aC = m.G0
	b = aC - 560
	m.G0 = b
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
	D = *(*float64)(unsafe.Add(a, uint32(l6)))
	aD = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	switch aD {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
b:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[10]))))
	i = w * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	if uint32(aE) <= uint32(f) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = f + x
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(f)>>4)))) = uint8(aG)
	d = f
i:
	aI = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	g = y + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	z = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, y+z, int32(0), int32(32))
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	Fn2575(m, d, 0, b+368)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d+aK))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(d)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	K = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	Fn1702(m, b+464, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+472))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+464))
	E = aY
	k = O
j:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l6))) = E
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = A + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(B)+3184)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	aZ = *(*float64)(unsafe.Add(a, uint32(B)+3176))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aZ
	if l != 6 {
		goto k
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	Fn1507(m, b+448, b+224)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(n+-1) {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+448))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto c
	}
d:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	e = Fn2481(m, aR, 72)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	h = A + e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn2575(m, e, C, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	Fn2575(m, e, 1, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(e)
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	Fn1138(m, b+512, b+64, b+48, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
m:
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
n:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	H = float64(4)
	Fn643(m, b+464, l1, H, H, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto o
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
p:
	m.G0 = b + 560
	return
e:
	E = float64(0)
	k = 7
	goto j
f:
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto e
	}
	goto b
g:
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto b
	}
	goto e
h:
	aH = Fn2503(m, x, 72)
	a = m.M
	d = aH
	goto i
a:
	return
k:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	Fn2612(m, b+480, b+320, 69336, 1476584)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	Fn2439(m, b+528, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto n
c:
	T = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	Fn2612(m, b+496, b+192, 69336, 1273616)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	V = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn2439(m, b+512, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto m
l:
	if n == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	aM = Fn2487(m, b+208)
	a = m.M
	if aM == 0 {
		goto d
	}
	goto c
o:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto p
}
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, r, ae, af, s, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var t, u, ar, as, v, at, au, av, w, aw, ax, x, ay, az, aA, y int64
	var aB, aC, aD, aE, aF, aG int64
	var aH, b, aI, aJ, c, aK, z, A, aL, B, C, aM, aN, aO, aP, aQ int32
	var aR, aS, D, E, F, aT, G, H, I, aU, aV, J, K, aW, L, N int32
	var O, aX, aY, aZ, a0 int32
	var a1, P, a2, d, Q, j, R, S, a3, e, T, k, U, a4, a5, g float64
	var V, l, W, h, X, n, Y, Z, a6, f, aa, o, ab, i, ac, p float64
	var ad float64
	q = 0
	aH = m.G0
	b = aH - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aI != 0 {
		goto c
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto d
	}
c:
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aJ + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2720)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	P = *(*float64)(unsafe.Add(a, uint32(c)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = P
	if r == 1 {
		d = P
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	Fn1001(m, b+288, b+208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	d = a2
e:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	if A&1073741824 == 0 {
		goto b
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	S = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = S
	if s == 1 {
		e = S
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn1001(m, b+288, b+192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	e = a3
h:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
j:
	if C&261930 != 0 {
		goto b
	}
d:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM == 0 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn1531(m, b+288, b+16, 87936, b, 1263608, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*float64)(unsafe.Add(a, uint32(l0))) = a4
l:
	m.G0 = b + 336
	return
m:
	Fn2501(m, 42, 67560)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2501(m, 42, 67560)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2501(m, 42, 67560)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn1531(m, b+288, b+176, 87936, b+160, 1263680, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn540(m, l2, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a5
	if t == 0 {
		goto m
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	v = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn1139(m, b+304, b+144, b+128, -1595575382)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if at == 1 {
		D = b + 304
		goto o
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	Fn1001(m, b+240, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	D = b + 240
o:
	g = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
q:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 1 {
		G = l2
		goto r
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn1001(m, b+224, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	G = b + 224
r:
	h = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
t:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(I | F)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn1531(m, b+288, b+80, 88040, b+64, 1263896, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	Z = *(*float64)(unsafe.Add(a, uint32(c)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Z
	if y == 1 {
		f = Z
		goto u
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn1001(m, b+288, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = a6
u:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
w:
	if w == 1 {
		L = l2
		goto x
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	Fn1001(m, b+240, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	L = b + 240
x:
	i = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
z:
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2608)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(c)+2600)) = base.F64_convert_i32_s(O | K)
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	goto l
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		z = 0
		goto A
	}
	Q = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Q)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto B
	}
	R = j
C:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
A:
	A = z
	goto g
B:
	R = base.F64_add(j, Q)
	goto C
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		B = 0
		goto D
	}
	T = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), T)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto E
	}
	U = k
F:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
D:
	C = B
	goto j
E:
	U = base.F64_add(k, T)
	goto F
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		E = 0
		goto G
	}
	V = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), V)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto H
	}
	W = l
I:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
G:
	F = E
	goto q
H:
	W = base.F64_add(l, V)
	goto I
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		H = 0
		goto J
	}
	X = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), X)), h)
	if base.F64_lt(n, float64(0)) != 0 {
		goto K
	}
	Y = n
L:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
J:
	I = H
	goto t
K:
	Y = base.F64_add(n, X)
	goto L
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		J = 0
		goto M
	}
	aa = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aa)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto N
	}
	ab = o
O:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
M:
	K = J
	goto w
N:
	ab = base.F64_add(o, aa)
	goto O
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		N = 0
		goto P
	}
	ac = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ac)), i)
	if base.F64_lt(p, float64(0)) != 0 {
		goto Q
	}
	ad = p
R:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
P:
	O = N
	goto z
Q:
	ad = base.F64_add(p, ac)
	goto R
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, H, I, j, J, K, L, N, k, l, O, P, n, Q, R, S int64
	var T, o, p, U, V, W, X, Y, Z, aa, ab, ac, ad, q, r, ae int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, s, t, u, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, v int64
	var aB, b, aC, w, x, i, f, aD, aE, aF, aG, d, aH, y, g, z int32
	var aI, aJ, aK, A, B, aL, aM, aN, aO, aP, aQ, e, aR, h, C, aS int32
	var aT, aU, aV, aW int32
	var D, aX, E, aY, F, G float64
	c = 0
	aB = m.G0
	b = aB - 560
	m.G0 = b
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
	D = *(*float64)(unsafe.Add(a, uint32(l6)))
	aC = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	switch aC {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
b:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[10]))))
	i = w * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	if uint32(aD) <= uint32(f) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = f + x
	aE = *(*int32)(unsafe.Add(a, _consts[13]))
	aF = 72
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(f)>>4)))) = uint8(aF)
	d = f
i:
	aH = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	g = y + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	z = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, y+z, int32(0), int32(32))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	Fn2575(m, d, 0, b+368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d+aJ))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(d)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	J = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	Fn1702(m, b+464, b+352, b+336)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+472))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	E = aX
	k = N
j:
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l6))) = E
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = A + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(B)+3184)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	aY = *(*float64)(unsafe.Add(a, uint32(B)+3176))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aY
	if l != 6 {
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn1507(m, b+448, b+224)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(n+-1) {
		goto l
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+448))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto c
	}
d:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	e = Fn2481(m, aQ, 72)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = A + e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn2575(m, e, C, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn2575(m, e, 1, b+80)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(e)
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	Fn1138(m, b+512, b+64, b+48, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
n:
	av = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn642(m, b+464, l1, float64(4.194308e+06), float64(4), b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 0 {
		goto o
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
p:
	m.G0 = b + 560
	return
e:
	E = float64(0)
	k = 7
	goto j
f:
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto e
	}
	goto b
g:
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto b
	}
	goto e
h:
	aG = Fn2503(m, x, 72)
	a = m.M
	d = aG
	goto i
a:
	return
k:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	Fn2612(m, b+480, b+320, 69336, 1468808)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	ae = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	Fn2439(m, b+528, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto n
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	Fn2612(m, b+496, b+192, 69336, 1135808)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	U = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	Fn2439(m, b+512, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto m
l:
	if n == 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	aL = Fn2487(m, b+208)
	a = m.M
	if aL == 0 {
		goto d
	}
	goto c
o:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto p
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, u, v, g, w, x, h, i, y, z, A, B, j, C, D, E int64
	var F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, k, l, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as int64
	var at, b, au, av, aw, n, ax, o, p, ay, az, aA, aB, aC, aD, aE int32
	var e, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var q, aO, r, aP, d, s, f, t, aQ float64
	c = 0
	at = m.G0
	b = at - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	Fn2612(m, b+448, b+336, 87960, 1148552)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	q = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = q
	if base.I32_wrap_i64(g) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 480
	return
a:
	return
e:
	Fn2501(m, 42, 67560)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2501(m, 42, 67560)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 67560)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	Fn2612(m, b+448, b+320, 91576, 1148624)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aO
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aw + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	r = *(*float64)(unsafe.Add(a, uint32(n)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = r
	if i == 1 {
		d = r
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	Fn1001(m, b+368, b+304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	d = aP
i:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
k:
	if p&2 == 0 {
		goto l
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	Fn2612(m, b+432, b+288, 68600, 1148696)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if j != 7 {
		goto d
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	Fn1531(m, b+416, b+192, 4208, b+176, 1148768, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = b + 416
m:
	T = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	if base.I32_wrap_i64(h) == 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Fn1531(m, b+368, b+160, 68600, b+144, 1149056, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn681(m, l3, l1, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn416(m, b+368, l1, b+112, b+96, b+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto c
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto n
	}
	s = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), s)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto o
	}
	t = f
p:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
n:
	p = o
	goto k
o:
	t = base.F64_add(f, s)
	goto p
l:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn367(m, b+368, l1, b+64, b+48, b+32, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn681(m, l0, l1, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
d:
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	Fn2612(m, b+400, b+272, 4208, 1148840)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if aC == 0 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	Fn1531(m, b+368, b+256, 4208, b+240, 1148912, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	Fn1531(m, b+384, b+224, 4208, b+208, 1148984, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = b + 384
	goto m
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, Q, R, s, S, T, e, U, f, t, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, u, at, au, av, aw, ax, ay, az, aA, aB, v, aC, aD, w int64
	var aE, aF, x int64
	var aG, b, aH, aI, y, aJ, aK, z, aL, A, B, p, g, aM, aN, aO int32
	var aP, h, aQ, aR, i, C, D, E, j, c, aS, F, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, G, a1, H, I, q, k, a2, a3, a4, a5, l, a6 int32
	var a7, n, J, K, L, o, a8, N, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh int32
	var O, r, bi, bj, bk, bl, bm, P float64
	_ = aJ
	d = 0
	aG = m.G0
	b = aG - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	Fn2612(m, b+400, b+272, 4488, 1271024)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	O = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = O
	if base.I32_wrap_i64(s) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto f
	}
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	Fn2612(m, b+400, b+256, 87784, 1271096)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+400))
	e = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if e != 1 {
		goto g
	}
	if base.F64_eq(r, float64(24)) != 0 {
		goto b
	}
	if base.F64_eq(r, float64(3)) != 0 {
		goto b
	}
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	Fn2612(m, b+400, b+240, 4488, 1271672)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	P = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = P
	if base.I32_wrap_i64(w) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto c
	}
f:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh == 0 {
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
d:
	m.G0 = b + 416
	return
a:
	return
b:
	Fn693(m, b+352, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+352))
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	z = b + 304
	aL = 5
	A = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[10]))))
	p = A * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	if uint32(aM) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11]))) = g + B
	aN = *(*int32)(unsafe.Add(a, _consts[13]))
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(g)>>4)))) = uint8(aO)
	h = g
j:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(h)
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aR + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	C = h + 16
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto k
	}
	E = D
l:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+304))
	c = j + base.I32_trunc_sat_f64_u(bj)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 117901057
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bi
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	aS = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aS)
	F = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	if F != 0 {
		goto m
	}
	aT = Fn2581(m, 91408)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aT)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Fn1456(m, b+384, b+224, 1059992, b+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l4))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	Fn688(m, b+336, l1, b+192, b+176, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if aX != 7 {
		goto o
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(bk) == 0 {
		goto p
	}
o:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	Fn696(m, b+400, l1, b+144, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn689(m, b+400, l1, b+96, b+80, b+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
p:
	Fn684(m, b+400, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+400))
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	G = b + 320
	a1 = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[10]))))
	q = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	if uint32(a2) <= uint32(k) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11]))) = k + I
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	a4 = 7
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(k)>>4)))) = uint8(a4)
	l = k
r:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(l)
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	n = a7 + l
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(a1)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 65536
	J = l + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto s
	}
	L = K
t:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	bm = *(*float64)(unsafe.Add(a, uint32(b)+320))
	o = j + base.I32_trunc_sat_f64_u(bm)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = bl
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a8)
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	if N != 0 {
		goto u
	}
	a9 = Fn2581(m, 100632)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(a9)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn1456(m, b+400, b+48, 1065464, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bc == 0 {
		goto w
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn1531(m, b+400, b+16, 91392, b, 1271600, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be == 0 {
		goto x
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto d
g:
	y = base.I32_trunc_sat_f64_u(r)
	aJ = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto y
	}
	if y == 24 {
		goto b
	}
y:
	if base.I32_wrap_i64(e) != 1 {
		goto e
	}
	if y != 3 {
		goto e
	}
	goto b
i:
	aP = Fn2503(m, B, 7)
	a = m.M
	h = aP
	goto j
k:
	E = C
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(F)
	goto n
q:
	a5 = Fn2503(m, I, 7)
	a = m.M
	l = a5
	goto r
s:
	L = J
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(N)
	goto v
w:
	Fn2501(m, 42, 67560)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto d
h:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto d
}
func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var U, b, V, q, W, r, s, n, g, X, Y, Z, aa, h, ab, ac int32
	var i, t, u, v, o, c, ad, w, ae, af, x, ag, ah, ai, aj, ak int32
	var al, y, z, A, p, j, am, an, ao, f, k, B, ap, aq, ar, as int32
	var at, au, av, aw, ax int32
	var ay, az, aA, C, D, E, F, aB float64
	var aC, aD, l, G, aE, aF, aG, aH, aI, H, aJ, aK, I, aL, aM, J int64
	var K, e, L, N, O, aN, d, aO, aP, aQ, aR, P, Q, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, R, S, a0, a1, a2, a3, a4, a5, T int64
	U = m.G0
	b = U - 608
	m.G0 = b
	Fn686(m, b+560, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l7)))
	aC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	q = b + 544
	W = 7
	r = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[10]))))
	n = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	if uint32(X) <= uint32(g) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))) = g + s
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(g)>>4)))) = uint8(Z)
	h = g
f:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(h)
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ac + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(W)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	t = h + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto g
	}
	v = u
h:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = o + base.I32_trunc_sat_f64_u(az)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4611686018427387904
	aA = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aA
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aD)
	w = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aC)
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ae)
	af = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(af)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = l
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	if x != 0 {
		goto i
	}
	ag = Fn2581(m, 100248)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ag)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	Fn1456(m, b+592, b+352, 1064456, b+336)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	Fn691(m, b+592, l1, b+320)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(H+-1) {
		goto k
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+592))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto c
	}
d:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	Q = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn367(m, b+592, l1, b+112, b+96, b+80, b+64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	Fn681(m, l5, l1, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if av != 7 {
		goto l
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto b
	}
l:
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn696(m, b+560, l1, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto m
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
n:
	m.G0 = b + 608
	return
a:
	return
e:
	aa = Fn2503(m, s, 7)
	a = m.M
	h = aa
	goto f
g:
	v = t
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto j
c:
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(I+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(l5)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto b
	}
p:
	y = 72
	z = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[10]))))
	p = z * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	if uint32(am) <= uint32(j) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11]))) = j + A
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(j)>>4)))) = uint8(y)
	f = j
r:
	k = o + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	J = 4647134273306886144
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	Fn2574(m, f, B, b+272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	L = 4647134273306886144
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(f)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn776(m, b+560, b+256, b+240, b+224, b+208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	Fn984(m, b+432, b+192, b+176, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn2499(m, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if H == 0 {
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	ak = Fn2487(m, b+304)
	a = m.M
	if ak == 0 {
		goto d
	}
	goto c
o:
	if I == 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	al = Fn2487(m, b+288)
	a = m.M
	if al == 0 {
		goto b
	}
	goto p
q:
	ao = Fn2503(m, A, y)
	a = m.M
	f = ao
	goto r
m:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto n
}
func Fn719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, i, E, F, G, H, j, I, J, k, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, l, n, Z, aa, o, p int64
	var ab, ac, e, ad, ae, af, ag, ah, ai, aj, ak, al, q, am, an, ao int64
	var ap, b, aq, ar, as, at, au, av, r, s, t, u, aw, ax, ay, az int32
	var aA, aB int32
	var v, w, x, y, d, z, f, A, B, C, D, aC float64
	c = 0
	ap = m.G0
	b = ap - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
h:
	i = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(i+-1) {
		goto i
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+240))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto c
	}
b:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn2612(m, b+192, b+48, 4488, 1158056)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	if 1 < uint64(e+-1) {
		goto j
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+224))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto d
	}
e:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn2612(m, b+192, b, 87784, 1158200)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	if q != 1 {
		goto f
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aC, float64(3)) != 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
k:
	m.G0 = b + 272
	return
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	Fn2612(m, b+224, b+160, 87824, 1157768)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(j+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+224))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto b
	}
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	if base.I32_wrap_i64(k) != 9 {
		goto m
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	Fn1099(m, b+192, b+112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
n:
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if U == 1 {
		r = b + 224
		goto o
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn1001(m, b+192, b+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = b + 192
o:
	d = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto p
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	u = t & 4098
	if u != 0 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	if u == 0 {
		goto t
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn2612(m, b+208, b+80, 4488, 1157912)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
t:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn2612(m, b+192, b+64, 4488, 1157984)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	goto h
i:
	if i == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	aq = Fn2487(m, b+176)
	a = m.M
	if aq == 0 {
		goto b
	}
	goto c
a:
	return
l:
	if j == 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	as = Fn2487(m, b+144)
	a = m.M
	if as != 0 {
		goto b
	}
	goto g
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn2612(m, b+192, b+128, 32800, 1157840)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	goto n
p:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		s = 0
		goto u
	}
	z = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto v
	}
	A = f
w:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
u:
	t = s
	goto q
v:
	A = base.F64_add(f, z)
	goto w
r:
	B = float64(1)
	goto s
d:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn2612(m, l0, b+16, 4488, 1158128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	goto b
j:
	if e == 0 {
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	az = Fn2487(m, b+32)
	a = m.M
	if az == 0 {
		goto e
	}
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto k
}
func Fn763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, c, d, l, n int32
	var e, f, g float64
	var o, p, h, q, r, i int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2560)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto c
	}
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) == 1 {
		goto b
	}
a:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 48
	return
b:
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	g = *(*float64)(unsafe.Add(a, uint32(c)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = g
	if h != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto a
	}
d:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn2499(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if d&255 == 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	l = Fn2487(m, b+16)
	a = m.M
	if l == 0 {
		goto a
	}
	goto b
e:
	return
}
func Fn918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, y, z, A, B, k, C, D, E, F, l, G, H, I, J, K int64
	var L, N, O, e, n, P, Q, R, S, f, T, U, V, W, X, Y int64
	var d, o, Z, aa, ab, p, q, ac, ad, ae, i, af, ag, ah, ai, aj int64
	var ak int64
	var al, b, am, an, r, s, ao, ap, aq, ar, as, at, au, g, av, h int32
	var t, aw, ax, ay, az, aA, aB int32
	var u, v, w, x, aC, j float64
	_, _ = ao, ap
	c = 0
	al = m.G0
	b = al - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	A = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	B = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	Fn1121(m, b+576, b+352, b+336)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+576))
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	if base.I32_wrap_i64(k) != 0 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	E = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	F = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	Fn1121(m, b+576, b+320, b+304)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+576))
	l = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if l != 1 {
		goto e
	}
	r = base.F64_ne(v, float64(0))
	if r != 0 {
		goto b
	}
	if r != 0 {
		goto f
	}
	w = float64(0)
g:
	j = w
	i = 2
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az == 0 {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn1126(m, b+384, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	m.G0 = b + 592
	return
a:
	return
h:
	Fn2501(m, 42, 64120)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = 0
	G = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	ap = 8
	H = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	I = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	J = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	O = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	Fn1121(m, b+544, b+288, b+272)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	n = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	Fn1689(m, b+528, b+256, b+240, b+224, b+208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	T = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn1682(m, b+512, b+192, b+176, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	g = Fn2481(m, au, 72)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = at + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Fn2575(m, g, t, b+144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	Fn1066(m, b+496, b+128, b+112, b+96, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 4679042100744945664
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn1684(m, b+384, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = aC
	i = ae
	goto d
e:
	if base.I32_wrap_i64(l) != 1 {
		goto b
	}
	s = base.I32_trunc_sat_f64_u(v)
	if s != 0 {
		goto b
	}
	if s != 0 {
		goto i
	}
	x = float64(0)
j:
	j = x
	i = 2
	goto d
f:
	w = float64(1)
	goto g
i:
	x = float64(1)
	goto j
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, v, A, ag, B, ah, r, h, C, j, s, k, ai, D, E int32
	var F, G, w, x, H, I, t, aj, ak, al, am, an, y, J, ao, ap int32
	var aq, K, ar, as, at, z, L, au int32
	var l, av, g, aw, u, N, ax, e, O, P, ay, az, f, Q, R, aA float64
	var aB, c float64
	var i, S, T, aC, aD, n, aE, aF, U, V, aG, aH, aI, aJ, o, W int64
	var aK, aL, p, X, Y, aM, aN, aO, aP, aQ, aR, Z, aa, ab, ac, aS int64
	var aT, q, ad, ae, aU, aV, aW, aX, aY, aZ, d int64
	af = m.G0
	b = af - 272
	m.G0 = b
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	v = base.I32_wrap_i64(i)
	if v&-129 == 67 {
		g = l
		n = i
		goto c
	}
	if v < 6 {
		g = l
		n = i
		goto c
	}
	A = 0
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(l) != A) == A {
		g = l
		n = i
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	S = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	Fn1127(m, b+224, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+224))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	g = av
	n = aD
c:
	B = base.I32_wrap_i64(n)
	if B != 4 {
		goto i
	}
	if base.F64_lt(g, float64(2.251799813685248e+15)) != 0 {
		e = g
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	r = ah + base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = 2
	j = r + 4 + h<<(uint(C)%32)
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if h != C {
		goto j
	}
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	u = base.F64_convert_i64_u(base.I64_extend_i32_u(s)<<32 | aE)
g:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj != 0 {
		goto k
	}
	N = u
l:
	e = N
f:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al != 0 {
		goto m
	}
	o = 1
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(o) < uint64(W+-1) {
		goto n
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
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
	if B != 1 {
		goto o
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
p:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = ax
	goto f
j:
	if !(3 <= uint32(h)) {
		u = base.F64_convert_i32_u(s)
		goto g
	}
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	U = base.I64_extend_i32_u(s)<<32 | aF
	k = base.I32_clz(s)
	if k != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	E = ai
	V = U
r:
	F = E << (uint(k) % 32)
	G = base.B2i32(F != 0)
	if h == 3 {
		t = G
		goto d
	}
	if F != 0 {
		t = G
		goto d
	}
	w = r + 8
	x = 3
s:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	I = base.B2i32(H != 0)
	if H != 0 {
		t = I
		goto d
	}
	if base.B2i32(uint32(h+-1) <= uint32(x)) == 0 {
		w = w + 4
		x = x + 1
		goto s
	}
	t = I
d:
	aw = Fn877(m, base.F64_convert_i64_u(V|base.I64_extend_i32_u(t)), h<<5-k+-64)
	a = m.M
	u = aw
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	E = D
	V = U<<(uint(base.I64_extend_i32_u(k))%64) | base.I64_extend_i32_u(int32(uint32(D)>>(uint(32-k)%32)))
	goto r
k:
	N = base.F64_neg(u)
	goto l
o:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn989(m, b+240, b+160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto p
m:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	K = Fn2481(m, aq, 35)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Z = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(Z) {
		goto t
	}
	aa = Z
u:
	*(*int64)(unsafe.Add(a, uint32(ap+K))) = aa
	f = base.F64_convert_i32_u(K)
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ab+-1) {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto e
	}
	c = f
	d = 35
	goto a
h:
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 57608 {
		c = e
		d = o
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = e
	X = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn1139(m, b+256, b+48, b+32, 132808088)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if y&-129 == 67 {
		c = e
		d = p
		goto a
	}
	if y < 6 {
		c = e
		d = p
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+256))
	J = 0
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(az) != J) == J {
		c = e
		d = p
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn1148(m, b+224, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = e
	d = p
	goto a
n:
	if W == 0 {
		c = e
		d = o
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	am = Fn2487(m, b+64)
	a = m.M
	if am == 0 {
		c = e
		d = o
		goto a
	}
	goto h
t:
	aa = 9221120237041090560
	goto u
e:
	q = 35
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aA) == 57608 {
		c = f
		d = q
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 35
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = f
	ad = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn1139(m, b+256, b+128, b+112, 132808088)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if z&-129 == 67 {
		c = f
		d = q
		goto a
	}
	if z < 6 {
		c = f
		d = q
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+256))
	L = 0
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != L) == L {
		c = f
		d = q
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	Fn1148(m, b+224, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	c = f
	d = q
	goto a
v:
	ac = 35
	if ab == 0 {
		c = f
		d = ac
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	as = Fn2487(m, b+144)
	a = m.M
	if as == 0 {
		c = f
		d = ac
		goto a
	}
	goto e
	goto e
}
func Fn1023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, n, o, R, S, T, U, p, q, r, V, W, X, Y, f, s int64
	var Z, aa, ab, t, ac, ad, u, v, w, ae, af, ag, ah, ai, g, x int64
	var aj, ak, al, y, am, an, ao, ap int64
	var aq, b, z, A, ar, as, at, B, C, D, au, av, aw, E, F, G int32
	var H, k, d, ax, e, ay, I, i, az, aA, aB, J, aC, K, aD, L int32
	var j, aE, aF, aG, N, aH, aI, O, l, aJ int32
	var aK, aL, aM, aN, P, h, aO, Q float64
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
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	z = Fn2607(m, b+192, b+176)
	a = m.M
	if z != 2 {
		B = z
		goto k
	}
	if o == 2 {
		goto b
	}
	if o&4294967167 != 67 {
		goto b
	}
	A = base.I32_trunc_sat_f64_u(aK)
	if A == 0 {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(as+A)))
	B = base.B2i32(at == ar)
k:
	if B == 0 {
		goto b
	}
l:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
h:
	m.G0 = b + 336
	return
b:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	C = Fn2607(m, b+160, b+144)
	a = m.M
	if C != 2 {
		E = C
		goto m
	}
	if r == 2 {
		goto c
	}
	if r&4294967167 != 67 {
		goto c
	}
	D = base.I32_trunc_sat_f64_u(aL)
	if D == 0 {
		goto n
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+D)))
	E = base.B2i32(aw == au)
m:
	if E == 0 {
		goto c
	}
n:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto h
c:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = base.I32_trunc_sat_f64_u(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(F)
	G = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = base.I32_trunc_sat_f64_u(aN)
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
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(i) {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+aB+i<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
e:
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
	K = Fn2607(m, b+96, b+80)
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
	Fn1601(m, b+224, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aO, float64(0)) != 0 {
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
	Fn2586(m, b+320, H, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
x:
	O = e + 1
	if O < e {
		goto D
	}
	l = O
E:
	Q = base.F64_convert_i32_s(l)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(Q, base.F64_convert_i32_u(aJ)) != 0 {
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
d:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	goto e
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
	Fn1121(m, b+272, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
t:
	if f&4398046511104 != 0 {
		J = b + 320
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
a:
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
	Fn1121(m, b+256, b+32, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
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
func Fn1084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aJ = Fn2605(m, b+176, b+160)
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
	aK = Fn2605(m, b+144, b+128)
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
	Q = Fn2607(m, b+96, b+80)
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
	Fn989(m, b+240, b+112)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		goto w
	}
a:
	return
x:
	Fn2501(m, 42, 3272)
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
	aj = Fn1503(m, b+32)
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
	Fn2501(m, 42, 3088)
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
	Fn2501(m, 45, 3064)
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
	S = *(*int32)(unsafe.Add(a, _consts[58]))
	if S == aQ {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&28)+uint32(_consts[59])))
	if int32(uint32(aR)>>(uint(g)%32))&1 == 0 {
		goto b
	}
	aS = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(k+S)))
	if aT == aS {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	if T != 0 {
		U = T
		goto z
	}
	Fn1222(m, b+240)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[60]))
	U = aU
z:
	aV = *(*int32)(unsafe.Add(a, _consts[61]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[58]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[60]))
	a1 = *(*int32)(unsafe.Add(a, _consts[61]))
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
		aX = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn989(m, b+240, b+64)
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
	Fn989(m, b+240, b+48)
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
	Fn1157(m, b+240, b+16, b)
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
func Fn1100(m *base.Module, l0 int32, l1 int32) {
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
	Fn1412(m, r, 9)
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
	Fn2501(m, 42, 41144)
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
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	if bM != 0 {
		goto z
	}
	Fn2505(m)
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
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+15)>>3))+uint32(_consts[62]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[10]))))
	K = aC * 12
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	if uint32(bW) <= uint32(C) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11]))) = C + aD
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	bY = 195
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(C)>>4)))) = uint8(bY)
	E = C
	goto e
Z:
	E = aB
	goto e
aa:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	cr = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cr) >> 20)
	bU = *(*int32)(unsafe.Add(a, _consts[65]))
	bV = Fn2475(m, bU, 16784746, n)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = n + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11]))) = B + aA
	bR = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(B)>>4)))) = uint8(az)
	aB = B
	goto o
z:
	bN = 0
	cn = *(*int64)(unsafe.Add(a, _consts[66]))
	co = *(*int64)(unsafe.Add(a, _consts[67]))
	a8 = cn + co
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	cp = *(*int64)(unsafe.Add(a, _consts[69]))
	if cp < 51 {
		ad = ab
		goto ac
	}
	cq = *(*int64)(unsafe.Add(a, _consts[70]))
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
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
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
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2524(m, a8)
	a = m.M
an:
	if uint32(s) < 8193 {
		goto ao
	}
	bO = Fn2525(m, s, az)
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[62]))))
	bP = Fn2523(m, I)
	a = m.M
	if bP == 0 {
		goto aa
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[10]))))
	J = I * 12
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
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
	b0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b0 != 0 {
		goto ap
	}
	Fn2505(m)
	a = m.M
	goto p
aq:
	E = aG
	goto e
ar:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = b7
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	cw = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cw) >> 20)
	b8 = *(*int32)(unsafe.Add(a, _consts[65]))
	b9 = Fn2475(m, b8, 16784746, o)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = o + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11]))) = D + aF
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(D)>>4)))) = uint8(aE)
	aG = D
	goto q
ap:
	b1 = 0
	cs = *(*int64)(unsafe.Add(a, _consts[66]))
	ct = *(*int64)(unsafe.Add(a, _consts[67]))
	bh = cs + ct
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	cu = *(*int64)(unsafe.Add(a, _consts[69]))
	if cu < 51 {
		ag = ae
		goto at
	}
	cv = *(*int64)(unsafe.Add(a, _consts[70]))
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
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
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
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2524(m, bh)
	a = m.M
aE:
	if uint32(t) < 8193 {
		goto aF
	}
	b2 = Fn2525(m, t, aE)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[62]))))
	b3 = Fn2523(m, L)
	a = m.M
	if b3 == 0 {
		goto ar
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[10]))))
	N = L * 12
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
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
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1027(m, c, l2)
	a = m.M
	if l2 != 0 {
		goto H
	}
	bH = 17000032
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
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	if l2 != 0 {
		goto L
	}
	bK = 17000916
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
	fZ = *(*float64)(unsafe.Add(a, _consts[72]))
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
	eR = *(*int32)(unsafe.Add(a, _consts[71]))
	b2 = (eR + 1) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[73]))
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
	eT = Fn2503(m, e, 0)
	a = m.M
	y = eT
d:
	b5 = 2147483647
	if uint32(y) < uint32(b5) {
		goto ag
	}
	aN = b5
ah:
	d6 = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(d6, float64(0)) != 0 {
		goto k
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[71]))
	b6 = e2 << 3
	if b6 == e1 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, b7+aN, b7+base.I32_trunc_sat_f64_u(d6), b6)
k:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[73])) = e
aa:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(c))) = et
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[71]))
	d7 = *(*float64)(unsafe.Add(a, _consts[72]))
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
	e7 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = e7 + 1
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
	e8 = *(*int32)(unsafe.Add(a, _consts[71]))
	cg = e8
N:
	ch = 3
	ci = l0 << (uint(ch) % 32)
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[71]))
	cj = (fa + l1) << (uint(ch) % 32)
	aQ = *(*int32)(unsafe.Add(a, _consts[73]))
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
	fc = Fn2503(m, f, 0)
	a = m.M
	z = fc
e:
	cm = 2147483647
	if uint32(z) < uint32(cm) {
		goto au
	}
	aS = cm
av:
	d8 = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(d8, float64(0)) != 0 {
		goto m
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[71]))
	cn = fl << 3
	if cn == fk {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, co+aS, co+base.I32_trunc_sat_f64_u(d8), cn)
m:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	fm = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(aS)
	*(*int32)(unsafe.Add(a, _consts[73])) = f
ao:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(c))) = eu
	cp = l1 << 3
	if cp == 0 {
		goto aw
	}
	fn = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[72]))
	cq = d + base.I32_trunc_sat_f64_u(f1)
	fo = *(*int32)(unsafe.Add(a, _consts[71]))
	base.MemoryCopy(m, cq+fo<<3, cq+ci, cp)
aw:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = fq + l1
	aT = l1 - b + cg
	cr = aT + b
	if aT < 2 {
		goto ax
	}
	fr = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	f2 = *(*float64)(unsafe.Add(a, _consts[72]))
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
	f3 = *(*float64)(unsafe.Add(a, _consts[72]))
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
	*(*int32)(unsafe.Add(a, _consts[71])) = a1
	ad = a1 - b
	cX = *(*int32)(unsafe.Add(a, _consts[71]))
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
	f4 = *(*float64)(unsafe.Add(a, _consts[72]))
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
	fB = *(*int32)(unsafe.Add(a, _consts[71]))
	dg = (fB + 1) << 3
	bc = *(*int32)(unsafe.Add(a, _consts[73]))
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
	fD = Fn2503(m, g, 0)
	a = m.M
	C = fD
g:
	dj = 2147483647
	if uint32(C) < uint32(dj) {
		goto a3
	}
	be = dj
a4:
	ec = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto t
	}
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[71]))
	dk = fM << 3
	if dk == fL {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dl+be, dl+base.I32_trunc_sat_f64_u(ec), dk)
t:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	fN = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(be)
	*(*int32)(unsafe.Add(a, _consts[73])) = g
aX:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eK
	*(*int64)(unsafe.Add(a, uint32(c))) = eK
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[71]))
	ed = *(*float64)(unsafe.Add(a, _consts[72]))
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
	fR = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = fR + 1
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
	fS = *(*int32)(unsafe.Add(a, _consts[71]))
	dt = fS
aK:
	du = dt - cX
	ao = du + ad
	dv = ao << 3
	if dv == 0 {
		goto bb
	}
	f6 = *(*float64)(unsafe.Add(a, _consts[72]))
	dw = d + base.I32_trunc_sat_f64_u(f6)
	base.MemoryCopy(m, dw+ci, dw+b<<3, dv)
bb:
	*(*int32)(unsafe.Add(a, _consts[71])) = ad + l0 + du
	dx = ao + l0
	if ao < 2 {
		goto bc
	}
	fT = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	f7 = *(*float64)(unsafe.Add(a, _consts[72]))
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
	f8 = *(*float64)(unsafe.Add(a, _consts[72]))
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
	*(*int32)(unsafe.Add(a, _consts[71])) = bo
	m.G0 = c + 16
	return bo - l0
H:
	bH = 17000048
	goto I
J:
	az = bI
	goto K
L:
	bK = 17000920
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
	f0 = *(*float64)(unsafe.Add(a, _consts[72]))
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
	eS = Fn2490(m, G)
	a = m.M
	b3 = eS
	goto ad
ab:
	G = base.F64_convert_i32_s(aL)
	goto ac
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[62]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[10]))))
	aM = b4 * 12
	k = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[11])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12])))
	if uint32(eU) <= uint32(k) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[11]))) = k + X
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[13]))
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
	e0 = Fn2503(m, X, 0)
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
	fb = Fn2490(m, H)
	a = m.M
	ck = fb
	goto ar
ap:
	H = base.F64_convert_i32_s(aQ)
	goto aq
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[62]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[10]))))
	aR = cl * 12
	l = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[11])))
	fd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[12])))
	if uint32(fd) <= uint32(l) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[11]))) = l + Y
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[13]))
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
	fj = Fn2503(m, Y, 0)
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
	f5 = *(*float64)(unsafe.Add(a, _consts[72]))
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
	fC = Fn2490(m, K)
	a = m.M
	dh = fC
	goto a0
aY:
	K = base.F64_convert_i32_s(bc)
	goto aZ
a2:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[62]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[10]))))
	bd = di * 12
	q = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	fE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[12])))
	if uint32(fE) <= uint32(q) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11]))) = q + an
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[13]))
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
	fK = Fn2503(m, an, 0)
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
func Fn1201(m *base.Module) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[75]))
	an = *(*int32)(unsafe.Add(a, _consts[76]))
	if an <= j {
		q = j
		goto j
	}
	dH = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(dH, float64(0)) != 0 {
		goto w
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = *(*float64)(unsafe.Add(a, _consts[78]))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+base.I32_trunc_sat_f64_u(dI)+j<<1)+4)))
	ao = bR
x:
	if ao != 94 {
		q = j
		goto j
	}
	ap = j + 1
	*(*int32)(unsafe.Add(a, _consts[75])) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4607182418800017408
	q = ap
j:
	if an <= q {
		bu = q
		goto y
	}
	bV = 0
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	bW = *(*int32)(unsafe.Add(a, _consts[79]))
	aq = bW & 16
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	D = q
z:
	bX = 0
	dK = *(*float64)(unsafe.Add(a, _consts[78]))
	ar = r + base.I32_trunc_sat_f64_u(dK)
	dL = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(dL, float64(0)) != 0 {
		goto A
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ar+D<<1)+4)))
	as = bY
B:
	if as == 93 {
		goto C
	}
	d = Fn1202(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if d != -2 {
		goto D
	}
	b1 = 0
	E = *(*int32)(unsafe.Add(a, _consts[75]))
	at = *(*int32)(unsafe.Add(a, _consts[76]))
	if at <= E {
		goto b
	}
	b2 = 0
	dM = *(*float64)(unsafe.Add(a, _consts[78]))
	F = r + base.I32_trunc_sat_f64_u(dM)
	dN = *(*float64)(unsafe.Add(a, _consts[77]))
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
	*(*int32)(unsafe.Add(a, _consts[75])) = s
	ax = b + 160
	b8 = *(*int32)(unsafe.Add(a, _consts[71]))
	ay = (b8 + 1) << 3
	R = *(*int32)(unsafe.Add(a, _consts[73]))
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
	ca = Fn2503(m, e, 0)
	a = m.M
	t = ca
d:
	aB = 2147483647
	if uint32(t) < uint32(aB) {
		goto P
	}
	T = aB
Q:
	bv = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(bv, float64(0)) != 0 {
		goto l
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[71]))
	aC = cj << 3
	if aC == ci {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aD+T, aD+base.I32_trunc_sat_f64_u(bv), aC)
l:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	ck = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(T)
	*(*int32)(unsafe.Add(a, _consts[73])) = e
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
	dB = *(*int32)(unsafe.Add(a, _consts[71]))
	dV = *(*float64)(unsafe.Add(a, _consts[72]))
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
	dD = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = dD + 1
b:
	dE = 0
	am = *(*int32)(unsafe.Add(a, _consts[75]))
	dF = *(*int32)(unsafe.Add(a, _consts[76]))
	if am < dF {
		D = am
		goto z
	}
	bu = am
y:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = 4673804027350220800
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	Fn1174(m, bu, b+16)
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
	dJ = *(*float64)(unsafe.Add(a, _consts[78]))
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
	bK = 4673837012699054080
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn1174(m, d, b+64)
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
	bI = 4673826017582776320
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	Fn1174(m, d, b+48)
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
	bG = 4673826017582776320
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	Fn1174(m, s, b+32)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = D + 1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	do = *(*int32)(unsafe.Add(a, _consts[71]))
	P = Fn1179(m, c, do-c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[79]))
	if bf&2 == dn {
		Q = P
		goto n
	}
	if P < 1 {
		Q = P
		goto n
	}
	dp = Fn1178(m, c, P, base.B2i32(bf&144 == 0))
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
	dT = *(*float64)(unsafe.Add(a, _consts[72]))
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
	*(*int32)(unsafe.Add(a, _consts[71])) = c
	dv = Fn1018(m, 3, du)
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
	H = *(*int32)(unsafe.Add(a, _consts[75]))
	aE = *(*int32)(unsafe.Add(a, _consts[76]))
	if aE <= H {
		goto c
	}
	cm = 0
	dO = *(*float64)(unsafe.Add(a, _consts[78]))
	I = r + base.I32_trunc_sat_f64_u(dO)
	dP = *(*float64)(unsafe.Add(a, _consts[77]))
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
	*(*int32)(unsafe.Add(a, _consts[75])) = J
	U = Fn1202(m)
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
	ct = *(*int32)(unsafe.Add(a, _consts[71]))
	aJ = (ct + 1) << 3
	V = *(*int32)(unsafe.Add(a, _consts[73]))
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
	cv = Fn2503(m, f, 0)
	a = m.M
	u = cv
f:
	aM = 2147483647
	if uint32(u) < uint32(aM) {
		goto ak
	}
	X = aM
al:
	bw = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto p
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[71]))
	aN = cE << 3
	if aN == cD {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aO+X, aO+base.I32_trunc_sat_f64_u(bw), aN)
p:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	cF = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(X)
	*(*int32)(unsafe.Add(a, _consts[73])) = f
ae:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(aI))) = bB
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[71]))
	dQ = *(*float64)(unsafe.Add(a, _consts[72]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = aT + 1
	aU = b + 160
	aV = (aT + 2) << 3
	Y = *(*int32)(unsafe.Add(a, _consts[73]))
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
	cK = Fn2503(m, g, 0)
	a = m.M
	v = cK
g:
	aY = 2147483647
	if uint32(v) < uint32(aY) {
		goto au
	}
	aa = aY
av:
	bx = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(bx, float64(0)) != 0 {
		goto r
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[71]))
	aZ = cT << 3
	if aZ == cS {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a0+aa, a0+base.I32_trunc_sat_f64_u(bx), aZ)
r:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	cU = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(aa)
	*(*int32)(unsafe.Add(a, _consts[73])) = g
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
	b9 = Fn2490(m, y)
	a = m.M
	az = b9
	goto M
K:
	y = base.F64_convert_i32_s(R)
	goto L
O:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[62]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[10]))))
	S = aA * 12
	k = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	if uint32(cb) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11]))) = k + G
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[13]))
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
	ch = Fn2503(m, G, 0)
	a = m.M
	t = ch
	goto d
P:
	T = t
	goto Q
c:
	a8 = b + 160
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[71]))
	a9 = (da + 1) << 3
	ae = *(*int32)(unsafe.Add(a, _consts[73]))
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
	dc = Fn2503(m, i, 0)
	a = m.M
	x = dc
h:
	bc = 2147483647
	if uint32(x) < uint32(bc) {
		goto aD
	}
	ag = bc
aE:
	bz = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto t
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[71]))
	bd = dl << 3
	if bd == dk {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, be+ag, be+base.I32_trunc_sat_f64_u(bz), bd)
t:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	dm = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(ag)
	*(*int32)(unsafe.Add(a, _consts[73])) = i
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
	cW = *(*int32)(unsafe.Add(a, _consts[71]))
	a2 = (cW + 1) << 3
	ab = *(*int32)(unsafe.Add(a, _consts[73]))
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
	cY = Fn2503(m, h, 0)
	a = m.M
	w = cY
i:
	a5 = 2147483647
	if uint32(w) < uint32(a5) {
		goto aL
	}
	ad = a5
aM:
	by = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(by, float64(0)) != 0 {
		goto v
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[71]))
	a6 = c7 << 3
	if a6 == c6 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a7+ad, a7+base.I32_trunc_sat_f64_u(by), a6)
v:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	c8 = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(ad)
	*(*int32)(unsafe.Add(a, _consts[73])) = h
aF:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(a1))) = bD
	ak = d
	al = U
	goto m
o:
	cu = Fn2490(m, z)
	a = m.M
	aK = cu
	goto ah
af:
	z = base.F64_convert_i32_s(V)
	goto ag
aj:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[62]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[10]))))
	W = aL * 12
	l = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[11])))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	if uint32(cw) <= uint32(l) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[11]))) = l + K
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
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
	cC = Fn2503(m, K, 0)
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
	cJ = Fn2490(m, A)
	a = m.M
	aW = cJ
	goto ar
ap:
	A = base.F64_convert_i32_s(Y)
	goto aq
at:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[62]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[10]))))
	Z = aX * 12
	n = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[12])))
	if uint32(cL) <= uint32(n) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11]))) = n + L
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[13]))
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
	cR = Fn2503(m, L, 0)
	a = m.M
	v = cR
	goto g
au:
	aa = v
	goto av
u:
	cX = Fn2490(m, B)
	a = m.M
	a3 = cX
	goto aI
aG:
	B = base.F64_convert_i32_s(ab)
	goto aH
aK:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[62]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[10]))))
	ac = a4 * 12
	o = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[11])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	if uint32(cZ) <= uint32(o) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[11]))) = o + N
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	c5 = Fn2503(m, N, 0)
	a = m.M
	w = c5
	goto i
aL:
	ad = w
	goto aM
s:
	db = Fn2490(m, C)
	a = m.M
	ba = db
	goto aA
ay:
	C = base.F64_convert_i32_s(ae)
	goto az
aC:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[62]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[10]))))
	af = bb * 12
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[11])))
	dd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	if uint32(dd) <= uint32(p) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[11]))) = p + O
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[13]))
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
	dj = Fn2503(m, O, 0)
	a = m.M
	x = dj
	goto h
aD:
	ag = x
	goto aE
W:
	dr = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = Fn1179(m, c, Q)
	a = m.M
	ah = Fn1181(m, c, bh, 1114111)
	a = m.M
	bi = ah << 3
	if bi == dr {
		goto aR
	}
	dS = *(*float64)(unsafe.Add(a, _consts[72]))
	bj = bg + base.I32_trunc_sat_f64_u(dS)
	bk = 3
	base.MemoryCopy(m, bj+c<<(uint(bk)%32), bj+(bh+c)<<(uint(bk)%32), bi)
aR:
	*(*int32)(unsafe.Add(a, _consts[71])) = ah + c
	ai = ah
	aj = bg
	goto X
e:
	dw = 0
	bm = Fn1018(m, 2, dw)
	a = m.M
	dU = *(*float64)(unsafe.Add(a, _consts[80]))
	bn = aj + bm*24 + base.I32_trunc_sat_f64_u(dU)
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = c
	bo = bm
	goto Y
S:
	bs = bq
	goto T
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1365(m, b+240, b+224, b+208, b+192)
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
	Fn1122(m, b+320, b+176)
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
	Fn2501(m, 42, 5200)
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
	Fn989(m, b+320, b+160)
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
	Fn1124(m, b+256, b+144, b+128)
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
	aq = Fn2594(m, b+112, b+96)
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
	as = Fn2607(m, b+48, b+32)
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
	at = Fn2607(m, b+16, b)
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
	ar = Fn2594(m, b+80, b+64)
	a = m.M
	if ar == 0 {
		goto j
	}
	c = float64(1)
	goto a
}
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	s = 4675406015791890432
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	Fn1271(m, b+336, b+208, b+192)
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
	Fn1090(m, l0, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
j:
	m.G0 = b + 352
	return
k:
	Fn2501(m, 42, 47056)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 46992)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2501(m, 42, 46920)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 7248)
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
	Fn1689(m, b+288, b+176, b+160, b+144, b+128)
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
	Fn1141(m, b+256, b+96, b+80)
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
	Fn1139(m, b+336, b+64, b+48, 378559351)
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
	Fn1241(m, b+336, b+32)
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
	ar = Fn2487(m, b+112)
	a = m.M
	l = ar
	goto q
}
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, ac, ad, ae, af, t, e, u, v, w, ag, ah, x, f, y, z int64
	var A, B, C, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, D, E, aw, ax, ay, az, aA, aB, F, G, aC, aD, k, aE, H int64
	var aF, aG, aH, aI, I, J, aJ, aK, aL, aM, aN, aO int64
	var aP, b, aQ, h, l, aR, c, K, aS, L, n, aT, aU, aV, aW, aX int32
	var aY, i, o, aZ, d, N, a0, O, p, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, q, ba, r, P, Q, R, bb, bc, bd, S, T, be, U, bf int32
	var bg, V, W, bh, j, bi, s, X, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, Y, Z, aa, ab, bs float64
	g = 0
	aP = m.G0
	b = aP - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ != 0 {
		goto i
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ad
i:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	h = b + 432
	l = b + 320
	aR = m.G0
	c = aR - 48
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if K == 6 {
		goto j
	}
	if K != 33 {
		goto k
	}
	aS = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, uint32(l)))
	n = L + base.I32_trunc_sat_f64_u(bm)
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if aT == aS {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aU != 0 {
		goto m
	}
l:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
d:
	v = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	Fn1221(m, h, c)
	a = m.M
g:
	m.G0 = c + 48
	bo = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(bo, float64(0)) != 0 {
		goto n
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	i = b + 432
	o = b + 304
	aZ = m.G0
	d = aZ - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if N == 6 {
		goto o
	}
	if N != 33 {
		goto p
	}
	a0 = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*float64)(unsafe.Add(a, uint32(o)))
	p = O + base.I32_trunc_sat_f64_u(bp)
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a1 == a0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a2 != 0 {
		goto r
	}
q:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = x
e:
	z = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	Fn1221(m, i, d)
	a = m.M
h:
	m.G0 = d + 48
	br = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(br, float64(0)) != 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = 7
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	q = Fn2481(m, a9, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	r = a7 + q
	*(*int64)(unsafe.Add(a, uint32(r))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	P = q + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto t
	}
	R = Q
u:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = R
	B = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(q)
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	Fn1139(m, b+416, b+288, b+272, 132808088)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	Fn1148(m, b+368, b+256, b+240)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	Fn2446(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if E != 1 {
		goto v
	}
	if D != 1 {
		goto c
	}
	if base.F64_ne(Y, Z) != 0 {
		goto c
	}
b:
	m.G0 = b + 448
	return
j:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(bn))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[81]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aY)>>4) & 1)
	goto g
k:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto g
m:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(L+aV)))
	if e == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
s:
	Fn2501(m, 42, 38072)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2501(m, 42, 38040)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*float64)(unsafe.Add(a, uint32(o)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+base.I32_trunc_sat_f64_u(bq))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[81]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(a6)>>4) & 1)
	goto h
p:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(O+a3)))
	if f == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = y
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn2482(m, d+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
a:
	return
t:
	R = P
	goto u
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn1251(m, b+432, b+128)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	G = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn1139(m, b+368, b+112, b+96, 132808088)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	aa = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+416))
	H = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if H != 1 {
		goto w
	}
	j = base.B2i32(k == 1) & base.F64_eq(aa, ab)
f:
	if base.B2i32(U != 33)&base.B2i32(uint32(U+-8) < 4294967294)|j != 1 {
		goto b
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	J = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn1139(m, b+400, b+48, b+32, 132808088)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if s&-129 == 67 {
		goto b
	}
	if s < 6 {
		goto b
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+400))
	X = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bs) != X) == X {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn1133(m, b+368, b+16, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
v:
	S = base.I32_wrap_i64(D)
	T = base.I32_wrap_i64(E)
	if T&-129 != 67 {
		goto x
	}
	if S&-129 == 67 {
		goto y
	}
x:
	if T != S {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Y) != base.I32_trunc_sat_f64_u(Z) {
		goto c
	}
	goto b
y:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	be = Fn2594(m, b+160, b+144)
	a = m.M
	if be != 0 {
		goto b
	}
	goto c
w:
	V = base.I32_wrap_i64(k)
	W = base.I32_wrap_i64(H)
	if W&-129 != 67 {
		goto z
	}
	if V&-129 == 67 {
		aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
		bh = Fn2594(m, b+80, b+64)
		a = m.M
		j = base.B2i32(bh != 0)
		goto f
	}
z:
	if W != V {
		j = 0
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(aa) == base.I32_trunc_sat_f64_u(ab))
	goto f
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1127(m, b+336, b+80, b+64)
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
	Fn1128(m, l0, b+32, b+16, b)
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
	Fn1121(m, b+320, b+160, b+144)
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
	Fn2501(m, 42, 37448)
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
	Fn1267(m, l0, b+128, b+112, b+96)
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
	Fn982(m, b+336, b+48)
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
	aB = Fn2594(m, b+288, b+272)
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
	Fn1086(m, b+320, b+224, b+208)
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
	Fn1121(m, b+320, b+256, b+240)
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
	Fn1121(m, b+304, b+192, b+176)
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
		Fn2482(m, c, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1321(m *base.Module) int32 {
	b := m.M
	var L, a, g, N, O, c, P, f, h, i, j, Q, R, S, T, U int32
	var V, W, X, Y, k int32
	var l, n, o, Z, aa, ab, p, d, q, ac, ad, ae, af, r, s, t int64
	var e, u, ag, ah, v, w, x, y, ai, aj, z, A, B, C, ak, al int64
	var D, E, F, G, am, an, H, I, J, K, ao, ap int64
	_ = Q
	L = m.G0
	a = L - 624
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[83]))
	if g != 0 {
		k = g
		goto b
	}
	N = *(*int32)(unsafe.Add(b, _consts[0]))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[84])))
	c = Fn2481(m, O, 7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = N + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474978283520
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	Q = 0
	*(*int32)(unsafe.Add(b, _consts[83])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(c)
	l = 4678229561652019200
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = o
	Z = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Z
	aa = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = l
	Fn1312(m, a+576, a+352, a+336, a+320, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 4678230661163646976
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = p
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d
	q = 4678231760675274752
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = q
	ac = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ad
	ae = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ae
	af = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = af
	Fn1519(m, a+576, a+304, a+288, a+272, a+256, 3)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = s
	t = 4678232860186902528
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = t
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	u = 4678233959698530304
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	ag = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ah
	Fn1519(m, a+576, a+240, a+224, a+208, a+192, 3)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 4676161380280172544
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = w
	x = 4678237258233413632
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = y
	ai = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aj
	Fn1312(m, a+576, a+176, a+160, a+144, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 4676159181256916992
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = A
	B = 4678235059210158080
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	ak = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = al
	Fn1312(m, a+576, a+128, a+112, a+96, 10)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 4676163579303428096
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = E
	F = 4678238357745041408
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	am = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = an
	Fn1312(m, a+576, a+80, a+64, a+48, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = 4676156982233661440
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = I
	J = 4678236158721785856
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = K
	ao = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ap
	Fn1312(m, a+576, a+32, a+16, a, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[83]))
	k = Y
b:
	m.G0 = a + 624
	return k
a:
	return 0
c:
	j = h
	goto d
}
func Fn1351(m *base.Module) int32 {
	b := m.M
	var N, a, e, O, P, c, Q, d, f, g, h, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, i int32
	var j, k, l, n, o, ae, p, q, r, s, af, ag, t, u, v, w int64
	var ah, ai, x, y, z, A, aj, ak, B, C, D, E, al, am, F, G int64
	var H, an, ao, ap, aq, ar, I, J, as, at, au, av, K, L, aw, ax int64
	var ay, az int64
	N = m.G0
	a = N - 704
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[89]))
	if e != 0 {
		i = e
		goto b
	}
	O = *(*int32)(unsafe.Add(b, _consts[0]))
	P = int32(*(*uint8)(unsafe.Add(b, _consts[90])))
	c = Fn2481(m, P, 7)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = O + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977759232
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[89])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(c)
	j = 4675406015791890432
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = j
	k = 4678927751535656960
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = o
	ae = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = k
	Fn1312(m, a+688, a+384, a+368, a+352, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 4663626947723526144
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = q
	r = 4678926652024029184
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	af = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ag
	Fn1312(m, a+688, a+336, a+320, a+304, 10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 4663635743816548352
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = u
	v = 4678928851047284736
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = w
	ah = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ai
	Fn1312(m, a+688, a+288, a+272, a+256, 10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 4676225151954583552
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = y
	z = 4678925552512401408
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = A
	aj = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ak
	Fn1312(m, a+688, a+240, a+224, a+208, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = C
	D = 4678929950558912512
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = E
	al = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = am
	Fn1312(m, a+688, a+192, a+176, a+160, 10)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4625196817309499392
	W = *(*int32)(unsafe.Add(b, _consts[91]))
	if W != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[91])) = 1
	F = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	Fn1129(m, a+688, a+144)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = 4644477853214179328
	Y = Fn1351(m)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(Y)
	H = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	an = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ar
	Fn1516(m, a+624, a+128, a+112, a+96, 0)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = I
	J = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = J
	as = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	Fn1312(m, a+688, a+80, a+64, a+48, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	K = 4674613267908263936
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = L
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	aw = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ax
	ay = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ay
	az = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = az
	Fn1312(m, a+688, a+32, a+16, a, 2)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, _consts[89]))
	i = ad
b:
	m.G0 = a + 704
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1354(m *base.Module) int32 {
	b := m.M
	var I, a, e, J, K, c, L, d, f, g, h, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, i int32
	var j, k, l, n, o, Z, p, q, r, s, aa, ab, t, u, v, w int64
	var ac, ad, x, y, z, A, ae, af, B, C, D, ag, ah, ai, aj, ak int64
	var E, F, al, am, an, ao, G, H, ap, aq, ar, as int64
	I = m.G0
	a = I - 624
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[92]))
	if e != 0 {
		i = e
		goto b
	}
	J = *(*int32)(unsafe.Add(b, _consts[0]))
	K = int32(*(*uint8)(unsafe.Add(b, _consts[47])))
	c = Fn2481(m, K, 7)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = J + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977169408
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[92])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(c)
	j = 4675406015791890432
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = j
	k = 4678935448117051392
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	Z = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	Fn1312(m, a+608, a+336, a+320, a+304, 10)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 4674863956559396864
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	r = 4678933249093795840
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	aa = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ab
	Fn1312(m, a+608, a+288, a+272, a+256, 10)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 4676225151954583552
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	v = 4678934348605423616
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	ac = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ad
	Fn1312(m, a+608, a+240, a+224, a+208, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = y
	z = 4678936547628679168
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	ae = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = af
	Fn1312(m, a+608, a+192, a+176, a+160, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = 4625196817309499392
	R = *(*int32)(unsafe.Add(b, _consts[93]))
	if R != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[93])) = 1
	B = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	Fn1129(m, a+608, a+144)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = 4644477853214179328
	T = Fn1354(m)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(T)
	D = 7
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	ag = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ak
	Fn1516(m, a+544, a+128, a+112, a+96, 0)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = E
	F = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = F
	al = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = E
	Fn1312(m, a+608, a+80, a+64, a+48, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	G = 4674617665954775040
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = H
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = H
	ap = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aq
	ar = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ar
	as = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = as
	Fn1312(m, a+608, a+32, a+16, a, 2)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[92]))
	i = Y
b:
	m.G0 = a + 624
	return i
a:
	return 0
c:
	h = f
	goto d
}
func Fn1555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, j, c, k, l, Q, R, S, v, T, U, n, o, V, W int32
	var X, w, Y, Z, aa, p, ab, ac, ad, ae, q, af, ag, ah int32
	var x, r, ai, f, y, s, aj, g, z, A float64
	var t, d, B, C, ak, al, D, E, am, an, ao, h, u, e, F, G int64
	var ap, aq, H, I, ar, as, at, i, J, K, au, av, aw, ax, ay, az int64
	var L, N, aA, aB, aC, aD, aE, aF, O int64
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
		goto k
	case 5:
		goto l
	default:
	}
	if k == 195 {
		goto d
	}
k:
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn1121(m, b+352, b+208, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(b)+360)))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+352))
	f = ai
	h = ao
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
		goto m
	case 5:
		goto n
	default:
	}
	if n == 195 {
		goto g
	}
m:
	F = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn1121(m, b+352, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	at = int64(*(*uint32)(unsafe.Add(a, uint32(b)+360)))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = aj
	i = at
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
		goto o
	}
	if p == 0 {
		goto p
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn1126(m, b+352, b+96, b+80, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
q:
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = A
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(q)
	if q == 72 {
		goto r
	}
	if q == 0 {
		goto s
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn1126(m, b+352, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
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
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	Fn1086(m, b+352, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
l:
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
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn1086(m, b+352, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
f:
	Fn2501(m, 42, 31296)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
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
p:
	Fn2501(m, 42, 42720)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn2578(m, base.I32_trunc_sat_f64_u(z), 1, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto q
i:
	Fn2501(m, 42, 31344)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 42720)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	Fn2578(m, base.I32_trunc_sat_f64_u(A), 2, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aL = Fn2607(m, b+112, b+96)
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
	aR = *(*int32)(unsafe.Add(a, _consts[76]))
	if aR <= o {
		x = -1
		goto j
	}
	aS = 0
	a0 = *(*float64)(unsafe.Add(a, _consts[78]))
	af = base.I32_trunc_sat_f64_u(a0)
	a1 = *(*float64)(unsafe.Add(a, _consts[77]))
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
	aV = Fn2607(m, b+48, b+32)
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
	aO = Fn2607(m, b+80, b+64)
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
	aY = Fn2607(m, b+16, b)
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
func Fn1605(m *base.Module, l0 int32, l1 int32) {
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
	Fn1063(m, b+176, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = aK
	goto d
p:
	Fn2501(m, 42, 2904)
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
	Fn989(m, b+176, b+96)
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
	y = Fn2607(m, b+80, b+64)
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
	Fn982(m, b+144, b+32)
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
	A = Fn2607(m, b+16, b)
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
	Fn989(m, b+176, b+48)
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
func Fn1680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, p, q, h, r, s, t, u, v, w, x, y, z, A, c, B int64
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, d, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, b, ah, ai, aj, ak, al, am, i, j, an, ao, ap, aq, ar, as int32
	var at, k, l, au, av, aw, f, ax, ay, az, g, aA, aB, aC int32
	var n, o, aD, aE float64
	_, _ = ay, aB
	e = 0
	ag = m.G0
	b = ag - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ah + -12 {
	case 0:
		goto f
	default:
	case 19:
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn2612(m, b+432, b+128, 6280, 1482344)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ar == 6 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn1681(m, b+384, b+112, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
d:
	m.G0 = b + 512
	return
e:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto d
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	Fn1395(m, b+448, b+160, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
i:
	az = m.G0
	g = az - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(g))) = 16784570
	aA = *(*int32)(unsafe.Add(a, _consts[65]))
	aB = Fn2475(m, aA, 16784588, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aw = m.G0
	f = aw - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(f))) = 16784570
	ax = *(*int32)(unsafe.Add(a, _consts[65]))
	ay = Fn2475(m, ax, 16784588, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	Fn1440(m, l0, b+368, b+352)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
f:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	Fn1507(m, b+400, b+336)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(h+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+400))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
l:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	Fn2612(m, b+416, b+304, 6280, 1482272)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if ak == 6 {
		goto m
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	Fn1681(m, b+384, b+288, b+272, b+256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
n:
	F = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	goto e
k:
	if h == 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	ai = Fn2487(m, b+320)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto l
a:
	return
m:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+416))
	i = base.I32_trunc_sat_f64_u(aD)
	j = *(*int32)(unsafe.Add(a, uint32(am+i)))
	if 1843 <= uint32(j) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	an = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[94])))
	m.T0[an].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(i)|4294967296, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto n
h:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+432))
	k = base.I32_trunc_sat_f64_u(aE)
	l = *(*int32)(unsafe.Add(a, uint32(at+k)))
	if 1843 <= uint32(l) {
		goto i
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	au = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[94])))
	m.T0[au].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(k)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, p, q, h, r, s, t, u, v, w, x, y, z, A, B, C int64
	var d, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, b, at, au, av, aw, ax, ay, i, j, az, aA, aB, aC, aD, aE int32
	var aF, k, l, aG, aH, aI, f, aJ, aK, aL, g, aM, aN, aO int32
	var n, o, aP, aQ float64
	_, _ = aK, aN
	c = 0
	as = m.G0
	b = as - 560
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch at + -12 {
	case 0:
		goto f
	default:
	case 19:
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn2612(m, b+496, b+144, 6288, 1482776)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aD == 6 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn1688(m, b+448, b+128, b+112, b+96, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
d:
	m.G0 = b + 560
	return
e:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto d
b:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn1397(m, b+512, b+192, b+176, b+160)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
i:
	aL = m.G0
	g = aL - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(g))) = 16784570
	aM = *(*int32)(unsafe.Add(a, _consts[65]))
	aN = Fn2475(m, aM, 16784588, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = m.G0
	f = aI - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(f))) = 16784570
	aJ = *(*int32)(unsafe.Add(a, _consts[65]))
	aK = Fn2475(m, aJ, 16784588, f)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	Fn1375(m, l0, b+432, b+416, b+400)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
f:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	Fn1507(m, b+464, b+384)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(h+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+464))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
l:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	Fn2612(m, b+480, b+352, 6288, 1482704)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if aw == 6 {
		goto m
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	Fn1688(m, b+448, b+336, b+320, b+304, b+288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
n:
	J = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	goto e
k:
	if h == 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	au = Fn2487(m, b+368)
	a = m.M
	if au == 0 {
		goto b
	}
	goto l
a:
	return
m:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+480))
	i = base.I32_trunc_sat_f64_u(aP)
	j = *(*int32)(unsafe.Add(a, uint32(ay+i)))
	if 1843 <= uint32(j) {
		goto j
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	az = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[94])))
	m.T0[az].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(i)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto n
h:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	k = base.I32_trunc_sat_f64_u(aQ)
	l = *(*int32)(unsafe.Add(a, uint32(aF+k)))
	if 1843 <= uint32(l) {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	aG = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[94])))
	m.T0[aG].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(k)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2590(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bV, b, g, h, v, bW, bX, bY, bZ, e, c, n, ay, az, b0, i int32
	var o, b1, b2, b3, L, b4, aA, N, w, b5, b6, aB, b7, b8, b9, ca int32
	var aC, aD, O, x, cb, cc, cd, aE, ce, j, p, cf, cg, ch, P, ci int32
	var aF, Q, y, cj, ck, aG, cl, cm, cn, co, q, cp, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, cq, k, r, cr, cs, ct, R, cu, aP, S, z, cv int32
	var cw, aQ, cx, cy, cz, cA, aR, aS, T, A, cB, cC, cD, aT, cE, l int32
	var s, cF, cG, cH, U, cI, aU, V, B, cJ, cK, aV, cL, cM, cN, cO int32
	var d, f, aW, aX, aY, W, X, aZ, C, D, E, cP, a0, cQ, a1, cR int32
	var cS, Y, Z, a2, aa, ab, a3, cT, a4, a5, a6, cU, a7, ac, ad, F int32
	var ae, G, cV, a8, cW, a9, cX, cY, af, ag, ba, bb, ah, ai, bc, cZ int32
	var bd, be, c0, t, bf, bg, c1, c2, c3, bh, c4, bi, c5, aj, c6, c7 int32
	var c8 int32
	var c9, da float64
	var ak, bj, db, dc, bk, al, dd, de, bl, bm, am, bn, an, bo, bp, H int64
	var bq, br, bs, df, dg, dh, bt, ao, di, dj, bu, bv, ap, bw, aq, bx int64
	var by, I, bz, bA, bB, dk, dl, dm, bC, ar, dn, do, bD, bE, as, bF int64
	var at, bG, bH, J, bI, bJ, bK, dp, dq, dr, bL, au, ds, dt, bM, bN int64
	var av, bO, aw, bP, bQ, K, bR, bS, bT, du, ax, u, bU, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD int64
	_, _, _, _, _, _, _, _, _, _, _, _ = b2, b7, ca, cg, cl, co, cs, cx, cA, cG, cL, cO
	bV = m.G0
	b = bV - 112
	m.G0 = b
	c9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = base.I32_trunc_sat_f64_u(c9)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(da)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 58 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bX = *(*int32)(unsafe.Add(a, uint32(v+bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bZ = *(*int32)(unsafe.Add(a, uint32(v+bY)))
	if 1023 < uint32(bX+bZ) {
		goto q
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	e = *(*int32)(unsafe.Add(a, uint32(v+h)))
	c = *(*int32)(unsafe.Add(a, uint32(v+g)))
	n = e + c
	if ak != 195 {
		goto g
	}
	if bj != 195 {
		goto g
	}
	ay = n + 4
	if uint32(ay) < 8193 {
		goto r
	}
	az = 195
	b0 = m.G0
	i = b0 - 32
	m.G0 = i
	o = ay
h:
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	if b1 != 0 {
		goto s
	}
	Fn2505(m)
	a = m.M
	goto h
i:
	m.G0 = b + 112
	return
f:
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dD
	Fn2589(m, l0, b+16, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	goto i
q:
	bf = 0
	bg = Fn2481(m, bf, bf)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(bg+c3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = Fn2481(m, c2, 58)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	bi = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bh + c5
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(bh)
	bU = 58
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	dv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	Fn2589(m, b+80, b+48, b+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dz
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	goto i
g:
	aM = n << 1
	aN = aM + 4
	if uint32(aN) < 8193 {
		goto t
	}
	aO = 67
	cq = m.G0
	k = cq - 32
	m.G0 = k
	r = aN
j:
	cr = *(*int32)(unsafe.Add(a, _consts[3]))
	if cr != 0 {
		goto u
	}
	Fn2505(m)
	a = m.M
	goto j
d:
	cp = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = aH + q
	*(*int32)(unsafe.Add(a, uint32(aI))) = n
	if c == cp {
		goto v
	}
	aJ = 4
	base.MemoryCopy(m, aI+aJ, aH+g+aJ, c)
v:
	if e == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = 4
	base.MemoryCopy(m, aK+q+c+aL, aK+h+aL, e)
w:
	u = 195
	t = q
	goto a
r:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+11)>>3))+uint32(_consts[62]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[10]))))
	O = aC * 12
	x = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[11])))
	cb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12])))
	if uint32(cb) <= uint32(x) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[11]))) = x + aD
	cc = *(*int32)(unsafe.Add(a, _consts[13]))
	cd = 195
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(x)>>4)))) = uint8(cd)
	q = x
	goto d
y:
	q = aB
	goto d
z:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b8
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	df = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(df) >> 20)
	b9 = *(*int32)(unsafe.Add(a, _consts[65]))
	ca = Fn2475(m, b9, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11]))) = w + aA
	b6 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(w)>>4)))) = uint8(az)
	aB = w
	goto k
s:
	b2 = 0
	db = *(*int64)(unsafe.Add(a, _consts[66]))
	dc = *(*int64)(unsafe.Add(a, _consts[67]))
	bk = db + dc
	al = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	dd = *(*int64)(unsafe.Add(a, _consts[69]))
	if dd < 51 {
		an = al
		goto B
	}
	de = *(*int64)(unsafe.Add(a, _consts[70]))
	bl = de << 1
	bm = 134217728
	if bl < bm {
		goto C
	}
	am = bm
D:
	if al < am {
		goto E
	}
	bn = al
F:
	an = bn
B:
	bo = 134217728
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(bp) < uint64(bo) {
		goto G
	}
	H = 0
H:
	bq = 1048576
	if uint64(bq) < uint64(H) {
		goto I
	}
	br = bq
J:
	if uint64(H) < uint64(an) {
		goto K
	}
	bs = an
L:
	if bk < bs {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2524(m, bk)
	a = m.M
M:
	if uint32(o) < 8193 {
		goto N
	}
	b3 = Fn2525(m, o, az)
	a = m.M
	aB = b3
	goto k
C:
	am = bl
	goto D
E:
	bn = am
	goto F
G:
	H = int64(uint64(bo-bp) >> 2)
	goto H
I:
	br = H
	goto J
K:
	bs = br
	goto L
N:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[62]))))
	b4 = Fn2523(m, L)
	a = m.M
	if b4 == 0 {
		goto z
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[10]))))
	N = L * 12
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	if uint32(b5) <= uint32(w) {
		o = aA
		goto h
	}
	goto A
x:
	aE = 195
	ce = m.G0
	j = ce - 32
	m.G0 = j
	p = aD
l:
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	if cf != 0 {
		goto O
	}
	Fn2505(m)
	a = m.M
	goto l
P:
	q = aG
	goto d
Q:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cm
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	dk = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dk) >> 20)
	cn = *(*int32)(unsafe.Add(a, _consts[65]))
	co = Fn2475(m, cn, 16784746, j)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11]))) = y + aF
	ck = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(y)>>4)))) = uint8(aE)
	aG = y
	goto m
O:
	cg = 0
	dg = *(*int64)(unsafe.Add(a, _consts[66]))
	dh = *(*int64)(unsafe.Add(a, _consts[67]))
	bt = dg + dh
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	di = *(*int64)(unsafe.Add(a, _consts[69]))
	if di < 51 {
		aq = ao
		goto S
	}
	dj = *(*int64)(unsafe.Add(a, _consts[70]))
	bu = dj << 1
	bv = 134217728
	if bu < bv {
		goto T
	}
	ap = bv
U:
	if ao < ap {
		goto V
	}
	bw = ao
W:
	aq = bw
S:
	bx = 134217728
	by = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(by) < uint64(bx) {
		goto X
	}
	I = 0
Y:
	bz = 1048576
	if uint64(bz) < uint64(I) {
		goto Z
	}
	bA = bz
aa:
	if uint64(I) < uint64(aq) {
		goto ab
	}
	bB = aq
ac:
	if bt < bB {
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2524(m, bt)
	a = m.M
ad:
	if uint32(p) < 8193 {
		goto ae
	}
	ch = Fn2525(m, p, aE)
	a = m.M
	aG = ch
	goto m
T:
	ap = bu
	goto U
V:
	bw = ap
	goto W
X:
	I = int64(uint64(bx-by) >> 2)
	goto Y
Z:
	bA = I
	goto aa
ab:
	bB = bA
	goto ac
ae:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[62]))))
	ci = Fn2523(m, P)
	a = m.M
	if ci == 0 {
		goto Q
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[10]))))
	Q = P * 12
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
	cj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	if uint32(cj) <= uint32(y) {
		p = aF
		goto l
	}
	goto R
e:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = f + d
	*(*int32)(unsafe.Add(a, uint32(aW))) = n
	aX = aW + 4
	if ak != 195 {
		goto af
	}
	if c == 0 {
		goto c
	}
	aY = c & 3
	if uint32(c) < 4 {
		Z = 0
		goto ag
	}
	W = d
	X = g
	aZ = 0
ah:
	C = f + W
	D = 4
	E = f + X
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(E+D))))
	*(*uint16)(unsafe.Add(a, uint32(C+D))) = uint16(cP)
	a0 = 6
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+5))))
	*(*uint16)(unsafe.Add(a, uint32(C+a0))) = uint16(cQ)
	a1 = 8
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(E+a0))))
	*(*uint16)(unsafe.Add(a, uint32(C+a1))) = uint16(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(E+7))))
	*(*uint16)(unsafe.Add(a, uint32(C+10))) = uint16(cS)
	Y = aZ + D
	if c&-4 != Y {
		W = W + a1
		X = X + D
		aZ = Y
		goto ah
	}
	if aY == 0 {
		goto c
	}
	Z = Y
ag:
	a2 = 4
	aa = Z + g + f + a2
	ab = d + Z<<1 + f + a2
	a3 = aY
ai:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(cT)
	a4 = a3 + -1
	if a4 != 0 {
		aa = aa + 1
		ab = ab + 2
		a3 = a4
		goto ai
	}
c:
	if bj != 195 {
		goto aj
	}
	ax = 67
	if e == 0 {
		u = ax
		t = d
		goto a
	}
	a6 = e & 3
	cU = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e) < 4 {
		ag = cU
		goto ak
	}
	ac = 0
	ad = f + c<<1
al:
	F = ad + d
	ae = 4
	G = a7 + h + ac
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(G+ae))))
	*(*uint16)(unsafe.Add(a, uint32(F+ae))) = uint16(cV)
	a8 = 6
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	*(*uint16)(unsafe.Add(a, uint32(F+a8))) = uint16(cW)
	a9 = 8
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(G+a8))))
	*(*uint16)(unsafe.Add(a, uint32(F+a9))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	*(*uint16)(unsafe.Add(a, uint32(F+10))) = uint16(cY)
	af = ac + ae
	if e&-4 != af {
		ac = af
		ad = ad + a9
		goto al
	}
	if a6 == 0 {
		u = ax
		t = d
		goto a
	}
	ag = af
ak:
	ba = 1
	bb = 4
	ah = d + ag<<(uint(ba)%32) + c<<(uint(ba)%32) + f + bb
	ai = ag + h + a7 + bb
	bc = a6
am:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(cZ)
	bd = bc + -1
	if bd != 0 {
		ah = ah + 2
		ai = ai + 1
		bc = bd
		goto am
	}
	u = ax
	t = d
	goto a
t:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM+11)>>3))+uint32(_consts[62]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[10]))))
	T = aR * 12
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	cB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	if uint32(cB) <= uint32(A) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11]))) = A + aS
	cC = *(*int32)(unsafe.Add(a, _consts[13]))
	cD = 67
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(A)>>4)))) = uint8(cD)
	d = A
	goto e
ao:
	d = aQ
	goto e
ap:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	dp = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dp) >> 20)
	cz = *(*int32)(unsafe.Add(a, _consts[65]))
	cA = Fn2475(m, cz, 16784746, k)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = k + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11]))) = z + aP
	cw = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(z)>>4)))) = uint8(aO)
	aQ = z
	goto n
u:
	cs = 0
	dl = *(*int64)(unsafe.Add(a, _consts[66]))
	dm = *(*int64)(unsafe.Add(a, _consts[67]))
	bC = dl + dm
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	dn = *(*int64)(unsafe.Add(a, _consts[69]))
	if dn < 51 {
		at = ar
		goto ar
	}
	do = *(*int64)(unsafe.Add(a, _consts[70]))
	bD = do << 1
	bE = 134217728
	if bD < bE {
		goto as
	}
	as = bE
at:
	if ar < as {
		goto au
	}
	bF = ar
av:
	at = bF
ar:
	bG = 134217728
	bH = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(bH) < uint64(bG) {
		goto aw
	}
	J = 0
ax:
	bI = 1048576
	if uint64(bI) < uint64(J) {
		goto ay
	}
	bJ = bI
az:
	if uint64(J) < uint64(at) {
		goto aA
	}
	bK = at
aB:
	if bC < bK {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2524(m, bC)
	a = m.M
aC:
	if uint32(r) < 8193 {
		goto aD
	}
	ct = Fn2525(m, r, aO)
	a = m.M
	aQ = ct
	goto n
as:
	as = bD
	goto at
au:
	bF = as
	goto av
aw:
	J = int64(uint64(bG-bH) >> 2)
	goto ax
ay:
	bJ = J
	goto az
aA:
	bK = bJ
	goto aB
aD:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[62]))))
	cu = Fn2523(m, R)
	a = m.M
	if cu == 0 {
		goto ap
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[10]))))
	S = R * 12
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	cv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	if uint32(cv) <= uint32(z) {
		r = aP
		goto j
	}
	goto aq
an:
	aT = 67
	cE = m.G0
	l = cE - 32
	m.G0 = l
	s = aS
o:
	cF = *(*int32)(unsafe.Add(a, _consts[3]))
	if cF != 0 {
		goto aE
	}
	Fn2505(m)
	a = m.M
	goto o
aF:
	d = aV
	goto e
aG:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cM
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	du = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(du) >> 20)
	cN = *(*int32)(unsafe.Add(a, _consts[65]))
	cO = Fn2475(m, cN, 16784746, l)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = l + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11]))) = B + aU
	cK = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(B)>>4)))) = uint8(aT)
	aV = B
	goto p
aE:
	cG = 0
	dq = *(*int64)(unsafe.Add(a, _consts[66]))
	dr = *(*int64)(unsafe.Add(a, _consts[67]))
	bL = dq + dr
	au = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	ds = *(*int64)(unsafe.Add(a, _consts[69]))
	if ds < 51 {
		aw = au
		goto aI
	}
	dt = *(*int64)(unsafe.Add(a, _consts[70]))
	bM = dt << 1
	bN = 134217728
	if bM < bN {
		goto aJ
	}
	av = bN
aK:
	if au < av {
		goto aL
	}
	bO = au
aM:
	aw = bO
aI:
	bP = 134217728
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	if uint64(bQ) < uint64(bP) {
		goto aN
	}
	K = 0
aO:
	bR = 1048576
	if uint64(bR) < uint64(K) {
		goto aP
	}
	bS = bR
aQ:
	if uint64(K) < uint64(aw) {
		goto aR
	}
	bT = aw
aS:
	if bL < bT {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	Fn2524(m, bL)
	a = m.M
aT:
	if uint32(s) < 8193 {
		goto aU
	}
	cH = Fn2525(m, s, aT)
	a = m.M
	aV = cH
	goto p
aJ:
	av = bM
	goto aK
aL:
	bO = av
	goto aM
aN:
	K = int64(uint64(bP-bQ) >> 2)
	goto aO
aP:
	bS = K
	goto aQ
aR:
	bT = bS
	goto aS
aU:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[62]))))
	cI = Fn2523(m, U)
	a = m.M
	if cI == 0 {
		goto aG
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[10]))))
	V = U * 12
	B = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[11])))
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	if uint32(cJ) <= uint32(B) {
		s = aU
		goto o
	}
	goto aH
af:
	a5 = c << 1
	if a5 == 0 {
		goto c
	}
	base.MemoryCopy(m, aX, f+g+4, a5)
	goto c
aj:
	be = e << 1
	if be == 0 {
		goto aV
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aX+c<<1, c0+h+4, be)
aV:
	u = 67
	t = d
	goto a
b:
	return
}
func Fn2653(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
