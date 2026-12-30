package p76

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p75"
	"math"
	"unsafe"
)

func Fn34(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, o, d, f, Q, g, k, R, p, q, r, S, T int32
	var U, V, W, X, Y, Z, l, aa, s, h, ab, i, n, ac, t, u int32
	var v, ad, w, ae, af, ag, x, ah, y, ai, aj int32
	var e, ak, al, am, an, z, A, ao, ap, B, C, D, aq, ar, as, at int64
	var au, E, F, G, av, aw, ax, ay, az, H, I, aA, j, J, c, K int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, L int64
	var aO, aP, aQ, aR, aS, aT, aU, aV float64
	N = m.G0
	b = N - 4576
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+352)) < 131073 {
		goto b
	}
	Fn1427(m, b+352)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ak == 7 {
		goto g
	}
	f = o
h:
	if f == 0 {
		g = o
		goto i
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = Q
i:
	if g == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(k)>>16) != g {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	p = d + R
	q = k & 65535
	r = q << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = al
	aP = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = aP
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	Fn530(m, b+336, b+240)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if U != 7 {
		goto k
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto d
	}
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	Fn533(m, b+2400, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C
	if 33030144 <= uint32(b+2400) {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+2400)) < 131073 {
		goto e
	}
	Fn1427(m, b+2400)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = D
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn3806(m, b+4544, b+208, 96928, 1256624)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if as != 1 {
		goto l
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if base.F64_eq(aR, float64(9)) != 0 {
		l = b + 4528
		goto m
	}
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn3806(m, b+4560, b+192, 156784, 1256696)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = b + 4560
m:
	E = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn3806(m, b+288, b+176, 157400, 1433960)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	if base.I32_wrap_i64(G) != 7 {
		goto n
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto d
	}
n:
	s = 0
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aw == 7 {
		goto o
	}
	h = s
p:
	if h == 0 {
		i = s
		goto q
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ab
q:
	if i == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[9])))
	if int32(uint32(n)>>16) != i {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	t = d + ac
	u = n & 65535
	v = u << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ax
	aU = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = aU
r:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	w = d + l1
	aV = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aV
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn3806(m, b+2400, b+144, 146088, 1307456)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	x = Fn3674(m, af, 6)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	y = x + ah
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 220
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(x)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = J
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	Fn529(m, b+4496, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
t:
	m.G0 = b + 4576
	return
a:
	return
g:
	f = base.I32_trunc_sat_f64_u(aO)
	goto h
c:
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	Fn1554(m, b+2400, b+256, 172672, 1433888)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
o:
	h = base.I32_trunc_sat_f64_u(aT)
	goto p
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn1554(m, b+2400, b+160, 172672, 1434032)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
s:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto t
}
func Fn120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, V, b, w, g, h, i, x, W, X, Y, Z, c, aa, ab, ac int32
	var j, k, l, ad, ae, af, ag, y, z, ah, ai, A, p, q, n, B int32
	var aj, ak, C, al, D, am, E, F, d, e, f, G, an, ao, ap, aq int32
	var H, ar, as, at, au, av, r, s, t, aw, I, J, u, K, L, ax int32
	var v, ay, az, aA, aB int32
	var N, aC, aD, O, aE, aF, P, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, Q, R, S, aR, aS, aT, aU, aV, aW, T, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, U, a6, a7 int64
	var a8, a9, ba, bb, bc, bd float64
	_, _, _ = ai, aj, ap
	o = 0
	V = m.G0
	b = V - 2432
	m.G0 = b
	w = -1
	g = o
	h = o
	i = o
	x = o
i:
	if w == 1 {
		d = g
		e = h
		f = i
		G = x
		goto c
	}
	if 33030144 <= uint32(b+368) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+368)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = i
	Fn1427(m, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = Y
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Z + l1
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = 4681193295244689408
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = i
	Fn3723(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = i
	Fn93(m, b+280, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Fn94(m, b+264, l1, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a8
	j = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn3806(m, b+248, b+144, 85736, 1395872)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+248))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	ba = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a9
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	bb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bb
	if P != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = l
	Fn3694(m, 42, 85048)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2432
	return
k:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto b
l:
	if T == 0 {
		goto m
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto b
a:
	aw = int32(m.ExcTag)
	a3 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aw == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if G != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = f
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	Fn108(m, b+216, l1, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 2
	ao = *(*int32)(unsafe.Add(a, _consts[25]))
	H = ao
q:
	*(*int32)(unsafe.Add(a, _consts[25])) = H + -1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	bc = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bc
	if S != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = f
	Fn3694(m, 42, 85048)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = l
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	Fn1559(m, b+232, b+128, 85736, b+112, 1395944, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	z = y + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	if y < ah {
		D = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = l
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	p = *(*int32)(unsafe.Add(a, _consts[26]))
	if A <= p {
		B = p
		goto s
	}
	q = p
t:
	if q != 0 {
		goto u
	}
	n = 8
v:
	if n < A {
		q = n
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = n
	B = n
s:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[27]))
	C = Fn1423(m, ak, B*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = C
	if C != 0 {
		goto w
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = *(*int32)(unsafe.Add(a, _consts[27]))
	E = am + D*164 + -164
	F = b + 180
	if F == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	d = k
	e = j
	f = l
	G = 0
	goto c
w:
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	D = al
	goto f
u:
	n = q << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[25]))
	Q = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 1
	H = aq
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = f
	aR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	Fn1559(m, b+184, b+64, 85736, b+48, 1396088, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if at != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	Fn3692(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+316))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if av != 2 {
		goto l
	}
	if T == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = f
	aX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto g
	}
	if s&2147483519 == 67 {
		goto g
	}
	bd = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bd) != 0) != 0 {
		t = r
		goto z
	}
g:
	t = b + 16
z:
	a1 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
n:
	I = int32(a3)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 180
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if L == 0 {
		goto h
	}
	if K == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if ax == K {
		goto A
	}
	v = 0
B:
	if v != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2428))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2424))
		aA = *(*int32)(unsafe.Add(a, uint32(b)+2420))
		w = v
		g = az
		h = aA
		i = ay
		x = J
		goto i
	}
	Fn21(m, u, J)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	v = L
	goto B
m:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto b
}
func Fn258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, J, K, c, l, L, n, o, p, N, q, r int32
	var O, P, Q, R, S, T, U, V, W, X int32
	var h, Y, Z, aa, ab, ac, ad, s, ae, af, ag, ah, ai, aj, ak, t int64
	var u, d, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, v, w int64
	var e, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, i, aP, aQ, x int64
	var y, z, g, A, j, B, aR, f, C, k, D, aS, aT, aU, aV, aW float64
	var E float64
	F = m.G0
	b = F - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+576)) < 131073 {
		goto b
	}
	Fn1427(m, b+576)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	Fn3806(m, b+544, b+368, 147936, 1665800)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	Fn3806(m, b+512, b+352, 123240, 1665872)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	ae = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = y
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	c = K + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	z = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = base.I64_extend_i32_u(l) & 255
	if s == 1 {
		n = b + 544
		goto e
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	Fn1523(m, b+464, b+336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = b + 464
e:
	g = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
g:
	if l&255 == 1 {
		f = z
		goto h
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	Fn1523(m, b+448, b+320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = aR
h:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	if O != 1 {
		goto k
	}
	aS = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	if base.F64_eq(aS, base.F64_convert_i32_s(r&p)) != 0 {
		goto l
	}
k:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn240(m, b+464, l1, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aT
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	aU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aU
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	Fn488(m, b+464, l1, b+176, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn241(m, b+464, l1, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
m:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	Fn3806(m, b+528, b+48, 150192, 1665944)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if U == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	Fn1559(m, b+512, b+32, 159616, b+16, 1666016, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+560))
	i = int64(*(*uint32)(unsafe.Add(a, uint32(b)+568)))
	if i != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn259(m, b+544, l1, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2624
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		o = 0
		goto o
	}
	A = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), A)), g)
	if base.F64_lt(j, float64(0)) != 0 {
		goto p
	}
	B = j
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
o:
	p = o
	goto g
p:
	B = base.F64_add(j, A)
	goto q
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		q = 0
		goto r
	}
	C = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), C)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto s
	}
	D = k
t:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
r:
	r = q
	goto j
s:
	D = base.F64_add(k, C)
	goto t
l:
	aV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aV
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	aW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aW
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	Fn488(m, b+464, l1, b+304, b+288, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	goto m
n:
	Fn3694(m, 42, 85048)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = E
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn3723(m, l1)
	a = m.M
	goto d
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, d, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V int32
	var c, W, X, Y, Z, e, aa, ab, ac, ad, f, ae, af, ag, ah, ai int64
	var aj, ak, al, h, i, am, an, ao, ap, j, k, aq, ar, as, at, l int64
	var au, av, aw, ax, n, o, ay, az, aA, aB, aC, aD, aE, p, aF, aG int64
	var aH, aI int64
	var g, q, aJ, r, aK, aL, s, t, aM, u float64
	_ = E
	v = m.G0
	b = v - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+464)) < 131073 {
		goto d
	}
	Fn1427(m, b+464)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	d = y + l1
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	z = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = uint8(z)
	Fn3723(m, l1)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Fn534(m, b+336, l1, b+288)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Z
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if e != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		goto e
	}
k:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	Fn364(m, b+432, b+272)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if C != 7 {
		goto l
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto b
	}
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	Fn3806(m, b+448, b+256, 86328, 1189808)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = *(*int64)(unsafe.Add(a, uint32(b)+456))
	E = base.B2i32(f != 1)
	if f != 1 {
		goto f
	}
	if base.F64_ne(r, float64(13)) != 0 {
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn365(m, l2, b+240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G != 7 {
		goto m
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto b
	}
m:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
c:
	m.G0 = b + 2512
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	Fn3723(m, l1)
	a = m.M
	goto g
e:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = q
	if uint32(base.I32_wrap_i64(e)) < 3 {
		goto g
	}
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	V = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = 0
	goto h
f:
	if f != 1 {
		goto i
	}
	if base.F64_ne(r, float64(31)) != 0 {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn366(m, l2, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I != 7 {
		goto n
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto b
	}
n:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto c
i:
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	i = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	J = Fn3804(m, b+208, b+192)
	a = m.M
	if J == 0 {
		goto o
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	Fn3806(m, b+336, b+176, 147208, 1190600)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	Fn3806(m, b+416, b+160, 91560, 1190672)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn3806(m, b+400, b+144, 149152, 1190744)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn3806(m, b+384, b+128, 155504, 1190816)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(l+-1) {
		goto p
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+384))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto j
	}
	goto b
o:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	U = Fn3804(m, b+16, b)
	a = m.M
	if U != 0 {
		goto e
	}
	goto b
j:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn3806(m, b+368, b+96, 86328, 1190888)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	R = Fn3804(m, b+80, b+64)
	a = m.M
	if R != 0 {
		goto q
	}
	u = float64(0)
	p = 7
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	goto c
p:
	if l == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	P = Fn3680(m, b+112)
	a = m.M
	if P == 0 {
		goto b
	}
	goto j
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn3806(m, b+352, b+48, 147208, 1190960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn3806(m, b+336, b+32, 96992, 1191032)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+336))
	u = aM
	p = aE
	goto r
}
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, S, T, U, V, W, X, g int32
	var l, n, Y, Z, aa int32
	var c, o, ab, ac, ad, ae, h, af, ag, ah, ai, aj, p, q, ak, al int64
	var i, am, r, an, ao, ap, aq, s, ar, as, at, au, t, av, aw, ax int64
	var ay, az, d, u, aA, aB, aC, aD, aE, aF, v, w, aG, aH, aI, aJ int64
	var x, aK int64
	var y, z, A, B, j, C, D, E, F, G, H, k, aL, e, I, f float64
	J = m.G0
	b = J - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+368)) < 131073 {
		goto h
	}
	Fn1427(m, b+368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(o+-1) {
		goto n
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
o:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	Fn3806(m, b+336, b+256, 156152, 1198808)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	if 1 < uint64(h+-1) {
		goto p
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+336))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto d
	}
q:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	Fn3806(m, b+2416, b+224, 156176, 1198880)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	Fn2475(m, b+320, b+208, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	if 1 < uint64(i+-1) {
		goto r
	}
	j = float64(0)
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(C, j)|base.F64_lt(C, j) == 1 {
		goto i
	}
	d = 195
	e = j
e:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l2))) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	I = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if d != 1 {
		goto s
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(e, I) != 0 {
		goto b
	}
	f = float64(0)
f:
	x = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = f
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
j:
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
n:
	if o == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	N = Fn3680(m, b+272)
	a = m.M
	if N != 0 {
		goto o
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto j
p:
	if h == 0 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	P = Fn3680(m, b+240)
	a = m.M
	if P != 0 {
		goto q
	}
	goto d
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn458(m, b+2416, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(s+-1) {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto k
	}
l:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn3806(m, b+304, b+96, 3152, 1199168)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = b + 304
u:
	az = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aL = *(*float64)(unsafe.Add(a, uint32(g)))
	d = az
	e = aL
	goto e
r:
	D = float64(0)
	r = 195
	if i == 0 {
		d = r
		e = D
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	S = Fn3680(m, b+176)
	a = m.M
	if S == 0 {
		d = r
		e = D
		goto e
	}
	goto i
k:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn3806(m, b+304, b+128, 120480, 1199096)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(t+-1) {
		goto v
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+304))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto g
	}
	k = float64(560)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = k
	g = b + 288
	goto u
t:
	if s == 0 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	U = Fn3680(m, b+144)
	a = m.M
	if U == 0 {
		goto l
	}
	goto k
g:
	k = float64(568)
	goto m
v:
	if t == 0 {
		goto g
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	W = Fn3680(m, b+112)
	a = m.M
	if W == 0 {
		goto g
	}
	k = float64(560)
	goto m
b:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn3806(m, b+2416, b+48, 156208, 1199240)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn2464(m, b+2416, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = float64(1)
	goto f
s:
	l = base.I32_wrap_i64(u)
	n = base.I32_wrap_i64(d)
	if n&-129 != 67 {
		goto w
	}
	if l&-129 == 67 {
		goto x
	}
w:
	if n != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(I) {
		goto b
	}
	f = float64(0)
	goto f
x:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Y = Fn3787(m, b+80, b+64)
	a = m.M
	if Y == 0 {
		goto b
	}
	f = float64(0)
	goto f
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var F, a, G, H, I, J, K, L, N, O, P, Q, f, R, S, d int32
	var T, U, V, e, W, X int32
	var c, Y, Z, g, aa, ab, ac, ad, h, i, ae, af, j, k, ag, ah int64
	var ai, aj, ak, al, am, l, n, o, an, ao, ap, aq, p, q, ar, as int64
	var at, au, r, s, av, aw, ax, ay, az, aA, t, u, aB, aC, v, w int64
	var x, aD, aE, aF, y, z, A, B, C, aG int64
	var D, E, aH, aI, aJ, aK float64
	F = m.G0
	a = F - 4688
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(G-(a+544)) < 131073 {
		goto e
	}
	Fn1427(m, a+544)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Z
	Fn448(m, a+528, a, a+352)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if 1 < uint64(g+-1) {
		goto h
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+528))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d&-129 != 67 {
		goto i
	}
	at = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = au
j:
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = 37
	V = *(*int32)(unsafe.Add(b, _consts[0]))
	e = V + l1
	aJ = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = aJ
	v = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	w = 4684238942453628928
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = x
	aD = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	aF = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aF
	Fn2486(m, a+2640, a+80, a+64, a+48)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = z
	aK = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = aK
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = B
	C = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	aG = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aG
	Fn2486(m, l0, a+32, a+16, a)
	b = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = a + 4688
		return
	}
a:
	return
f:
	ac = *(*int64)(unsafe.Add(b, _consts[42]))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ac
	ad = *(*int64)(unsafe.Add(b, _consts[43]))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ad
	Fn3806(m, a+512, a+320, 84560, 1546640)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	Fn3806(m, a+480, a+304, 84576, 1546712)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = af
	Fn447(m, a+464, a+288)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	k = 4686560836133584896
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	ag = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = al
	Fn2469(m, a+2640, a+272, a+256, a+240, a+224)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aH = *(*float64)(unsafe.Add(b, uint32(l2)))
	if 33030144 <= uint32(a+2640) {
		goto g
	}
	P = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(P-(a+2640)) < 131073 {
		goto g
	}
	Fn1427(m, a+2640)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = l
	f = base.I32_wrap_i64(am)
	if f < 6 {
		goto c
	}
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aH) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = n
	o = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = o
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	Fn1765(m, a+2624, a+208, a+192)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = p
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = p
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = as
	Fn1710(m, a+432, a+176, a+160)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
h:
	if g == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ab
	J = Fn3680(m, a+336)
	b = m.M
	if J == 0 {
		goto b
	}
	goto f
c:
	ap = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = aq
	goto k
i:
	if d < 6 {
		goto d
	}
	aI = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aI) == 0) != 0 {
		goto d
	}
	if d|128 == 195 {
		goto d
	}
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	s = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = s
	av = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = av
	Fn1765(m, a+2640, a+144, a+128)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ay
l:
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = t
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = t
	aB = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aC
	Fn1710(m, a+528, a+112, a+96)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto j
d:
	az = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aA
	goto l
}
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, K, c, j int32
	var L, k, l, n, N, o, p, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, d, q, aC, aD, aE, aF, aG, aH, aI, aJ, aK, e, r, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, s int64
	var t, g, u, h, v, aU, f, w, i, x, aV, aW, aX float64
	y = m.G0
	b = y - 2672
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+560)) < 131073 {
		goto b
	}
	Fn1427(m, b+560)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	Fn3806(m, b+528, b+400, 86568, 1241000)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	Fn3806(m, b+496, b+384, 159616, 1241072)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	Fn1070(m, b+480, l1, b+368, b+352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if E == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	Fn1559(m, b+2656, b+336, 85032, b+320, 1241144, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	Fn3806(m, b+2656, b+304, 149152, 1241216)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	H = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if H == 0 {
		goto e
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	Fn1559(m, b+512, b+288, 162200, b+272, 1241288, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	Fn3806(m, b+2656, b+256, 123240, 1172888)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	c = K + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = t
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = base.I64_extend_i32_u(j) & 255
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if ax == 1 {
		k = b + 2656
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	Fn1523(m, b+2624, b+240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = b + 2624
f:
	g = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
h:
	if j&255 == 1 {
		f = t
		goto i
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn1523(m, b+2608, b+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	f = aU
i:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	if O != 1 {
		goto l
	}
	aV = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	if base.F64_eq(aV, base.F64_convert_i32_s(p&n)) != 0 {
		goto m
	}
l:
	Fn496(m, b+2656, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	aW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aW
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	Fn488(m, b+2656, l1, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn495(m, b+544, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2672
	return
a:
	return
e:
	Fn3694(m, 42, 85048)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3694(m, 42, 85048)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		l = 0
		goto n
	}
	u = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), u)), g)
	if base.F64_lt(h, float64(0)) != 0 {
		goto o
	}
	v = h
p:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
n:
	n = l
	goto h
o:
	v = base.F64_add(h, u)
	goto p
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		o = 0
		goto q
	}
	w = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), w)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto r
	}
	x = i
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
q:
	p = o
	goto k
r:
	x = base.F64_add(i, w)
	goto s
m:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	aX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aX
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	Fn488(m, b+544, l1, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, R, b, o, d, p, S, T, U, V, W, q, r, s, X, f int32
	var Y, Z, aa, t, u, ab, ac, v, i, j, g, w, ad, ae, x, af int32
	var y, ag, z, A, h, B, ah, C, ai, aj, ak, al, am, an, ao, ap int32
	var D, E, k, F, G, aq, l, ar, as int32
	var e, at, au, av, aw, H, ax, ay, az, aA, I, J, aB, aC, aD, aE int64
	var K, L, aF, c, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, N int64
	var aZ, a0, O, a1, P, Q, a2 float64
	_, _, _, _, _ = aa, ac, ad, aj, al
	n = 0
	R = m.G0
	b = R - 2528
	m.G0 = b
	o = -1
	d = n
	p = n
g:
	if o != 1 {
		goto h
	}
	h = d
	B = p
i:
	if B != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ah + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(h))) = aF
	a2 = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a2
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = h
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn488(m, b+288, l1, b+104, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ak + -1
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2528
	return
a:
	ap = int32(m.ExcTag)
	aY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ap == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
h:
	if 33030144 <= uint32(b+464) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+464)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = d
	Fn1427(m, b+464)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = d
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn3806(m, b+384, b+248, 149152, 1312280)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if V != 7 {
		goto b
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = d
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	Fn3806(m, b+448, b+232, 147936, 1312352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ax
	if base.I32_wrap_i64(H) == 7 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	s = b + 440
n:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = d
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn3806(m, b+416, b+216, 149152, 1312424)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aA
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(I) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a1) != 0))
	f = s
o:
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(J+-1) {
		goto p
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+432))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto d
	}
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = base.I32_trunc_sat_f64_u(a0)
	if q != 0 {
		goto q
	}
	O = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = O
	r = b + 440
	if q == 0 {
		f = r
		goto o
	}
	s = r
	goto n
q:
	O = float64(1)
	goto r
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = f
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	Fn3806(m, b+368, b+184, 155488, 1312496)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l2))) = L
	aa = 0
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = u
	ab = *(*int32)(unsafe.Add(a, _consts[26]))
	if t < ab {
		y = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = f
	ac = 0
	v = *(*int32)(unsafe.Add(a, _consts[25]))
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	if v <= i {
		w = i
		goto s
	}
	j = i
t:
	if j != 0 {
		goto u
	}
	g = 8
v:
	if g < v {
		j = g
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = g
	w = g
s:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[27]))
	x = Fn1423(m, ae, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = x
	if x != 0 {
		goto w
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if J == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = f
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	Y = Fn3680(m, b+200)
	a = m.M
	if Y == 0 {
		goto b
	}
	goto d
e:
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
	z = ag + y*164 + -164
	A = b + 268
	if A == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	h = f
	B = 0
	goto i
w:
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	y = af
	goto e
u:
	g = j << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = am + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = h
	aM = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn3806(m, b+432, b+168, 5712, 1312568)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = h
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	Fn1376(m, b+272, l1, b+152, b+136, b+120)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
k:
	D = int32(aY)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 268
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G == 0 {
		goto f
	}
	if F == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if aq == F {
		goto y
	}
	l = 0
z:
	if l != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+2524))
		o = l
		d = ar
		p = E
		goto g
	}
	Fn21(m, k, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l = G
	goto z
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, R, b, o, e, p, S, T, U, V, W, q, r, s, X, Y int32
	var h, Z, aa, t, u, ab, ac, v, i, j, f, w, ad, ae, x, af int32
	var y, ag, z, A, g, B, ah, C, ai, aj, ak, al, am, an, ao, ap int32
	var D, E, k, F, G, aq, l, ar, as int32
	var d, at, au, av, aw, H, ax, ay, az, I, aA, aB, aC, aD, J, K int64
	var aE, aF, aG, c, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, L int64
	var a0, a1, N, a2, a3, O, P, Q, a4 float64
	_, _, _, _, _ = aa, ac, ad, aj, al
	n = 0
	R = m.G0
	b = R - 2528
	m.G0 = b
	o = -1
	e = n
	p = n
h:
	if o != 1 {
		goto i
	}
	g = e
	B = p
j:
	if B != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ah + l1
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(g))) = aG
	a4 = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a4
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = g
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn488(m, b+288, l1, b+104, b+88, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ak + -1
b:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2528
	return
a:
	ap = int32(m.ExcTag)
	aZ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ap == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
i:
	if 33030144 <= uint32(b+464) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+464)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = e
	Fn1427(m, b+464)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = e
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn3806(m, b+368, b+248, 149152, 1312640)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if V != 7 {
		goto b
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(a0) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = e
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	Fn3806(m, b+448, b+232, 147936, 1312712)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ax
	if base.I32_wrap_i64(H) == 7 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	s = b + 440
o:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = e
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn3806(m, b+416, b+216, 149152, 1312784)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = I
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aA
	if base.I32_wrap_i64(I) != 7 {
		goto d
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto d
	}
	O = float64(0)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = O
	h = s
q:
	K = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(K+-1) {
		goto r
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+432))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto e
	}
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = base.I32_trunc_sat_f64_u(a1)
	if q != 0 {
		goto s
	}
	N = float64(0)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = N
	r = b + 440
	if q == 0 {
		h = r
		goto q
	}
	s = r
	goto o
s:
	N = float64(1)
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = e
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn3806(m, b+400, b+200, 155488, 1312856)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aD
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = J
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(J) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a3) != 0))
	goto p
e:
	aa = 0
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = u
	ab = *(*int32)(unsafe.Add(a, _consts[26]))
	if t < ab {
		y = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = h
	ac = 0
	v = *(*int32)(unsafe.Add(a, _consts[25]))
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	if v <= i {
		w = i
		goto u
	}
	j = i
v:
	if j != 0 {
		goto w
	}
	f = 8
x:
	if f < v {
		j = f
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = f
	w = f
u:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[27]))
	x = Fn1423(m, ae, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = x
	if x != 0 {
		goto y
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = h
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Z = Fn3680(m, b+184)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto e
f:
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
	z = ag + y*164 + -164
	A = b + 268
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	g = h
	B = 0
	goto j
y:
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	y = af
	goto f
w:
	f = j << 1
	goto x
z:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = am + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = g
	aN = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	Fn3806(m, b+432, b+168, 5712, 1312928)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = g
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	Fn1376(m, b+272, l1, b+152, b+136, b+120)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	D = int32(aZ)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 268
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G == 0 {
		goto g
	}
	if F == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if aq == F {
		goto A
	}
	l = 0
B:
	if l != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+2524))
		o = l
		e = ar
		p = E
		goto h
	}
	Fn21(m, k, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	l = G
	goto B
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, h, O, P, Q int32
	var R, S, i, T, U, V, W, X, j, Y, Z, aa, ab, ac, ad, ae int32
	var af, k, ag, ah, e, f, g int32
	var d, ai, aj, ak, al, am, an, ao, ap, aq, l, ar, as, at, n, au int64
	var av, aw, o, ax, p, ay, az, aA, aB, aC, aD, q, r, aE, aF, aG int64
	var s, aH, aI, aJ, aK, aL, aM, aN, t, u, v, w, c, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, x, a8, y, a9, z, ba, A, bb, bc, B, bd, be float64
	C = m.G0
	b = C - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+464)) < 131073 {
		goto c
	}
	Fn1427(m, b+464)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	Fn3806(m, b+2512, b+336, 150048, 1176560)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if G != 0 {
		goto b
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	Fn3806(m, b+448, b+320, 150064, 1176632)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if I != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(a7))))
	x = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = x
	h = J
	y = x
g:
	if h != 0 {
		goto b
	}
	if base.F64_ne(y, float64(0)) != 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	Fn3806(m, b+2512, b+288, 90728, 1176704)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	if base.I32_wrap_i64(l) != 72 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	R = *(*int32)(unsafe.Add(a, uint32(Q+base.I32_trunc_sat_f64_u(a9))))
	z = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = z
	i = P
	A = z
i:
	if i != 0 {
		goto b
	}
	if base.F64_ne(A, float64(1)) != 0 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	Fn3806(m, b+2512, b+256, 150080, 1176776)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4613937818241073152
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = p
	if o != p {
		goto j
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(bb, float64(3)) != 0 {
		goto d
	}
b:
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah == 0 {
		goto l
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto e
	}
	if f&2147483519 == 67 {
		goto e
	}
	be = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(be) != 0) != 0 {
		g = e
		goto m
	}
e:
	g = b
m:
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
n:
	m.G0 = b + 2528
	return
a:
	return
f:
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	Fn2465(m, b+432, b+304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	h = base.B2i32(ao != 1)
	y = a8
	goto g
h:
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	Fn2465(m, b+2512, b+272)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	au = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	ba = *(*float64)(unsafe.Add(a, uint32(b)+432))
	i = base.B2i32(n != 1)
	A = ba
	goto i
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	Fn3806(m, b+2512, b+208, 150080, 1176848)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if aE == 1 {
		j = l6
		goto o
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	Fn1523(m, b+400, b+192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = b + 400
o:
	bc = *(*float64)(unsafe.Add(a, uint32(j)))
	B = base.F64_sub(float64(15), bc)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = B
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = s
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if aH != s {
		goto p
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(bd, B) == 0 {
		goto b
	}
q:
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn3806(m, b+2512, b+144, 90728, 1176920)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn2471(m, b+416, b+128, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = Fn3674(m, ac, 6)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ae + af
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 329
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn565(m, b+400, b+96, l2, b+80, b+64, b+48, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	goto k
j:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	U = Fn3800(m, b+240, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != -1 {
		goto b
	}
	goto d
p:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	Y = Fn3800(m, b+176, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 1 {
		goto b
	}
	goto q
l:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto n
}
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, s, k, t, f, u, S, v, w, T, x, y, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, l, n, o int32
	var z, g, A, ag, ah, ai, aj, B, ak, al, am, C, an, ao, ap, aq int64
	var h, D, ar, as, at, au, av, aw, ax, i, ay, az, aA, aB, aC, aD int64
	var c, E, F, aE, aF, aG, j, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT int64
	var p, G, H, aU, d, I, q, J, aV, e, K, r, L, aW, aX, N float64
	var O, aY, aZ float64
	P = m.G0
	b = P - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+688)) < 131073 {
		goto b
	}
	Fn1427(m, b+688)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	g = 37
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	k = s + l1
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	p = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = p
	f = s + t
	A = int64(*(*uint8)(unsafe.Add(a, uint32(f)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	G = *(*float64)(unsafe.Add(a, uint32(f)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = p
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4080)))
	H = *(*float64)(unsafe.Add(a, uint32(f)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(u) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = p
	if A == 1 {
		d = G
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	Fn1523(m, b+560, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = aU
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	if u&255 == 1 {
		e = H
		goto j
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	Fn1523(m, b+544, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+544))
	e = aV
j:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
	if U != 1 {
		goto c
	}
	aW = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if base.F64_ne(aW, base.F64_convert_i32_s(y&w)) != 0 {
		goto c
	}
	aX = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aX
	B = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	Fn3806(m, b+656, b+352, 148888, 1409696)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if W != 6 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	Fn1927(m, b+448, b+256)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(C+-1) {
		goto n
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+448))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto d
	}
e:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn1947(m, b+624, b+144, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
o:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aL
p:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto q
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	l = b + 96
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto f
	}
	if n&2147483519 == 67 {
		goto f
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aZ) != 0) != 0 {
		o = l
		goto r
	}
f:
	o = b + 80
r:
	aQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
s:
	m.G0 = b + 2736
	return
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		v = 0
		goto t
	}
	I = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), I)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto u
	}
	J = q
v:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
t:
	w = v
	goto i
u:
	J = base.F64_add(q, I)
	goto v
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		x = 0
		goto w
	}
	K = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), K)), e)
	if base.F64_lt(r, float64(0)) != 0 {
		goto x
	}
	L = r
y:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
w:
	y = x
	goto l
x:
	L = base.F64_add(r, K)
	goto y
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	E = 4685814267738324992
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1509(m, b+528, b+64, b+48, b+32, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	Fn3692(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	Fn3806(m, b+576, b+336, 26592, 1690568)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	Fn2469(m, b+640, b+320, b+304, b+288, b+272)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	Fn3806(m, b+560, b+224, 26592, 1409768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aY
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn2469(m, b+624, b+208, b+192, b+176, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
n:
	if C == 0 {
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	X = Fn3680(m, b+240)
	a = m.M
	if X == 0 {
		goto e
	}
	goto d
q:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto s
}
func Fn665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, ad, ae, c, r, h, af, ag, s, t, ah, ai, aj, ak int32
	var al, am, u, v, an, w, x, ao, ap, aq int32
	var d, y, ar, as, z, at, au, A, av, aw, ax, B, ay, az, C, aA int64
	var aB, D, aC, aD, E, F, G, H, I, aE, aF, aG, J int64
	var aH, i, k, K, L, N, aI, e, O, l, P, aJ, aK, aL, n, o float64
	var Q, R, aM, f, S, p, T, U, aN, g, V, q, W, X, j, Y float64
	var aO, Z, aa, aP, aQ, aR float64
	ab = m.G0
	b = ab - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+304)) < 131073 {
		goto e
	}
	Fn1427(m, b+304)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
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
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ae + l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = uint8(r)
	aH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	if uint32(r) < 3 {
		goto i
	}
	Fn3723(m, l1)
	a = m.M
i:
	i = base.F64_convert_i32_u(l1)
	k = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = k
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	y = base.I64_extend_i32_u(h) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	if 1 < uint32((h+-1)&255) {
		goto j
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+288))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto c
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = k
	if uint32((h+-1)&255) < 2 {
		o = k
		goto f
	}
	if h&255 == 0 {
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ak = Fn3680(m, b+144)
	a = m.M
	if ak == 0 {
		goto d
	}
g:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	R = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = R
	if B == 1 {
		f = R
		goto l
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn1523(m, b+2352, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	f = aM
l:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
n:
	if v&134217727 != 0 {
		j = float64(0)
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = U
	if C == 1 {
		g = U
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn1523(m, b+2352, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	g = aN
p:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
r:
	if x&134217727 != 0 {
		goto s
	}
	X = float64(1)
t:
	j = X
o:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = j
	Y = float64(0)
	if base.F64_gt(j, Y)|base.F64_lt(j, Y) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	aO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.B2i32(ao == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aO) == 0))
u:
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(D+-1) {
		goto v
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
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
	al = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = i
	goto g
f:
	Q = float64(0)
	if base.F64_gt(o, Q)|base.F64_lt(o, Q) == 1 {
		goto g
	}
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = i
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	N = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = N
	if z == 1 {
		e = N
		goto w
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn1523(m, b+2352, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	e = aI
w:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	if ah != 1 {
		goto z
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if base.F64_eq(aJ, base.F64_convert_i32_u(t&4194048)) != 0 {
		n = float64(0)
		goto A
	}
z:
	aK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = i
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	Fn3806(m, b+208, b+112, 91560, 1523816)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+208))
	n = base.F64_convert_i32_u(base.B2i32(aj != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aL) != 0))
A:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = n
	o = n
	goto f
j:
	if h&255 == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	af = Fn3680(m, b+160)
	a = m.M
	if af != 0 {
		goto k
	}
	goto c
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		s = 0
		goto B
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto C
	}
	P = l
D:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
B:
	t = s
	goto y
C:
	P = base.F64_add(l, O)
	goto D
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		u = 0
		goto E
	}
	S = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), S)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto F
	}
	T = p
G:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
E:
	v = u
	goto n
F:
	T = base.F64_add(p, S)
	goto G
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		w = 0
		goto H
	}
	V = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), V)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto I
	}
	W = q
J:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
H:
	x = w
	goto r
I:
	W = base.F64_add(q, V)
	goto J
s:
	X = float64(0)
	goto t
b:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	aP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aP
	aR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aR
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	aE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn663(m, b+2352, l1, b+48, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto h
v:
	if D == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	ap = Fn3680(m, b+64)
	a = m.M
	if ap != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, l, h, d, N, n, O, P, f, j, o, e int32
	var Q, R, p, S, T, U, V, W, X, q, r, s, Y, Z, aa, ab int32
	var ac, ad, ae int32
	var i, af, ag, t, ah, ai, aj, u, ak, al, am, an, ao, v, w, ap int64
	var aq, x, ar, y, as, at, au, av, aw, ax, ay, z, A, az, aA, aB int64
	var aC, aD, B, aE, aF, aG, aH, aI, aJ, aK, C, c, D, E, aL, aM int64
	var aN, aO, aP, aQ, F, aR, aS, aT, aU, g, G, k, H, aV float64
	I = m.G0
	b = I - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+528)) < 131073 {
		goto b
	}
	Fn1427(m, b+528)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	Fn3806(m, b+512, b+288, 90768, 1383344)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+520))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aN
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ah
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	l = 3
	Fn1511(m, b+496, l)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+496))
	d = h + base.I32_trunc_sat_f64_u(aP)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aO
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aQ
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aj)
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	if n != 0 {
		goto e
	}
	O = Fn3774(m, 184920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(O)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	Fn2020(m, b+432, b+272, 1071800, b+256)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ao
	f = h + l1
	F = *(*float64)(unsafe.Add(a, uint32(f)+3816))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3824)))
	if j != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(F) != 0 {
		goto c
	}
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if v != 7 {
		goto g
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto h
	}
g:
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+3816)) = aS
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+3824)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto i
	}
	Fn3723(m, l1)
	a = m.M
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	o = 3
	Fn1511(m, b+480, o)
	a = m.M
	aT = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = h + base.I32_trunc_sat_f64_u(aT)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Q)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	aU = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aU
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ar)
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = x
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	if p != 0 {
		goto j
	}
	S = Fn3774(m, 185216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(S)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn2020(m, b+432, b+208, 1071872, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if U == 0 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn1559(m, b+432, b+176, 159640, b+160, 1383416, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	A = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn1777(m, b+464, b+144, b+128, -1554927784)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aB == 1 {
		q = b + 464
		goto n
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn1523(m, b+432, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = b + 432
n:
	g = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
p:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(s | 524288)
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn1559(m, b+512, b+96, 48512, b+80, 1383488, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	m.G0 = b + 2576
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto f
q:
	Fn3694(m, 42, 85048)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 85048)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3694(m, 42, 85048)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	D = 4685595190046490624
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1509(m, b+416, b+64, b+48, b+32, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn3692(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	if j == 0 {
		goto q
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn1559(m, b+432, b+240, 5336, b+224, 1383560, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+432))
	C = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(f)+3824)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(f)+3816)) = aV
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto d
	}
	Fn3723(m, l1)
	a = m.M
	goto d
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto k
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		r = 0
		goto r
	}
	G = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), G)), g)
	if base.F64_lt(k, float64(0)) != 0 {
		goto s
	}
	H = k
t:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
r:
	s = r
	goto p
s:
	H = base.F64_add(k, G)
	goto t
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, q, d, f, P, g, k, Q, r, s, t, R, S int32
	var T, U, V, u, W, h, X, Y, Z, aa, ab, ac, v, i, ad, j int32
	var l, ae, w, x, y, af, ag, ah, n, o, p int32
	var c, ai, aj, ak, al, am, an, e, ao, ap, aq, ar, z, as, at, au int64
	var A, av, aw, B, C, D, ax, ay, az, aA, aB, aC, aD, E, F, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, G, H, I, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW int64
	var aX, aY, aZ, J, K, a0, a1, a2, a3, a4 float64
	L = m.G0
	b = L - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+528)) < 131073 {
		goto c
	}
	Fn1427(m, b+528)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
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
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ai == 7 {
		goto h
	}
	f = q
i:
	if f == 0 {
		g = q
		goto j
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = P
j:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[73])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	r = d + Q
	s = k & 65535
	t = s << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	aY = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aY
k:
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	U = Fn3674(m, S, 6)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	u = U + V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 122
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	Fn716(m, b+512, b+288, l1, b+272, b+256, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+304)))
	aZ = *(*float64)(unsafe.Add(a, uint32(h)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	Fn2471(m, b+448, b+224, b+208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(A+-1) {
		goto l
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+448))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto b
	}
e:
	v = 0
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aI == 7 {
		goto m
	}
	i = v
n:
	if i == 0 {
		j = v
		goto o
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ad
o:
	if j == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[74])))
	if int32(uint32(l)>>16) != j {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	w = d + ae
	x = l & 65535
	y = x << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	a2 = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a2
p:
	G = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn3806(m, b+464, b+32, 88000, 1122920)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	if base.I32_wrap_i64(I) != 0 {
		goto q
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto r
	}
q:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto t
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	n = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto g
	}
	if o&2147483519 == 67 {
		goto g
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a4) != 0) != 0 {
		p = n
		goto u
	}
g:
	p = b
u:
	aT = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
v:
	m.G0 = b + 2576
	return
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(aX)
	goto i
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	Fn1554(m, b+480, b+304, 86568, 1122632)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
b:
	a0 = *(*float64)(unsafe.Add(a, uint32(h)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a0
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	Fn2466(m, b+336, b+176, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn3806(m, b+416, b+128, 84560, 1122704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn3806(m, b+400, b+112, 84576, 1122776)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	F = 4680789224721481728
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn2464(m, b+336, b+96, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
l:
	if A == 0 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Y = Fn3680(m, b+192)
	a = m.M
	if Y != 0 {
		goto e
	}
	goto b
m:
	i = base.I32_trunc_sat_f64_u(a1)
	goto n
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn1554(m, b+336, b+48, 85032, 1122848)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	goto s
t:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto v
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, l, W, n, X, Y, s, e, t, Z, aa, u, ab int32
	var ac, ad, ae, v, af, ag, d, w, o, ah, ai, aj, ak, al, am, x int32
	var an, ao, ap, y, z, p, h, aq, ar, as, at, g, A, au, i, av int32
	var aw, ax, ay, az, aA int32
	var c, aB, aC, aD, aE, aF, aG, aH, B, aI, aJ, aK, q, C, j, D int64
	var E, aL, aM, F, G, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, H int64
	var I, f, J, aX, aY, aZ, a0, K, a1, L, N, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, r, ba, bb, O, P, Q, R, bc, bd, k, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, S float64
	_, _, _ = X, af, ak
	T = m.G0
	b = T - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+656)) < 131073 {
		goto d
	}
	Fn1427(m, b+656)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	l = base.I32_wrap_i64(aB)
	if uint32(l+-80) < 12 {
		j = c
		goto c
	}
	if l == 72 {
		j = 0
		goto c
	}
	if l == 195 {
		j = 0
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	Fn1507(m, b+640, b+368)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	n = b + 352
	X = 0
	Y = m.G0
	s = 48
	e = Y - s
	m.G0 = e
	bq = *(*float64)(unsafe.Add(a, uint32(n)))
	aG = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aH
	t = base.I32_trunc_sat_f64_u(bq)
	Fn3771(m, t, 4, e+16)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(Z - aa)
	B = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	aI = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aI
	Fn3771(m, t, 5, e)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, _consts[75])) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, _consts[76])) = aK
	m.G0 = e + s
	br = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = base.I32_trunc_sat_f64_u(br)
	q = *(*int64)(unsafe.Add(a, uint32(b)+648))
	C = q & 4294967295
	if C != 0 {
		goto e
	}
	if u != 0 {
		goto e
	}
	j = q
c:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	Fn2471(m, b+608, b+304, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	Fn2471(m, b+592, b+272, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = 0
	H = j
g:
	if H != 0 {
		goto h
	}
	if v == 0 {
		goto i
	}
h:
	af = 0
	ag = m.G0
	d = ag - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, _consts[76]))
	o = w + base.I32_trunc_sat_f64_u(bs)
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ah) < 5 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 4 < uint32(ai) {
		goto k
	}
j:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(d))) = I
b:
	ak = 0
	aX = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[75])) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[76])) = aY
	m.G0 = d + 16
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	Fn1589(m, b+448, b+240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	x = am + l1
	bt = *(*float64)(unsafe.Add(a, uint32(x)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bt
	K = int64(*(*uint8)(unsafe.Add(a, uint32(x)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	Fn3806(m, b+544, b+224, 94016, 1470680)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	Fn2464(m, b+576, b+208, b+192, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 2
	y = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[79]))))
	p = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	if uint32(aq) <= uint32(h) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80]))) = h + z
	ar = *(*int32)(unsafe.Add(a, _consts[82]))
	as = 72
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(h)>>4)))) = uint8(as)
	g = h
m:
	A = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	i = au + g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	Fn3768(m, g, 0, b+160)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	Fn3806(m, b+448, b+144, 91560, 1470752)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	S = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = S
	if r == 0 {
		goto n
	}
	if r != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto f
	}
n:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	O = 4679812308640202752
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	Fn2098(m, b+528, b+128, b+112, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	Fn2464(m, b+512, b+80, b+64, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ay == 0 {
		goto o
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	Fn1559(m, b+496, b+32, 91560, b+16, 1470824, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bn
f:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	Fn3771(m, g, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 2704
	return
a:
	return
e:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	Fn1681(m, b+608, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn1681(m, b+592, b+320)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = base.B2i32(C == 0) | base.B2i32(u != 0)
	H = q
	goto g
k:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(w+aj)+32))
	if f == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(d))) = J
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn3675(m, d, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
l:
	at = Fn3696(m, z, 72)
	a = m.M
	g = at
	goto m
o:
	Fn3694(m, 42, 85048)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, R, n, c, S, T, U, V, W, o, p, q int32
	var k, g, X, Y, Z, e, h, r, aa, ab, ac, ad, ae, s, t, l int32
	var i, af, ag, ah, ai, f, u, aj, j, ak int32
	var d, al, am, an, v, ao, ap, aq, w, ar, as, x, at, au, av, aw int64
	var y, z, A, ax, ay, az, aA, aB, aC, aD, aE, aF, B, C, D, E int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, F, G, H, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, I, J, a4, a5 int64
	var a6, K, L, a7, a8, a9, ba float64
	N = m.G0
	b = N - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+640)) < 131073 {
		goto b
	}
	Fn1427(m, b+640)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	Fn1342(m, b+624, l1, b+400)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = an
	v = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	Fn3806(m, b+608, b+384, 158256, 1398176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aq
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a6
	if w != 6 {
		goto e
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	Fn1927(m, b+496, b+272)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(x+-1) {
		goto f
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+496))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto c
	}
d:
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	ba = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ba
	o = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	p = 72
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[79]))))
	k = o * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	if uint32(X) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))) = g + q
	Y = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(g)>>4)))) = uint8(p)
	e = g
h:
	h = n + e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	Fn3768(m, e, r, b+144)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	Fn3768(m, e, 1, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(e)
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	Fn1776(m, b+560, b+112, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if ab != 0 {
		goto k
	}
	Fn3694(m, 42, 85048)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	Fn3806(m, b+512, b+368, 86128, 1689344)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a8
	B = *(*int64)(unsafe.Add(a, uint32(b)+520))
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a9
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	Fn3633(m, b+576, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
c:
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	Fn3806(m, b+544, b+240, 86128, 1398968)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a7
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Fn3633(m, b+560, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
f:
	if x == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	S = Fn3680(m, b+256)
	a = m.M
	if S == 0 {
		goto d
	}
	goto c
g:
	Z = Fn3696(m, q, p)
	a = m.M
	e = Z
	goto h
k:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	Fn1559(m, b+416, b+64, 158104, b+48, 1399040, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a1
	ae = 2
	s = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[79]))))
	l = s * 12
	i = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	if uint32(af) <= uint32(i) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80]))) = i + t
	ag = *(*int32)(unsafe.Add(a, _consts[82]))
	ah = 72
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(i)>>4)))) = uint8(ah)
	f = i
m:
	u = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aj + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn3806(m, b+416, b+32, 149152, 1399112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	Fn3771(m, f, 0, b+16)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn3771(m, f, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = b + 2688
	return
l:
	ai = Fn3696(m, t, 72)
	a = m.M
	f = ai
	goto m
}
func Fn946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, X, b, y, i, j, k, q, z, Y, Z, aa, ab, c, ac, ad int32
	var l, n, o, ae, af, ag, ah, A, B, ai, aj, C, r, s, p, D int32
	var ak, al, E, am, F, an, G, H, f, d, g, e, I, ao, ap, aq int32
	var ar, J, as, at, au, av, aw, t, u, v, ax, K, L, w, N, O int32
	var ay, x, az, aA, aB, aC, aD int32
	var P, Q, aE, aF, R, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, S int64
	var T, U, aQ, aR, aS, aT, aU, aV, V, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, W, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd float64
	_, _, _ = aj, ak, aq
	h = 0
	X = m.G0
	b = X - 2384
	m.G0 = b
	y = -1
	i = h
	j = h
	k = h
	q = h
	z = h
i:
	if y == 1 {
		f = i
		d = j
		g = k
		e = q
		I = z
		goto c
	}
	if 33030144 <= uint32(b+320) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+320)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = q
	Fn1427(m, b+320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aa
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ab + l1
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = 4681198243047014400
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = c
	Fn3723(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = c
	Fn913(m, b+232, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = c
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a7
	l = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = l
	n = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = n
	o = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	Fn3806(m, b+216, b+128, 85736, 1421216)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+216))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a8
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	ba = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ba
	if R != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = c
	Fn3694(m, 42, 85048)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2384
	return
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto b
l:
	if V == 0 {
		goto m
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto b
a:
	ax = int32(m.ExcTag)
	a2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ax == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if I != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = e
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))))
	*(*int64)(unsafe.Add(a, uint32(d))) = aL
	bb = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	aM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn915(m, b+184, l1, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 2
	ap = *(*int32)(unsafe.Add(a, _consts[25]))
	J = ap
q:
	*(*int32)(unsafe.Add(a, _consts[25])) = J + -1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	bc = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bc
	if U != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = e
	Fn3694(m, 42, 85048)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = c
	aH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn1559(m, b+200, b+112, 85736, b+96, 1421288, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	B = A + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[26]))
	if A < ai {
		F = B
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = c
	aj = 0
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if C <= r {
		D = r
		goto s
	}
	s = r
t:
	if s != 0 {
		goto u
	}
	p = 8
v:
	if p < C {
		s = p
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = p
	D = p
s:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[27]))
	E = Fn1423(m, al, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = E
	if E != 0 {
		goto w
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = *(*int32)(unsafe.Add(a, _consts[27]))
	G = an + F*164 + -164
	H = b + 148
	if H == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	f = n
	d = l
	g = o
	e = c
	I = 0
	goto c
w:
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	F = am
	goto f
u:
	p = s << 1
	goto v
x:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	S = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 1
	J = ar
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = e
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	Fn1559(m, b+152, b+64, 85736, b+48, 1421360, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if au != 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = e
	aU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn3692(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
y:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+268))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aw != 2 {
		goto l
	}
	if V == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2380)) = e
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	t = b + 32
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto g
	}
	if u&2147483519 == 67 {
		goto g
	}
	bd = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bd) != 0) != 0 {
		v = t
		goto z
	}
g:
	v = b + 16
z:
	a0 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto b
n:
	K = int32(a2)
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	w = *(*int32)(unsafe.Add(a, uint32(K)))
	N = b + 148
	O = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if O == 0 {
		goto h
	}
	if N == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay == N {
		goto A
	}
	x = 0
B:
	if x != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(b)+2380))
		aA = *(*int32)(unsafe.Add(a, uint32(b)+2376))
		aB = *(*int32)(unsafe.Add(a, uint32(b)+2372))
		aC = *(*int32)(unsafe.Add(a, uint32(b)+2368))
		y = x
		i = aB
		j = aC
		k = aA
		q = az
		z = L
		goto i
	}
	Fn21(m, w, L)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	x = O
	goto B
m:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto b
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var B, a, f, C, D, e, c, g, E, F, G, H, h, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, i, W, X, Y, Z, j int32
	var aa, ab int32
	var d, k, ac, ad, ae, l, af, ag, n, ah, ai, aj, ak, al, o, am int64
	var an, ao, p, ap, aq, ar, as, q, at, au, av, aw, ax, ay, az, r int64
	var aA, aB, aC, s, aD, aE, aF, t, aG, aH, u, aI, aJ, v int64
	var w, aK, x, aL, aM, aN, aO, y, aP, aQ, z, aR, A float64
	B = m.G0
	a = B - 4496
	m.G0 = a
	f = 33030144
	if uint32(f) <= uint32(a+368) {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(C-(a+368)) < 131073 {
		goto c
	}
	Fn1427(m, a+368)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	c = e + l1
	w = *(*float64)(unsafe.Add(b, uint32(c)+200))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = base.I64_extend_i32_u(g) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = w
	if uint32(f) <= uint32(a+2448) {
		goto d
	}
	E = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(E-(a+2448)) < 131073 {
		goto d
	}
	Fn1427(m, a+2448)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	if g&255 != 72 {
		goto k
	}
	G = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(w))))
	h = 0
	x = base.F64_convert_i32_u(G)
l:
	if h != 0 {
		goto e
	}
	if base.F64_ne(x, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 0
m:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aL = *(*float64)(unsafe.Add(b, uint32(l2)))
n:
	J = *(*int32)(unsafe.Add(b, uint32(a)+360))
	if J != 7 {
		goto o
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+352))
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto b
	}
o:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = al
	Fn3806(m, a+2448, a+208, 95360, 1124792)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(a)+2456))
	if L != 7 {
		goto f
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto f
	}
	aO = *(*float64)(unsafe.Add(b, uint32(c)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = aO
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	am = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = am
	Fn961(m, a+2448, a, a+48)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
p:
	z = *(*float64)(unsafe.Add(b, uint32(c)+200))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = base.I64_extend_i32_u(i) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = z
	if 33030144 <= uint32(a+2448) {
		goto g
	}
	W = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(W-(a+2448)) < 131073 {
		goto g
	}
	Fn1427(m, a+2448)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
	if i&255 != 72 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(z))))
	j = 0
	A = base.F64_convert_i32_u(Y)
r:
	if j != 0 {
		goto h
	}
	if base.F64_ne(A, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 0
i:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aJ
	goto n
a:
	return
k:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ad
	Fn2465(m, a+2432, a+256)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	aK = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	h = base.B2i32(ae != 1)
	x = aK
	goto l
e:
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = l
	af = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ag
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn2471(m, a+272, a+240, a+224)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto m
b:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 4496
	return
s:
	Fn3694(m, 42, 85048)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto s
f:
	an = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ao
	Fn3806(m, a+2448, a+192, 95400, 1125152)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	p = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = y
	if p != 1 {
		goto j
	}
	if aj != 1 {
		goto j
	}
	if base.F64_le(y, aL) == 0 {
		goto b
	}
u:
	aP = *(*float64)(unsafe.Add(b, uint32(c)+200))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(l1)
	q = int64(*(*uint8)(unsafe.Add(b, uint32(c)+208)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q
	at = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = at
	Fn961(m, a+2448, a, a+144)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = av
	S = *(*int32)(unsafe.Add(b, uint32(a)+360))
	Fn3806(m, a+304, a+128, 95416, 1125224)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto t
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = az
	Fn1559(m, a+2448, a+112, 95376, a+96, 1125296, 1)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(c)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = aQ
	r = int64(*(*uint8)(unsafe.Add(b, uint32(c)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	aA = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	Fn963(m, a+2448, a, a+80, a+64)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto p
j:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = as
	P = Fn3800(m, a+176, a+160)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < P {
		goto b
	}
	goto u
q:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aE
	Fn2465(m, a+2432, a+32)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	aR = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	j = base.B2i32(aF != 1)
	A = aR
	goto r
h:
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = t
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aH
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = u
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn2471(m, a+272, a+16, a)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, f, c, J, K, g, L, j, N, O, P, Q, k int32
	var R, S, T, h, U, V, W, l, X, Y, Z, aa, n, ab, ac, ad int32
	var o, ae, p, af, ag int32
	var d, ah, ai, aj, ak, q, al, am, an, r, ao, ap, s, aq, ar, e int64
	var t, as, u, at, au, av, v, aw, ax, w, ay, x, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, y int64
	var i, z, A, aM, B, aN, aO, C, D, aP, E, aQ, F, aR, aS, aT float64
	var aU float64
	G = m.G0
	b = G - 4480
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+336)) < 131073 {
		goto d
	}
	Fn1427(m, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l2
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn960(m, b+2432, l2, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto j
	}
	z = float64(0)
	if base.F64_gt(i, z)|base.F64_lt(i, z) != 1 {
		goto c
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag == 0 {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
l:
	m.G0 = b + 4480
	return
a:
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(j) & 255
	if 33030144 <= uint32(b+2432) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+2432)) < 131073 {
		goto e
	}
	Fn1427(m, b+2432)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	if j&255 != 72 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(A))))
	k = 0
	B = base.F64_convert_i32_u(P)
n:
	if k != 0 {
		goto f
	}
	if base.F64_ne(B, float64(0)) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
o:
	E = *(*float64)(unsafe.Add(a, uint32(c)+200))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = base.I64_extend_i32_u(l) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = E
	if 33030144 <= uint32(b+2432) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+2432)) < 131073 {
		goto g
	}
	Fn1427(m, b+2432)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	if l&255 != 72 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(E))))
	n = 0
	F = base.F64_convert_i32_u(Z)
q:
	if n != 0 {
		goto h
	}
	if base.F64_ne(F, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
r:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ay
	x = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = x
	if base.I32_wrap_i64(x) != 7 {
		goto s
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto b
	}
s:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aS = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aS
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn3806(m, b+304, b+96, 95400, 1126088)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if aC == 1 {
		o = b + 304
		goto t
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn1523(m, b+2432, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = b + 2432
t:
	aT = *(*float64)(unsafe.Add(a, uint32(o)))
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aF == 1 {
		p = l5
		goto u
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn1523(m, b+2416, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = b + 2416
u:
	aU = *(*float64)(unsafe.Add(a, uint32(p)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn962(m, b+2432, l2, b+48, base.F64_sub(aT, aU))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
j:
	if g&255 == 0 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	L = Fn3680(m, b+208)
	a = m.M
	if L != 0 {
		goto b
	}
	goto c
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	Fn2465(m, b+2416, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	k = base.B2i32(an != 1)
	B = aM
	goto n
f:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	Fn2471(m, b+272, b+176, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if S != 7 {
		goto v
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto o
	}
v:
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4607182418800017408
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aO = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto w
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto b
	}
i:
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	aP = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aP
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn2475(m, b+320, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
w:
	if h&255 == 0 {
		goto i
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	U = Fn3680(m, b+32)
	a = m.M
	if U != 0 {
		goto b
	}
	goto i
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	Fn2465(m, b+2416, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	n = base.B2i32(av != 1)
	F = aQ
	goto q
h:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = v
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn2471(m, b+240, b+128, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
k:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto l
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, g, L, p, N, O, P, Q, R, S, T, f int32
	var i, U, c, q, V, r, j, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an int32
	var d, ao, ap, aq, ar, as, at, s, t, au, av, aw, ax, ay, az, aA int64
	var aB, u, e, v, w, x, y, aC, aD, aE, aF, aG, aH, aI, aJ, z int64
	var A, aK, aL, aM, aN, B, aO, aP, aQ, aR, aS, aT, aU, aV, aW, k int64
	var l, n, o, h, aX, aY, aZ, a0, C int64
	var D, a1, E, a2, a3, F, G float64
	H = m.G0
	b = H - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+560)) < 131073 {
		goto d
	}
	Fn1427(m, b+560)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	D = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = D
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	g = K + l1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+608)))
	if L == 2 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 0
c:
	ay = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	Fn3806(m, b+544, b+264, 86952, 1092392)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	f = b + 400
	i = b + 248
	U = m.G0
	c = U - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto i
	}
	if q != 33 {
		goto j
	}
	V = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(i)))
	j = r + base.I32_trunc_sat_f64_u(a2)
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W == V {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if X != 0 {
		goto l
	}
k:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
b:
	w = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	Fn1891(m, f, c)
	a = m.M
e:
	m.G0 = c + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(y+-1) {
		goto m
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+400))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto f
	}
g:
	Fn3694(m, 42, 86776)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	a1 = *(*float64)(unsafe.Add(a, uint32(g)+600))
	p = base.I32_trunc_sat_f64_u(a1)
	if p != 0 {
		goto n
	}
	E = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = E
	if p != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = D
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+608)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(g)+600)) = 4607182418800017408
	ao = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	Fn3806(m, b+496, b+360, 86952, 1092176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if P != 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	Fn3806(m, b+480, b+344, 84560, 1092248)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	Fn3806(m, b+464, b+328, 84576, 1092320)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 4680713358419165184
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	Fn2464(m, b+432, b+312, b+296, b+280)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
n:
	E = float64(0)
	goto o
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(a3))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[91]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ab)>>4) & 1)
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
l:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = *(*int64)(unsafe.Add(a, uint32(r+Y)))
	if e == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn3675(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
f:
	Fn1511(m, b+528, 4)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	Fn3806(m, b+512, b+216, 376, 1092464)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn1786(m, b+432, b+200, b+184)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2251799813685248
	z = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn2513(m, b+448, b+168, b+152, b+136, 0, b+392)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	Fn3806(m, b+432, b+120, 87200, 1092536)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	if base.I32_wrap_i64(B) == 0 {
		goto p
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn1559(m, b+432, b+104, 87216, b+88, 1092608, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn3806(m, b+432, b+72, 87232, 1092680)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	Fn3806(m, b+432, b+56, 87248, 1092752)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	Fn2464(m, b+432, b+40, b+24, b+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto q
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
r:
	m.G0 = b + 2608
	return
m:
	if y == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	ac = Fn3680(m, b+232)
	a = m.M
	if ac == 0 {
		goto g
	}
	goto f
p:
	Fn3694(m, 42, 85048)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto r
}
func Fn1093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, al, u, v, w, x, am, y, z, an, A, B, C int32
	var j, ao, D, E, F, ap, G, H, aq, I, J, K, ar, L, N, O int32
	var as, at, au int32
	var k, l, av, aw, ax, ay, az, aA, aB, aC, P, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, Q, R, aP, aQ, aR, aS, aT, aU int64
	var d, S, n, T, aV, aW, c, U, o, V, W, h, X, p, Y, e float64
	var Z, q, aa, ab, i, ac, r, ad, f, ae, s, af, g, ag, t, ah float64
	ai = m.G0
	b = ai - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+272)) < 131073 {
		goto c
	}
	Fn1427(m, b+272)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if l == 1 {
		u = l1
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	Fn1523(m, b+224, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	u = b + 224
d:
	d = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	x = w & 42
	if x == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(x)
a:
	m.G0 = b + 2320
	return
b:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		v = 0
		goto h
	}
	S = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), S)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto i
	}
	T = n
j:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
h:
	w = v
	goto f
i:
	T = base.F64_add(n, S)
	goto j
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ax != 1 {
		goto k
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aV
l:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn1523(m, b+208, b+144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+208))
	h = base.F64_neg(W)
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
p:
	C = B & z
	if base.I32_popcnt(C) != 1 {
		goto q
	}
	j = base.I32_ctz(C)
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
	aL = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	Fn3806(m, b+256, b+112, 84560, 1169360)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn3806(m, b+240, b+96, 84576, 1169432)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = 4684338448255942656
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	aP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn2464(m, b+224, b+80, b+64, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto a
k:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn1523(m, b+224, b+160)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = aW
	goto l
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		y = 0
		goto H
	}
	U = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), U)), c)
	if base.F64_lt(o, float64(0)) != 0 {
		goto I
	}
	V = o
J:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
H:
	z = y
	goto n
I:
	V = base.F64_add(o, U)
	goto J
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		A = 0
		goto K
	}
	X = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), X)), h)
	if base.F64_lt(p, float64(0)) != 0 {
		goto L
	}
	Y = p
M:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
K:
	B = A
	goto p
L:
	Y = base.F64_add(p, X)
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
	if l == 1 {
		L = l1
		goto N
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	Fn1523(m, b+224, b+128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	L = b + 224
N:
	g = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(O & 62914560)
	goto a
A:
	if l == 1 {
		I = l1
		goto Q
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn1523(m, b+224, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	I = b + 224
Q:
	f = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(K & 3932160)
	goto a
z:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	if P == 1 {
		D = b + 256
		goto T
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn1523(m, b+224, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	D = b + 224
T:
	e = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
V:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn1523(m, b+208, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+208))
	i = base.F64_neg(ab)
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(H & F)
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
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		E = 0
		goto Y
	}
	Z = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), Z)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto Z
	}
	aa = q
aa:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
Y:
	F = E
	goto V
Z:
	aa = base.F64_add(q, Z)
	goto aa
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		G = 0
		goto ab
	}
	ac = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ac)), i)
	if base.F64_lt(r, float64(0)) != 0 {
		goto ac
	}
	ad = r
ad:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
ab:
	H = G
	goto X
ac:
	ad = base.F64_add(r, ac)
	goto ad
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		J = 0
		goto ae
	}
	ae = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ae)), f)
	if base.F64_lt(s, float64(0)) != 0 {
		goto af
	}
	af = s
ag:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
ae:
	K = J
	goto S
af:
	af = base.F64_add(s, ae)
	goto ag
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		N = 0
		goto ah
	}
	ag = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ag)), g)
	if base.F64_lt(t, float64(0)) != 0 {
		goto ai
	}
	ah = t
aj:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
ah:
	O = N
	goto P
ai:
	ah = base.F64_add(t, ag)
	goto aj
}
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, q, d, f, P, g, k, Q, r, s, t, R, S int32
	var T, U, V, u, W, h, X, Y, Z, aa, ab, ac, v, i, ad, j int32
	var l, ae, w, x, y, af, ag, ah, n, o, p int32
	var c, ai, aj, ak, al, am, an, e, ao, ap, aq, ar, z, as, at, au int64
	var A, av, aw, B, C, D, ax, ay, az, aA, aB, aC, aD, E, F, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, G, H, I, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW int64
	var aX, aY, aZ, J, K, a0, a1, a2, a3, a4 float64
	L = m.G0
	b = L - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+528)) < 131073 {
		goto c
	}
	Fn1427(m, b+528)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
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
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ai == 7 {
		goto h
	}
	f = q
i:
	if f == 0 {
		g = q
		goto j
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = P
j:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[92])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	r = d + Q
	s = k & 65535
	t = s << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	aY = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aY
k:
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	U = Fn3674(m, S, 6)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	u = U + V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 19
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	Fn1119(m, b+512, b+288, l1, b+272, b+256, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = d + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+384)))
	aZ = *(*float64)(unsafe.Add(a, uint32(h)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	Fn2471(m, b+448, b+224, b+208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(A+-1) {
		goto l
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+448))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto b
	}
e:
	v = 0
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aI == 7 {
		goto m
	}
	i = v
n:
	if i == 0 {
		j = v
		goto o
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ad
o:
	if j == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[93])))
	if int32(uint32(l)>>16) != j {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	w = d + ae
	x = l & 65535
	y = x << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	a2 = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a2
p:
	G = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn3806(m, b+464, b+32, 88000, 1094624)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	if base.I32_wrap_i64(I) != 0 {
		goto q
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto r
	}
q:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto t
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	n = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto g
	}
	if o&2147483519 == 67 {
		goto g
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a4) != 0) != 0 {
		p = n
		goto u
	}
g:
	p = b
u:
	aT = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
v:
	m.G0 = b + 2576
	return
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(aX)
	goto i
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	Fn1554(m, b+480, b+304, 86568, 1094336)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
b:
	a0 = *(*float64)(unsafe.Add(a, uint32(h)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a0
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	Fn2466(m, b+336, b+176, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn3806(m, b+416, b+128, 84560, 1094408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn3806(m, b+400, b+112, 84576, 1094480)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	F = 4680789224721481728
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn2464(m, b+336, b+96, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
l:
	if A == 0 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Y = Fn3680(m, b+192)
	a = m.M
	if Y != 0 {
		goto e
	}
	goto b
m:
	i = base.I32_trunc_sat_f64_u(a1)
	goto n
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn1554(m, b+336, b+48, 85032, 1094552)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	goto s
t:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto v
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, g, h, V, W, i, X int32
	var c, Y, Z, aa, ab, ac, ad, ae, af, j, k, ag, ah, ai, aj, ak int64
	var al, am, an, l, n, ao, o, ap, aq, p, q, r, s, t, u, v int64
	var ar, as, at, au, av, w, aw, ax, x, ay, az, y int64
	var aA, aB, aC, d, f, aD, aE, e, z, A, aF, aG, aH, aI float64
	B = m.G0
	b = B - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+352)) < 131073 {
		goto d
	}
	Fn1427(m, b+352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E != 7 {
		goto e
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto e
	}
	d = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 1 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	Fn3806(m, b+256, b+192, 149152, 1333880)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	Fn3806(m, b+288, b+176, 176368, 1333952)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	Fn3806(m, b+272, b+160, 176384, 1334024)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	Fn3806(m, b+256, b+144, 149152, 1334096)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if P != 7 {
		goto i
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aD) == 0 {
		e = f
		goto j
	}
i:
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn3806(m, b+256, b+128, 149152, 1334168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	Fn3806(m, b+256, b+112, 176368, 1334240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	o = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	aE = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(o) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0))
j:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	z = float64(0)
	if base.F64_gt(e, z)|base.F64_lt(e, z) != 1 {
		goto k
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn3806(m, b+256, b+96, 149152, 1334312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn3806(m, b+256, b+80, 176368, 1334384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn3806(m, b+256, b+64, 176384, 1334456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
k:
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if ar != 1 {
		goto b
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ne(A, aF) != 0 {
		goto b
	}
c:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2400
	return
a:
	return
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	Fn3806(m, b+256, b+240, 149152, 1333664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if G != 7 {
		goto m
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		d = float64(0)
		goto f
	}
m:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	Fn3806(m, b+320, b+224, 149152, 1333736)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn3806(m, b+304, b+208, 176368, 1333808)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = base.F64_convert_i32_u(base.B2i32(J != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0))
	goto f
b:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto g
	}
	if w != 7 {
		goto n
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto g
	}
n:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	Fn1158(m, b+256, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if x == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	aI = *(*float64)(unsafe.Add(a, uint32(b)+336))
	i = base.B2i32(x != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(i)
	if i != 1 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn1002(m, b+256, l1, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+344))
	h = base.I32_wrap_i64(v)
	if h&-129 != 67 {
		goto o
	}
	if g&-129 == 67 {
		goto p
	}
o:
	if h != g {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(aG) {
		goto b
	}
	goto c
p:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	V = Fn3787(m, b+48, b+32)
	a = m.M
	if V != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, h, y, i, z, A, B, C, j int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var c, R, S, T, U, V, W, k, X, Y, l, d, n, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, e, at, au, av, aw, ax, ay, az, aA, aB, aC, f, g, aD, aE int64
	var aF, aG, aH, aI, o, p, aJ, aK, aL, aM, aN, aO, q int64
	var aP, aQ, aR float64
	r = m.G0
	b = r - 4800
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+640)) < 131073 {
		goto b
	}
	Fn1427(m, b+640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	Fn1150(m, b+2752, b+448, b+432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(l5))) = W
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if k != 7 {
		goto e
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto c
	}
e:
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	Fn3806(m, b+624, b+416, 149152, 1449944)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	h = Fn3674(m, w, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 196
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(h)
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	ae = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	Fn1127(m, b+2752, b+400, l1, b+384, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ah
	if k == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	Fn1559(m, b+2752, b+288, 149152, b+272, 1450016, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	Fn1559(m, b+2752, b+256, 158224, b+240, 1450088, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	j = C + l1
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aQ
	D = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn1511(m, b+576, 2)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	Fn3806(m, b+560, b+224, 159616, 1450160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn2469(m, b+544, b+208, b+192, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if D == 0 {
		goto g
	}
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn1559(m, b+2752, b+144, 159616, b+128, 1450232, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4611686018427387904
	if 33030144 <= uint32(b+2752) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+2752)) < 131073 {
		goto d
	}
	Fn1427(m, b+2752)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = f
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	Fn1101(m, b+2704, l1, b+112, b+96, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	Fn492(m, l6, l1, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if L != 7 {
		goto h
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto c
	}
h:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	p = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn300(m, b+2752, l1, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto i
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
j:
	m.G0 = b + 4800
	return
a:
	return
g:
	Fn3694(m, 42, 85048)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 85048)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto j
}
func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, s, k, t, f, u, S, v, w, T, x, y, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, l, n, o int32
	var z, g, A, ag, ah, ai, aj, B, ak, al, am, C, an, ao, ap, aq int64
	var h, D, ar, as, at, au, av, aw, ax, i, ay, az, aA, aB, aC, aD int64
	var c, E, F, aE, aF, aG, j, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT int64
	var p, G, H, aU, d, I, q, J, aV, e, K, r, L, aW, aX, N float64
	var O, aY, aZ float64
	P = m.G0
	b = P - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+688)) < 131073 {
		goto b
	}
	Fn1427(m, b+688)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	g = 37
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	k = s + l1
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	p = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = p
	f = s + t
	A = int64(*(*uint8)(unsafe.Add(a, uint32(f)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	G = *(*float64)(unsafe.Add(a, uint32(f)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = p
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4080)))
	H = *(*float64)(unsafe.Add(a, uint32(f)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(u) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = p
	if A == 1 {
		d = G
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	Fn1523(m, b+560, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = aU
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	if u&255 == 1 {
		e = H
		goto j
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	Fn1523(m, b+544, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+544))
	e = aV
j:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
	if U != 1 {
		goto c
	}
	aW = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	if base.F64_ne(aW, base.F64_convert_i32_s(y&w)) != 0 {
		goto c
	}
	aX = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aX
	B = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	Fn3806(m, b+656, b+352, 148888, 1419560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if W != 6 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	Fn1927(m, b+448, b+256)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(C+-1) {
		goto n
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+448))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto d
	}
e:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn1947(m, b+624, b+144, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
o:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aL
p:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto q
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	l = b + 96
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto f
	}
	if n&2147483519 == 67 {
		goto f
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aZ) != 0) != 0 {
		o = l
		goto r
	}
f:
	o = b + 80
r:
	aQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
s:
	m.G0 = b + 2736
	return
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		v = 0
		goto t
	}
	I = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), I)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto u
	}
	J = q
v:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
t:
	w = v
	goto i
u:
	J = base.F64_add(q, I)
	goto v
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		x = 0
		goto w
	}
	K = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), K)), e)
	if base.F64_lt(r, float64(0)) != 0 {
		goto x
	}
	L = r
y:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
w:
	y = x
	goto l
x:
	L = base.F64_add(r, K)
	goto y
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	E = 4685814267738324992
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1509(m, b+528, b+64, b+48, b+32, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	Fn3692(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	Fn3806(m, b+576, b+336, 26592, 1691144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	Fn2469(m, b+640, b+320, b+304, b+288, b+272)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	Fn3806(m, b+560, b+224, 26592, 1419632)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aY
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn2469(m, b+624, b+208, b+192, b+176, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
n:
	if C == 0 {
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	X = Fn3680(m, b+240)
	a = m.M
	if X == 0 {
		goto e
	}
	goto d
q:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto s
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var D, a, E, F, G, h, d, H, e, I, J, K, L, N, O, P int32
	var Q, R, S, T, i, U int32
	var c, V, W, j, k, X, Y, Z, aa, l, n, ab, ac, o, p, ad int64
	var ae, af, ag, ah, ai, f, aj, ak, al, q, r, am, an, s, t, ao int64
	var ap, aq, ar, u, v, w, x, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH int64
	var g, y, aI, z, A, B, C float64
	D = m.G0
	a = D - 2656
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(E-(a+592)) < 131073 {
		goto e
	}
	Fn1427(m, a+592)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 37
	G = *(*int32)(unsafe.Add(b, _consts[0]))
	h = G + l1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(h)+2496)))
	g = *(*float64)(unsafe.Add(b, uint32(h)+2488))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto g
	}
	y = float64(0)
	if base.F64_gt(g, y)|base.F64_lt(g, y) != 1 {
		goto b
	}
h:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if e < 6 {
		goto c
	}
	aI = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aI) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = j
	k = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = k
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	Fn1765(m, a+576, a+336, a+320)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	n = 4684025362319933440
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	ab = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ac
	Fn1710(m, l2, a+304, a+288)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 4683887098732740608
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = p
	ad = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = p
	Fn1978(m, a+448, a+272, -1925467671)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ai
	Fn1878(m, a+560, a+256, a+240)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = f
	aj = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aj
	if 1 < uint64(f+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+560))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
f:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aH
k:
	m.G0 = a + 2656
	return
a:
	return
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto k
g:
	if d&255 == 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = W
	H = Fn3680(m, a+352)
	b = m.M
	if H != 0 {
		goto h
	}
	goto b
c:
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aa
	goto i
d:
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = q
	r = 4683887098732740608
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = q
	Fn1978(m, a+544, a+208, -1925467671)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = an
	Fn3806(m, a+528, a+192, 91008, 1146536)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 4684025637197840384
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = t
	ao = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ar
	Fn2464(m, a+2640, a+176, a+160, a+144)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	Fn3806(m, a+512, a+128, 139288, 1146608)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = w
	x = 4684026461831561216
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = x
	as = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ax = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aw
	Fn2469(m, a+2640, a+112, a+96, a+80, a+64)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aB
	Fn2471(m, a+496, a+48, a+32)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+504))
	if i != 33 {
		goto l
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aD
	Fn1896(m, a+368, a+16)
	b = m.M
	aE = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = aF
	U = Fn3786(m, a, 26696, 8)
	b = m.M
	C = base.F64_convert_i32_s(U)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = C
	goto f
j:
	if f == 0 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = al
	N = Fn3680(m, a+224)
	b = m.M
	if N != 0 {
		goto f
	}
	goto d
l:
	if i == 6 {
		goto n
	}
	B = float64(0)
o:
	C = B
	goto m
n:
	B = float64(1)
	goto o
}
func Fn1285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, i, e, K, L, N, O, P, Q, j, l, g, n int32
	var k, R, S, T, o, U, V, W, X, Y, Z, aa, ab int32
	var c, p, q, ac, ad, r, s, ae, af, ag, ah, t, ai, aj, u, v int64
	var ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, w, x, aE, y, aF, aG, aH, z, A, f, aI int64
	var aJ, B int64
	var aK, aL, d, C, D, E, F, G float64
	H = m.G0
	b = H - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+416)) < 131073 {
		goto e
	}
	Fn1427(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = i + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	aK = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aK
	if p == c {
		goto i
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	r = 4680833754942406656
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	Fn1559(m, b+384, b+256, 88696, b+240, 1668536, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aL = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aL
	if s == 0 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn1559(m, b+2480, b+224, 88744, b+208, 1668608, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	d = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	C = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	if t != 72 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(C))))
	E = base.F64_convert_i32_u(N)
m:
	if base.F64_lt(d, E) != 0 {
		goto f
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto o
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
p:
	m.G0 = b + 2496
	return
a:
	return
i:
	Fn3694(m, 42, 85048)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3694(m, 42, 85048)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = F
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(j)
	if j != 72 {
		goto q
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_u(d)
r:
	if 2147483646 < uint32(g) {
		goto h
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto h
	}
	n = base.I32_trunc_sat_f64_u(F)
	k = i + n
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(R) <= uint32(g) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(S) <= uint32(g) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = *(*int64)(unsafe.Add(a, uint32(i+T+g<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	if base.I32_wrap_i64(x) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(n)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	Fn2157(m, b+336, b+48, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
t:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	Fn2464(m, b+2480, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l4))) = G
	d = G
	goto k
u:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	P = Fn3800(m, b+176, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != -1 {
		goto n
	}
	goto f
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn2465(m, b+2480, b+192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = D
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = v
	if u != v {
		goto u
	}
	E = D
	goto m
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = w
	goto c
q:
	if j&127 != 67 {
		goto v
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn1679(m, b+2480, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	goto d
g:
	if base.F64_gt(d, float64(0)) != 0 {
		goto w
	}
	l = 0
x:
	g = l
	goto r
w:
	l = -1
	goto x
h:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn2471(m, b+352, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
s:
	if h&4398046511104 != 0 {
		o = b + 2480
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
v:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn2471(m, b+2480, b+144, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	goto d
o:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto p
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p, q, r, s, t, u int32
	var c, d, v, w, x, e, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac int64
	var f, g float64
	h = m.G0
	a = h - 2400
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(i-(a+352)) < 131073 {
		goto c
	}
	Fn1427(m, a+352)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	k = Fn1830(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(k)
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = v
	Fn3806(m, a+320, a+240, 81288, 1049760)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+328))
	if o != 6 {
		goto e
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = x
	Fn1927(m, a+256, a+144)
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if 1 < uint64(e+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+256))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
d:
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn2464(m, a+304, a+32, a+16, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
h:
	m.G0 = a + 2400
	return
a:
	return
e:
	K = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = L
	Fn3806(m, a+272, a+224, 81120, 1052064)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = U
	Fn2469(m, l0, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	Fn3806(m, a+288, a+112, 81120, 1050840)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	Fn2469(m, a+304, a+96, a+80, a+64, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
f:
	if e == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = z
	p = Fn3680(m, a+128)
	b = m.M
	if p == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, d, f, g, h, H, I, i, J, K, L, N, O, P, j int32
	var e, Q, R, S, T, U, V int32
	var W, k, l, X, Y, Z, c float64
	var n, o, aa, ab, ac, ad, p, ae, af, ag, ah, q, r, s, ai, aj int64
	var ak, t, u, v, w, al, am, x, y, z, A, an, ao, B, C, D int64
	var E, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, F int64
	G = m.G0
	b = G - 608
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(W)
	if base.B2i32(d == 7)&base.B2i32(f == 0) != 0 {
		goto d
	}
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o != 1 {
		goto i
	}
	if n != 1 {
		goto c
	}
	if base.F64_eq(k, l) != 0 {
		goto e
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto f
	}
	if p != 7 {
		goto j
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto f
	}
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	Fn1791(m, b+592, b+416, b+400)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(Y, float64(0)) != 0 {
		goto k
	}
	i = b + 576
	Fn1511(m, i, 2)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Z))
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	r = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn1780(m, i, b+224, b+208, b+192, 344506837)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	al = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn1780(m, b+576, b+176, b+160, b+144, 1217607948)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	an = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn1780(m, b+576, b+128, b+112, b+96, -2091850227)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	B = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn1780(m, b+576, b+80, b+64, b+48, 378559351)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1778(m, b+576, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 608
	return
e:
	Fn3694(m, 42, 60232)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 50256)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3694(m, 42, 60200)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = base.I32_wrap_i64(n)
	h = base.I32_wrap_i64(o)
	if h&-129 != 67 {
		goto l
	}
	if g&-129 == 67 {
		goto m
	}
l:
	if h != g {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) != base.I32_trunc_sat_f64_u(l) {
		goto c
	}
	goto e
m:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	H = Fn3787(m, b+448, b+432)
	a = m.M
	if H != 0 {
		goto e
	}
	goto c
a:
	return
k:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P != 1 {
		goto n
	}
	if d != 72 {
		goto o
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	e = base.I32_trunc_sat_f64_u(c)
p:
	if 2147483646 < uint32(e) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto h
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	Fn3771(m, f, e, b+240)
	a = m.M
	goto b
n:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	Fn1764(m, b+592, b+384, b+368, b+352)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
o:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	Fn1764(m, b+592, b+336, b+320, b+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto q
	}
	j = 0
r:
	e = j
	goto p
q:
	j = -1
	goto r
h:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	Fn1764(m, b+592, b+288, b+272, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, s, t, k, f, l, W, X, u, v, Y, Z, n, aa, ab, ac int64
	var ad, ae, w, x, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, y, z, A, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, g, aH, aI, B, d, C, D, aJ, aK, aL, E, F, aM int64
	var aN, G int64
	var aO, b, o, i, H, p, I, J, K, L, N, aP, aQ, aR, aS, aT int32
	var j, aU, aV, aW, aX, O, aY, h, aZ, a0, c, P, q, a1, a2, a3 int32
	var Q, R, S, T, a4, a5 int32
	var a6, U, a7, a8, a9, r, V, ba, bb, bc float64
	e = 0
	aO = m.G0
	b = aO - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = 4294967295
	k = s & t
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = base.I32_trunc_sat_f64_u(a6)
	i = base.I32_wrap_i64(s)
	H = i & -129
	U = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = base.I32_trunc_sat_f64_u(U)
	f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = f & t
	if l != e {
		goto e
	}
	if p != 0 {
		goto e
	}
	I = 1
	J = base.B2i32(k == 2)
	K = 0
	L = base.B2i32(o == K)
	if base.B2i32(i == I)|(base.B2i32(H == 67)|(J&L|(J&base.B2i32(o == I)|base.B2i32(k == 7)&L))) == K {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
b:
	m.G0 = b + 304
	return
j:
	Fn3694(m, 42, 49952)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 49904)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if i == 4 {
		goto k
	}
	N = 0
	if base.B2i32(H != 67)&(base.B2i32(5 < i)&(base.B2i32(k != 7)|base.B2i32(o != N))) == N {
		goto g
	}
k:
	u = 4677089368094015488
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn1777(m, b+288, b+208, b+192, -811401934)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if base.I32_wrap_i64(n) != 6 {
		goto g
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa&4294967167 != 67 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
m:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a7
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn2464(m, b+256, b+160, b+144, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj
g:
	if l != 0 {
		goto n
	}
	if p == 0 {
		goto o
	}
	if f == 0 {
		goto f
	}
n:
	if f != 7 {
		goto p
	}
	if p == 0 {
		goto f
	}
p:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak&4294967167 != 67 {
		goto q
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
r:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	if l != 6 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	Fn2469(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
o:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j = base.I32_wrap_i64(A)
	switch j + -4 {
	case 0:
		goto s
	default:
	case 29:
		goto t
	case 30:
		goto u
	case 31:
		goto v
	case 32:
		goto w
	}
x:
	if 6 < j {
		goto c
	}
	if j == 1 {
		goto c
	}
	if j&-129 == 67 {
		goto c
	}
	F = A & 4294967295
	R = base.B2i32(F == 2)
	bc = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = base.I32_trunc_sat_f64_u(bc)
	T = base.B2i32(S == 0)
	if R&T != 0 {
		goto c
	}
	if R&base.B2i32(S == 1) != 0 {
		goto c
	}
	if base.B2i32(F == 7)&T == 0 {
		goto y
	}
c:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
a:
	return
l:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn1506(m, b+288, b+176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto m
q:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	Fn1506(m, b+288, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto r
t:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	h = b + 288
	aZ = 0
	a0 = m.G0
	c = a0 - 48
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, uint32(b+32)))
	q = P + base.I32_trunc_sat_f64_u(ba)
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a1 == aZ {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a2 != 0 {
		goto A
	}
z:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
d:
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aJ
	Q = base.I32_wrap_i64(D)
	if Q == 33 {
		goto B
	}
	if Q != 6 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 4607182418800017408
h:
	m.G0 = c + 48
	bb = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(bb, float64(0)) != 0 {
		goto x
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
s:
	Fn3694(m, 42, 50088)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = *(*int64)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(a8))))
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	r = base.F64_reinterpret_i64(g)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto E
	}
	V = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	goto b
w:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aC&4294967167 != 67 {
		goto G
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto b
v:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU == 1 {
		ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = az
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn1514(m, l0, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
G:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn1506(m, l0, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
D:
	if g&4398046511104 != 0 {
		O = b + 288
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		a9 = *(*float64)(unsafe.Add(a, uint32(b)+288))
		r = a9
		goto i
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
E:
	V = float64(1)
	goto F
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(P+a3)))
	if d == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
		goto d
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto d
	}
	if d&4398046511104 != 0 {
		Fn3675(m, c+32, d)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
C:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto h
B:
	aK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aL
	Fn1895(m, h, c)
	a = m.M
	goto h
y:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto b
}
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, ad, ae, af, ag, u, e, v, w, x, ah, ai, y, f, z, A int64
	var B, C, D, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, E, F, ax, ay, az, aA, k, G, aB, aC, aD, aE, aF, aG, aH int64
	var l, aI, aJ, H, I, aK, aL, n, aM, J, aN, aO, aP, aQ, K, L int64
	var aR, aS, aT, aU, aV, aW int64
	var aX, b, aY, h, o, aZ, c, N, a0, O, p, a1, a2, a3, a4, a5 int32
	var a6, i, q, a7, d, P, a8, Q, r, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, R, S, bi, s, T, bj, bk, bl, bm, U, bn, bo, bp, V int32
	var W, bq, j, br, t, X, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, Y, Z, bC, bD, bE, aa, ab, ac, bF float64
	g = 0
	aX = m.G0
	b = aX - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY != 0 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ae
l:
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	h = b + 464
	o = b + 336
	aZ = m.G0
	c = aZ - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if N == 6 {
		goto m
	}
	if N != 33 {
		goto n
	}
	a0 = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(o)))
	p = O + base.I32_trunc_sat_f64_u(bw)
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a1 == a0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a2 != 0 {
		goto p
	}
o:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	Fn1891(m, h, c)
	a = m.M
g:
	m.G0 = c + 48
	by = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_eq(by, float64(0)) != 0 {
		goto q
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	i = b + 464
	q = b + 320
	a7 = m.G0
	d = a7 - 48
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if P == 6 {
		goto r
	}
	if P != 33 {
		goto s
	}
	a8 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(q)))
	r = Q + base.I32_trunc_sat_f64_u(bz)
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a9 == a8 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ba != 0 {
		goto u
	}
t:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
e:
	A = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	Fn1891(m, i, d)
	a = m.M
h:
	m.G0 = d + 48
	bB = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_eq(bB, float64(0)) != 0 {
		goto v
	}
	Fn1511(m, b+432, 4)
	a = m.M
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	D = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	Fn1777(m, b+416, b+304, b+288, 132808088)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn1786(m, b+464, b+272, b+256)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn3639(m, l0, b+240, b+224, b+208, b+192)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if F != 1 {
		goto w
	}
	if E != 1 {
		goto c
	}
	if base.F64_ne(Y, Z) != 0 {
		goto c
	}
b:
	m.G0 = b + 480
	return
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(o)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+base.I32_trunc_sat_f64_u(bx))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[91]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(a6)>>4) & 1)
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto g
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(O+a3)))
	if e == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn3675(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
i:
	Fn3694(m, 42, 5120)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3694(m, 42, 51664)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3694(m, 42, 51632)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(q)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+base.I32_trunc_sat_f64_u(bA))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[91]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(be)>>4) & 1)
	goto h
s:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
u:
	bb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(Q+bb)))
	if f == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn3675(m, d+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
a:
	return
c:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto i
	}
	if k != 7 {
		goto x
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bC) == 0 {
		goto i
	}
x:
	s = base.I32_wrap_i64(k)
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	T = base.I32_wrap_i64(G)
	if T == 7 {
		goto j
	}
	if T != 33 {
		goto y
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn1769(m, b+448, b+144)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+448))
	l = aE
	aa = bD
z:
	if base.I32_wrap_i64(l) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aa
A:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	H = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn1777(m, b+464, b+112, b+96, 132808088)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	ab = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+416))
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if J != 1 {
		goto B
	}
	j = base.B2i32(n == 1) & base.F64_eq(ab, ac)
f:
	if base.B2i32(s != 33)&base.B2i32(uint32(s+-8) < 4294967294)|j != 1 {
		goto b
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn1777(m, b+400, b+48, b+32, 132808088)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if t&-129 == 67 {
		goto b
	}
	if t < 6 {
		goto b
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+400))
	X = 0
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bF) != X) == X {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn1771(m, b+464, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
w:
	R = base.I32_wrap_i64(E)
	S = base.I32_wrap_i64(F)
	if S&-129 != 67 {
		goto C
	}
	if R&-129 == 67 {
		goto D
	}
C:
	if S != R {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Y) != base.I32_trunc_sat_f64_u(Z) {
		goto c
	}
	goto b
D:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	bi = Fn3787(m, b+176, b+160)
	a = m.M
	if bi != 0 {
		goto b
	}
	goto c
k:
	Fn1880(m, b+464, s)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto A
j:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+464))
	U = bm + base.I32_trunc_sat_f64_u(bE)
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(U)+5)))
	bn = *(*int32)(unsafe.Add(a, uint32(U)+8))
	l = aH
	aa = base.F64_convert_i32_s(bn)
	goto z
y:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	Fn1767(m, b+464, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bl != 7 {
		goto k
	}
	goto j
B:
	V = base.I32_wrap_i64(n)
	W = base.I32_wrap_i64(J)
	if W&-129 != 67 {
		goto E
	}
	if V&-129 == 67 {
		aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
		aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
		aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
		bq = Fn3787(m, b+80, b+64)
		a = m.M
		j = base.B2i32(bq != 0)
		goto f
	}
E:
	if W != V {
		j = 0
		goto f
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(ab) == base.I32_trunc_sat_f64_u(ac))
	goto f
}
func Fn1589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, ac, o, ad, ae, C, D, s, g, p, af, t, q, ag, ah int64
	var E, h, ai, d, F, G, aj, H, I, ak, al, J, u, am, an, ao int64
	var ap, v, w, e, aq, i, K, L, ar, N int64
	var as, b, j, O, c, at, au, av, P, aw, ax, ay, az, Q, aA, aB int32
	var aC, aD, aE, R, S, T, aF, U, aG, aH, aI, aJ, aK, V, aL, aM int32
	var W, aN, aO int32
	var aP, aQ, x, y, X, z, r, aR, Y, A, aS, k, Z, aa, B, aT float64
	var ab, l float64
	_ = aA
	n = 0
	as = m.G0
	b = as - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = base.I32_trunc_sat_f64_u(aP)
	c = j + O
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(at) < 3 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(au) < 3 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+av)+16))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto i
	}
	y = base.F64_reinterpret_i64(f)
j:
	X = float64(0)
	if base.F64_gt(y, X)|base.F64_lt(y, X) != 1 {
		goto b
	}
a:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 304
	return
f:
	Fn3694(m, 42, 5840)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3694(m, 42, 5728)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn3771(m, O, 2, b+160)
	a = m.M
	z = float64(0)
	s = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax == 0 {
		p = s
		r = z
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == 0 {
		p = s
		r = z
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+az)))
	if g == 0 {
		p = s
		r = z
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto l
	}
	p = 1
	r = base.F64_reinterpret_i64(g)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = r
m:
	A = float64(0)
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(aC) {
		goto n
	}
	d = 0
	k = A
d:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	S = Fn3801(m, b+112, b+96)
	a = m.M
	if S != 2 {
		U = S
		goto o
	}
	if base.I32_wrap_i64(d) == 2 {
		goto h
	}
	if d&4294967167 != 67 {
		goto h
	}
	T = base.I32_trunc_sat_f64_u(k)
	if T == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j+T)))
	U = base.B2i32(aF == 0)
o:
	if U != 0 {
		goto a
	}
h:
	H = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn1777(m, b+288, b+80, b+64, 1607383141)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	Z = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Z
	u = J & 4294967295
	if base.B2i32(u != 7)&base.B2i32(u != 0) != 0 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto a
	}
p:
	if u != 6 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn2475(m, b+288, b+48, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	v = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+288))
	B = float64(0)
	w = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aI) < 4 {
		i = w
		l = B
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aJ) < 4 {
		i = w
		l = B
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aK)+24))
	if e == 0 {
		i = w
		l = B
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	i = 1
	l = base.F64_reinterpret_i64(e)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	K = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	aL = Fn3801(m, b+16, b)
	a = m.M
	switch aL {
	case 0, 2:
		goto r
	default:
	}
	if v != 32 {
		goto a
	}
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(aa))+34)) = uint8(aM)
	goto a
s:
	if o == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	aw = Fn3680(m, b+176)
	a = m.M
	if aw != 0 {
		goto a
	}
	goto b
i:
	if f&4398046511104 == 0 {
		goto t
	}
	P = b + 288
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = aQ
	o = ac
u:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	if 1 < uint64(o+-1) {
		goto s
	}
	y = x
	goto j
t:
	x = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	o = int64(uint64(f)>>43) & 255
	goto u
l:
	if g&4398046511104 == 0 {
		goto v
	}
	Q = b + 288
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+288))
	t = af
	Y = aR
w:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	if t&4294967294 != 38 {
		goto m
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	aA = Fn3635(m, b+144, b+128, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	goto a
v:
	t = int64(uint64(g)>>43) & 255
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto w
c:
	return
n:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(4 <= uint32(aD)) {
		d = 0
		k = A
		goto d
	}
	E = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aE)+24))
	if h == E {
		d = E
		k = A
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		d = 1
		k = base.F64_reinterpret_i64(h)
		goto d
	}
	if h&4398046511104 != 0 {
		R = b + 288
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
		aS = *(*float64)(unsafe.Add(a, uint32(b)+288))
		d = ai
		k = aS
		goto d
	}
	d = int64(uint64(h)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
q:
	if e&4398046511104 != 0 {
		V = b + 288
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
		aT = *(*float64)(unsafe.Add(a, uint32(b)+288))
		i = aq
		l = aT
		goto e
	}
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ab
	i = int64(uint64(e)>>43) & 255
	l = ab
	goto e
r:
	W = base.I32_wrap_i64(v)
	if W&-129 == 67 {
		goto f
	}
	if W < 6 {
		goto f
	}
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aa) == 0) != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, C, ax, v, k, D, ay, d, h, E, F, G, w, l, az int32
	var aA, aB, aC, e, aD, H, n, I, J, aE, K, aF, aG, aH, L, x int32
	var N, aI, aJ, y, O, aK, aL, P, Q, R, S, aM, T, U, i, aN int32
	var aO, aP, aQ, aR, aS, V, W, o, aT, j, X, Y, Z, aU, aa, aV int32
	var aW, ab, ac, aX, aY, ad, ae, af, ag, ah, ai, aj, aZ, a0 int32
	var z, ak, A, al, am, a1, a2, a3, f, p, an, a4, ao, ap, q, g float64
	var a5, a6, r, aq, ar, s, a7, c float64
	var B, as, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, at, t int64
	var bk, bl, bm, au, u, bn, bo, bp, av, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC int64
	aw = m.G0
	b = aw - 352
	m.G0 = b
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if B != 9 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(z))+4)))
	d = C
	A = base.F64_convert_i32_u(ax & 1)
j:
	al = float64(0)
	if base.F64_gt(A, al)|base.F64_lt(A, al) != 1 {
		L = d
		goto f
	}
	h = d + base.I32_trunc_sat_f64_u(z)
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[79]))))
	w = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81])))
	if uint32(az) <= uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80]))) = l + G
	aA = *(*int32)(unsafe.Add(a, _consts[82]))
	aB = 72
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(l)>>4)))) = uint8(aB)
	e = l
l:
	aD = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	n = H + e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	I = e + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	base.MemoryFill(m, H+I, int32(0), int32(32))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = base.I32_trunc_sat_f64_u(am)
	aE = *(*int32)(unsafe.Add(a, uint32(d+J)))
c:
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = d + base.I32_trunc_sat_f64_u(a3)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if aK == 0 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	Fn1737(m, b+336, b+272, b+256, 2, O)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	f = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto g
	}
	i = base.I32_trunc_sat_f64_s(f)
o:
	if i == -1 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 0
	p = base.F64_convert_i32_s(i)
	an = base.F64_convert_i32_s(aN)
	if as&4294967295 != 195 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn2108(m, b+288, b+160, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	bq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	Fn3779(m, b+336, e, b+112)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[95]))
	if i != aQ {
		goto c
	}
	if i < aE {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
p:
	aR = *(*int32)(unsafe.Add(a, uint32(d+e)))
	if aR != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 352
	return
b:
	Fn3694(m, 42, 50984)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	af = 0
	if N&33 == af {
		aj = af
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ah = 0
	if ah < ag {
		goto w
	}
	ai = ah
x:
	aj = ai
v:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn1603(m, l0, b+16, b, 0, aj)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto d
f:
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = L + base.I32_trunc_sat_f64_u(a2)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if aI == 0 {
		goto u
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn1737(m, l0, b+48, b+32, 0, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
y:
	if k&-129 == 67 {
		goto b
	}
	if k < 6 {
		goto b
	}
	K = 0
	if base.B2i32(B != 7)|base.B2i32(v != K) == K {
		goto b
	}
	Fn1880(m, b+336, 9)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if k != aG {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if v != base.I32_trunc_sat_f64_u(a1) {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aH
	goto f
i:
	v = base.I32_trunc_sat_f64_u(z)
	k = base.I32_wrap_i64(B)
	if k != 9 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(D+v)+4)))
	if ay&1 != 0 {
		goto z
	}
	ak = float64(0)
A:
	d = D
	A = ak
	goto j
z:
	ak = float64(1)
	goto A
k:
	aC = Fn3696(m, G, 72)
	a = m.M
	e = aC
	goto l
a:
	return
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
m:
	if O&33 != 0 {
		goto B
	}
	S = 0
C:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn1603(m, b+336, b+240, b+224, 2, S)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto n
B:
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Q = 0
	if Q < P {
		goto D
	}
	R = Q
E:
	S = R
	goto C
D:
	R = P
	goto E
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto F
	}
	T = 2147483647
G:
	if base.F64_ne(f, f) != 0 {
		goto H
	}
	U = T
I:
	i = U
	goto o
F:
	T = -2147483648
	goto G
H:
	U = 0
	goto I
s:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	V = aS & 144
	if V != 0 {
		goto J
	}
	ao = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ao
	if V != 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	ap = base.F64_add(p, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	c = ap
M:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(c, float64(2.147483648e+09)) != 0 {
		goto O
	}
N:
	if base.F64_lt(c, float64(0)) != 0 {
		goto P
	}
	ad = 2147483647
Q:
	if base.F64_ne(c, c) != 0 {
		goto R
	}
	ae = ad
S:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	goto c
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	au = 67
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	bn = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	bo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	Fn2165(m, b+288, b+208, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto r
J:
	ao = float64(1)
	goto K
L:
	br = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	W = b + 288
	o = b + 96
	aT = m.G0
	j = aT - 16
	m.G0 = j
	q = *(*float64)(unsafe.Add(a, uint32(b+80)))
	g = base.F64_add(q, float64(1))
	a5 = *(*float64)(unsafe.Add(a, uint32(b+64)))
	if base.F64_eq(a5, float64(0)) != 0 {
		s = g
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(o)))
	Y = base.I32_trunc_sat_f64_u(a6)
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	if Z != -1 {
		aa = Z
		goto T
	}
	bx = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(j))) = by
	aU = Fn1658(m, j)
	a = m.M
	aa = aU
T:
	if base.F64_ge(g, base.F64_convert_i32_s(aa)) != 0 {
		s = g
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aV != 67 {
		s = g
		goto e
	}
	r = base.F64_add(base.F64_add(q, q), base.F64_convert_i32_u(Y))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	ab = base.I32_trunc_sat_f64_s(r)
U:
	ac = X + ab
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+6)))
	if uint32((aX+8192)&65535) < 64512 {
		goto V
	}
	aq = base.F64_add(q, float64(2))
W:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+4)))
	if aY&64512 != 55296 {
		goto X
	}
	ar = aq
Y:
	s = ar
e:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(W))) = s
	m.G0 = j + 16
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = a7
	goto M
h:
	aW = Fn3683(m, r)
	a = m.M
	ab = aW
	goto U
V:
	aq = g
	goto W
X:
	ar = g
	goto Y
O:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.I32_trunc_sat_f64_s(c)
	goto c
P:
	ad = -2147483648
	goto Q
R:
	ae = 0
	goto S
w:
	ai = ag
	goto x
}
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, W, aV, X, r, B, aW, C, aX, aY, D, aZ, Y, a0, Z int32
	var aa, E, F, G, p, H, I, J, ab, K, e, ac, ad, a1, a2, ae int32
	var af, L, a3, a4, a5, ag, N, a6, a7, O, a8, ah, ai, s, P, j int32
	var a9, ba, bb, bc, bd, be, aj, Q, ak, R, k, bf, bg, al, am, an int32
	var ao, ap, aq, ar, as, bh, at, au, av, aw, t, u, bi, v, w, ax int32
	var x, S, l, bj, bk, bl, bm, bn, bo, ay, T, az, U, aA, aB, aC int32
	var bp, aD, d, aE, aF, bq, aG, aH, aI, aJ, aK int32
	var br, bs, y, bt, aL, aM, bu, bv, aN, bw, bx, by, V, bz, bA, n int64
	var aO, aP, bB, z, h, aQ, aR, bC int64
	var i, c, aS, aT, q, f, A, o, g float64
	_, _, _ = aZ, a4, bi
	aU = m.G0
	b = aU - 192
	m.G0 = b
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	W = Fn2058(m, b+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = 195
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = base.B2i32(base.I32_wrap_i64(y) == X) & base.B2i32(base.I32_wrap_i64(bt) == X)
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = base.I32_trunc_sat_f64_u(i)
	aW = *(*int32)(unsafe.Add(a, _consts[96]))
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = base.I32_trunc_sat_f64_u(c)
	if aW != C {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[97]))
	if aX != B {
		goto b
	}
	aY = 0
	D = *(*int32)(unsafe.Add(a, _consts[98]))
	if D == aY {
		goto b
	}
	aZ = 0
	Y = *(*int32)(unsafe.Add(a, _consts[99]))
	aL = *(*int64)(unsafe.Add(a, _consts[100]))
	aS = *(*float64)(unsafe.Add(a, _consts[101]))
	if r != 0 {
		t = D
		u = Y
		z = aL
		A = aS
		goto c
	}
	v = D
	w = Y
	h = aL
	o = aS
d:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[79]))))
	S = ax * 12
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[80])))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[81])))
	if uint32(bj) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[80]))) = l + x
	bk = *(*int32)(unsafe.Add(a, _consts[82]))
	bl = -2
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(l)>>4)))) = uint8(bl)
	if x == 0 {
		ay = l
		goto h
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bn+l, bm, x)
	T = l
u:
	az = 2147483647
	if uint32(T) < uint32(az) {
		goto v
	}
	U = az
w:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aC = base.I32_trunc_sat_f64_s(c)
x:
	bp = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aD + U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	bC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	aE = Fn3801(m, b+16, b)
	a = m.M
	if aE != 2 {
		aG = aE
		goto j
	}
	if base.I32_wrap_i64(h) == 2 {
		goto e
	}
	if h&4294967167 != 67 {
		goto e
	}
	aF = base.I32_trunc_sat_f64_u(o)
	if aF != 0 {
		goto y
	}
	g = float64(0)
k:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aJ = base.I32_trunc_sat_f64_s(g)
z:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(U)
	m.G0 = b + 192
	return
g:
	return
c:
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = B
	*(*int32)(unsafe.Add(a, _consts[96])) = C
	*(*int32)(unsafe.Add(a, _consts[98])) = t
	*(*int64)(unsafe.Add(a, _consts[100])) = z
	*(*float64)(unsafe.Add(a, _consts[101])) = A
	*(*int32)(unsafe.Add(a, _consts[99])) = u
	v = t
	w = u
	h = z
	o = A
	goto d
b:
	if r == 0 {
		goto a
	}
	a0 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[103]))
	if Z == a0 {
		goto a
	}
	aa = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aa
	H = Z
	J = aa
	F = G
	p = H
	I = J
A:
	ab = F + 1
	if ab < F {
		goto B
	}
	K = ab
C:
	if K != 512 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E+p))) = 0
D:
	e = E + p
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad != C {
		goto E
	}
	if ac == B {
		goto F
	}
E:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	bu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	a1 = Fn3787(m, b+128, b+112)
	a = m.M
	if a1 == 0 {
		goto m
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(ac)
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	a2 = Fn3787(m, b+96, b+80)
	a = m.M
	if a2 == 0 {
		goto m
	}
F:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(E+I))) = a3
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	*(*int32)(unsafe.Add(a, _consts[103])) = p
G:
	if L == 0 {
		goto a
	}
	if ae != 0 {
		goto H
	}
	V = 1
I:
	aT = base.F64_convert_i32_s(ae)
	if r != 0 {
		t = L
		u = af
		z = V
		A = aT
		goto c
	}
	v = L
	w = af
	h = V
	o = aT
	goto d
a:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	N = Fn1600(m, b+64, W)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto g
	}
	a7 = 0
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	n = *(*int64)(unsafe.Add(a, _consts[105]))
	q = *(*float64)(unsafe.Add(a, _consts[106]))
	if r == a7 {
		v = N
		w = O
		h = n
		o = q
		goto d
	}
	a8 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[79]))))
	P = ai * 12
	j = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[80])))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[81])))
	if uint32(a9) <= uint32(j) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[80]))) = j + s
	ba = *(*int32)(unsafe.Add(a, _consts[82]))
	bb = -2
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(j)>>4)))) = uint8(bb)
	if s == 0 {
		aj = j
		goto n
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bd+j, bc, s)
	Q = j
K:
	ak = 2147483647
	if uint32(Q) < uint32(ak) {
		goto L
	}
	R = ak
M:
	k = ah + R
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if base.F64_gt(c, float64(-2.147483649e+09)) == bf {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	an = base.I32_trunc_sat_f64_s(c)
N:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = an
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aq = base.I32_trunc_sat_f64_s(i)
O:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	bB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	ar = Fn3801(m, b+48, b+32)
	a = m.M
	if ar != 2 {
		at = ar
		goto q
	}
	if base.I32_wrap_i64(n) == 2 {
		goto f
	}
	if n&4294967167 != 67 {
		goto f
	}
	as = base.I32_trunc_sat_f64_u(q)
	if as != 0 {
		goto P
	}
	f = float64(0)
r:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aw = base.I32_trunc_sat_f64_s(f)
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aw
	*(*uint16)(unsafe.Add(a, uint32(k)+20)) = uint16(O)
	*(*int32)(unsafe.Add(a, _consts[103])) = R
	t = N
	u = O
	z = n
	A = q
	goto c
B:
	K = 2147483647
	goto C
m:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag != 0 {
		G = K
		H = ag
		J = p
		F = G
		p = H
		I = J
		goto A
	}
	goto a
H:
	V = 72
	goto I
n:
	Q = aj
	goto K
J:
	be = Fn3696(m, s, a8)
	a = m.M
	aj = be
	goto n
L:
	R = Q
	goto M
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto R
	}
	al = 2147483647
S:
	if base.F64_ne(c, c) != 0 {
		goto T
	}
	am = al
U:
	an = am
	goto N
R:
	al = -2147483648
	goto S
T:
	am = 0
	goto U
p:
	if base.F64_lt(i, float64(0)) != 0 {
		goto V
	}
	ao = 2147483647
W:
	if base.F64_ne(i, i) != 0 {
		goto X
	}
	ap = ao
Y:
	aq = ap
	goto O
V:
	ao = -2147483648
	goto W
X:
	ap = 0
	goto Y
f:
	f = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q))
	goto r
q:
	if at != 0 {
		f = float64(0)
		goto r
	}
	goto f
P:
	bh = *(*int32)(unsafe.Add(a, uint32(ah+as)))
	at = base.B2i32(bh == 0)
	goto q
s:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Z
	}
	au = 2147483647
aa:
	if base.F64_ne(f, f) != 0 {
		goto ab
	}
	av = au
ac:
	aw = av
	goto Q
Z:
	au = -2147483648
	goto aa
ab:
	av = 0
	goto ac
h:
	T = ay
	goto u
t:
	bo = Fn3696(m, x, 0)
	a = m.M
	ay = bo
	goto h
v:
	U = T
	goto w
i:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ad
	}
	aA = 2147483647
ae:
	if base.F64_ne(c, c) != 0 {
		goto af
	}
	aB = aA
ag:
	aC = aB
	goto x
ad:
	aA = -2147483648
	goto ae
af:
	aB = 0
	goto ag
e:
	g = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(o))
	goto k
j:
	if aG != 0 {
		g = float64(0)
		goto k
	}
	goto e
y:
	bq = *(*int32)(unsafe.Add(a, uint32(aD+aF)))
	aG = base.B2i32(bq == 0)
	goto j
l:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ah
	}
	aH = 2147483647
ai:
	if base.F64_ne(g, g) != 0 {
		goto aj
	}
	aI = aH
ak:
	aJ = aI
	goto z
ah:
	aH = -2147483648
	goto ai
aj:
	aI = 0
	goto ak
}
func Fn2047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, bW, b, f, J, an, aX, bX, ao, aY, aZ, a0, bY, a1, K, ap int32
	var o, bZ, b0, b1, b2, b3, u, a2, L, N, a3, a4, v, w, aq, b4 int32
	var b5, b6, a5, ar, O, as, a6, b7, at, a7, a8, a9, b8, ba, P, au int32
	var p, b9, ca, cb, cc, cd, x, bb, Q, R, bc, bd, e, c, h, d int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, av, be, bf, aw int32
	var ax, S, ay, bg, cq, az, bh, bi, bj, cr, bk, T, aA, q, cs, ct int32
	var cu, cv, cw, y, bl, U, V, bm, bn, z, A, aB, cx, aC, bo, bp int32
	var aD, aE, W, aF, bq, cy, aG, br, bs, bt, cz, bu, X, aH, r, cA int32
	var cB, cC, cD, cE, B, bv, Y, Z, bw, bx, C, D, aI, cF, aJ, by int32
	var bz, aK, aL, aa, aM, bA, cG, aN, bB, bC, bD, cH, bE, ab, aO, s int32
	var cI, cJ, cK, cL, cM, E, bF, ac, ad, bG, bH, F, G, aP, cN, aQ int32
	var bI, bJ, aR, aS, ae, aT, bK, cO, aU, bL, bM, bN, cP, bO, af, aV int32
	var t, cQ, cR, cS, cT, cU, H, bP, ag, ah, bQ, bR, ai, I, aW, cV int32
	var i int32
	var aj, bS, cW, ak, bT, cX, al, bU, cY, am, bV, cZ int64
	var c0, j, c1, k, c2, l, c3, n float64
	g = l1
	bW = m.G0
	b = bW - 176
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	J = f + l0
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	aX = an + 1
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aX <= bX {
		v = l0
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aY = aX << 1
	aZ = aY << (uint(ao) % 32)
	a0 = int32(int64(aZ) + int64(int32(12)))
	if uint32(a0) < 8193 {
		goto s
	}
	bY = Fn3696(m, a0, 0)
	a = m.M
	u = bY
b:
	a2 = 2147483647
	if uint32(u) < uint32(a2) {
		goto t
	}
	L = a2
u:
	N = f + L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	a3 = an << (uint(ao&31) % 32)
	if a3 == 0 {
		v = L
		goto h
	}
	a4 = 12
	base.MemoryCopy(m, N+a4, J+a4, a3)
	v = L
h:
	w = f + v
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if b4 == 0 {
		goto v
	}
	b5 = 92
	*(*uint16)(unsafe.Add(a, uint32(w+aq<<1)+12)) = uint16(b5)
w:
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + a5
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ar + v
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	a6 = as + a5
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if a6 <= b7 {
		e = v
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a7 = a6 << 1
	a8 = a7 << (uint(at) % 32)
	a9 = int32(int64(a8) + int64(int32(12)))
	if uint32(a9) < 8193 {
		goto x
	}
	b8 = Fn3696(m, a9, 0)
	a = m.M
	x = b8
c:
	bb = 2147483647
	if uint32(x) < uint32(bb) {
		goto y
	}
	Q = bb
z:
	R = ar + Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	bc = as << (uint(at&31) % 32)
	if bc == 0 {
		e = Q
		goto i
	}
	bd = 12
	base.MemoryCopy(m, R+bd, O+bd, bc)
	e = Q
i:
	c = f + e
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g + -8 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto j
	case 4:
		goto D
	case 5:
		goto E
	case 26:
		goto F
	default:
	}
	if g != 92 {
		goto j
	}
F:
	if h == 0 {
		goto G
	}
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(g)
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
a:
	m.G0 = b + 176
	return i
s:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aZ)+int64(int32(19))))>>3))+uint32(_consts[107]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[79]))))
	ap = a1 * 12
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[80])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[81])))
	if uint32(bZ) <= uint32(o) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[80]))) = o + K
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[82]))
	b2 = 254
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(o)>>4)))) = uint8(b2)
	if K == b0 {
		u = o
		goto b
	}
	base.MemoryFill(m, f+o, int32(0), K)
	u = o
	goto b
I:
	b3 = Fn3696(m, K, 0)
	a = m.M
	u = b3
	goto b
t:
	L = u
	goto u
v:
	b6 = 92
	*(*uint8)(unsafe.Add(a, uint32(w+aq)+12)) = uint8(b6)
	goto w
x:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(a8)+int64(int32(19))))>>3))+uint32(_consts[107]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[79]))))
	au = ba * 12
	p = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[80])))
	b9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[81])))
	if uint32(b9) <= uint32(p) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[80]))) = p + P
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[82]))
	cc = 254
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(p)>>4)))) = uint8(cc)
	if P == ca {
		x = p
		goto c
	}
	base.MemoryFill(m, ar+p, int32(0), P)
	x = p
	goto c
J:
	cd = Fn3696(m, P, 0)
	a = m.M
	x = cd
	goto c
y:
	Q = x
	goto z
j:
	if h == 0 {
		goto K
	}
	co = 117
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(co)
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	av = g >> 12
	if 9 < av {
		goto M
	}
	j = base.F64_convert_i32_s(av + 48)
N:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aw = base.I32_trunc_sat_f64_s(j)
O:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	S = ax + e
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	bg = ay + 1
	cq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bg <= cq {
		z = e
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bh = bg << 1
	bi = bh << (uint(az) % 32)
	bj = int32(int64(bi) + int64(int32(12)))
	if uint32(bj) < 8193 {
		goto P
	}
	cr = Fn3696(m, bj, 0)
	a = m.M
	y = cr
d:
	bl = 2147483647
	if uint32(y) < uint32(bl) {
		goto Q
	}
	U = bl
R:
	V = ax + U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(V))) = ay
	bm = ay << (uint(az&31) % 32)
	if bm == 0 {
		z = U
		goto l
	}
	bn = 12
	base.MemoryCopy(m, V+bn, S+bn, bm)
	z = U
l:
	A = f + z
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cx == 0 {
		goto S
	}
	*(*uint16)(unsafe.Add(a, uint32(A+aB<<1)+12)) = uint16(aw)
T:
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
	aC = int32(uint32(g)>>8) & 15
	if 9 < uint32(aC) {
		goto U
	}
	k = base.F64_convert_i32_u(aC | 48)
V:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aD = base.I32_trunc_sat_f64_s(k)
W:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aE + z
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	bq = aF + 1
	cy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bq <= cy {
		C = z
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	br = bq << 1
	bs = br << (uint(aG) % 32)
	bt = int32(int64(bs) + int64(int32(12)))
	if uint32(bt) < 8193 {
		goto X
	}
	cz = Fn3696(m, bt, 0)
	a = m.M
	B = cz
e:
	bv = 2147483647
	if uint32(B) < uint32(bv) {
		goto Y
	}
	Y = bv
Z:
	Z = aE + Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF
	bw = aF << (uint(aG&31) % 32)
	if bw == 0 {
		C = Y
		goto n
	}
	bx = 12
	base.MemoryCopy(m, Z+bx, W+bx, bw)
	C = Y
n:
	D = f + C
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cF == 0 {
		goto aa
	}
	*(*uint16)(unsafe.Add(a, uint32(D+aI<<1)+12)) = uint16(aD)
ab:
	*(*int32)(unsafe.Add(a, uint32(D))) = aI + 1
	aJ = int32(uint32(g)>>4) & 15
	if 9 < uint32(aJ) {
		goto ac
	}
	l = base.F64_convert_i32_u(aJ | 48)
ad:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aK = base.I32_trunc_sat_f64_s(l)
ae:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = aL + C
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	bA = aM + 1
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bA <= cG {
		F = C
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bB = bA << 1
	bC = bB << (uint(aN) % 32)
	bD = int32(int64(bC) + int64(int32(12)))
	if uint32(bD) < 8193 {
		goto af
	}
	cH = Fn3696(m, bD, 0)
	a = m.M
	E = cH
f:
	bF = 2147483647
	if uint32(E) < uint32(bF) {
		goto ag
	}
	ac = bF
ah:
	ad = aL + ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM
	bG = aM << (uint(aN&31) % 32)
	if bG == 0 {
		F = ac
		goto p
	}
	bH = 12
	base.MemoryCopy(m, ad+bH, aa+bH, bG)
	F = ac
p:
	G = f + F
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cN == 0 {
		goto ai
	}
	*(*uint16)(unsafe.Add(a, uint32(G+aP<<1)+12)) = uint16(aK)
aj:
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
	aQ = g & 15
	if 9 < uint32(aQ) {
		goto ak
	}
	n = base.F64_convert_i32_u(aQ | 48)
al:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aR = base.I32_trunc_sat_f64_s(n)
am:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aS + F
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	bK = aT + 1
	cO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bK <= cO {
		ai = F
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bL = bK << 1
	bM = bL << (uint(aU) % 32)
	bN = int32(int64(bM) + int64(int32(12)))
	if uint32(bN) < 8193 {
		goto an
	}
	cP = Fn3696(m, bN, 0)
	a = m.M
	H = cP
g:
	bP = 2147483647
	if uint32(H) < uint32(bP) {
		goto ao
	}
	ag = bP
ap:
	ah = aS + ag
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ah))) = aT
	bQ = aT << (uint(aU&31) % 32)
	if bQ == 0 {
		ai = ag
		goto r
	}
	bR = 12
	base.MemoryCopy(m, ah+bR, ae+bR, bQ)
	ai = ag
r:
	I = f + ai
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	cV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if cV == 0 {
		goto aq
	}
	*(*uint16)(unsafe.Add(a, uint32(I+aW<<1)+12)) = uint16(aR)
ar:
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
	i = ai
	goto a
E:
	if h == 0 {
		goto as
	}
	cm = 114
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(cm)
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
D:
	if h == 0 {
		goto au
	}
	ck = 102
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(ck)
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
C:
	if h == 0 {
		goto aw
	}
	ci = 110
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(ci)
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
B:
	if h == 0 {
		goto ay
	}
	cg = 116
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(cg)
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
A:
	if h == 0 {
		goto aA
	}
	ce = 98
	*(*uint16)(unsafe.Add(a, uint32(c+d<<1)+12)) = uint16(ce)
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	i = e
	goto a
G:
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(g)
	goto H
aA:
	cf = 98
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cf)
	goto aB
ay:
	ch = 116
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(ch)
	goto az
aw:
	cj = 110
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cj)
	goto ax
au:
	cl = 102
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cl)
	goto av
as:
	cn = 114
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cn)
	goto at
K:
	cp = 117
	*(*uint8)(unsafe.Add(a, uint32(c+d)+12)) = uint8(cp)
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(av)
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	bS = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	cW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cW
	Fn3798(m, b+128, b+112, b+96)
	a = m.M
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	j = c0
	goto N
k:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aC
	}
	be = 2147483647
aD:
	if base.F64_ne(j, j) != 0 {
		goto aE
	}
	bf = be
aF:
	aw = bf
	goto O
aC:
	be = -2147483648
	goto aD
aE:
	bf = 0
	goto aF
P:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bi)+int64(int32(19))))>>3))+uint32(_consts[107]))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[79]))))
	aA = bk * 12
	q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[80])))
	cs = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[81])))
	if uint32(cs) <= uint32(q) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[80]))) = q + T
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[82]))
	cv = 254
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(q)>>4)))) = uint8(cv)
	if T == ct {
		y = q
		goto d
	}
	base.MemoryFill(m, ax+q, int32(0), T)
	y = q
	goto d
aG:
	cw = Fn3696(m, T, 0)
	a = m.M
	y = cw
	goto d
Q:
	U = y
	goto R
S:
	*(*uint8)(unsafe.Add(a, uint32(A+aB)+12)) = uint8(aw)
	goto T
U:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aC)
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	bT = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	cX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	Fn3798(m, b+128, b+80, b+64)
	a = m.M
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	k = c1
	goto V
m:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aH
	}
	bo = 2147483647
aI:
	if base.F64_ne(k, k) != 0 {
		goto aJ
	}
	bp = bo
aK:
	aD = bp
	goto W
aH:
	bo = -2147483648
	goto aI
aJ:
	bp = 0
	goto aK
X:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bs)+int64(int32(19))))>>3))+uint32(_consts[107]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<1)+uint32(_consts[79]))))
	aH = bu * 12
	r = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[80])))
	cA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[81])))
	if uint32(cA) <= uint32(r) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[80]))) = r + X
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[82]))
	cD = 254
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(r)>>4)))) = uint8(cD)
	if X == cB {
		B = r
		goto e
	}
	base.MemoryFill(m, aE+r, int32(0), X)
	B = r
	goto e
aL:
	cE = Fn3696(m, X, 0)
	a = m.M
	B = cE
	goto e
Y:
	Y = B
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(D+aI)+12)) = uint8(aD)
	goto ab
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aJ)
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	bU = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	cY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cY
	Fn3798(m, b+128, b+48, b+32)
	a = m.M
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	l = c2
	goto ad
o:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aM
	}
	by = 2147483647
aN:
	if base.F64_ne(l, l) != 0 {
		goto aO
	}
	bz = by
aP:
	aK = bz
	goto ae
aM:
	by = -2147483648
	goto aN
aO:
	bz = 0
	goto aP
af:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bC)+int64(int32(19))))>>3))+uint32(_consts[107]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[79]))))
	aO = bE * 12
	s = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[80])))
	cI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[81])))
	if uint32(cI) <= uint32(s) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[80]))) = s + ab
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[82]))
	cL = 254
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(s)>>4)))) = uint8(cL)
	if ab == cJ {
		E = s
		goto f
	}
	base.MemoryFill(m, aL+s, int32(0), ab)
	E = s
	goto f
aQ:
	cM = Fn3696(m, ab, 0)
	a = m.M
	E = cM
	goto f
ag:
	ac = E
	goto ah
ai:
	*(*uint8)(unsafe.Add(a, uint32(G+aP)+12)) = uint8(aK)
	goto aj
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(aQ)
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	bV = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	Fn3798(m, b+128, b+16, b)
	a = m.M
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	n = c3
	goto al
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aR
	}
	bI = 2147483647
aS:
	if base.F64_ne(n, n) != 0 {
		goto aT
	}
	bJ = bI
aU:
	aR = bJ
	goto am
aR:
	bI = -2147483648
	goto aS
aT:
	bJ = 0
	goto aU
an:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bM)+int64(int32(19))))>>3))+uint32(_consts[107]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[79]))))
	aV = bO * 12
	t = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81])))
	if uint32(cQ) <= uint32(t) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80]))) = t + af
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[82]))
	cT = 254
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(t)>>4)))) = uint8(cT)
	if af == cR {
		H = t
		goto g
	}
	base.MemoryFill(m, aS+t, int32(0), af)
	H = t
	goto g
aV:
	cU = Fn3696(m, af, 0)
	a = m.M
	H = cU
	goto g
ao:
	ag = H
	goto ap
aq:
	*(*uint8)(unsafe.Add(a, uint32(I+aW)+12)) = uint8(aR)
	goto ar
}
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, E, ay, az, F, G, aA, H, I, aB, aC, aD, aE, aF, aG, J int64
	var aH, aI, aJ, h, aK, aL, i, K, L, aM, aN, aO, N, j, O, aP int64
	var aQ, aR, aS, P, aT, aU, Q, R, aV, aW, S, aX, aY, T, U, aZ int64
	var a0, a1, a2, a3, a4 int64
	var a5, b, a6, V, W, t, o, a7, a8, a9, ba, k, bb, X, p, Y int32
	var Z, q, u, l, bc, bd, be, bf, bg, bh, aa, d, ab, ac, ad, ae int32
	var n, r, bi, af, ag, bj, ah, ai, bk, bl, bm, aj, bn, bo, v, bp int32
	var bq, br, w, bs, bt, ak, bu, bv, bw, al, bx, x, by, bz, am, e int32
	var an, bA, bB, y, z, A, f, ao, bC, bD, ap, bE, bF, bG, bH, aq int32
	var bI, bJ, bK, c, ar, B, bL, bM, bN, bO, bP, s, bQ, bR, bS, bT int32
	var C, as, bU int32
	var D, at, bV, bW, bX, bY, au, av, bZ, aw, ax, b0, b1 float64
	_, _, _ = by, bJ, bO
	g = 0
	a5 = m.G0
	b = a5 - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[79]))))
	t = V * 12
	o = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	if uint32(a7) <= uint32(o) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80]))) = o + W
	a8 = *(*int32)(unsafe.Add(a, _consts[82]))
	a9 = 72
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(o)>>4)))) = uint8(a9)
	k = o
q:
	bb = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	p = X + k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	Y = k + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	base.MemoryFill(m, X+Y, int32(0), int32(32))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[79]))))
	u = Z * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	if uint32(bc) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80]))) = l + q
	bd = *(*int32)(unsafe.Add(a, _consts[82]))
	be = -2
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(l)>>4)))) = uint8(be)
	if q == 0 {
		aa = l
		goto m
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bg+l, bf, q)
	d = l
s:
	if -1 < k {
		ad = k
		goto t
	}
	D = base.F64_convert_i32_u(k)
	if base.F64_lt(D, float64(0)) != 0 {
		goto u
	}
	ab = 2147483647
v:
	if base.F64_ne(D, D) != 0 {
		goto w
	}
	ac = ab
x:
	ad = ac
t:
	ae = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	r = n + d
	E = 0
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 30
	at = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = at
	if d == ae {
		goto a
	}
	bi = 0
	af = *(*int32)(unsafe.Add(a, _consts[108]))
	if af == bi {
		goto a
	}
	ag = int32(uint32(d) >> 4)
	if uint32(d) < uint32(af) {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, _consts[109]))
	ah = int32(uint32(d) >> 5)
	ai = bj + ah&134217472 + ah&224
	ay = *(*int64)(unsafe.Add(a, uint32(ai)))
	az = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(ag))%64))&(az^-1) == 0 {
		goto z
	}
y:
	bk = *(*int32)(unsafe.Add(a, _consts[110]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(d)>>9)))) = uint8(bl)
z:
	bm = *(*int32)(unsafe.Add(a, _consts[82]))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bm+ag))))
	if aj == 30 {
		goto a
	}
	if aj == 246 {
		goto a
	}
	bn = 30
	bo = *(*int32)(unsafe.Add(a, _consts[111]))
	v = int32(uint32(d) >> 13)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+v))))
	switch bp + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
a:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if F == 0 {
		goto d
	}
	if F != 7 {
		goto C
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		goto d
	}
C:
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	al = 0
	I = G & 4294967295
	if I == 72 {
		y = al
		goto D
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn1507(m, b+240, b+176)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	x = b + 160
	by = 0
	bz = m.G0
	am = 48
	e = bz - am
	m.G0 = e
	bW = *(*float64)(unsafe.Add(a, uint32(x)))
	aF = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	an = base.I32_trunc_sat_f64_u(bW)
	Fn3771(m, an, 4, e+16)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, _consts[25]))
	bB = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(bA - bB)
	J = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aH
	Fn3771(m, an, 5, e)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, _consts[75])) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, _consts[76])) = aJ
	m.G0 = e + am
	bX = *(*float64)(unsafe.Add(a, uint32(b)+240))
	y = base.I32_trunc_sat_f64_u(bX)
D:
	z = n + y
	bY = *(*float64)(unsafe.Add(a, uint32(l0)))
	A = n + base.I32_trunc_sat_f64_u(bY)
	f = al
E:
	if I != 72 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if ao <= f {
		goto f
	}
	if uint32(ao) <= uint32(f) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bC) <= uint32(f) {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+bD+f<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
h:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	s = f + 1
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn2100(m, b+304, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	f = s
	goto E
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 30
	*(*float64)(unsafe.Add(a, uint32(l0))) = at
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(S+-1) {
		goto H
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto j
	}
c:
	m.G0 = b + 320
	return
o:
	Fn3694(m, 42, 52896)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ba = Fn3696(m, W, 72)
	a = m.M
	k = ba
	goto q
m:
	d = aa
	goto s
r:
	bh = Fn3696(m, q, 0)
	a = m.M
	aa = bh
	goto m
u:
	ab = -2147483648
	goto v
w:
	ac = 0
	goto x
n:
	bw = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(d)>>4)))) = uint8(bn)
	goto a
B:
	if d&8191 != 0 {
		goto a
	}
	goto n
A:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[112]))
	w = br + v*12
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if bs&8 == bq {
		ak = v
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ak = bt
I:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	bv = base.I32_rem_u_s(d-ak<<13, bu)
	if bv == 0 {
		goto n
	}
	goto a
b:
	return
g:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	goto h
f:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if aO != 0 {
		goto J
	}
	if y == 0 {
		goto d
	}
J:
	bJ = 0
	bK = m.G0
	c = bK - 16
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*float64)(unsafe.Add(a, _consts[76]))
	B = ar + base.I32_trunc_sat_f64_u(bZ)
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bL) < 5 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 4 < uint32(bM) {
		goto L
	}
K:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(c))) = N
e:
	bO = 0
	aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[75])) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[76])) = aQ
	m.G0 = c + 16
	aR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn1589(m, b+304, b+112)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto d
F:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn1681(m, b+208, b+144)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bF) < 3 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bG) <= 2 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+bH)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
l:
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(L+-1) {
		goto N
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+192))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		s = f
		goto i
	}
	goto f
G:
	if h&4398046511104 != 0 {
		ap = b + 304
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
k:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	goto l
M:
	if i&4398046511104 != 0 {
		aq = b + 192
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
N:
	if L == 0 {
		s = f
		goto i
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	bI = Fn3680(m, b+128)
	a = m.M
	if bI == 0 {
		s = f
		goto i
	}
	goto f
L:
	bN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ar+bN)+32))
	if j == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
		*(*int64)(unsafe.Add(a, uint32(c))) = O
		goto e
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto e
	}
	if j&4398046511104 != 0 {
		Fn3675(m, c, j)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
j:
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b0) == 73872 {
		goto c
	}
	T = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1777(m, b+304, b+48, b+32, 132808088)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if C&-129 == 67 {
		goto c
	}
	if C < 6 {
		goto c
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	as = 0
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b1) != as) == as {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn1786(m, b+272, b+16, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto c
H:
	if S == 0 {
		goto c
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	bS = Fn3680(m, b+64)
	a = m.M
	if bS == 0 {
		goto c
	}
	goto j
	goto j
}
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, r, s, i, j, L, N, O, P, Q, t, u, f int32
	var R, S, T, v, U, V, W, X, Y, Z, e, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var d, w, aq, h, ar, as, x, y, at, au, av, aw, l, g, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, z, A int64
	var aN, B, aO, aP, aQ, aR, C, aS, aT, aU, aV, D, aW, n, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, o int64
	var a6, a7, E, k, c, F, G, H, p, a8, a9, ba, q float64
	_ = L
	I = m.G0
	b = I - 2432
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+352)) < 131073 {
		goto f
	}
	Fn1427(m, b+352)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(a6)
	i = r + s
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = base.B2i32(j != 72)
	E = float64(0)
	k = E
	h = w
	c = E
l:
	if j != 72 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	G = base.F64_convert_i32_u(N)
n:
	if base.F64_lt(c, G) != 0 {
		goto g
	}
o:
	if h&-129 != 67 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(k)
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	if aa != e {
		goto p
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = ab
p:
	ac = *(*int32)(unsafe.Add(a, _consts[115]))
	if ac != e {
		goto q
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = ad
q:
	ae = *(*int32)(unsafe.Add(a, _consts[117]))
	if ae != e {
		goto r
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[118])) = af
r:
	ag = *(*int32)(unsafe.Add(a, _consts[119]))
	if ag != e {
		goto s
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = ah
s:
	ai = *(*int32)(unsafe.Add(a, _consts[121]))
	if ai != e {
		goto t
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = aj
t:
	ak = *(*int32)(unsafe.Add(a, _consts[123]))
	if ak != e {
		goto u
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = al
u:
	am = *(*int32)(unsafe.Add(a, _consts[125]))
	if am != e {
		goto v
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = an
v:
	ao = *(*int32)(unsafe.Add(a, _consts[127]))
	if ao != e {
		goto h
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = ap
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2432
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	H = float64(0)
	t = base.F64_gt(c, H) | base.F64_lt(c, H)
	if t != 0 {
		goto w
	}
	l = 195
x:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	if t != 0 {
		goto y
	}
	p = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = p
	if j != 72 {
		goto A
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(R) <= uint32(f) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(S) <= uint32(f) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int64)(unsafe.Add(a, uint32(r+T+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = g
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	if base.I32_wrap_i64(A) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(s)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn2157(m, b+272, b+96, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
D:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
d:
	if l != 1 {
		goto k
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if aR != 1 {
		goto k
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_add(p, a8)
	n = C
E:
	if h&4294967167 != 67 {
		goto F
	}
	if n&4294967167 != 67 {
		goto e
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn3780(m, b+2416, b+16, b)
	a = m.M
G:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	q = ba
	o = a5
H:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = q
	k = q
	h = o
	c = base.F64_add(c, float64(1))
	goto l
I:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	P = Fn3800(m, b+224, b+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != -1 {
		goto o
	}
	goto g
m:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	Fn2465(m, b+2416, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = F
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = y
	if x != y {
		goto I
	}
	G = F
	goto n
w:
	l = aq
	goto x
y:
	p = a7
	goto z
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = z
	goto c
A:
	if j&-129 != 67 {
		goto J
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	Fn1679(m, b+2416, b+160, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	goto d
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto K
	}
	u = 0
L:
	f = u
	goto B
K:
	u = -1
	goto L
j:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	Fn2471(m, b+288, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
C:
	if g&4398046511104 != 0 {
		v = b + 2416
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
J:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn2471(m, b+2416, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	goto d
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	Fn1974(m, b+2416, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	n = D
	goto E
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	Fn1593(m, b+2416, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto G
F:
	if h != 1 {
		goto e
	}
	if n != 1 {
		goto e
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = base.F64_add(k, a9)
	o = 1
	goto H
}
func Fn2383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, O, P, e, f int32
	var Q, R, g, h, S, T, U, i, V, W, X, Y, j int32
	var k, l, Z, aa, ab, ac, ad, n, ae, af, ag, ah, ai, o, aj, ak int64
	var al, am, an, p, ao, ap, aq, ar, as, q, at, au, av, aw, ax, r int64
	var ay, az, aA, aB, aC, s, aD, aE, aF, aG, aH, t, aI, aJ, aK, aL int64
	var aM, u, aN, aO, aP, aQ, aR, v, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, w, x, a3, y, z, a4, A, c, B, a5 float64
	var a6, d float64
	C = m.G0
	b = C - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+320)) < 131073 {
		goto f
	}
	Fn1427(m, b+320)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4649966615260037120
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z != l {
		goto m
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aX, float64(768)) != 0 {
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4664233878142058496
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = o
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj != o {
		goto n
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aZ, float64(6832)) != 0 {
		goto h
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4665095895258234880
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = q
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at != q {
		goto o
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a1, float64(7616)) != 0 {
		goto i
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4665843563165122560
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aD != s {
		goto p
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = base.F64_ge(a3, float64(8400))
	if g != 0 {
		goto j
	}
	if g != 0 {
		goto q
	}
	y = float64(0)
r:
	c = y
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	B = float64(0)
	if base.F64_gt(c, B)|base.F64_lt(c, B) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4679174042140278784
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = u
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN != u {
		goto t
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a5, float64(65056)) != 0 {
		goto k
	}
	d = float64(0)
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
s:
	m.G0 = b + 2384
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4650942981585502208
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae != n {
		goto u
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aY, float64(879)) == 0 {
		goto c
	}
	c = float64(1)
	goto b
m:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	F = Fn3800(m, b+304, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 1 < uint32(F) {
		goto c
	}
	goto g
u:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	H = Fn3800(m, b+272, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 1 <= H {
		goto c
	}
	c = float64(1)
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4664320739560652800
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = p
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao != p {
		goto v
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a0, float64(6911)) == 0 {
		goto d
	}
	c = float64(1)
	goto b
n:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	J = Fn3800(m, b+240, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 1 < uint32(J) {
		goto d
	}
	goto h
v:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	L = Fn3800(m, b+208, b+192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 1 <= L {
		goto d
	}
	c = float64(1)
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4665165164490784768
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = r
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay != r {
		goto w
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_le(a2, float64(7679))
	if e == 0 {
		goto e
	}
	if e != 0 {
		goto x
	}
	w = float64(0)
y:
	c = w
	goto b
o:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	O = Fn3800(m, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 1 < uint32(O) {
		goto e
	}
	goto i
w:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	f = Fn3800(m, b+144, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = base.B2i32(f < 1)
	if R == 0 {
		goto e
	}
	if f < 1 {
		goto z
	}
	x = float64(0)
A:
	c = x
	goto b
x:
	w = float64(1)
	goto y
z:
	x = float64(1)
	goto A
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4665869401688375296
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = t
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI != t {
		goto B
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.F64_le(a4, float64(8447))
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	A = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	c = A
	goto b
p:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	h = Fn3800(m, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(h) <= 1 {
		goto j
	}
	if uint32(h) < 2 {
		goto D
	}
	z = float64(0)
E:
	c = z
	goto b
q:
	y = float64(1)
	goto r
D:
	z = float64(1)
	goto E
B:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	T = Fn3800(m, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = base.B2i32(T < 1)
	goto C
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4679176103724580864
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = v
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS != v {
		goto F
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.F64_le(a6, float64(65071))
G:
	d = base.F64_convert_i32_u(j)
	goto l
t:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	V = Fn3800(m, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if uint32(V) <= 1 {
		goto k
	}
	d = float64(0)
	goto l
F:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	X = Fn3800(m, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = base.B2i32(X < 1)
	goto G
}
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var dy, l, P, dz, dA, bh, bi, Q, dB, dC, R, bj, n, S, T, bk int32
	var bl, o, U, V, dD, dE, bm, bn, W, dF, dG, X, bo, p, Y, Z int32
	var bp, bq, q, g, aa, dH, dI, br, bs, ab, dJ, dK, ac, bt, r, ad int32
	var ae, bu, bv, F, af, dL, dM, bw, bx, ag, dN, dO, ah, by, s, ai int32
	var aj, bz, bA, ak, bB, dP, bC, dQ, dR, dS, al, dT, dU, dV, dW, dX int32
	var am, an, ao, bD, bE, ap, dY, dZ, bF, bG, aq, d0, d1, ar, bH, t int32
	var as, at, bI, bJ, bK, au, av, aw, ax, d2, d3, bL, bM, ay, d4, d5 int32
	var az, bN, u, aA, aB, bO, bP, G, aC, b, h, bQ, bR, bS, bT, bU int32
	var aD, d6, d7, bV, bW, aE, d8, d9, aF, bX, v, aG, aH, bY, bZ, H int32
	var b0, b1, w, ea, b2, aI, eb, ec, b3, b4, aJ, ed, ee, aK, b5, x int32
	var aL, aM, b6, b7, I, b8, b9, ca, aN, ef, eg, cb, cc, aO, eh, ei int32
	var aP, cd, y, aQ, aR, ce, cf, J, aS, z, ej, cg, ch, aT, ek, el int32
	var ci, cj, aU, em, en, aV, ck, A, aW, aX, cl, cm, B, cn, c, d int32
	var eo, aY, ep, eq, co, cp, aZ, er, es, a0, cq, C, a1, a2, cr, cs int32
	var ct, et, eu, cu, D, ev int32
	var ew, a3, cv, cw, cx, cy, ex, a4, cz, cA, cB, cC, ey, a5, cD, cE int64
	var cF, cG, ez, a6, cH, cI, cJ, cK, a7, eA, cL, cM, eB, eC, a8, cN int64
	var cO, cP, cQ, a9, cR, cS, eD, ba, cT, cU, cV, cW, E, cX, cY, eE int64
	var bb, cZ, c0, c1, c2, K, c3, c4, c5, eF, bc, c6, c7, c8, c9, L int64
	var eG, bd, da, db, dc, dd, de, N, be, df, dg, eH, bf, dh, di, dj int64
	var dk, i, dl, j, dm, dn, O, do, dp, dq, dr, ds, eI, e, eJ, bg int64
	var dt, du, dv, dw, k, eK, dx, f int64
	_, _ = ea, ej
	dy = m.G0
	l = dy - 16
	m.G0 = l
	if 36 < uint32(l1) {
		goto e
	}
	if l1 == 1 {
		goto e
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if P == dz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	o = dA
y:
	if uint32(o+-9) < 5 {
		goto f
	}
	switch o + -32 {
	case 0:
		goto f
	default:
	case 11, 13:
		goto z
	}
	q = o
	g = 0
g:
	if base.B2i32(l1 != 0)&base.B2i32(l1 != 16) != 0 {
		goto h
	}
	if q != 48 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aa == dH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	F = dI
B:
	if F&-33 != 88 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if af == dL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ak = dM
E:
	bB = 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[129]))))
	if uint32(dP) < uint32(bB) {
		b = bB
		h = ak
		goto d
	}
	a7 = 0
	eA = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eA < a7 {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -1
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -2
	f = a7
b:
	m.G0 = l + 16
	return f
c:
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK < 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ev + -1
G:
	if uint64(k) < uint64(l3) {
		goto j
	}
	if base.I32_wrap_i64(l3)&1 != 0 {
		goto k
	}
	if D != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 68
	f = l3 + -1
	goto b
a:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[129]))))
	if uint32(c) <= uint32(eo) {
		D = g
		k = e
		goto c
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aY == ep {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ct = eq
J:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[129]))))
	if uint32(et) < uint32(c) {
		goto H
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = 68
	if l3&1 == 0 {
		goto K
	}
	cu = eu
L:
	D = cu
	k = l3
	goto c
d:
	if b&(b+-1) == 0 {
		goto M
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))))
	if uint32(bQ) < uint32(b) {
		goto N
	}
	c = b
	d = h
	e = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[130])) = 28
	f = 0
	goto b
z:
	if o == 45 {
		goto O
	}
	U = 0
P:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V == dD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	q = dE
	g = U
	goto g
x:
	ew = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a3 = ew + base.I64_extend_i32_s(bh-bi)
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cv == 0 {
		goto R
	}
	if cv <= a3 {
		R = bh
		bj = bi
		goto S
	}
R:
	Q = Fn2438(m, l0)
	a = m.M
	if -1 < Q {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = dB
	bj = dC
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a3 + base.I64_extend_i32_s(bj-R)
	bl = -1
U:
	o = bl
	goto y
T:
	cw = a3 + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cx == 0 {
		T = S
		goto l
	}
	cy = cx - cw
	if base.I64_extend_i32_s(S-n) <= cy {
		T = S
		goto l
	}
	T = n + base.I32_wrap_i64(cy)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cw + base.I64_extend_i32_s(bk-n)
	if uint32(bk) < uint32(n) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(n+-1))) = uint8(Q)
V:
	bl = Q
	goto U
O:
	U = -1
	goto P
Q:
	ex = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = ex + base.I64_extend_i32_s(bm-bn)
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cz == 0 {
		goto W
	}
	if cz <= a4 {
		X = bm
		bo = bn
		goto X
	}
W:
	W = Fn2438(m, l0)
	a = m.M
	if -1 < W {
		goto Y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = dF
	bo = dG
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a4 + base.I64_extend_i32_s(bo-X)
	bq = -1
Z:
	q = bq
	g = U
	goto g
Y:
	cA = a4 + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cB == 0 {
		Z = Y
		goto m
	}
	cC = cB - cA
	if base.I64_extend_i32_s(Y-p) <= cC {
		Z = Y
		goto m
	}
	Z = p + base.I32_wrap_i64(cC)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Z
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cA + base.I64_extend_i32_s(bp-p)
	if uint32(bp) < uint32(p) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(p+-1))) = uint8(W)
aa:
	bq = W
	goto Z
n:
	if am != 10 {
		b = am
		h = an
		goto d
	}
	ao = an + -48
	if 9 < uint32(ao) {
		aw = ao
		a9 = 0
		goto ab
	}
	bD = ao
	bE = 0
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ap == dY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap + 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bK = dZ
ae:
	au = bE*10 + bD
	av = bK + -48
	if 9 < uint32(av) {
		goto af
	}
	if uint32(au) < 429496729 {
		bD = av
		bE = au
		goto ac
	}
af:
	aw = av
	a9 = base.I64_extend_i32_u(au)
ab:
	if 9 < uint32(aw) {
		D = g
		k = a9
		goto c
	}
	cR = a9 * 10
	cS = base.I64_extend_i32_u(aw)
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ax == d2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax + 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	G = d3
ai:
	E = cR + cS
	aC = G + -48
	if 9 < uint32(aC) {
		goto aj
	}
	if uint64(E) < 1844674407370955162 {
		goto ak
	}
aj:
	if 9 < uint32(aC) {
		D = g
		k = E
		goto c
	}
	c = 10
	d = G
	e = E
	goto a
h:
	if l1 != 0 {
		goto al
	}
	al = 10
am:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))))
	if uint32(dT) < uint32(al) {
		am = al
		an = q
		goto n
	}
	cM = 0
	eB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eB < cM {
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU + -1
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dV - dW)
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dX
	*(*int32)(unsafe.Add(a, _consts[130])) = 28
	f = cM
	goto b
A:
	ey = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = ey + base.I64_extend_i32_s(br-bs)
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cD == 0 {
		goto ao
	}
	if cD <= a5 {
		ac = br
		bt = bs
		goto ap
	}
ao:
	ab = Fn2438(m, l0)
	a = m.M
	if -1 < ab {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = dJ
	bt = dK
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a5 + base.I64_extend_i32_s(bt-ac)
	bv = -1
ar:
	F = bv
	goto B
aq:
	cE = a5 + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cF == 0 {
		ae = ad
		goto o
	}
	cG = cF - cE
	if base.I64_extend_i32_s(ad-r) <= cG {
		ae = ad
		goto o
	}
	ae = r + base.I32_wrap_i64(cG)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ae
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cE + base.I64_extend_i32_s(bu-r)
	if uint32(bu) < uint32(r) {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(r+-1))) = uint8(ab)
as:
	bv = ab
	goto ar
C:
	if l1 != 0 {
		am = l1
		an = F
		goto n
	}
	b = 8
	h = F
	goto d
D:
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = ez + base.I64_extend_i32_s(bw-bx)
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cH == 0 {
		goto at
	}
	if cH <= a6 {
		ah = bw
		by = bx
		goto au
	}
at:
	ag = Fn2438(m, l0)
	a = m.M
	if -1 < ag {
		goto av
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = dN
	by = dO
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a6 + base.I64_extend_i32_s(by-ah)
	bA = -1
aw:
	ak = bA
	goto E
av:
	cI = a6 + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cJ == 0 {
		aj = ai
		goto p
	}
	cK = cJ - cI
	if base.I64_extend_i32_s(ai-s) <= cK {
		aj = ai
		goto p
	}
	aj = s + base.I32_wrap_i64(cK)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cI + base.I64_extend_i32_s(bz-s)
	if uint32(bz) < uint32(s) {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(s+-1))) = uint8(ag)
ax:
	bA = ag
	goto aw
i:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = cL
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dQ - dR)
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dS
	f = cL
	goto b
F:
	if l2 != 0 {
		f = a7
		goto b
	}
	goto i
al:
	al = l1
	goto am
ad:
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = eC + base.I64_extend_i32_s(bF-bG)
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cN == 0 {
		goto ay
	}
	if cN <= a8 {
		ar = bF
		bH = bG
		goto az
	}
ay:
	aq = Fn2438(m, l0)
	a = m.M
	if -1 < aq {
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = d0
	bH = d1
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a8 + base.I64_extend_i32_s(bH-ar)
	bJ = -1
aB:
	bK = bJ
	goto ae
aA:
	cO = a8 + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cP == 0 {
		at = as
		goto q
	}
	cQ = cP - cO
	if base.I64_extend_i32_s(as-t) <= cQ {
		at = as
		goto q
	}
	at = t + base.I32_wrap_i64(cQ)
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = at
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cO + base.I64_extend_i32_s(bI-t)
	if uint32(bI) < uint32(t) {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(t+-1))) = uint8(aq)
aC:
	bJ = aq
	goto aB
aD:
	c = 10
	d = G
	e = E
	goto a
ah:
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ba = eD + base.I64_extend_i32_s(bL-bM)
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cT == 0 {
		goto aE
	}
	if cT <= ba {
		az = bL
		bN = bM
		goto aF
	}
aE:
	ay = Fn2438(m, l0)
	a = m.M
	if -1 < ay {
		goto aG
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = d4
	bN = d5
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ba + base.I64_extend_i32_s(bN-az)
	bP = -1
aH:
	G = bP
	goto ai
aG:
	cU = ba + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cV == 0 {
		aB = aA
		goto r
	}
	cW = cV - cU
	if base.I64_extend_i32_s(aA-u) <= cW {
		aB = aA
		goto r
	}
	aB = u + base.I32_wrap_i64(cW)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aB
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cU + base.I64_extend_i32_s(bO-u)
	if uint32(bO) < uint32(u) {
		goto aI
	}
	*(*uint8)(unsafe.Add(a, uint32(u+-1))) = uint8(ay)
aI:
	bP = ay
	goto aH
ak:
	cX = E * 10
	cY = base.I64_extend_i32_u(aC)
	if uint64(cX) <= uint64(cY^-1) {
		cR = cX
		cS = cY
		goto ag
	}
	goto aD
N:
	b9 = 0
	ca = bQ
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aN == ef {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN + 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	J = eg
aL:
	aS = ca + b9*b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[129]))))
	ej = base.B2i32(uint32(b) <= uint32(z))
	if uint32(b) <= uint32(z) {
		goto aM
	}
	if uint32(aS) < 119304647 {
		b9 = aS
		ca = z
		goto aJ
	}
aM:
	de = base.I64_extend_i32_u(aS)
	if uint32(b) <= uint32(z) {
		c = b
		d = J
		e = de
		goto a
	}
	N = base.I64_extend_i32_u(b)
	cg = J
	be = de
	ch = z
aN:
	df = be * N
	dg = base.I64_extend_i32_u(ch) & 255
	if uint64(dg^-1) < uint64(df) {
		c = b
		d = cg
		e = be
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aT == ek {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	B = el
aP:
	i = df + dg
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[129]))))
	if uint32(b) <= uint32(cn) {
		c = b
		d = B
		e = i
		goto a
	}
	dl = 0
	j = 32
	dm = int64(uint64(i) >> (uint(j) % 64))
	dn = int64(uint64(N) >> (uint(j) % 64))
	O = 4294967295
	do = i & O
	dp = N & O
	dq = do * dp
	dr = int64(uint64(dq)>>(uint(j)%64)) + do*dn
	ds = dr&O + dm*dp
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dl*N + dl*i + dm*dn + int64(uint64(dr)>>(uint(j)%64)) + int64(uint64(ds)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(l))) = ds<<(uint(j)%64) | dq&O
	eI = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if eI == 0 {
		cg = B
		be = i
		ch = cn
		goto aN
	}
	c = b
	d = B
	e = i
	goto a
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))))
	if !(uint32(bR) < uint32(b)) {
		c = b
		d = h
		e = 0
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[131]))))
	bT = bR
	bU = 0
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aD == d6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	H = d7
aS:
	b0 = bU << (uint(bS) % 32)
	b1 = int32(int64(bT) | int64(b0))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[129]))))
	ea = base.B2i32(uint32(b) <= uint32(w))
	if uint32(b) <= uint32(w) {
		goto aT
	}
	if uint32(b0) < 134217728 {
		bT = w
		bU = b1
		goto aQ
	}
aT:
	K = base.I64_extend_i32_u(b1)
	if uint32(b) <= uint32(w) {
		c = b
		d = H
		e = K
		goto a
	}
	c3 = base.I64_extend_i32_u(bS)
	c4 = int64(base.Ui64(int64(-1)) >> (uint(c3) % 64))
	if uint64(c4) < uint64(K) {
		c = b
		d = H
		e = K
		goto a
	}
	b2 = w
	c5 = K
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aI == eb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	I = ec
aW:
	L = c5<<(uint(c3)%64) | base.I64_extend_i32_u(b2)&255
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[129]))))
	if uint32(b) <= uint32(b8) {
		c = b
		d = I
		e = L
		goto a
	}
	if uint64(L) <= uint64(c4) {
		b2 = b8
		c5 = L
		goto aU
	}
	c = b
	d = I
	e = L
	goto a
aR:
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = eE + base.I64_extend_i32_s(bV-bW)
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cZ == 0 {
		goto aX
	}
	if cZ <= bb {
		aF = bV
		bX = bW
		goto aY
	}
aX:
	aE = Fn2438(m, l0)
	a = m.M
	if -1 < aE {
		goto aZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aF = d8
	bX = d9
aY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bb + base.I64_extend_i32_s(bX-aF)
	bZ = -1
a0:
	H = bZ
	goto aS
aZ:
	c0 = bb + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c1 == 0 {
		aH = aG
		goto s
	}
	c2 = c1 - c0
	if base.I64_extend_i32_s(aG-v) <= c2 {
		aH = aG
		goto s
	}
	aH = v + base.I32_wrap_i64(c2)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aH
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c0 + base.I64_extend_i32_s(bY-v)
	if uint32(bY) < uint32(v) {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(v+-1))) = uint8(aE)
a1:
	bZ = aE
	goto a0
aV:
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bc = eF + base.I64_extend_i32_s(b3-b4)
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c6 == 0 {
		goto a2
	}
	if c6 <= bc {
		aK = b3
		b5 = b4
		goto a3
	}
a2:
	aJ = Fn2438(m, l0)
	a = m.M
	if -1 < aJ {
		goto a4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = ed
	b5 = ee
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bc + base.I64_extend_i32_s(b5-aK)
	b7 = -1
a5:
	I = b7
	goto aW
a4:
	c7 = bc + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c8 == 0 {
		aM = aL
		goto t
	}
	c9 = c8 - c7
	if base.I64_extend_i32_s(aL-x) <= c9 {
		aM = aL
		goto t
	}
	aM = x + base.I32_wrap_i64(c9)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c7 + base.I64_extend_i32_s(b6-x)
	if uint32(b6) < uint32(x) {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(x+-1))) = uint8(aJ)
a6:
	b7 = aJ
	goto a5
aK:
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = eG + base.I64_extend_i32_s(cb-cc)
	da = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if da == 0 {
		goto a7
	}
	if da <= bd {
		aP = cb
		cd = cc
		goto a8
	}
a7:
	aO = Fn2438(m, l0)
	a = m.M
	if -1 < aO {
		goto a9
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = eh
	cd = ei
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bd + base.I64_extend_i32_s(cd-aP)
	cf = -1
ba:
	J = cf
	goto aL
a9:
	db = bd + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dc == 0 {
		aR = aQ
		goto u
	}
	dd = dc - db
	if base.I64_extend_i32_s(aQ-y) <= dd {
		aR = aQ
		goto u
	}
	aR = y + base.I32_wrap_i64(dd)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = db + base.I64_extend_i32_s(ce-y)
	if uint32(ce) < uint32(y) {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(y+-1))) = uint8(aO)
bb:
	cf = aO
	goto ba
aO:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = eH + base.I64_extend_i32_s(ci-cj)
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dh == 0 {
		goto bc
	}
	if dh <= bf {
		aV = ci
		ck = cj
		goto bd
	}
bc:
	aU = Fn2438(m, l0)
	a = m.M
	if -1 < aU {
		goto be
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = em
	ck = en
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bf + base.I64_extend_i32_s(ck-aV)
	cm = -1
bf:
	B = cm
	goto aP
be:
	di = bf + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dj == 0 {
		aX = aW
		goto v
	}
	dk = dj - di
	if base.I64_extend_i32_s(aW-A) <= dk {
		aX = aW
		goto v
	}
	aX = A + base.I32_wrap_i64(dk)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = di + base.I64_extend_i32_s(cl-A)
	if uint32(cl) < uint32(A) {
		goto bg
	}
	*(*uint8)(unsafe.Add(a, uint32(A+-1))) = uint8(aU)
bg:
	cm = aU
	goto bf
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = eJ + base.I64_extend_i32_s(co-cp)
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dt == 0 {
		goto bh
	}
	if dt <= bg {
		a0 = co
		cq = cp
		goto bi
	}
bh:
	aZ = Fn2438(m, l0)
	a = m.M
	if -1 < aZ {
		goto bj
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = er
	cq = es
bi:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bg + base.I64_extend_i32_s(cq-a0)
	cs = -1
bk:
	ct = cs
	goto J
bj:
	du = bg + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dv == 0 {
		a2 = a1
		goto w
	}
	dw = dv - du
	if base.I64_extend_i32_s(a1-C) <= dw {
		a2 = a1
		goto w
	}
	a2 = C + base.I32_wrap_i64(dw)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = du + base.I64_extend_i32_s(cr-C)
	if uint32(cr) < uint32(C) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(C+-1))) = uint8(aZ)
bl:
	cs = aZ
	goto bk
K:
	cu = g
	goto L
j:
	dx = base.I64_extend_i32_s(D)
	f = k ^ dx - dx
	goto b
k:
	if uint64(k) <= uint64(l3) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 68
	f = l3
	goto b
}
func Fn3755(m *base.Module) {
	a := m.M
	var aX, b, V, B, C, aY, e, D, W, q, n, r, E, F, o, G int32
	var H, X, Y, i, c, s, aZ, a0, f, g, I, Z, aa, J, p, t int32
	var a1, a2, ab, K, h, L, ac, ad, ae, a3, a4, a5, N, d, af, ag int32
	var O, ah, u, ai, aj, ak, al, am, an, a6, a7, ao, ap, aq, ar, as int32
	var at, a8, a9, au, ba, av, P, aw, bb, ax, ay, Q, R, S, az, aA int32
	var v, aB, aC, aD, aE, w, aF, aG, bc, bd, be, bf, aH, aI, aJ, aK int32
	var bg, x, aL int32
	var bh, bi, y, bj, aM, bk, z, bl, aN, j, bm, bn, k, bo, aO, aP int64
	var bp, aQ, bq, l, br, aR, aS, bs, aT, bt int64
	var A, aU, bu, T, aV, U, aW float64
	_, _, _ = a3, bb, bc
	aX = m.G0
	b = aX - 64
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, _consts[132]))
	if V < 1 {
		goto k
	}
	B = V
	C = 0
l:
	aY = *(*int32)(unsafe.Add(a, _consts[133]))
	e = *(*int32)(unsafe.Add(a, uint32(aY+C<<2)))
	if e < 1 {
		x = B
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[109]))
	W = int32(uint32(e) >> 5)
	bh = *(*int64)(unsafe.Add(a, uint32(D+W&67108608+W&224)))
	if int64(uint64(bh)>>(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&1 == 0 {
		x = B
		goto f
	}
	q = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	r = n + e
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	o = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == q {
		f = q
		g = q
		goto b
	}
	H = n + G
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(X) < uint32(Y) {
		goto m
	}
	i = Y
n:
	c = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if c == G+16 {
		f = i
		g = c
		goto b
	}
	if c < 1 {
		f = i
		g = c
		goto b
	}
	s = D + int32(uint32(c)>>5)&67108832
	bi = *(*int64)(unsafe.Add(a, uint32(s)))
	y = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if bi&y == 0 {
		f = i
		g = c
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a0 == aZ {
		goto o
	}
	bj = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if bj&y == 0 {
		f = i
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = 1
o:
	aM = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if aM&y != 0 {
		f = i
		g = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aM | y
	f = i
	g = c
b:
	if o == 0 {
		K = q
		h = f
		goto p
	}
	I = n + o
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(Z) < uint32(aa) {
		goto q
	}
	J = aa
r:
	p = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if p == o+16 {
		goto d
	}
	if p < 1 {
		goto d
	}
	t = D + int32(uint32(p)>>5)&67108832
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	z = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(p)>>4))) % 64)
	if bk&z == 0 {
		goto d
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a2 == a1 {
		goto s
	}
	bl = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bl&z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = 1
s:
	aN = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if aN&z != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aN | z
d:
	if uint32(f) < uint32(J) {
		goto t
	}
	ab = J
u:
	K = p
	h = ab
p:
	L = 0
	ac = *(*int32)(unsafe.Add(a, _consts[134]))
	ad = base.B2i32(F != L) & base.B2i32(E != L) & base.B2i32(ac == L)
	if ad != 1 {
		N = ac
		d = n
		goto v
	}
	ae = E << 2
	if ae == 0 {
		goto w
	}
	base.MemoryFill(m, n+F, int32(0), ae)
w:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, _consts[134]))
	N = a5
	d = a4
v:
	if N != 0 {
		goto x
	}
	O = 0
y:
	if uint32(h) <= uint32(O) {
		av = N
		goto z
	}
	ah = d + e
	u = O
A:
	ai = u << 3
	aj = d + g + ai
	j = *(*int64)(unsafe.Add(a, uint32(aj)))
	if j == -1 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
g:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al != 4 {
		aU = A
		goto C
	}
	if base.F64_lt(A, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	aU = base.F64_add(A, float64(-2.251799813685248e+15))
C:
	am = 1
	an = base.I32_trunc_sat_f64_s(aU)
	if an < am {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(an) < uint32(a6) {
		ao = am
		goto D
	}
h:
	a7 = Fn3733(m, A, al)
	a = m.M
	ao = a7
D:
	if ao == 0 {
		goto E
	}
	if ad == 0 {
		goto e
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+48))
	ap = base.I32_trunc_sat_f64_u(bu)
	aq = (int32(uint32(ap)>>3) ^ int32(uint32(ap)>>19)) * 2146121005
	ar = int32(uint32(aq)>>15) ^ aq
F:
	as = ar & (E + -1)
	at = d + F + as<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 != 0 {
		ar = as + 1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = u + 1
e:
	au = u + 1
	if au != h {
		u = au
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, _consts[134]))
	av = ba
z:
	if av == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(h) <= uint32(P) {
		goto i
	}
	aw = P << 3
	bb = 0
	ax = *(*int32)(unsafe.Add(a, _consts[109]))
	ay = *(*int32)(unsafe.Add(a, _consts[108]))
	Q = d + (g + aw)
	R = d + (K + aw)
	S = P
G:
	k = *(*int64)(unsafe.Add(a, uint32(Q)))
	if k == -1 {
		goto a
	}
	if 18444492273895866367 < uint64(k) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
c:
	if o == 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
a:
	aH = 8
	aI = S + 1
	if h != aI {
		Q = Q + aH
		R = R + aH
		S = aI
		goto G
	}
i:
	aJ = d
	aK = h
J:
	*(*int32)(unsafe.Add(a, uint32(aJ+e)+20)) = aK
	bg = *(*int32)(unsafe.Add(a, _consts[132]))
	x = bg
f:
	aL = C + 1
	if aL < x {
		B = x
		C = aL
		goto l
	}
k:
	m.G0 = b + 64
	return
m:
	i = X
	goto n
q:
	J = Z
	goto r
t:
	ab = f
	goto u
x:
	af = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(af) < uint32(h) {
		goto K
	}
	ag = h
L:
	O = ag
	goto y
K:
	ag = af
	goto L
B:
	if j&4398046511104 != 0 {
		ak = b + 48
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
E:
	*(*int64)(unsafe.Add(a, uint32(aj))) = -1
	if o == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d+K+ai))) = -2251799813685248
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = a9 + 1
	goto e
j:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[110]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(e)>>9)))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = bf
	aK = S
	goto J
H:
	if k&4398046511104 == 0 {
		goto N
	}
	az = b + 32
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aP = bo
O:
	aA = base.I32_wrap_i64(aP)
	if uint32(aA) < 3 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if aA != 4 {
		aV = T
		goto P
	}
	if base.F64_lt(T, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	aV = base.F64_add(T, float64(-2.251799813685248e+15))
P:
	v = base.I32_trunc_sat_f64_s(aV)
	if uint32(v) < uint32(ay) {
		goto c
	}
	if v < 1 {
		goto c
	}
	aB = int32(uint32(v) >> 5)
	aC = ax + aB&67108608 + aB&224
	bp = *(*int64)(unsafe.Add(a, uint32(aC)))
	aQ = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if bp&aQ == 0 {
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	if bq&aQ != 0 {
		goto j
	}
	goto c
N:
	aO = int64(uint64(k)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	aP = aO
	goto O
I:
	if l&4398046511104 == 0 {
		goto Q
	}
	aD = b + 16
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aS = br
R:
	aE = base.I32_wrap_i64(aS)
	if uint32(aE) < 3 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if aE != 4 {
		aW = U
		goto S
	}
	if base.F64_lt(U, float64(2.251799813685248e+15)) != 0 {
		goto a
	}
	aW = base.F64_add(U, float64(-2.251799813685248e+15))
S:
	w = base.I32_trunc_sat_f64_s(aW)
	if uint32(w) < uint32(ay) {
		goto a
	}
	if w < 1 {
		goto a
	}
	aF = int32(uint32(w) >> 5)
	aG = ax + aF&67108608 + aF&224
	bs = *(*int64)(unsafe.Add(a, uint32(aG)))
	aT = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(w)>>4))) % 64)
	if bs&aT == 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if bt&aT == 0 {
		goto a
	}
	goto j
Q:
	aR = int64(uint64(l)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	aS = aR
	goto R
}
func Fn3798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, P, Q, g, aC, h, aD, e, c, n, aE, aF, bX, i, o int32
	var bY, bZ, b0, R, b1, aG, S, x, b2, b3, aH, b4, b5, b6, b7, aI int32
	var aJ, T, y, b8, b9, ca, aK, cb, j, p, cc, cd, ce, U, cf, aL int32
	var V, z, cg, ch, aM, ci, cj, ck, cl, q, cm, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, cn, k, r, co, cp, cq, W, cr, aV, X, A, cs, ct int32
	var aW, cu, cv, cw, cx, aX, aY, Y, B, cy, cz, cA, aZ, cB, l, s int32
	var cC, cD, cE, Z, cF, a0, aa, C, cG, cH, a1, cI, cJ, cK, cL, d int32
	var f, a2, a3, a4, a5, ab, ac, D, E, F, cM, a6, cN, a7, cO, cP int32
	var ad, ae, a8, af, ag, a9, cQ, ba, bb, bc, cR, bd, ah, ai, G, aj int32
	var H, cS, be, cT, bf, cU, cV, ak, al, bg, bh, am, an, bi, cW, bj int32
	var bk, cX, t int32
	var u, v, cY, cZ, ao, c0, c1, bl, c2, c3, bm, ap, c4, c5, bn, bo int64
	var aq, bp, ar, bq, br, I, bs, bt, bu, c6, c7, c8, bv, as, c9, da int64
	var bw, bx, at, by, au, bz, bA, J, bB, bC, bD, db, dc, dd, bE, av int64
	var de, df, bF, bG, aw, bH, ax, bI, bJ, K, bK, bL, bM, dg, dh, di int64
	var bN, ay, dj, dk, bO, bP, az, bQ, aA, bR, bS, L, bT, bU, bV, dl int64
	var aB, w int64
	var dm, dn, do, dp, dq, dr, ds, N, dt, du, dv, O, dw, dx float64
	_, _, _, _, _, _, _, _, _, _, _, _ = bZ, b4, b7, cd, ci, cl, cp, cu, cx, cD, cI, cL
	bW = m.G0
	b = bW - 80
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != 1 {
		goto i
	}
	if u != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(dm, dn)
j:
	m.G0 = b + 80
	return
i:
	if v == 1 {
		goto d
	}
	P = base.I32_wrap_i64(v)
	if P&-129 == 67 {
		goto a
	}
	switch P + -6 {
	case 0:
		goto a
	case 1:
		goto u
	default:
	}
	if P != 72 {
		goto d
	}
a:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	Fn3796(m, b+56, b+16)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(b)+56))
	g = base.I32_trunc_sat_f64_u(dw)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto v
	}
	aC = g
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn3796(m, b+32, b)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	h = base.I32_trunc_sat_f64_u(dx)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(aD+h)))
	c = *(*int32)(unsafe.Add(a, uint32(aD+g)))
	n = e + c
	if ao != 195 {
		goto k
	}
	if bl != 195 {
		goto k
	}
	aE = n + 4
	if uint32(aE) < 8193 {
		goto x
	}
	aF = 195
	bX = m.G0
	i = bX - 32
	m.G0 = i
	o = aE
l:
	bY = *(*int32)(unsafe.Add(a, _consts[108]))
	if bY != 0 {
		goto y
	}
	Fn3698(m)
	a = m.M
	goto l
d:
	if u == 1 {
		goto m
	}
	Q = base.I32_wrap_i64(u)
	if Q&-129 == 67 {
		goto a
	}
	switch Q + -6 {
	case 0:
		goto a
	case 1:
		goto z
	default:
	}
	if Q == 72 {
		goto a
	}
m:
	if v != 1 {
		goto A
	}
	dq = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = dq
e:
	if u != 1 {
		goto B
	}
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = dt
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(N, O)
	goto j
u:
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(do) != 0 {
		goto a
	}
	goto d
z:
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dp) == 0 {
		goto m
	}
	goto a
A:
	switch base.I32_wrap_i64(v) + -2 {
	case 0:
		goto C
	default:
	case 5:
		goto D
	}
E:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto e
D:
	ds = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ds) != 0 {
		goto E
	}
	N = float64(0)
	goto e
C:
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dr))
	goto e
B:
	switch base.I32_wrap_i64(u) + -2 {
	case 0:
		goto F
	default:
	case 5:
		goto G
	}
H:
	O = math.Float64frombits(uint64(0x7ff8000000000000))
	goto f
G:
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		goto H
	}
	O = float64(0)
	goto f
F:
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(du))
	goto f
v:
	aC = 0
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	goto j
k:
	aS = n << 1
	aT = aS + 4
	if uint32(aT) < 8193 {
		goto I
	}
	aU = 67
	cn = m.G0
	k = cn - 32
	m.G0 = k
	r = aT
n:
	co = *(*int32)(unsafe.Add(a, _consts[108]))
	if co != 0 {
		goto J
	}
	Fn3698(m)
	a = m.M
	goto n
g:
	cm = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = aN + q
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	if c == cm {
		goto K
	}
	aP = 4
	base.MemoryCopy(m, aO+aP, aN+g+aP, c)
K:
	if e == 0 {
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = 4
	base.MemoryCopy(m, aQ+q+c+aR, aQ+h+aR, e)
L:
	w = 195
	t = q
	goto b
x:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+11)>>3))+uint32(_consts[107]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[79]))))
	T = aI * 12
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	b8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[81])))
	if uint32(b8) <= uint32(y) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80]))) = y + aJ
	b9 = *(*int32)(unsafe.Add(a, _consts[82]))
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(y)>>4)))) = uint8(ca)
	q = y
	goto g
N:
	q = aH
	goto g
O:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b5
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c6 = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c6) >> 20)
	b6 = *(*int32)(unsafe.Add(a, _consts[138]))
	b7 = Fn3668(m, b6, 33562026, i)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = i + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[80]))) = x + aG
	b3 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(x)>>4)))) = uint8(aF)
	aH = x
	goto o
y:
	bZ = 0
	c2 = *(*int64)(unsafe.Add(a, _consts[139]))
	c3 = *(*int64)(unsafe.Add(a, _consts[140]))
	bm = c2 + c3
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	c4 = *(*int64)(unsafe.Add(a, _consts[142]))
	if c4 < 51 {
		ar = ap
		goto Q
	}
	c5 = *(*int64)(unsafe.Add(a, _consts[143]))
	bn = c5 << 1
	bo = 134217728
	if bn < bo {
		goto R
	}
	aq = bo
S:
	if ap < aq {
		goto T
	}
	bp = ap
U:
	ar = bp
Q:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	if uint64(br) < uint64(bq) {
		goto V
	}
	I = 0
W:
	bs = 1048576
	if uint64(bs) < uint64(I) {
		goto X
	}
	bt = bs
Y:
	if uint64(I) < uint64(ar) {
		goto Z
	}
	bu = ar
aa:
	if bm < bu {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	Fn3717(m, bm)
	a = m.M
ab:
	if uint32(o) < 8193 {
		goto ac
	}
	b0 = Fn3718(m, o, aF)
	a = m.M
	aH = b0
	goto o
R:
	aq = bn
	goto S
T:
	bp = aq
	goto U
V:
	I = int64(uint64(bq-br) >> 2)
	goto W
X:
	bt = I
	goto Y
Z:
	bu = bt
	goto aa
ac:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[107]))))
	b1 = Fn3716(m, R)
	a = m.M
	if b1 == 0 {
		goto O
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[79]))))
	S = R * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[80])))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[81])))
	if uint32(b2) <= uint32(x) {
		o = aG
		goto l
	}
	goto P
M:
	aK = 195
	cb = m.G0
	j = cb - 32
	m.G0 = j
	p = aJ
p:
	cc = *(*int32)(unsafe.Add(a, _consts[108]))
	if cc != 0 {
		goto ad
	}
	Fn3698(m)
	a = m.M
	goto p
ae:
	q = aM
	goto g
af:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cj
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	db = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(db) >> 20)
	ck = *(*int32)(unsafe.Add(a, _consts[138]))
	cl = Fn3668(m, ck, 33562026, j)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = j + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[80]))) = z + aL
	ch = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(z)>>4)))) = uint8(aK)
	aM = z
	goto q
ad:
	cd = 0
	c7 = *(*int64)(unsafe.Add(a, _consts[139]))
	c8 = *(*int64)(unsafe.Add(a, _consts[140]))
	bv = c7 + c8
	as = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	c9 = *(*int64)(unsafe.Add(a, _consts[142]))
	if c9 < 51 {
		au = as
		goto ah
	}
	da = *(*int64)(unsafe.Add(a, _consts[143]))
	bw = da << 1
	bx = 134217728
	if bw < bx {
		goto ai
	}
	at = bx
aj:
	if as < at {
		goto ak
	}
	by = as
al:
	au = by
ah:
	bz = 134217728
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	if uint64(bA) < uint64(bz) {
		goto am
	}
	J = 0
an:
	bB = 1048576
	if uint64(bB) < uint64(J) {
		goto ao
	}
	bC = bB
ap:
	if uint64(J) < uint64(au) {
		goto aq
	}
	bD = au
ar:
	if bv < bD {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	Fn3717(m, bv)
	a = m.M
as:
	if uint32(p) < 8193 {
		goto at
	}
	ce = Fn3718(m, p, aK)
	a = m.M
	aM = ce
	goto q
ai:
	at = bw
	goto aj
ak:
	by = at
	goto al
am:
	J = int64(uint64(bz-bA) >> 2)
	goto an
ao:
	bC = J
	goto ap
aq:
	bD = bC
	goto ar
at:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[107]))))
	cf = Fn3716(m, U)
	a = m.M
	if cf == 0 {
		goto af
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[79]))))
	V = U * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[80])))
	cg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[81])))
	if uint32(cg) <= uint32(z) {
		p = aL
		goto p
	}
	goto ag
h:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = f + d
	*(*int32)(unsafe.Add(a, uint32(a2))) = n
	a3 = a2 + 4
	if ao != 195 {
		goto au
	}
	if c == 0 {
		goto c
	}
	a4 = c & 3
	if uint32(c) < 4 {
		ae = 0
		goto av
	}
	a5 = 0
	ab = d
	ac = g
aw:
	D = f + ab
	E = 4
	F = f + ac
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cM)
	a6 = 6
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a6))) = uint16(cN)
	a7 = 8
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(F+a6))))
	*(*uint16)(unsafe.Add(a, uint32(D+a7))) = uint16(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cP)
	ad = a5 + E
	if c&-4 != ad {
		a5 = ad
		ab = ab + a7
		ac = ac + E
		goto aw
	}
	if a4 == 0 {
		goto c
	}
	ae = ad
av:
	a8 = 4
	af = ae + g + f + a8
	ag = d + ae<<1 + f + a8
	a9 = a4
ax:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cQ)
	ba = a9 + -1
	if ba != 0 {
		af = af + 1
		ag = ag + 2
		a9 = ba
		goto ax
	}
c:
	if bl != 195 {
		goto ay
	}
	aB = 67
	if e == 0 {
		w = aB
		t = d
		goto b
	}
	bc = e & 3
	cR = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e) < 4 {
		al = cR
		goto az
	}
	ah = 0
	ai = f + c<<1
aA:
	G = ai + d
	aj = 4
	H = bd + h + ah
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(H+aj))))
	*(*uint16)(unsafe.Add(a, uint32(G+aj))) = uint16(cS)
	be = 6
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	*(*uint16)(unsafe.Add(a, uint32(G+be))) = uint16(cT)
	bf = 8
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(H+be))))
	*(*uint16)(unsafe.Add(a, uint32(G+bf))) = uint16(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	*(*uint16)(unsafe.Add(a, uint32(G+10))) = uint16(cV)
	ak = ah + aj
	if e&-4 != ak {
		ah = ak
		ai = ai + bf
		goto aA
	}
	if bc == 0 {
		w = aB
		t = d
		goto b
	}
	al = ak
az:
	bg = 1
	bh = 4
	am = d + al<<(uint(bg)%32) + c<<(uint(bg)%32) + f + bh
	an = al + h + bd + bh
	bi = bc
aB:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cW)
	bj = bi + -1
	if bj != 0 {
		am = am + 2
		an = an + 1
		bi = bj
		goto aB
	}
	w = aB
	t = d
	goto b
I:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS+11)>>3))+uint32(_consts[107]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[79]))))
	Y = aX * 12
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[80])))
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[81])))
	if uint32(cy) <= uint32(B) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[80]))) = B + aY
	cz = *(*int32)(unsafe.Add(a, _consts[82]))
	cA = 67
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(B)>>4)))) = uint8(cA)
	d = B
	goto h
aD:
	d = aW
	goto h
aE:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cv
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	dg = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dg) >> 20)
	cw = *(*int32)(unsafe.Add(a, _consts[138]))
	cx = Fn3668(m, cw, 33562026, k)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = k + 32
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[80]))) = A + aV
	ct = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(A)>>4)))) = uint8(aU)
	aW = A
	goto r
J:
	cp = 0
	dc = *(*int64)(unsafe.Add(a, _consts[139]))
	dd = *(*int64)(unsafe.Add(a, _consts[140]))
	bE = dc + dd
	av = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	de = *(*int64)(unsafe.Add(a, _consts[142]))
	if de < 51 {
		ax = av
		goto aG
	}
	df = *(*int64)(unsafe.Add(a, _consts[143]))
	bF = df << 1
	bG = 134217728
	if bF < bG {
		goto aH
	}
	aw = bG
aI:
	if av < aw {
		goto aJ
	}
	bH = av
aK:
	ax = bH
aG:
	bI = 134217728
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	if uint64(bJ) < uint64(bI) {
		goto aL
	}
	K = 0
aM:
	bK = 1048576
	if uint64(bK) < uint64(K) {
		goto aN
	}
	bL = bK
aO:
	if uint64(K) < uint64(ax) {
		goto aP
	}
	bM = ax
aQ:
	if bE < bM {
		goto aR
	}
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	Fn3717(m, bE)
	a = m.M
aR:
	if uint32(r) < 8193 {
		goto aS
	}
	cq = Fn3718(m, r, aU)
	a = m.M
	aW = cq
	goto r
aH:
	aw = bF
	goto aI
aJ:
	bH = aw
	goto aK
aL:
	K = int64(uint64(bI-bJ) >> 2)
	goto aM
aN:
	bL = K
	goto aO
aP:
	bM = bL
	goto aQ
aS:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[107]))))
	cr = Fn3716(m, W)
	a = m.M
	if cr == 0 {
		goto aE
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[79]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[80])))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[81])))
	if uint32(cs) <= uint32(A) {
		r = aV
		goto n
	}
	goto aF
aC:
	aZ = 67
	cB = m.G0
	l = cB - 32
	m.G0 = l
	s = aY
s:
	cC = *(*int32)(unsafe.Add(a, _consts[108]))
	if cC != 0 {
		goto aT
	}
	Fn3698(m)
	a = m.M
	goto s
aU:
	d = a1
	goto h
aV:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cJ
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	dl = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dl) >> 20)
	cK = *(*int32)(unsafe.Add(a, _consts[138]))
	cL = Fn3668(m, cK, 33562026, l)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[80]))) = C + a0
	cH = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(C)>>4)))) = uint8(aZ)
	a1 = C
	goto t
aT:
	cD = 0
	dh = *(*int64)(unsafe.Add(a, _consts[139]))
	di = *(*int64)(unsafe.Add(a, _consts[140]))
	bN = dh + di
	ay = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	dj = *(*int64)(unsafe.Add(a, _consts[142]))
	if dj < 51 {
		aA = ay
		goto aX
	}
	dk = *(*int64)(unsafe.Add(a, _consts[143]))
	bO = dk << 1
	bP = 134217728
	if bO < bP {
		goto aY
	}
	az = bP
aZ:
	if ay < az {
		goto a0
	}
	bQ = ay
a1:
	aA = bQ
aX:
	bR = 134217728
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	if uint64(bS) < uint64(bR) {
		goto a2
	}
	L = 0
a3:
	bT = 1048576
	if uint64(bT) < uint64(L) {
		goto a4
	}
	bU = bT
a5:
	if uint64(L) < uint64(aA) {
		goto a6
	}
	bV = aA
a7:
	if bN < bV {
		goto a8
	}
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	Fn3717(m, bN)
	a = m.M
a8:
	if uint32(s) < 8193 {
		goto a9
	}
	cE = Fn3718(m, s, aZ)
	a = m.M
	a1 = cE
	goto t
aY:
	az = bO
	goto aZ
a0:
	bQ = az
	goto a1
a2:
	L = int64(uint64(bR-bS) >> 2)
	goto a3
a4:
	bU = L
	goto a5
a6:
	bV = bU
	goto a7
a9:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[107]))))
	cF = Fn3716(m, Z)
	a = m.M
	if cF == 0 {
		goto aV
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[79]))))
	aa = Z * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[80])))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[81])))
	if uint32(cG) <= uint32(C) {
		s = a0
		goto s
	}
	goto aW
au:
	bb = c << 1
	if bb == 0 {
		goto c
	}
	base.MemoryCopy(m, a3, f+g+4, bb)
	goto c
ay:
	bk = e << 1
	if bk == 0 {
		goto ba
	}
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a3+c<<1, cX+h+4, bk)
ba:
	w = 67
	t = d
	goto b
}
