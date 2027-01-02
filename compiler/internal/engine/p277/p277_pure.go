package p277

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p276"
	"math"
	"unsafe"
)

func Fn81(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, p, c, d, V, e, l, W, q, r, s, X, Y int32
	var t, f, Z, g, n, aa, u, v, w, ab, ac, ad, x, h, ae, i int32
	var o, af, y, z, A, ag, ah, ai int32
	var B, aj, ak, al, am, C, D, E, F, j, k, G, H, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, I, J, K, L, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, N, O, P, Q, aH, aI, aJ, aK, R int64
	var aL, aM, aN, aO, aP, aQ float64
	S = m.G0
	b = S - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj == 7 {
		goto f
	}
	d = p
g:
	if d == 0 {
		e = p
		goto h
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = V
h:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + W
	r = l & 65535
	s = r << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	aM = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aM
i:
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 4683494023325810688
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	Fn9924(m, b+400, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ap == 7 {
		goto j
	}
	f = t
k:
	if f == 0 {
		g = t
		goto l
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Z
l:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + aa
	v = n & 65535
	w = v << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	aO = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aO
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn10157(m, b+416, b+144, 128032, 3977376)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	J = 4683535255011852288
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	L = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn9933(m, b+400, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = 0
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto n
	}
	h = x
o:
	if h == 0 {
		i = x
		goto p
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ae
p:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[4])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	y = c + af
	z = o & 65535
	A = z << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	aQ = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aQ
q:
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = O
	P = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	Fn9870(m, b+400, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai == 0 {
		goto r
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
s:
	m.G0 = b + 2496
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aL)
	goto g
c:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	Fn9162(m, b+400, b+272, 241168, 3977232)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aN)
	goto k
d:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9162(m, b+400, b+160, 442120, 3977304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aP)
	goto o
e:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	Fn9162(m, b+400, b+48, 444056, 3977448)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
r:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto s
}
func Fn205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, D, k, f, n, e, E, o, F, G, H, I, J, g int32
	var i, K, d, p, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, X, Y, q, Z, aa, ab, r, ac, ad, ae, af, ag, ah int64
	var ai, j, aj, ak, al, am, an, ao, ap, aq, s, ar, as, at, au, t int64
	var av, aw, ax, ay, az, aA, aB, aC, u, v, w, aD, l, x, y, aE int64
	var aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, h, aS, z, A float64
	B = m.G0
	b = B - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	aM = *(*float64)(unsafe.Add(a, uint32(f)+2408))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aN
	aO = *(*float64)(unsafe.Add(a, uint32(l5)))
	aP = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = 3
	Fn9120(m, b+496, n)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = k + base.I32_trunc_sat_f64_u(aQ)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Y)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681419794640011264
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aP
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aO
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if o != 0 {
		goto h
	}
	F = Fn10115(m, 724856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	Fn9394(m, b+368, b+312, 2480856, b+296)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aR = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aR
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn10157(m, b+464, b+280, 721384, 5492832)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 336
	i = b + 152
	K = m.G0
	d = K - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = as
	Fn8721(m, d+32, d+16)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = au
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(t+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aS))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn10157(m, b+416, b+120, 376, 5492904)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	Fn9306(m, b+368, b+104, b+88)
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
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	l = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2592
	return
l:
	if t == 0 {
		goto f
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	l = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aD = Fn9997(m, h)
	a = m.M
	l = aD
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto q
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, e, f, H, I, J, h, j, c, K, L, k, N int32
	var O, l, d, n, P, Q, R, o, i, S, T int32
	var g, p, q, U, V, W, X, Y, Z, aa, ab, r, ac, ad, ae, s int64
	var t, u, af, ag, ah, ai, aj, v, w, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, x, y, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, z, aJ, A, B, aK, aL, C, D float64
	E = m.G0
	b = E - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+496)) < 131073 {
		goto d
	}
	Fn8678(m, b+496)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	aF = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aF
	p = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	aG = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aG
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	Fn9876(m, b+432, b+304, b+288, b+272, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	Fn9900(m, b+480, b+240, b+224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	aH = *(*float64)(unsafe.Add(a, uint32(f)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aH
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	Fn10157(m, b+400, b+208, 487464, 5867520)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	aI = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aI
	s = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	z = float64(1)
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aJ) != 0 {
		goto e
	}
	A = float64(0)
f:
	if base.I32_wrap_i64(s) != 0 {
		goto g
	}
	B = A
h:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = B
	h = Fn10106(m, 0, 2)
	a = m.M
	j = 3
	Fn9120(m, b+400, j)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = e + base.I32_trunc_sat_f64_u(aK)
	K = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(K)
	L = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if k != 0 {
		goto i
	}
	N = Fn10115(m, 852560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(N)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	Fn9394(m, b+336, b+192, 2551920, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	Fn10112(m, h, 0, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+h))) = 1
	l = 4
	Fn9120(m, b+384, l)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = e + base.I32_trunc_sat_f64_u(aL)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695570509289488384
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if n != 0 {
		goto k
	}
	P = Fn10115(m, 852600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(P)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn9394(m, b+336, b+144, 2551992, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	Fn9876(m, b+336, b+112, b+96, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*float64)(unsafe.Add(a, uint32(b)+480))
	y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if y != 1 {
		goto m
	}
	if x != 1 {
		goto b
	}
	if base.F64_eq(D, C) != 0 {
		goto c
	}
b:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
n:
	m.G0 = b + 2544
	return
a:
	return
e:
	A = z
	goto f
g:
	B = z
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto l
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto n
m:
	o = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto o
	}
	if o&-129 == 67 {
		goto p
	}
o:
	if i != o {
		goto b
	}
	if i != 4 {
		goto q
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	S = Fn10146(m, b+48, b+32)
	a = m.M
	if S == 0 {
		goto c
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(D) == base.I32_trunc_sat_f64_u(C) {
		goto c
	}
	goto b
p:
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	T = Fn10130(m, b+16, b)
	a = m.M
	if T == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, o, d, e, I, f, i, J, p, q, r, K, L int32
	var N, s, g, O, h, j, P, t, u, v, Q, R, S, T, U, V int32
	var W, X, Y int32
	var c, Z, aa, ab, ac, k, l, n, ad, ae, af, ag, ah, ai, aj, w int64
	var x, ak, al, am, an, y, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, z, A, aI, aJ int64
	var aK, aL, B, C, aM, aN, D, E float64
	F = m.G0
	b = F - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+416)) < 131073 {
		goto d
	}
	Fn8678(m, b+416)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto h
	}
	e = o
i:
	if e == 0 {
		f = o
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = I
j:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[13])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + J
	q = i & 65535
	r = q << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	aL = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aL
k:
	k = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	Fn10157(m, b+288, b+240, 128040, 4146144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	if 1 < uint64(n+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+384))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto f
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto m
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2464
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aK)
	goto i
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	Fn9162(m, b+288, b+256, 214592, 4146072)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
f:
	s = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ag == 7 {
		goto n
	}
	g = s
o:
	if g == 0 {
		h = s
		goto p
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = O
p:
	if h == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[14])))
	if int32(uint32(j)>>16) != h {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	t = d + P
	u = j & 65535
	v = u << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	aN = *(*float64)(unsafe.Add(a, uint32(t+v+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aN
q:
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	Fn10157(m, b+336, b+192, 461872, 4146288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn9881(m, b+368, b+176, b+160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(y+-1) {
		goto r
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+368))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto b
	}
s:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn10157(m, b+352, b+128, 128016, 4146360)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn10157(m, b+320, b+112, 128040, 4146432)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn9874(m, b+304, b+96, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
l:
	if n == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	N = Fn10003(m, b+224)
	a = m.M
	if N == 0 {
		goto b
	}
	goto f
n:
	g = base.I32_trunc_sat_f64_u(aM)
	goto o
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn9162(m, b+288, b+208, 430896, 4146216)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto q
r:
	if y == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	T = Fn10003(m, b+144)
	a = m.M
	if T == 0 {
		goto b
	}
	goto s
t:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, e, c, G, n, H, I, i, J, o, p, K, L int32
	var N, O, q, P, Q, R int32
	var d, r, S, f, T, U, V, W, X, Y, j, s, Z, t, u, v int64
	var w, g, aa, ab, ac, ad, x, y, ae, af, ag, z, ah, A, h, B int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, k, C, l, at, au, av, aw, ax, ay, az, aA, aB, aC float64
	D = m.G0
	b = D - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = e + G
	r = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	as = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	Fn10157(m, b+464, b+304, 221496, 3667632)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	T = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn9870(m, b+512, b+288, b+272, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto e
	}
	C = float64(0)
	if base.F64_gt(k, C)|base.F64_lt(k, C) != 1 {
		goto b
	}
c:
	az = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = az
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn10157(m, b+480, b+128, 220952, 3667776)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	q = e + O
	aA = *(*float64)(unsafe.Add(a, uint32(q)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aA
	z = int64(*(*uint8)(unsafe.Add(a, uint32(q)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn10157(m, b+352, b+112, 6328, 3667848)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aB
	A = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aC
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	Fn9876(m, b+400, b+96, b+80, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 2592
		return
	}
a:
	return
b:
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = l
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(o)
	j = 37
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	p = e + o
	at = *(*float64)(unsafe.Add(a, uint32(p)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = l
	s = int64(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	Fn10157(m, b+352, b+224, 6328, 3667704)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+352))
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	av = *(*float64)(unsafe.Add(a, uint32(c)+40))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	aw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = av
	ax = *(*float64)(unsafe.Add(a, uint32(c)+56))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ax
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	Fn9933(m, b+352, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ay
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
	goto c
e:
	if i&255 == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	J = Fn10003(m, b+240)
	a = m.M
	if J != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, z, A, B, h, i, C, D, d, j, E, F, G int32
	var H, k, I, J, K, L, N, O, P, e, f, l, n, Q, R, S int32
	var T, U int32
	var c, V, W, o, X, Y, Z, aa, ab, p, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, q, r, g, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, s, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, t int64
	var aJ, u, aK, v, aL, aM float64
	w = m.G0
	b = w - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	Fn10157(m, b+480, b+320, 137896, 5573328)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if o == 0 {
		goto d
	}
	if o != 7 {
		goto f
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto d
	}
f:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	v = base.F64_convert_i32_u(l1)
	d = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = v
	j = d + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))))
	aL = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	Fn10157(m, b+448, b+272, 127168, 5573472)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn9876(m, b+352, b+256, b+240, b+224, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	Fn10157(m, b+352, b+192, 721928, 5573544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	Fn10157(m, b+464, b+176, 747752, 5573616)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	if g == 0 {
		goto e
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+448))
	k = base.I32_trunc_sat_f64_u(aM)
	if g != 7 {
		goto h
	}
	if k == 0 {
		goto e
	}
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	K = Fn10113(m, J+6189, I)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(K)
	if base.I32_wrap_i64(g) != 72 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	if L == 0 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn10157(m, b+384, b+96, 111680, 5573904)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	Fn9870(m, b+400, b+80, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2544
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = u
	B = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	aK = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aK
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == B {
		goto k
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	Fn9166(m, b+416, b+304, 137896, b+288, 5573400, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	v = u
	d = h
	goto g
i:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	Fn10157(m, b+368, b+160, 111680, 6301752)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn9870(m, b+352, b+144, b+128, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	e = Fn10049(m, P, 72)
	a = m.M
	f = d + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	l = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + l
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn10109(m, e, n, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(e)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	Fn9301(m, b+400, b+l, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, o, e, g, H, h, n, I, p, q, r, J, s int32
	var t, f, i, K, d, u, L, N, O, P, Q, R, S, T, U, V int32
	var W, j, k, v, X, Y, Z, aa, ab int32
	var c, ac, ad, ae, af, l, ag, w, ah, ai, aj, ak, al, x, am, an int64
	var ao, ap, aq, ar, as, at, y, z, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, A, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var B int64
	var aR, aS, aT, aU, aV, C, D float64
	E = m.G0
	b = E - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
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
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto i
	}
	g = o
j:
	if g == 0 {
		h = o
		goto k
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = H
k:
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[21])))
	if int32(uint32(n)>>16) != h {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	p = e + I
	q = n & 65535
	r = q << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	aS = *(*float64)(unsafe.Add(a, uint32(p+r+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aS
l:
	l = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	if l == 0 {
		goto e
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+480))
	s = base.I32_trunc_sat_f64_u(aT)
	if l != 7 {
		goto m
	}
	if s == 0 {
		goto e
	}
m:
	t = e + l1
	aU = *(*float64)(unsafe.Add(a, uint32(t)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aU
	w = int64(*(*uint8)(unsafe.Add(a, uint32(t)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	f = b + 352
	i = b + 296
	K = m.G0
	d = K - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if u == 6 {
		goto n
	}
	if u != 33 {
		goto o
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	Fn8721(m, d+32, d+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	Fn8779(m, f, d)
	a = m.M
f:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(x+-1) {
		goto p
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+352))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	g = base.I32_trunc_sat_f64_u(aR)
	goto j
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	Fn9162(m, b+368, b+312, 97064, 3072696)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
e:
	Fn10017(m, 42, 97192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aV))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto f
o:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn9120(m, b+448, 3)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	Fn10157(m, b+432, b+264, 376, 3072768)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Fn9306(m, b+368, b+248, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = -2251799813685248
	y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	Fn9895(m, b+416, b+216, b+200, b+184, 0, b+344)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if base.I32_wrap_i64(l) != 72 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+s)+12))
	if T == 0 {
		goto r
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn10157(m, b+400, b+104, 111680, 3072840)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn9870(m, b+368, b+88, b+72, b+56)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2544
	return
p:
	if x == 0 {
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	P = Fn10003(m, b+280)
	a = m.M
	if P == 0 {
		goto h
	}
	goto g
q:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	Fn10157(m, b+384, b+168, 111680, 6199872)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	Fn9870(m, b+368, b+152, b+136, b+120)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	j = Fn10049(m, W, 72)
	a = m.M
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn10109(m, j, v, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(j)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	aG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn9301(m, b+368, b+24, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var s, a, t, u, v, w, x, y, z, A, B, C, e, D, E, F int32
	var G, H, I, J, K, L, N int32
	var c, O, P, Q, R, S, T, f, U, V, W, X, g, h, Y, Z int64
	var aa, ab, d, ac, ad, ae, i, af, ag, ah, j, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, k int64
	var l, n, o, p, aK, q, r float64
	s = m.G0
	a = s - 2592
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(t-(a+544)) < 131073 {
		goto f
	}
	Fn8678(m, a+544)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	O = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = P
	Fn10157(m, a+528, a+384, 106240, 3687072)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = T
	Fn9881(m, a+432, a+368, a+352)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(f+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+432))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto c
	}
b:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.G0 = a + 2592
	return
a:
	return
c:
	W = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = X
	Fn10157(m, a+416, a+320, 211104, 3687144)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	Y = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Z
	Fn9881(m, a+416, a+304, a+288)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ab
	Fn10157(m, a+416, a+272, 429968, 3687216)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d
	ac = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ac
	if 1 < uint64(d+-1) {
		goto i
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+528))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto d
	}
j:
	aE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aF
	Fn10157(m, a+512, a+240, 429968, 3687432)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aJ
	Fn9881(m, a+416, a+224, a+208)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	if f == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = V
	x = Fn10003(m, a+336)
	b = m.M
	if x != 0 {
		goto b
	}
	goto c
d:
	C = *(*int32)(unsafe.Add(b, _consts[0]))
	e = C + l1
	aK = *(*float64)(unsafe.Add(b, uint32(e)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = aK
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	af = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = af
	Fn10157(m, a+480, a+192, 429968, 3687288)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+488))
	if E != 6 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ah
	Fn8778(m, a+400, a+112)
	b = m.M
	j = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(j+-1) {
		goto l
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+400))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto e
	}
g:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aD
	Fn9881(m, a+416, a+16, a)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	if d == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ae
	B = Fn10003(m, a+256)
	b = m.M
	if B != 0 {
		goto j
	}
	goto d
k:
	as = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = at
	Fn10157(m, a+448, a+176, 96720, 6212832)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = az
	Fn9870(m, a+416, a+160, a+144, a+128)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = al
	Fn10157(m, a+464, a+80, 96720, 3687360)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ar
	Fn9870(m, a+416, a+64, a+48, a+32)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	if j == 0 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aj
	F = Fn10003(m, a+96)
	b = m.M
	if F == 0 {
		goto g
	}
	goto e
	goto e
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var I, b, J, K, i, d, c, L, N, O, P, o, Q, R, p, S int32
	var T, j, U, V, q, W, X, Y, k, l, r, Z, aa int32
	var e, s, t, u, f, v, w, x, y, g, z, A, n, ab, ac, ad int64
	var B, ae, h, C, af, ag, D, E, ah, ai, aj, ak, al, F, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, G, H, aA, aB, aC float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l2, 4)
	a = m.M
	c = i + d
	ax = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ax
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	t = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	Fn9127(m, b+448, b+272, b+256, b+240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+448))
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ay
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	x = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn9127(m, b+448, b+224, b+208, b+192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = az
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	n = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	if 1 < uint64(n+-1) {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(l6)))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto b
	}
d:
	aB = *(*float64)(unsafe.Add(a, uint32(b)+496))
	D = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aB
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	S = Fn10113(m, p+2550, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(S)
	T = Fn10113(m, p+2551, d)
	a = m.M
	Fn9120(m, b+480, 2)
	a = m.M
	aC = *(*float64)(unsafe.Add(a, uint32(b)+480))
	j = i + base.I32_trunc_sat_f64_u(aC)
	U = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = base.F64_convert_i32_u(T)
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(V)
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if q != 0 {
		goto j
	}
	W = Fn10115(m, 318400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(W)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn9394(m, b+448, b+96, 2228928, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	k = Fn10049(m, Y, 72)
	a = m.M
	l = i + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	ak = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn10109(m, k, r, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	am = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn9309(m, b+448, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa == 0 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn10004(m, l0, b+16, b)
	a = m.M
m:
	m.G0 = b + 2560
	return
a:
	return
b:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	o = i + P
	B = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	aA = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	ae = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	Fn10157(m, b+464, b+160, 129600, 3669360)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn9870(m, b+496, b+144, b+128, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
h:
	if n == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	O = Fn10003(m, b+176)
	a = m.M
	if O != 0 {
		goto d
	}
	goto b
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto k
l:
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto m
}
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var c, h, I, J, K, L, N, O, i, j, P, Q, R, S, f, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, k, l, g, e, am, an, ao, ap, aq, ar, as, at, au, av int64
	var n, d, o, p, q, r, aw, ax int64
	var ay, az, s, t float64
	u = m.G0
	b = u - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h == c {
		goto c
	}
	if h != 7 {
		goto h
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		goto c
	}
h:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	Fn10157(m, b+592, b+272, 504008, 4418088)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	Fn10157(m, b+576, b+256, 149184, 4418160)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	Fn10157(m, b+544, b+240, 507416, 4418232)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if i == 0 {
		goto i
	}
	if i != 7 {
		goto d
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(az) != 0 {
		goto d
	}
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
j:
	f = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	T = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	if 1 < uint64(f+-1) {
		goto k
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+528))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto e
	}
f:
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	p = 4692593031801470976
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	r = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn9118(m, b+464, b+64, b+48, b+32, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn10015(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	Fn9878(m, b+528, b+224, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa&4294967167 != 67 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
m:
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ah&4294967167 != 67 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4692461915039858688
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	Fn10143(m, b+480, 5, b+304)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn9933(m, l0, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = b + 2656
	return
k:
	if f == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	B = Fn10003(m, b+192)
	a = m.M
	if B == 0 {
		goto f
	}
	goto e
l:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn9072(m, b+384, b+176)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto m
n:
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	Fn9072(m, b+384, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var F, b, G, H, I, g, J, K, L, h, N, O, P, Q, R, S int32
	var i, e, T, U, V, W int32
	var j, c, X, Y, Z, aa, ab, ac, ad, k, ae, af, l, n, ag, ah int64
	var d, ai, aj, ak, al, o, am, an, ao, ap, p, q, r, s, t, u int64
	var aq, ar, as, at, au, av, aw, ax, v, w, ay, az, x, y, aA, aB int64
	var aC, z, A, f, B, C, D, E float64
	_ = N
	F = m.G0
	b = F - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	g = I + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	aC = *(*float64)(unsafe.Add(a, uint32(g)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aC
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	Fn9933(m, b+464, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(k+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+464))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	d = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if d != 1 {
		goto k
	}
	if base.F64_eq(f, float64(181)) != 0 {
		goto d
	}
	if base.F64_eq(f, float64(219)) != 0 {
		goto d
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto l
	}
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2560
	return
b:
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto m
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	Fn10004(m, l0, b+240, b+224)
	a = m.M
	goto c
j:
	if k == 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	K = Fn10003(m, b+256)
	a = m.M
	if K == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
e:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto n
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
d:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn10157(m, b+496, b+208, 172984, 3793920)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn10157(m, b+480, b+192, 177168, 3793992)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(o+-1) {
		goto o
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+480))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto i
	}
	goto a
k:
	h = base.I32_trunc_sat_f64_u(f)
	N = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto p
	}
	if h == 181 {
		goto d
	}
p:
	if base.I32_wrap_i64(d) != 1 {
		goto a
	}
	if h != 219 {
		goto a
	}
	goto d
i:
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn10157(m, b+416, b+160, 128816, 3794064)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn9878(m, b+400, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	E = *(*float64)(unsafe.Add(a, uint32(b)+400))
	u = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if u != 1 {
		goto q
	}
	if t != 1 {
		goto a
	}
	if base.F64_eq(E, D) != 0 {
		goto e
	}
	goto a
o:
	if o == 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Q = Fn10003(m, b+176)
	a = m.M
	if Q == 0 {
		goto a
	}
	goto i
q:
	i = base.I32_wrap_i64(t)
	e = base.I32_wrap_i64(u)
	if e&-129 != 67 {
		goto r
	}
	if i&-129 == 67 {
		goto s
	}
r:
	if e != i {
		goto a
	}
	if e != 4 {
		goto t
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	T = Fn10146(m, b+112, b+96)
	a = m.M
	if T == 0 {
		goto e
	}
	goto a
t:
	if base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(D) {
		goto e
	}
	goto a
s:
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	U = Fn10130(m, b+80, b+64)
	a = m.M
	if U == 0 {
		goto a
	}
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
}
func Fn3072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, e, n, d, f, N, o, O, P, Q, R, S, T int32
	var U, V, c, p, q, W, r, s, X, t, u, Y, v, w, Z, aa int32
	var ab, ac int32
	var g, ad, ae, x, af, ag, ah, y, z, ai, aj, ak, al, am, an, ao int64
	var ap, A, h, aq, B, i, ar, C, D, j, as, E, F, k, at, G int64
	var H, au, av, l, aw, I int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG float64
	J = m.G0
	b = J - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	e = Fn10114(m, l1, 4)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	n = 2
	Fn9120(m, b+400, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+400))
	f = d + base.I32_trunc_sat_f64_u(ax)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(N)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if o != 0 {
		goto d
	}
	O = Fn10115(m, 430808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(O)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn9394(m, b+336, b+240, 2253624, b+224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	z = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9304(m, b+336, b+208, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	T = Fn10113(m, S+2632, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(T)
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U == R {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	Fn9166(m, b+416, b+160, 6328, b+144, 3695640, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	c = d + e
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(p)
	q = d + p
	A = int64(*(*uint8)(unsafe.Add(a, uint32(q)+576)))
	ay = *(*float64)(unsafe.Add(a, uint32(q)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ay
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	Fn9881(m, b+368, b+128, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(r)
	s = d + r
	B = int64(*(*uint8)(unsafe.Add(a, uint32(s)+1824)))
	az = *(*float64)(unsafe.Add(a, uint32(s)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn9881(m, b+336, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+336))
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aA
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(t)
	u = d + t
	D = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1808)))
	aB = *(*float64)(unsafe.Add(a, uint32(u)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	Fn9881(m, b+336, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+336))
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aC
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(v)
	w = d + v
	F = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1776)))
	aD = *(*float64)(unsafe.Add(a, uint32(w)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	Fn9881(m, b+336, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+336))
	G = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aE
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if H == 0 {
		goto c
	}
	if H != 7 {
		goto j
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto c
	}
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn10157(m, b+336, b, 128408, 3695712)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	aG = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aG
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2480
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3148(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, f, g, B, C, j, D, E, k, F, h, G, l int32
	var d, H, I, n, J, K, o, e, L, N, p, O, P, Q int32
	var c, q, R, S, T, r, U, V, W, s, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, t, u, i, ai, aj, ak, v, al, am, an, ao int64
	var ap, w, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, x, aE, aF, aG, aH, aI float64
	y = m.G0
	b = y - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn9900(m, l0, b+208, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	j = f + C
	aC = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aC
	r = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	Fn10157(m, b+448, b+176, 487464, 5864568)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(s == 0) == 0 {
		goto c
	}
	x = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = x
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X&4294967167 != 67 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Z
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	aE = *(*float64)(unsafe.Add(a, uint32(g)+24))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aE
	if k&127 != 67 {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4695502408288043008
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4695503439080194048
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4687006138342834176
	Fn10143(m, b+2544, 5, b+256)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	h = Fn10106(m, 0, 2)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(g)+40))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	l = 3
	Fn9120(m, b+368, l)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+368))
	d = f + base.I32_trunc_sat_f64_u(aH)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(G)
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	I = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	if n != 0 {
		goto i
	}
	J = Fn10115(m, 844768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	Fn9394(m, b+2544, b+128, 2541120, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn10112(m, h, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+h))) = 1
	o = 3
	Fn9120(m, b+352, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = f + base.I32_trunc_sat_f64_u(aI)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ak)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(L)
	N = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695498903594729472
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aF
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(h)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if p != 0 {
		goto k
	}
	O = Fn10115(m, 844808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(O)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	Fn9394(m, b+2544, b+80, 2541192, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn9876(m, b+2544, b+48, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = b + 2560
		return
	}
a:
	return
c:
	aD = *(*float64)(unsafe.Add(a, uint32(l0)))
	x = base.F64_convert_i32_u(base.B2i32(s != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0))
	goto d
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn9072(m, b+2544, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
g:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn9072(m, b+336, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
}
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, D, k, f, n, e, E, o, F, G, H, I, J, g int32
	var i, K, d, p, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, X, Y, q, Z, aa, ab, r, ac, ad, ae, af, ag, ah int64
	var ai, j, aj, ak, al, am, an, ao, ap, aq, s, ar, as, at, au, t int64
	var av, aw, ax, ay, az, aA, aB, aC, u, v, w, aD, l, x, y, aE int64
	var aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, h, aS, z, A float64
	B = m.G0
	b = B - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	aM = *(*float64)(unsafe.Add(a, uint32(f)+2664))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aN
	aO = *(*float64)(unsafe.Add(a, uint32(l5)))
	aP = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = 3
	Fn9120(m, b+496, n)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = k + base.I32_trunc_sat_f64_u(aQ)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Y)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694469004796887040
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aP
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aO
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	if o != 0 {
		goto h
	}
	F = Fn10115(m, 724360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	Fn9394(m, b+368, b+312, 2479992, b+296)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aR = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aR
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn10157(m, b+464, b+280, 721384, 5491752)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 336
	i = b + 152
	K = m.G0
	d = K - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = as
	Fn8721(m, d+32, d+16)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = au
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(t+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aS))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn10157(m, b+416, b+120, 376, 5491824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	Fn9306(m, b+368, b+104, b+88)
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
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	l = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2592
	return
l:
	if t == 0 {
		goto f
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	l = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aD = Fn9997(m, h)
	a = m.M
	l = aD
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto q
}
func Fn3595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var u, a, v, w, x, y, z, e, A, B, C, g, D, E, F, f int32
	var G, H, I, J int32
	var c, K, L, N, O, h, i, j, P, k, l, Q, R, S, T, U int64
	var V, n, W, X, o, p, Y, d, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, q, aj, ak, r, al, am, s, an, ao, t, ap, aq, ar, as int64
	var at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD float64
	u = m.G0
	a = u - 2640
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(v-(a+592)) < 131073 {
		goto d
	}
	Fn8678(m, a+592)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	K = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = L
	Fn10157(m, a+560, a+304, 587320, 4516224)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = O
	Fn10157(m, a+544, a+288, 315488, 4516296)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	Fn10157(m, a+400, a+272, 584912, 4516368)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = j
	P = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = P
	e = base.I32_wrap_i64(j)
	if e < 6 {
		goto b
	}
	ax = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ax) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	k = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = l
	Q = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	Fn9293(m, a+400, a+256, a+240)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = T
h:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = n
	W = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = X
	o = 4691426449964400640
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	Fn9233(m, a+528, a+224, a+208)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, _consts[0]))
	g = C + l1
	ay = *(*float64)(unsafe.Add(b, uint32(g)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = ay
	p = int64(*(*uint8)(unsafe.Add(b, uint32(g)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = p
	Y = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Y
	Fn10157(m, a+496, a+192, 6328, 4516440)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	Z = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ac
	Fn9870(m, a+480, a+176, a+160, a+144)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if ad != 1 {
		goto e
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+488))
	if ae != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = 1
	az = *(*float64)(unsafe.Add(b, uint32(a)+528))
	aA = *(*float64)(unsafe.Add(b, uint32(a)+480))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_add(az, aA)
c:
	al = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = am
i:
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = s
	an = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ao
	t = 4693292389916213248
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	Fn9233(m, a+432, a+64, a+48)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aq
	Fn10157(m, a+416, a+32, 584920, 4516512)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if ar != 1 {
		goto f
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if as != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	aC = *(*float64)(unsafe.Add(b, uint32(a)+432))
	aD = *(*float64)(unsafe.Add(b, uint32(a)+416))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(aC, aD)
g:
	m.G0 = a + 2640
	return
a:
	return
b:
	U = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = V
	goto h
e:
	af = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ai
	Fn9558(m, a+464, a+128, a+112)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+472))
	if f < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+464))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aB) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = q
	aj = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ak
	r = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	Fn9293(m, a+448, a+96, a+80)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
f:
	at = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aw
	Fn9558(m, l0, a+16, a)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, V, W, q, c, d, X, e, l, Y, r, s, t int32
	var Z, aa, ab, u, f, ac, g, n, ad, v, w, x, ae, af, y, h int32
	var ag, i, o, ah, z, A, B, ai, aj int32
	var j, C, D, ak, al, E, am, an, ao, ap, aq, ar, F, G, as, at int64
	var au, av, aw, ax, ay, az, H, I, J, K, aA, aB, aC, aD, aE, aF int64
	var L, N, O, P, aG, aH, aI, aJ, aK, aL int64
	var p, Q, R, aM, aN, aO, aP, aQ, aR, k float64
	S = m.G0
	b = S - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	C = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	Fn9906(m, b+336, b+256, b+240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(E+-1) {
		goto i
	}
	p = float64(0)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_gt(Q, p)|base.F64_lt(Q, p) == 1 {
		goto d
	}
	k = p
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2448
	return
a:
	return
d:
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao == 7 {
		goto j
	}
	d = q
k:
	if d == 0 {
		e = q
		goto l
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = X
l:
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(l)>>16) != e {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + Y
	s = l & 65535
	t = s << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aN = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aN
m:
	F = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	Fn9881(m, b+384, b+192, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn9907(m, b+352, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = 0
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw == 7 {
		goto n
	}
	f = u
o:
	if f == 0 {
		g = u
		goto p
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ac
p:
	if g == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(n)>>16) != g {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ad
	w = n & 65535
	x = w << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	aP = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aP
q:
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	J = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	Fn9870(m, b+304, b+128, b+112, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto r
	}
	h = y
s:
	if h == 0 {
		i = y
		goto t
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ag
t:
	if i == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[29])))
	if int32(uint32(o)>>16) != i {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ah
	A = o & 65535
	B = A << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	aR = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aR
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	P = 4681926119744602112
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9933(m, b+304, b+64, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = float64(1)
	goto b
i:
	R = float64(0)
	if E == 0 {
		k = R
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	W = Fn10003(m, b+224)
	a = m.M
	if W == 0 {
		k = R
		goto b
	}
	goto d
j:
	d = base.I32_trunc_sat_f64_u(aM)
	goto k
e:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	Fn9162(m, b+352, b+208, 244960, 3480432)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
n:
	f = base.I32_trunc_sat_f64_u(aO)
	goto o
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	Fn9162(m, b+304, b+144, 267928, 3480504)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto q
r:
	h = base.I32_trunc_sat_f64_u(aQ)
	goto s
g:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn9162(m, b+304, b+80, 280640, 3480576)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn3789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, t, c, f, W, g, o, X, u, v, w, Y, Z int32
	var aa, x, e, ab, h, p, ac, y, z, A, B, ad, C, i, ae, j int32
	var q, af, D, E, F, ag, ah, G, k, ai, l, r, aj, H, I, J int32
	var ak, al, am int32
	var n, an, ao, ap, aq, s, ar, d, K, as, at, au, L, av, aw, ax int64
	var ay, az, aA, aB, aC, N, O, aD, aE, P, aF, Q, aG, aH, aI, aJ int64
	var aK, R, S, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 float64
	T = m.G0
	b = T - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto j
	}
	f = t
k:
	if f == 0 {
		g = t
		goto l
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = W
l:
	if g == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[30])))
	if int32(uint32(o)>>16) != g {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + X
	v = o & 65535
	w = v << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ao
	aS = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = aS
m:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	if s == 0 {
		goto n
	}
	if s != 7 {
		goto b
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aT) != 0 {
		goto b
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	Fn9311(m, b+224, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aa == 0 {
		goto o
	}
	x = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au == 7 {
		goto p
	}
	e = x
q:
	if e == 0 {
		h = x
		goto r
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	h = ab
r:
	if h == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[31])))
	if int32(uint32(p)>>16) != h {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ac = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	y = c + ac
	z = p & 65535
	A = 3
	B = z << (uint(A) % 32)
	aV = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(y+B+p&65528)+8)) = aV
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < uint32(A) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
b:
	C = 0
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto s
	}
	i = C
t:
	if i == 0 {
		j = C
		goto u
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ae
u:
	if j == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[32])))
	if int32(uint32(q)>>16) != j {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + af
	E = q & 65535
	F = E << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aA
	aX = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = aX
v:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn9878(m, l0, b+80, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	aF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	if base.I32_wrap_i64(P) != 0 {
		goto c
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aY) != 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	if base.I32_wrap_i64(Q) != 0 {
		goto w
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(aZ) == 0 {
		goto c
	}
w:
	G = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH == 7 {
		goto x
	}
	k = G
y:
	if k == 0 {
		l = G
		goto z
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ai
z:
	if l == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[33])))
	if int32(uint32(r)>>16) != l {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + aj
	I = r & 65535
	J = I << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aI
	a1 = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = a1
i:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn9873(m, b+2320, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
c:
	m.G0 = b + 2336
	return
a:
	return
j:
	f = base.I32_trunc_sat_f64_u(aR)
	goto k
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn9162(m, b+2320, b+176, 433376, 4170912)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
o:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e = base.I32_trunc_sat_f64_u(aU)
	goto q
f:
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn9166(m, b+2320, b+128, 433376, b+112, 4170984, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	i = base.I32_trunc_sat_f64_u(aW)
	goto t
g:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	Fn9162(m, b+2320, b+96, 433376, 4171056)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto v
x:
	k = base.I32_trunc_sat_f64_u(a0)
	goto y
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	Fn9162(m, b+2320, b+48, 433376, 4171128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, q, c, e, K, f, k, L, r, s, t, N, O int32
	var P, Q, u, g, R, h, l, S, v, w, x, T, n, o, i, U int32
	var j, p, V, y, z, A, W, X, Y int32
	var d, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, B, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, C, D int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, E, aL, aM, aN, aO, aP int64
	var aQ, aR, F, G, aS, aT, aU, aV float64
	H = m.G0
	b = H - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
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
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto i
	}
	e = q
j:
	if e == 0 {
		f = q
		goto k
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = K
k:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + L
	s = k & 65535
	t = s << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	aR = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aR
l:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	Fn9878(m, b+384, b+256, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	Fn9870(m, b+304, b+224, b+208, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(B+-1) {
		goto m
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+304))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
n:
	m.G0 = b + 2464
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(aQ)
	goto j
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	Fn9162(m, b+320, b+272, 464992, 4184016)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
d:
	u = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 7 {
		goto o
	}
	g = u
p:
	if g == 0 {
		h = u
		goto q
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = R
q:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[35])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + S
	w = l & 65535
	x = w << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	aT = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aT
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	n = 0
	o = Fn10106(m, n, 2)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ax == 7 {
		goto s
	}
	i = n
t:
	if i == 0 {
		j = n
		goto u
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = U
u:
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[36])))
	if int32(uint32(p)>>16) != j {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + V
	z = p & 65535
	A = z << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	aV = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aV
h:
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn9933(m, b+288, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	Fn10112(m, o, 0, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+o))) = 1
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(o)
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto n
m:
	if B == 0 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Q = Fn10003(m, b+176)
	a = m.M
	if Q == 0 {
		goto e
	}
	goto d
o:
	g = base.I32_trunc_sat_f64_u(aS)
	goto p
f:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn9162(m, b+320, b+160, 465112, 4184088)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(aU)
	goto t
g:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	Fn9162(m, b+320, b+144, 465008, 4184160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn3886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var A, a, B, C, D, E, c, h, F, i, G, H, g, I, J, K int32
	var L, N, O, P, Q, R, d, e, j, k, S, T, U, V, W, X int32
	var l, n, o, Y, Z, p, q, aa, ab, r, f, ac, ad, ae, s, t int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, u, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, v, aH, aI int64
	var w, x, y, aJ, aK, aL, aM, aN int64
	var aO, z, aP, aQ, aR float64
	A = m.G0
	a = A - 2720
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(B-(a+672)) < 131073 {
		goto c
	}
	Fn8678(m, a+672)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	l = 4684309586075713536
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = n
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = o
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	Fn9900(m, a+656, a+416, a+400)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p
	q = 4683933553099014144
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = q
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	Fn9900(m, a+640, a+384, a+368)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[0]))
	h = c + l1
	F = *(*int32)(unsafe.Add(b, uint32(h)))
	i = c + F
	r = int64(*(*uint8)(unsafe.Add(b, uint32(i)+80)))
	aO = *(*float64)(unsafe.Add(b, uint32(i)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aO
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	ac = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ae
	Fn9870(m, a+624, a+352, a+336, a+320)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 37
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = s
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = z
	H = *(*int32)(unsafe.Add(b, uint32(h)))
	g = c + H
	t = int64(*(*uint8)(unsafe.Add(b, uint32(g)+96)))
	aP = *(*float64)(unsafe.Add(b, uint32(g)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = t
	I = *(*int32)(unsafe.Add(b, uint32(g)))
	af = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = t
	ah = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ah
	Fn3880(m, a+576, I, a+304, a+288)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aj
	K = Fn10129(m, a+272, 96784, 10)
	b = m.M
	if K != 0 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = al
	Fn10157(m, a+608, a+176, 261248, 4290504)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(a)+616))
	if N != 72 {
		goto e
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+608))
	O = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(aQ))+12))
	if O == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = an
	Fn10157(m, a+560, a+96, 111680, 4290576)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = at
	Fn9870(m, a+592, a+80, a+64, a+48)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 2720
	return
a:
	return
d:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aI
	Fn10157(m, a+480, a+256, 454800, 4290432)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(b, uint32(a)+480))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aR
	w = 4691876425098067968
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aL
	Fn9870(m, a+464, a+240, a+224, a+208)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aN
	Fn10015(m, a+192)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aA
	Fn10157(m, a+544, a+160, 111680, 6242568)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aG
	Fn9870(m, a+480, a+144, a+128, a+112)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	R = int32(*(*uint8)(unsafe.Add(b, _consts[20])))
	d = Fn10049(m, R, 72)
	b = m.M
	e = c + d
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 2
	j = 16
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = d + j
	k = 0
	*(*int32)(unsafe.Add(b, uint32(e))) = k
	au = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	Fn10109(m, d, k, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(d)
	u = 72
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	aw = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a))) = ay
	Fn9301(m, a+592, a+j, a)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4080(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var y, a, z, A, c, d, B, C, D, E, p, n, F, q, G, H int32
	var e, I, o, J, f, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X float64
	var r, Y, Z, aa, s, t, u, ab, ac, ad, ae, g, v, af, ag, ah int64
	var ai, aj, h, ak, w, al, am, an, ao, ap, i, aq, ar, as, at, j int64
	var au, av, aw, ax, ay, az, k, x, aA, aB, aC, aD, aE, l, aF, aG int64
	var aH, aI, aJ, aK int64
	y = m.G0
	a = y - 2848
	m.G0 = a
	if 33030144 <= uint32(a+800) {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(z-(a+800)) < 131073 {
		goto b
	}
	Fn8678(m, a+800)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(b, _consts[0]))
	d = c + l1
	Q = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = Q
	r = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	Y = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = Y
	Fn10157(m, a+752, a+416, 268120, 4113312)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aa
	Fn10157(m, a+784, a+400, 433736, 4113384)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = R
	s = 4691639617781235712
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = u
	ab = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ad
	Fn9870(m, a+784, a+384, a+368, a+352)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	p = c + E
	ae = int64(*(*uint8)(unsafe.Add(b, uint32(p)+192)))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ae
	S = *(*float64)(unsafe.Add(b, uint32(p)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = S
	n = Fn10106(m, 0, 2)
	b = m.M
	F = *(*int32)(unsafe.Add(b, uint32(d)))
	q = c + F
	T = *(*float64)(unsafe.Add(b, uint32(q)+440))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = T
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = g
	v = int64(*(*uint8)(unsafe.Add(b, uint32(q)+448)))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g
	af = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ah
	Fn9870(m, a+544, a+336, a+320, a+304)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aj
	Fn10112(m, n, 0, a+288)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+n))) = 1
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = h
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	e = c + H
	U = *(*float64)(unsafe.Add(b, uint32(e)+456))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_convert_i32_u(n)
	V = *(*float64)(unsafe.Add(b, uint32(e)+120))
	ak = int64(*(*uint8)(unsafe.Add(b, uint32(e)+128)))
	w = int64(*(*uint8)(unsafe.Add(b, uint32(e)+464)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ak
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = w
	al = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = al
	Fn9881(m, a+672, a+272, a+256)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = Fn10106(m, 0, 2)
	b = m.M
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	f = c + J
	am = int64(*(*uint8)(unsafe.Add(b, uint32(f)+480)))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = am
	W = *(*float64)(unsafe.Add(b, uint32(f)+472))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = W
	X = *(*float64)(unsafe.Add(b, uint32(f)+152))
	an = int64(*(*uint8)(unsafe.Add(b, uint32(f)+160)))
	ao = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = an
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = X
	Fn10157(m, a+624, a+240, 368, 4113456)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	aq = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = at
	Fn9870(m, a+608, a+224, a+208, a+192)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	au = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ax
	Fn9870(m, a+480, a+176, a+160, a+144)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = az
	Fn10112(m, o, 0, a+128)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+o))) = 1
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(o)
	x = 72
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	aA = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	aC = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aE
	Fn9876(m, a+576, a+112, a+96, a+80, a+64)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l
	aF = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a))) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aK
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = a + 2848
		return
	}
a:
	return
}
func Fn4277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, l, n, d, I, e, c, o, f, J, p, K int32
	var L, N, O, P, Q, q, r, R, s, t, S, T, U, V, W, X int32
	var Y int32
	var g, Z, aa, u, ab, ac, ad, v, w, ae, af, ag, ah, ai, aj, ak int64
	var al, x, h, am, y, i, an, z, A, ao, ap, j, aq, ar, as, k int64
	var at, au, av, B, aw, ax, C, D int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG float64
	_ = H
	E = m.G0
	b = E - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	n = 6
	d = Fn10114(m, l1, n)
	a = m.M
	I = Fn10113(m, l+3455, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + e
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(I)
	Fn10056(m, d)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	o = 2
	Fn9120(m, b+352, o)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+352))
	f = e + base.I32_trunc_sat_f64_u(ay)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(J)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	if p != 0 {
		goto d
	}
	K = Fn10115(m, 453672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(K)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn9394(m, b+288, b+224, 2268384, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn9304(m, b+288, b+192, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn10113(m, l+3448, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(O)
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	Fn9166(m, b+368, b+144, 6328, b+128, 4041312, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(q)
	r = e + q
	x = int64(*(*uint8)(unsafe.Add(a, uint32(r)+576)))
	az = *(*float64)(unsafe.Add(a, uint32(r)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = az
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn9881(m, b+320, b+112, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(s)
	t = e + s
	y = int64(*(*uint8)(unsafe.Add(a, uint32(t)+2352)))
	aA = *(*float64)(unsafe.Add(a, uint32(t)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn9881(m, b+288, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+288))
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aB
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if A == 0 {
		goto c
	}
	if A != 7 {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto c
	}
h:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn10157(m, b+288, b+48, 126912, 4041384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	aD = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aD
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	Fn10157(m, b+288, b+32, 216728, 4041456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = aE
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	Fn10157(m, b+288, b+16, 186504, 4041528)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aF
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn10157(m, b+288, b, 196176, 4041600)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+288))
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aG
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2432
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, l, c, e, K, f, i, L, n, o, p, N, O int32
	var P, Q, q, g, R, h, j, S, r, s, t, T, U, V, u, W int32
	var X, Y, Z int32
	var d, aa, ab, ac, ad, k, ae, af, ag, v, ah, ai, w, aj, ak, al int64
	var am, an, ao, x, y, z, A, B, ap, aq, ar, C, D, as, at, au int64
	var av, aw, ax, ay, az int64
	var aA, aB, aC, E, F, G, aD, aE, aF float64
	H = m.G0
	b = H - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto j
	}
	e = l
k:
	if e == 0 {
		f = l
		goto l
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = K
l:
	if f == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[38])))
	if int32(uint32(i)>>16) != f {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + L
	o = i & 65535
	p = o << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ab
	aB = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = aB
m:
	k = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	if k == 0 {
		goto g
	}
	if k != 7 {
		goto n
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto g
	}
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn10157(m, b+272, b+176, 97528, 3184512)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+272))
	v = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if v != 1 {
		goto o
	}
	if base.F64_ne(E, float64(127)) != 0 {
		goto b
	}
c:
	q = 0
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto p
	}
	g = q
q:
	if g == 0 {
		h = q
		goto r
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = R
r:
	if h == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(j)>>16) != h {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + S
	s = j & 65535
	t = s << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = am
	aE = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = aE
i:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+2352, b, 263592, 3184656)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
s:
	m.G0 = b + 2368
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(aA)
	goto k
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	Fn9162(m, b+2352, b+192, 245536, 3184440)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
d:
	u = c + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	aF = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	Fn10157(m, b+256, b+128, 376, 3184728)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn8763(m, b+224, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = 4681712814488813568
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn9218(m, b+240, b+96, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn9881(m, l0, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto s
g:
	Fn10017(m, 42, 96968)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	Fn4772(m, b+2352, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(w+-1) {
		goto t
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto c
	}
	goto d
o:
	if base.I32_wrap_i64(v) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(E) == 127 {
		goto c
	}
	goto b
t:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	Q = Fn10003(m, b+144)
	a = m.M
	if Q == 0 {
		goto d
	}
	goto c
p:
	g = base.I32_trunc_sat_f64_u(aD)
	goto q
h:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	Fn9162(m, b+2352, b+16, 245536, 3184584)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn4821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, R, S, q, c, e, T, f, k, U, r, s, t int32
	var V, W, u, g, X, h, l, Y, v, w, x, Z, aa, ab, ac, ad int32
	var y, i, ae, j, n, af, z, A, B, ag, ah, ai int32
	var d, C, D, aj, ak, E, al, am, an, ao, ap, aq, F, G, ar, as int64
	var at, au, av, aw, ax, ay, H, I, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, o, p, J, K, aJ, aK, aL, aM int64
	var L, N, aN, aO, aP, aQ, aR, aS float64
	O = m.G0
	b = O - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	C = 4628574517030027264
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	Fn9906(m, b+304, b+240, b+224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(E+-1) {
		goto h
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+304))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto b
	}
i:
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto j
	}
	e = q
k:
	if e == 0 {
		f = q
		goto l
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = T
l:
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[40])))
	if int32(uint32(k)>>16) != f {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + U
	s = k & 65535
	t = s << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	aO = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aO
m:
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn9881(m, b+368, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	u = 0
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 7 {
		goto n
	}
	g = u
o:
	if g == 0 {
		h = u
		goto p
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = X
p:
	if h == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[41])))
	if int32(uint32(l)>>16) != h {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + Y
	w = l & 65535
	x = w << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	aQ = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aQ
q:
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn10157(m, b+320, b+128, 3152, 3379560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if ab == 0 {
		goto r
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	Fn9166(m, b+272, b+112, 3152, b+96, 3379632, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn9907(m, b+272, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto s
	}
	i = y
t:
	if i == 0 {
		j = y
		goto u
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ae
u:
	if j == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[42])))
	if int32(uint32(n)>>16) != j {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + af
	A = n & 65535
	B = A << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aS = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aS
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	J = 4681945361198088192
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
v:
	m.G0 = b + 2432
	return
a:
	return
r:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto v
h:
	if E == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	S = Fn10003(m, b+208)
	a = m.M
	if S != 0 {
		goto i
	}
	goto b
j:
	e = base.I32_trunc_sat_f64_u(aN)
	goto k
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn9162(m, b+336, b+192, 244960, 3379416)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(aP)
	goto o
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn9162(m, b+272, b+144, 245536, 3379488)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto q
s:
	i = base.I32_trunc_sat_f64_u(aR)
	goto t
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn9162(m, b+272, b+64, 245008, 3379704)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, c, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q float64
	var d, i, j, k, R, S, T, U, V, W, X, Y, Z, aa, ab, l int64
	var e, n, o, ac, ad, ae, af, ag, ah, ai, aj, ak, p, f, q, r int64
	var al, am, an, ao, ap, aq, ar, as, at, s, g, t, u, au, av, aw int64
	var ax, ay, az, aA, aB, aC, v, h, w, x, aD, aE, aF, aG, aH int64
	y = m.G0
	b = y - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+656)) < 131073 {
		goto b
	}
	Fn8678(m, b+656)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	c = B + l1
	L = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = L
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	i = 4691793411970170880
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	R = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	Fn9933(m, b+592, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	Fn5383(m, b+592, l1, b+368, b+352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ab
	l = 4691800833673658368
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	N = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = N
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	ac = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	Fn9876(m, b+592, b+336, b+320, b+304, b+288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	Fn5384(m, b+592, l1, b+272, b+256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ak
	p = 4691803307574820864
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	O = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = O
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	al = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	Fn9876(m, b+592, b+240, b+224, b+208, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	Fn5385(m, b+592, l1, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l2))) = at
	s = 4691804956842262528
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	P = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = P
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	au = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9876(m, b+592, b+144, b+128, b+112, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn5386(m, b+592, l1, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aC
	v = 4691805506598076416
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	Q = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = Q
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	Fn9876(m, b+592, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aH
		m.G0 = b + 2704
		return
	}
a:
	return
}
func Fn5621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, N, h, f, i, O, d, k, P, Q, R, S int32
	var T, U, V, W, g, j, X, e, l, Y, Z, aa, ab, n, ac, ad int32
	var ae, af, ag, ah int32
	var c, o, p, q, r, ai, aj, ak, al, am, s, an, ao, ap, aq, ar int64
	var as, at, au, t, u, av, aw, ax, ay, az, aA, aB, aC, v, aD, aE int64
	var aF, aG, aH, w, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, z, A int64
	var aQ, aR, B, C, aS, aT, aU, aV, D int64
	var aW, aX, E, F, aY, aZ, G, H float64
	I = m.G0
	b = I - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	o = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	Fn8869(m, b+576, b+384, b+368, b+352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	h = N + l1
	aW = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aW
	r = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	f = b + 448
	i = b + 336
	O = m.G0
	d = O - 48
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if k == 6 {
		goto i
	}
	if k != 33 {
		goto j
	}
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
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
	s = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(s+-1) {
		goto k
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
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(aX))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+544, 4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	Fn10157(m, b+528, b+304, 376, 5266896)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	Fn9306(m, b+432, b+288, b+272)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -2251799813685248
	t = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	av = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	Fn9895(m, b+512, b+256, b+240, b+224, 0, b+424)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	Fn5620(m, b+432, b+208, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aY
	v = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	g = b + 408
	j = b + 160
	X = m.G0
	e = X - 48
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l == 6 {
		goto l
	}
	if l != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aF
	Fn8721(m, e+32, e+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aH
	Fn8779(m, g, e)
	a = m.M
g:
	m.G0 = e + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if 1 < uint64(w+-1) {
		goto n
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+408))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto b
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if s == 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	S = Fn10003(m, b+320)
	a = m.M
	if S == 0 {
		goto f
	}
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(aZ))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aa)>>4) & 1)
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto g
b:
	n = b + 432
	Fn9120(m, n, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn10157(m, n, b+128, 376, 5266968)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9306(m, b+432, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = -2251799813685248
	z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn9895(m, b+432, b+80, b+64, b+48, 0, b+400)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn5620(m, b+432, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2640
	return
n:
	if w == 0 {
		goto h
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	ab = Fn10003(m, b+144)
	a = m.M
	if ab == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var t, a, u, v, w, i, g, j, x, y, z, A, k, B, C, l int32
	var D, E, F, G, H, I, J, K, L, N, O int32
	var c, n, o, d, P, Q, R, h, S, T, U, V, W, X, Y, Z int64
	var e, aa, ab, ac, ad, ae, af, ag, ah, p, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, f, aA, aB, aC int64
	var aD, aE, aF int64
	var aG, q, aH, r, s float64
	t = m.G0
	a = t - 2608
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(u-(a+560)) < 131073 {
		goto d
	}
	Fn8678(m, a+560)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	w = 0
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	g = Fn10114(m, w, 1)
	b = m.M
	j = i + g
	aG = *(*float64)(unsafe.Add(b, uint32(l1)))
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = aG
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto h
	}
	Fn10056(m, g)
	b = m.M
h:
	x = *(*int32)(unsafe.Add(b, _consts[47]))
	if x != 0 {
		q = float64(87744)
		goto i
	}
	y = Fn9340(m)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = base.F64_convert_i32_u(y)
i:
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = q
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = o
	P = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	Fn9128(m, a+544, a+368, a+352, a+336, a+320)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if h == 0 {
		goto e
	}
	aH = *(*float64)(unsafe.Add(b, uint32(a)+544))
	k = base.I32_trunc_sat_f64_u(aH)
	if h != 7 {
		goto j
	}
	if k == 0 {
		goto e
	}
j:
	B = *(*int32)(unsafe.Add(b, _consts[19]))
	C = Fn10113(m, B+7834, g)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(C)
	l = base.I32_wrap_i64(h)
	if l == 81 {
		goto k
	}
	if l != 72 {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(i+k)+12))
	if D == 0 {
		goto m
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	Fn10157(m, a+496, a+160, 266656, 5094600)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Z
	Fn9870(m, a+512, a+144, a+128, a+112)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
n:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(l0))) = af
f:
	m.G0 = a + 2608
	return
a:
	return
g:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aF
	goto f
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f
	aA = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	Fn9629(m, a+512, a+208, a+192, a+176)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	as = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = at
	Fn10157(m, a+480, a+48, 266656, 6278064)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a))) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = az
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
k:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ah
	Fn8778(m, a+400, a+304)
	b = m.M
	p = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(p+-1) {
		goto o
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+400))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto c
	}
	goto b
m:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = e
	aa = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	Fn9195(m, a+512, a+96, a+80, a+64)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto n
c:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = al
	Fn10157(m, a+496, a+272, 266656, 5094672)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ar
	Fn9870(m, a+512, a+256, a+240, a+224)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
o:
	if p == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aj
	H = Fn10003(m, a+288)
	b = m.M
	if H == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, E, F, G, H, c, d, n, I, J, e, o int32
	var K, L, f, p, N, O, g, q, P, Q int32
	var r, R, S, T, U, V, W, X, Y, h, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, s, ai, aj, ak, al, am, an, ao, ap, t, aq, ar, as int64
	var at, au, av, aw, ax, u, ay, az, aA, aB, aC, aD, aE, aF int64
	var i, v, j, w, k, x, l, y, z float64
	A = m.G0
	b = A - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+368)) < 131073 {
		goto g
	}
	Fn8678(m, b+368)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
g:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	Fn10157(m, b+352, b+304, 139696, 6017568)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	E = Fn10129(m, b+288, 48096, 6)
	a = m.M
	if E != 0 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	F = Fn10129(m, b, 135696, 8)
	a = m.M
	if F == 0 {
		goto b
	}
a:
	z = float64(1)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2432
	return
f:
	return
b:
	z = float64(0)
	goto i
h:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Fn10157(m, b+320, b+272, 607976, 6017640)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	c = H + l1
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = i
	v = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if h != 1 {
		goto j
	}
	if d != 1 {
		goto c
	}
	if base.F64_eq(v, i) != 0 {
		goto a
	}
c:
	j = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = j
	w = *(*float64)(unsafe.Add(a, uint32(b)+320))
	s = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if s != 1 {
		goto k
	}
	if e != 1 {
		goto d
	}
	if base.F64_eq(w, j) != 0 {
		goto a
	}
d:
	k = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = k
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if t != 1 {
		goto l
	}
	if f != 1 {
		goto e
	}
	if base.F64_eq(x, k) != 0 {
		goto a
	}
e:
	l = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = l
	y = *(*float64)(unsafe.Add(a, uint32(b)+336))
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if u != 1 {
		goto m
	}
	if g != 1 {
		goto b
	}
	if base.F64_eq(y, l) != 0 {
		goto a
	}
	goto b
j:
	n = base.I32_wrap_i64(h)
	if n&-129 != 67 {
		goto n
	}
	if d&127 == 67 {
		goto o
	}
n:
	if n != d {
		goto c
	}
	if d != 4 {
		goto p
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	I = Fn10146(m, b+256, b+240)
	a = m.M
	if I == 0 {
		goto a
	}
	goto c
o:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	J = Fn10130(m, b+224, b+208)
	a = m.M
	if J != 0 {
		goto a
	}
	goto c
p:
	if base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(i) {
		goto a
	}
	goto c
k:
	o = base.I32_wrap_i64(s)
	if o&-129 != 67 {
		goto q
	}
	if e&127 == 67 {
		goto r
	}
q:
	if o != e {
		goto d
	}
	if e != 4 {
		goto s
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	K = Fn10146(m, b+192, b+176)
	a = m.M
	if K == 0 {
		goto a
	}
	goto d
r:
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	L = Fn10130(m, b+160, b+144)
	a = m.M
	if L != 0 {
		goto a
	}
	goto d
s:
	if base.I32_trunc_sat_f64_u(w) == base.I32_trunc_sat_f64_u(j) {
		goto a
	}
	goto d
l:
	p = base.I32_wrap_i64(t)
	if p&-129 != 67 {
		goto t
	}
	if f&127 == 67 {
		goto u
	}
t:
	if p != f {
		goto e
	}
	if f != 4 {
		goto v
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	N = Fn10146(m, b+128, b+112)
	a = m.M
	if N == 0 {
		goto a
	}
	goto e
u:
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	O = Fn10130(m, b+96, b+80)
	a = m.M
	if O != 0 {
		goto a
	}
	goto e
v:
	if base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(k) {
		goto a
	}
	goto e
m:
	q = base.I32_wrap_i64(u)
	if q&-129 != 67 {
		goto w
	}
	if g&127 == 67 {
		goto x
	}
w:
	if q != g {
		goto b
	}
	if g != 4 {
		goto y
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	P = Fn10146(m, b+64, b+48)
	a = m.M
	if P == 0 {
		goto a
	}
	goto b
x:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Q = Fn10130(m, b+32, b+16)
	a = m.M
	if Q != 0 {
		goto a
	}
	goto b
y:
	if base.I32_trunc_sat_f64_u(y) == base.I32_trunc_sat_f64_u(l) {
		goto a
	}
	goto b
	goto b
}
func Fn5949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, k, c, l, g, G, H, I, e, h, J, K, L int32
	var N, O, P, Q, R, i, S, T, U, f, V, n, W int32
	var d, X, Y, Z, aa, ab, ac, ad, ae, af, ag, o, p, q, r, ah int64
	var s, ai, aj, ak, al, am, t, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, u, v, j, w, x, az int64
	var aA, y, aB, aC, aD, aE, z, A, B, aF, aG, C float64
	D = m.G0
	b = D - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+384)) < 131073 {
		goto f
	}
	Fn8678(m, b+384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	if l|128 != 195 {
		goto b
	}
	aA = *(*float64)(unsafe.Add(a, uint32(c)+472))
	g = k + base.I32_trunc_sat_f64_u(aA)
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 1 {
		goto b
	}
	if l != 195 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	e = H
m:
	if e&65534 == 8204 {
		goto g
	}
	switch e + -92 {
	case 0:
		goto n
	case 1, 2:
		goto b
	case 3:
		goto g
	default:
	}
	if e != 36 {
		goto b
	}
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	y = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_extend_i32_u(h)
	Fn5927(m, b+336, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h&127 != 67 {
		goto o
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if X&4294967167 != 67 {
		goto c
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn10122(m, b+368, b+192, b+176)
	a = m.M
p:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+368))
	o = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aC
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto h
	}
	Fn10056(m, l1)
	a = m.M
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
d:
	m.G0 = b + 2432
	return
a:
	return
b:
	aD = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aD
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	Fn10157(m, b+352, b+160, 569648, 4489080)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aE
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn9870(m, b+272, b+144, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(t+-1) {
		goto q
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+272))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto i
	}
j:
	C = *(*float64)(unsafe.Add(a, uint32(c)+424))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	if j&127 != 67 {
		goto r
	}
	f = -32
s:
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	if V != base.I32_trunc_sat_f64_u(C) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = 0
t:
	n = f + 4
	if n != 0 {
		f = n
		goto s
	}
r:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	w = 4685546261779054592
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn5928(m, l0, l1, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
l:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	e = I
	goto m
n:
	Fn5927(m, b+368, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693147323100823552
	Fn10056(m, l1)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto d
c:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	Fn9559(m, b+368, b+224, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
o:
	if h != 1 {
		goto c
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if ac != 1 {
		goto c
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(K)
	aB = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(y, aB)
	goto h
i:
	B = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = B
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(i)
	Fn5927(m, b+288, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i&127 != 67 {
		goto u
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if ap&4294967167 != 67 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn10122(m, b+256, b+48, b+32)
	a = m.M
v:
	aG = *(*float64)(unsafe.Add(a, uint32(b)+256))
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aG
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto k
	}
	Fn10056(m, l1)
	a = m.M
k:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto d
q:
	if t == 0 {
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	R = Fn10003(m, b+96)
	a = m.M
	if R == 0 {
		goto j
	}
	goto i
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn9559(m, b+256, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto v
u:
	if i != 1 {
		goto e
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if au != 1 {
		goto e
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(T)
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(B, aF)
	goto k
}
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, h, e, y, z, A, B, C, D, E, F, G, H int32
	var k, c, I, J, l, K, L, N, O int32
	var d, n, P, Q, R, S, T, U, V, W, X, i, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, o, ai, aj, ak, al, am, f, an, ao, ap int64
	var aq, ar, as, at, p, q, r, g, au, s, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, t int64
	var aG, j, u, aH, aI, aJ float64
	v = m.G0
	b = v - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))))
	aG = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Fn10157(m, b+448, b+288, 710216, 5464824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	Fn9870(m, b+480, b+272, b+256, b+240)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Fn10157(m, b+2544, b+224, 710232, 5464896)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = j
	if 1 < uint64(i+-1) {
		goto f
	}
	u = float64(0)
	if base.F64_gt(j, u)|base.F64_lt(j, u) == 1 {
		goto d
	}
e:
	o = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	aH = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	Fn10157(m, b+2544, b+144, 710904, 5465040)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn10157(m, b+432, b+128, 268376, 5465112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn6105(m, b+416, l1, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if ap&4294967167 != 67 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ar
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	Fn10143(m, b+2544, 3, b+320)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	au = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	k = 4
	Fn9120(m, b+384, k)
	a = m.M
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	c = h + base.I32_trunc_sat_f64_u(aJ)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(au)
	J = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(J)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4694382486975676416
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	if l != 0 {
		goto i
	}
	K = Fn10115(m, 714328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(K)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	Fn9394(m, b+2544, b+64, 2472720, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9870(m, b+2544, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto k
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
b:
	m.G0 = b + 2560
	return
a:
	return
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	Fn10157(m, b+464, b+192, 433376, 5464968)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto l
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto b
f:
	if i == 0 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	B = Fn10003(m, b+208)
	a = m.M
	if B == 0 {
		goto e
	}
	goto d
l:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto b
g:
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	Fn9072(m, b+2544, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto j
k:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto b
}
func Fn6689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, k, c, f, C, g, j, D, l, n, o, E, F int32
	var G, H, I, J, K, L, N, O, p, d, P, q, Q, R, h, S int32
	var T, r, U, V, e int32
	var i, W, X, Y, Z, aa, ab, s, t, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, u int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, v, aH, aI, aJ, w, aK, aL int64
	var aM, aN, aO int64
	var aP, aQ, aR, x, y, aS, aT, aU float64
	z = m.G0
	b = z - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+384)) < 131073 {
		goto d
	}
	Fn8678(m, b+384)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
		goto g
	}
	f = k
h:
	if f == 0 {
		g = k
		goto i
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = C
i:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[61])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	l = c + D
	n = j & 65535
	o = n << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Z
	aQ = *(*float64)(unsafe.Add(a, uint32(l+o+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aQ
j:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn10157(m, b+320, b+240, 268120, 6009504)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	Fn10157(m, b+304, b+224, 319032, 6009576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	Fn9876(m, b+2432, b+208, b+192, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if I != 7 {
		goto k
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto b
	}
k:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn10157(m, b+352, b+144, 268120, 6010224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn10157(m, b+336, b+128, 319032, 6010296)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn6690(m, b+2432, b, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(u+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto f
	}
b:
	Fn9120(m, b+368, 2)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+368))
	h = c + base.I32_trunc_sat_f64_u(aU)
	S = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4695741345908654080
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if r != 0 {
		goto m
	}
	U = Fn10115(m, 883904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(U)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn9394(m, b+2432, b+16, 2598000, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = b + 368
c:
	aN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 2448
	return
a:
	return
g:
	f = base.I32_trunc_sat_f64_u(aP)
	goto h
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	Fn9162(m, b+2432, b+256, 872160, 6009432)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn10157(m, b+368, b+64, 622176, 6010368)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	p = 2
	Fn9120(m, b+2432, p)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	aS = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d = c + base.I32_trunc_sat_f64_u(aS)
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695741552067084288
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aT
	aG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aG)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if q != 0 {
		goto n
	}
	Q = Fn10115(m, 883872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn9394(m, b+2432, b+48, 2597928, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = b + 336
	goto c
l:
	if u == 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	N = Fn10003(m, b+80)
	a = m.M
	if N == 0 {
		goto b
	}
	goto f
n:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	e = b + 336
	goto c
m:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	e = b + 368
	goto c
}
func Fn6950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, J, K, j, L, N, g, i, O, c, l, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var d, n, ab, o, ac, ad, ae, p, q, af, ag, ah, ai, r, aj, ak int64
	var al, am, an, ao, ap, aq, s, t, u, v, ar, k, w, x, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, y, f, z, A, B, C, aC, aD int64
	var e, aE, D, E, h float64
	F = m.G0
	b = F - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	I = Fn9404(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(I)
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	Fn10157(m, b+496, b+288, 3152, 2317488)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+504))
	switch j {
	case 0:
		goto j
	case 1:
		e = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto e
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if j == 67 {
		goto o
	}
	if j != 195 {
		goto e
	}
o:
	e = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = e
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	L = Fn10129(m, b+272, 216, 6)
	a = m.M
	if L != 0 {
		goto p
	}
	ad = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn10157(m, b+512, b+176, 436496, 4448472)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	g = b + 336
	i = b + 160
	O = m.G0
	c = O - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l == 6 {
		goto q
	}
	if l != 33 {
		goto r
	}
	af = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	Fn8721(m, c+32, c+16)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	Fn8779(m, g, c)
	a = m.M
f:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(r+-1) {
		goto s
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+336))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto g
	}
h:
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
k:
	e = float64(96584)
	goto b
e:
	e = float64(111656)
	goto b
l:
	e = float64(96632)
	goto b
m:
	e = float64(96616)
	goto b
n:
	e = float64(96600)
	goto b
j:
	e = float64(536)
	goto b
p:
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	A = 4692701058818899968
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	C = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	Fn9125(m, b+416, b+256, b+240, b+224, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn10015(m, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(aE))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto f
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto f
g:
	Fn9120(m, b+480, 4)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn10157(m, b+464, b+128, 376, 4448544)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	Fn9306(m, b+320, b+112, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = s + -1
	if 3 < uint64(t) {
		goto c
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	u = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(u) {
		goto u
	}
	v = u
v:
	k = v
i:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -536561673833312
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn9895(m, b+448, b+80, b+64, b+48, 2, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn9896(m, b+432, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto w
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn10004(m, l0, b+16, b)
	a = m.M
x:
	m.G0 = b + 2576
	return
s:
	if r == 0 {
		goto h
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	S = Fn10003(m, b+144)
	a = m.M
	if S == 0 {
		goto h
	}
	goto g
c:
	k = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
y:
	ar = Fn9997(m, h)
	a = m.M
	k = ar
	goto i
u:
	v = 9221120237041090560
	goto v
w:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto x
}
func Fn7602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bh, b, bi, bj, bk, bl, Z, bm, aa, k, z, ab, ac, ad, l, ae int32
	var af, ag, ah, A, n, o, ai, aj, B, ak, al, p, bn, bo, am, bp int32
	var bq, an, ao, C, q, br, bs, bt, bu, g, ap, bv, r, s, bw, bx int32
	var by, aq, bz, ar, as, D, at, au, av, aw, ax, ay, bA, bB, az, aA int32
	var E, t, bC, bD, bE, bF, h, aB, bG, u, v, aC, bH int32
	var aD, aE, aF, aG, bI, bJ, bK, bL, i, F, e, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, G, H, I, J, aS, aT, K, L, w, N int64
	var aU, O, aV, aW, bM, bN, bO, bP, bQ, aX, P, x, bR, bS, bT, bU int64
	var bV, bW, aY, bX, bY, bZ, b0, b1, aZ, b2, a0, Q, a1, a2, R, a3 int64
	var a4, S, a5, b3, b4, b5, b6, b7, b8 int64
	var b9, d, y, a6, a7, j, T, c, ca, a8, cb, f, a9, U, ba, V float64
	var bb, W, bc, bd, X, be, bf, Y, bg float64
	bh = m.G0
	b = bh - 2288
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bi-(b+224)) < 131073 {
		goto e
	}
	Fn8678(m, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
e:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(aE) != 4 {
		goto k
	}
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	Fn9070(m, b+208, 4, b+160, b+144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+208))
	c = b9
l:
	if base.F64_eq(c, float64(0)) != 0 {
		goto m
	}
	if base.F64_ne(c, float64(7)) != 0 {
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4632233691727265792
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aW
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bM != aW {
		goto o
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l3)))
	am = base.F64_gt(ca, float64(50))
p:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = 3
	an = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[67]))))
	C = an * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	br = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	if uint32(br) <= uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68]))) = q + ao
	bs = *(*int32)(unsafe.Add(a, _consts[70]))
	bt = 72
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(q)>>4)))) = uint8(bt)
	g = q
r:
	ap = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bv + g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	s = bp + g
	if am != 0 {
		goto s
	}
	a8 = c
t:
	aX = base.I64_reinterpret_f64(base.F64_mul(base.F64_div(a8, float64(10.5)), float64(255)))
	if 18444492273895866367 < uint64(aX) {
		goto u
	}
	P = aX
v:
	if P == 0 {
		goto w
	}
	x = P
x:
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(s))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bw == 0 {
		goto y
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2288
	return
a:
	return
k:
	if aE == 1 {
		Z = l3
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	Fn9067(m, b+2272, b+176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Z = b + 2272
z:
	d = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.F64_gt(d, float64(0)) == 0 {
		goto d
	}
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(d, base.F64_trunc(d)) != 0 {
		goto d
	}
	bm = base.I32_rem_s(base.I32_trunc_sat_f64_s(d), int32(10))
	T = base.F64_convert_i32_s(bm)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = T
	c = T
	goto l
d:
	y = float64(10)
	i = base.I64_reinterpret_f64(y)
	F = i << 1
	if F == 0 {
		goto f
	}
	if base.F64_ne(y, y) != 0 {
		goto f
	}
	e = base.I64_reinterpret_f64(d)
	aa = 2047
	k = base.I32_wrap_i64(int64(uint64(e)>>52)) & aa
	if k != aa {
		goto B
	}
f:
	a6 = base.F64_mul(d, y)
	j = base.F64_div(a6, a6)
b:
	T = j
	goto A
B:
	aH = e << 1
	if uint64(F) < uint64(aH) {
		goto C
	}
	if aH == F {
		goto D
	}
	a7 = d
E:
	j = a7
	goto b
C:
	z = base.I32_wrap_i64(int64(uint64(i)>>52)) & 2047
	if k != 0 {
		goto F
	}
	ab = 0
	aI = e << 12
	if aI < 0 {
		l = ab
		goto G
	}
	aJ = aI
	ac = ab
H:
	ad = ac + -1
	aK = aJ << 1
	if -1 < aK {
		aJ = aK
		ac = ad
		goto H
	}
	l = ad
G:
	aL = e << (uint(base.I64_extend_i32_u(1-l)) % 64)
	if z != 0 {
		aN = aL
		ae = l
		goto g
	}
	aO = aL
	af = l
I:
	aP = i << 12
	if 0 <= aP {
		goto J
	}
	A = 0
K:
	G = i << (uint(base.I64_extend_i32_u(1-A)) % 64)
	H = aO
	n = af
	o = A
L:
	if n <= o {
		K = H
		B = n
		goto h
	}
	I = H
	ai = n
M:
	J = I - G
	if J <= -1 {
		aS = I
		goto i
	}
	if J != 0 {
		aS = J
		goto i
	}
	j = base.F64_mul(d, float64(0))
	goto b
D:
	a7 = base.F64_mul(d, float64(0))
	goto E
g:
	G = i&4503599627370495 | 4503599627370496
	H = aN
	n = ae
	o = z
	goto L
F:
	aM = e&4503599627370495 | 4503599627370496
	if z == 0 {
		aO = aM
		af = k
		goto I
	}
	aN = aM
	ae = k
	goto g
J:
	aQ = aP
	ag = 0
N:
	ah = ag + -1
	aR = aQ << 1
	if -1 < aR {
		aQ = aR
		ag = ah
		goto N
	}
	A = ah
	goto K
h:
	L = K - G
	if L <= -1 {
		w = K
		goto j
	}
	if L != 0 {
		w = L
		goto j
	}
	j = base.F64_mul(d, float64(0))
	goto b
O:
	K = aT
	B = o
	goto h
i:
	aT = aS << 1
	aj = ai + -1
	if o < aj {
		I = aT
		ai = aj
		goto M
	}
	goto O
j:
	if 4503599627370495 < uint64(w) {
		O = w
		p = B
		goto P
	}
	N = w
	ak = B
Q:
	al = ak + -1
	aU = N << 1
	if uint64(N) < 2251799813685248 {
		N = aU
		ak = al
		goto Q
	}
	O = aU
	p = al
P:
	if p <= 0 {
		goto R
	}
	aV = O + -4503599627370496 | base.I64_extend_i32_u(p)<<52
S:
	j = base.F64_reinterpret_i64(aV | e&int64(-9223372036854775807-1))
	goto b
R:
	aV = int64(uint64(O) >> (uint(base.I64_extend_i32_u(1-p)) % 64))
	goto S
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4632233691727265792
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aY
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bX != aY {
		goto T
	}
	cb = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = base.F64_gt(cb, float64(50))
U:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(aq)
	aZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	Fn9067(m, b+2272, b+96)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
W:
	V = base.F64_mul(base.F64_add(base.F64_convert_i32_s(as), float64(1)), float64(0.5))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
	aw = D
	ax = D
	ay = D
Y:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = 3
	az = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[67]))))
	E = az * 12
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	if uint32(bC) <= uint32(t) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68]))) = t + aA
	bD = *(*int32)(unsafe.Add(a, _consts[70]))
	bE = 72
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(t)>>4)))) = uint8(bE)
	h = t
aa:
	aB = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bG + h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	v = bA + h
	a0 = base.I64_reinterpret_f64(base.F64_mul(base.F64_mul(V, base.F64_convert_i32_u(ax&1)), float64(255)))
	if 18444492273895866367 < uint64(a0) {
		goto ab
	}
	Q = a0
ac:
	if Q == 0 {
		goto ad
	}
	a1 = Q
ae:
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = a1
	a2 = base.I64_reinterpret_f64(base.F64_mul(base.F64_mul(V, base.F64_convert_i32_u(int32(uint32(ay)>>2)&1)), float64(255)))
	if 18444492273895866367 < uint64(a2) {
		goto af
	}
	R = a2
ag:
	if R == 0 {
		goto ah
	}
	a3 = R
ai:
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = a3
	aC = 1
	a4 = base.I64_reinterpret_f64(base.F64_mul(base.F64_mul(V, base.F64_convert_i32_u(int32(uint32(aw)>>(uint(aC)%32))&aC)), float64(255)))
	if 18444492273895866367 < uint64(a4) {
		goto aj
	}
	S = a4
ak:
	if S == 0 {
		goto al
	}
	a5 = S
am:
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bH == 0 {
		goto an
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
o:
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bn = Fn10149(m, b+48, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	am = base.B2i32(bn == 1)
	goto p
q:
	bu = Fn10019(m, ao, 72)
	a = m.M
	g = bu
	goto r
s:
	a8 = base.F64_add(c, float64(3.5))
	goto t
u:
	P = 9221120237041090560
	goto v
w:
	x = -2243003720663040
	goto x
y:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	goto c
T:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	bx = Fn10149(m, b+128, b+112)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aq = base.B2i32(bx == 1)
	goto U
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ar = 0
		goto ao
	}
	a9 = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a9)), f)
	if base.F64_lt(U, float64(0)) != 0 {
		goto ap
	}
	ba = U
aq:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
ao:
	as = ar
	goto W
ap:
	ba = base.F64_add(U, a9)
	goto aq
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		at = 0
		goto ar
	}
	bb = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), bb)), c)
	if base.F64_lt(W, float64(0)) != 0 {
		goto as
	}
	bc = W
at:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bc))
ar:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		au = 0
		goto au
	}
	bd = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), bd)), c)
	if base.F64_lt(X, float64(0)) != 0 {
		goto av
	}
	be = X
aw:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		av = 0
		goto ax
	}
	bf = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), bf)), c)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto ay
	}
	bg = Y
az:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
ax:
	aw = au
	ax = at
	ay = av
	goto Y
as:
	bc = base.F64_add(W, bb)
	goto at
av:
	be = base.F64_add(X, bd)
	goto aw
ay:
	bg = base.F64_add(Y, bf)
	goto az
Z:
	bF = Fn10019(m, aA, 72)
	a = m.M
	h = bF
	goto aa
ab:
	Q = 9221120237041090560
	goto ac
ad:
	a1 = -2243003720663040
	goto ae
af:
	R = 9221120237041090560
	goto ag
ah:
	a3 = -2243003720663040
	goto ai
aj:
	S = 9221120237041090560
	goto ak
al:
	a5 = -2243003720663040
	goto am
an:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto c
}
func Fn7885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, L, f, N, O, P, Q, R int32
	var g, S, T, U, V, W, X, Y, Z int32
	var c, aa, h, i, j, k, ab, ac, l, n, ad, ae, o, p, af, ag int64
	var q, r, ah, ai, aj, ak, al, am, s, an, ao, ap, t, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, u int64
	var v, w, d, x, e, y, z, aN, A, B, aO, C float64
	D = m.G0
	b = D - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h = aa & 4294967167
	if h == 67 {
		goto h
	}
	v = float64(0)
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	if h != 67 {
		goto j
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = j
	k = 4691799871600984064
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	G = Fn10149(m, b+352, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 1 < uint32(G) {
		goto d
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = l
	n = 4691800009039937536
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = n
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	I = Fn10149(m, b+320, b+304)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 1 <= I {
		goto d
	}
	z = float64(1)
k:
	u = 2
	C = z
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
j:
	m.G0 = b + 2512
	return
a:
	return
h:
	v = float64(1)
	goto i
m:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	g = R + l1
	aN = *(*float64)(unsafe.Add(a, uint32(g)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aN
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	Fn10157(m, b+416, b+192, 569512, 4488288)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if T != 9 {
		goto n
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	Fn8778(m, b+368, b+112)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(t+-1) {
		goto o
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto b
	}
e:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn8800(m, b+2496, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	u = aM
	C = aO
	goto l
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = o
	p = 4691800146478891008
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = p
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	K = Fn10149(m, b+288, b+272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 1 < uint32(K) {
		goto g
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = q
	r = 4691800283917844480
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	f = Fn10149(m, b+256, b+240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = base.B2i32(f < 1)
	if O == 0 {
		goto g
	}
	if f < 1 {
		goto p
	}
	w = float64(0)
q:
	d = w
r:
	x = float64(0)
	if base.F64_gt(d, x)|base.F64_lt(d, x) != 0 {
		e = d
		goto s
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	Q = Fn10129(m, b+208, 210600, 1)
	a = m.M
	e = base.F64_convert_i32_s(Q)
s:
	y = float64(0)
	if base.F64_gt(e, y)|base.F64_lt(e, y) == 0 {
		goto m
	}
	z = e
	goto k
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	P = Fn10129(m, b+224, 7128, 1)
	a = m.M
	d = base.F64_convert_i32_s(P)
	goto r
p:
	w = float64(1)
	goto q
n:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn10157(m, b+384, b+176, 97168, 6255456)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	Fn9870(m, b+2496, b+160, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
b:
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	Fn10157(m, b+400, b+80, 97168, 4488360)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn9870(m, b+2496, b+64, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
o:
	if t == 0 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	U = Fn10003(m, b+96)
	a = m.M
	if U == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, n, d, f, J, g, j, K, o, p, q, L, N int32
	var O, r, h, P, i, k, Q, s, t, u, R, S, T, U, V, W int32
	var X, v, l, Y, Z, e, aa int32
	var c, ab, ac, ad, ae, w, x, af, ag, ah, ai, y, z, aj, ak, al int64
	var am, an, ao, ap, aq, A, ar, as, at, au, av, aw, B, C, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, D, E, F float64
	G = m.G0
	b = G - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	c = 0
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
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto g
	}
	f = n
h:
	if f == 0 {
		g = n
		goto i
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = J
i:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[71])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	o = d + K
	p = j & 65535
	q = p << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	aM = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aM
j:
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn10157(m, b+336, b+224, 294368, 3815880)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if O != 2 {
		goto k
	}
	r = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if af == 7 {
		goto l
	}
	h = r
m:
	if h == 0 {
		i = r
		goto n
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = P
n:
	if i == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[72])))
	if int32(uint32(k)>>16) != i {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	s = d + Q
	t = k & 65535
	u = t << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	aO = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aO
o:
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn10157(m, b+304, b+32, 294368, 3816024)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto p
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2416
	return
a:
	return
g:
	f = base.I32_trunc_sat_f64_u(aL)
	goto h
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn9162(m, b+256, b+240, 444352, 3815808)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	Fn10157(m, b+352, b+208, 128016, 3816096)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	A = int64(*(*uint32)(unsafe.Add(a, uint32(b)+360)))
	if A == 1 {
		goto q
	}
	D = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = D
	if A != 1 {
		goto s
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn10157(m, b+320, b+192, 128016, 3816168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	Fn10157(m, b+288, b+176, 146776, 3816240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn10157(m, b+272, b+160, 128016, 3816312)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	F = *(*float64)(unsafe.Add(a, uint32(b)+272))
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if C != 1 {
		goto t
	}
	e = base.B2i32(B == 1) & base.F64_eq(E, F)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(e)
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto u
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
l:
	h = base.I32_trunc_sat_f64_u(aN)
	goto m
f:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn9162(m, b+256, b+48, 444352, 3815952)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto o
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto c
q:
	D = float64(1)
	goto r
t:
	v = base.I32_wrap_i64(B)
	l = base.I32_wrap_i64(C)
	if l&-129 != 67 {
		goto v
	}
	if v&-129 == 67 {
		ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
		aA = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
		Y = Fn10130(m, b+112, b+96)
		a = m.M
		e = Y
		goto b
	}
v:
	if l != v {
		e = 0
		goto b
	}
	if l == 4 {
		aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
		Z = Fn10146(m, b+144, b+128)
		a = m.M
		e = base.B2i32(Z == 0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(F))
	goto b
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
}
func Fn8266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, D, k, f, n, e, E, o, F, G, H, I, J, g int32
	var i, K, d, p, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, X, Y, q, Z, aa, ab, r, ac, ad, ae, af, ag, ah int64
	var ai, j, aj, ak, al, am, an, ao, ap, aq, s, ar, as, at, au, t int64
	var av, aw, ax, ay, az, aA, aB, aC, u, v, w, aD, l, x, y, aE int64
	var aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, h, aS, z, A float64
	B = m.G0
	b = B - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	aM = *(*float64)(unsafe.Add(a, uint32(f)+2056))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2064)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aN
	aO = *(*float64)(unsafe.Add(a, uint32(l4)))
	aP = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	n = 3
	Fn9120(m, b+496, n)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = k + base.I32_trunc_sat_f64_u(aQ)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Y)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693946599334739968
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aP
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aO
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	if o != 0 {
		goto h
	}
	F = Fn10115(m, 722368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	Fn9394(m, b+368, b+312, 2477112, b+296)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aR = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aR
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn10157(m, b+464, b+280, 721384, 5486568)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 336
	i = b + 152
	K = m.G0
	d = K - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = as
	Fn8721(m, d+32, d+16)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = au
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(t+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+336))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aS))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[8]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn10157(m, b+416, b+120, 376, 5486640)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	Fn9306(m, b+368, b+104, b+88)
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
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	l = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2592
	return
l:
	if t == 0 {
		goto f
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	l = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aD = Fn9997(m, h)
	a = m.M
	l = aD
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto q
}
func Fn8594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, c, f, E, i, j, F, G, H, g, I, k, d int32
	var l, n, J, K, o, e, L, N, p, O, P, Q, R, q, S, T int32
	var U, V, W int32
	var r, s, X, Y, Z, aa, ab, ac, ad, t, ae, af, u, ag, ah, ai int64
	var aj, ak, v, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, w, x, aB, aC, h, aD, aE, y, z, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, A float64
	B = m.G0
	b = B - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + l1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(c+E)))
	j = c + i
	s = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	aH = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Fn10157(m, b+432, b+288, 487464, 5051616)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn10157(m, b+416, b+272, 139696, 5051688)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	H = Fn10129(m, b+256, 102208, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(H)
	g = Fn10106(m, 0, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aI
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn10157(m, b+368, b+240, 128032, 5051760)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	k = 3
	Fn9120(m, b+368, k)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	d = c + base.I32_trunc_sat_f64_u(aK)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(af)
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4694005491926302720
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if n != 0 {
		goto d
	}
	J = Fn10115(m, 670392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(J)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	Fn9394(m, b+320, b+224, 2427360, b+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	Fn10112(m, g, 0, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+g))) = 1
	o = 3
	Fn9120(m, b+352, o)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aL)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(L)
	N = 18439
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694005079609442304
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(g)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	if p != 0 {
		goto f
	}
	O = Fn10115(m, 670432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(O)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	Fn9394(m, b+320, b+176, 2427432, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn9876(m, b+320, b+144, b+128, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	q = c + R
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	aM = *(*float64)(unsafe.Add(a, uint32(q)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aM
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn10157(m, b+448, b+80, 183536, 5051832)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn10157(m, b+320, b+64, 111736, 5051904)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9900(m, b+320, b+48, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if h == 0 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if h != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
i:
	m.G0 = b + 2528
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto g
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn10157(m, b+320, b+16, 183536, 5051976)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn10157(m, b+400, b, 111736, 5052048)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto i
}
func Fn8799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var be, s, A, ai, aj, bf, bg, bh, G, bi, j, ak, B, h, k, bj int32
	var d, bk, al, am, bl, an, ao, l, ap, aq, ar, bm, n, t, bn, bo int32
	var bp, H, bq, as, I, C, br, bs, at, bt, bu, bv, bw, au, av, J int32
	var D, bx, by, bz, aw, bA, o, u, bB, bC, bD, K, bE, ax, L, E int32
	var bF, bG, ay, bH, bI, bJ, bK, F, b, az, c, bL, aA, aB, bM, aC int32
	var aD, i, N, bN, aE, aF, aG, v, bO, aH, bP, aI, aJ, aK, O, aL int32
	var aM, P, bQ, aN, aO, Q, bR, aP, aQ, R, bS, aR, aS, S, bT, aT int32
	var T, U, bU, aU, aV, bV, V, aW, aX, p, q, W, aY, X, w, aZ int32
	var Y, x int32
	var a0, bW, bX, a1, bY, bZ, b0, b1, a2, b2, b3 int64
	var b4, b5, a3, b6, y, Z, e, a4, aa, a5, a6, a7, ab, f, ac, g float64
	var a8, ad, a9, ba, bb, ae, af, bc, ag, ah, r, bd, z float64
	_, _, _, _, _, _ = bo, bt, bw, bC, bH, bK
	be = m.G0
	s = be - 16
	m.G0 = s
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = base.I32_wrap_i64(a0)
	if A == 9 {
		goto r
	}
	if A&-129 == 67 {
		goto a
	}
	if A < 6 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = base.I32_trunc_sat_f64_u(b4)
	aj = 0
	if base.B2i32(a0&4294967295 != 7)|base.B2i32(ai != aj) == aj {
		goto a
	}
	Fn9435(m, s, 9)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if A != bg {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(s)))
	if ai != base.I32_trunc_sat_f64_u(b5) {
		goto a
	}
	x = 195
	z = float64(49176)
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(x) & 255
	m.G0 = s + 16
	return
r:
	G = 195
	a3 = float64(49176)
	bi = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = j + base.I32_trunc_sat_f64_u(b6)
	B = *(*int32)(unsafe.Add(a, uint32(ak)))
	if B == bi {
		x = G
		z = a3
		goto c
	}
	h = j + B
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		x = G
		z = a3
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+22)))
	if k < 1 {
		goto h
	}
	y = base.F64_convert_i32_u(B)
	d = 0
s:
	if d < 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = base.F64_convert_i32_s(bk)
	if base.F64_lt(base.F64_convert_i32_u(d), Z) == 0 {
		goto t
	}
	am = h + d
u:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	l = bl
v:
	if 91 < l {
		goto w
	}
	switch l + -10 {
	case 0, 3:
		goto j
	case 1, 2:
		w = d
		goto d
	default:
	}
	if l != 47 {
		w = d
		goto d
	}
j:
	ap = k * 6
	aq = ap + 8
	if uint32(aq) < 8193 {
		goto x
	}
	ar = 195
	bm = m.G0
	n = bm - 32
	m.G0 = n
	t = aq
k:
	bn = *(*int32)(unsafe.Add(a, _consts[76]))
	if bn != 0 {
		goto y
	}
	Fn10023(m)
	a = m.M
	goto k
a:
	Fn10017(m, 42, 49184)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	return
h:
	x = bj
	z = base.F64_convert_i32_s(B)
	goto c
i:
	ab = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(ab, float64(0)) != 0 {
		goto z
	}
	an = 2147483647
A:
	if base.F64_ne(ab, ab) != 0 {
		goto B
	}
	ao = an
C:
	l = ao
	goto v
t:
	e = base.F64_convert_i32_s(d)
	if base.F64_gt(Z, e) == 0 {
		goto D
	}
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		a6 = e
		goto E
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		al = 0
		goto F
	}
	a4 = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), a4)), e)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto G
	}
	a5 = aa
H:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
F:
	a6 = base.F64_convert_i32_s(al)
E:
	a7 = base.F64_add(a6, y)
I:
	am = j + base.I32_trunc_sat_f64_u(a7)
	goto u
D:
	if base.F64_le(Z, e) != 0 {
		goto i
	}
	a7 = base.F64_add(y, e)
	goto I
G:
	a5 = base.F64_add(aa, a4)
	goto H
z:
	an = -2147483648
	goto A
B:
	ao = 0
	goto C
d:
	aZ = w + 1
	if aZ < w {
		goto J
	}
	Y = aZ
K:
	if Y < k {
		d = Y
		goto s
	}
	goto h
w:
	if l == 92 {
		goto L
	}
	if 2 <= uint32(l+-8232) {
		w = d
		goto d
	}
	goto j
L:
	w = d + 1
	goto d
e:
	b = j + F
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	c = az
	f = float64(0)
M:
	if c < 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = base.F64_convert_i32_s(bL)
	if base.F64_lt(base.F64_convert_i32_u(c), ac) == 0 {
		goto N
	}
	aB = h + c
O:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	i = bM
P:
	switch i + -91 {
	case 0:
		ah = float64(1)
		goto f
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
	if i != 47 {
		goto m
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = 12124
	*(*uint16)(unsafe.Add(a, uint32(b+P)+4)) = uint16(bQ)
	aN = -2
	if aN < P {
		goto S
	}
	aO = aN
T:
	p = c
	q = aO + 2
	r = f
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	W = p
	bd = r
U:
	aY = W + 1
	if aY < W {
		goto V
	}
	X = aY
W:
	if X < k {
		c = X
		f = bd
		goto M
	}
	x = G
	z = base.F64_convert_i32_u(F)
	goto c
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+15)>>3))+uint32(_consts[77]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[67]))))
	J = au * 12
	D = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[68])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[69])))
	if uint32(bx) <= uint32(D) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[68]))) = D + av
	by = *(*int32)(unsafe.Add(a, _consts[70]))
	bz = 195
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(D)>>4)))) = uint8(bz)
	F = D
	goto e
Y:
	F = at
	goto e
Z:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bu
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	bZ = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(bZ) >> 20)
	bv = *(*int32)(unsafe.Add(a, _consts[80]))
	bw = Fn9991(m, bv, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = n + 32
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68]))) = C + as
	bs = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(C)>>4)))) = uint8(ar)
	at = C
	goto n
y:
	bo = 0
	bW = *(*int64)(unsafe.Add(a, _consts[81]))
	bX = *(*int64)(unsafe.Add(a, _consts[82]))
	a1 = bW + bX
	bY = Fn10050(m)
	a = m.M
	if a1 < bY {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn10051(m, a1)
	a = m.M
ab:
	if !(uint32(t) < 8193) {
		bp = Fn10052(m, t, ar)
		a = m.M
		at = bp
		goto n
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[77]))))
	bq = Fn10048(m, H)
	a = m.M
	if bq == 0 {
		goto Z
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[67]))))
	I = H * 12
	C = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68])))
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	if uint32(br) <= uint32(C) {
		t = as
		goto k
	}
	goto aa
X:
	aw = 195
	bA = m.G0
	o = bA - 32
	m.G0 = o
	u = av
o:
	bB = *(*int32)(unsafe.Add(a, _consts[76]))
	if bB != 0 {
		goto ac
	}
	Fn10023(m)
	a = m.M
	goto o
ad:
	F = ay
	goto e
ae:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = bI
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	b3 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(b3) >> 20)
	bJ = *(*int32)(unsafe.Add(a, _consts[80]))
	bK = Fn9991(m, bJ, 33555012, o)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = o + 32
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[68]))) = E + ax
	bG = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(E)>>4)))) = uint8(aw)
	ay = E
	goto p
ac:
	bC = 0
	b0 = *(*int64)(unsafe.Add(a, _consts[81]))
	b1 = *(*int64)(unsafe.Add(a, _consts[82]))
	a2 = b0 + b1
	b2 = Fn10050(m)
	a = m.M
	if a2 < b2 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn10051(m, a2)
	a = m.M
ag:
	if !(uint32(u) < 8193) {
		bD = Fn10052(m, u, aw)
		a = m.M
		ay = bD
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[77]))))
	bE = Fn10048(m, K)
	a = m.M
	if bE == 0 {
		goto ae
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[67]))))
	L = K * 12
	E = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[68])))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	if uint32(bF) <= uint32(E) {
		u = ax
		goto o
	}
	goto af
l:
	ae = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(ae, float64(0)) != 0 {
		goto ah
	}
	aC = 2147483647
ai:
	if base.F64_ne(ae, ae) != 0 {
		goto aj
	}
	aD = aC
ak:
	i = aD
	goto P
N:
	g = base.F64_convert_i32_s(c)
	if base.F64_gt(ac, g) == 0 {
		goto al
	}
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		ba = g
		goto am
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aA = 0
		goto an
	}
	a8 = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), a8)), g)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto ao
	}
	a9 = ad
ap:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
an:
	ba = base.F64_convert_i32_s(aA)
am:
	bb = base.F64_add(ba, y)
aq:
	aB = j + base.I32_trunc_sat_f64_u(bb)
	goto O
al:
	if base.F64_le(ac, g) != 0 {
		goto l
	}
	bb = base.F64_add(y, g)
	goto aq
ao:
	a9 = base.F64_add(ad, a8)
	goto ap
ah:
	aC = -2147483648
	goto ai
aj:
	aD = 0
	goto ak
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(b+V)+4)) = uint8(i)
	aW = -1
	if aW < V {
		goto ar
	}
	aX = aW
as:
	p = c
	q = aX + 1
	r = ah
	goto b
R:
	ah = float64(0)
	goto f
Q:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	bN = 92
	*(*uint8)(unsafe.Add(a, uint32(b+N)+4)) = uint8(bN)
	aE = -1
	if aE < N {
		goto at
	}
	aF = aE
au:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + aG
	v = c + aG
	if v < k {
		goto av
	}
	W = v
	bd = f
	goto U
at:
	aF = N
	goto au
av:
	if c < -1 {
		goto q
	}
	af = base.F64_convert_i32_s(v)
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	bc = base.F64_convert_i32_s(bO)
	if base.F64_lt(af, bc) == 0 {
		goto aw
	}
	aH = h + v
ax:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	aK = bP
ay:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(b+O)+4)) = uint8(aK)
	aL = -1
	if aL < O {
		goto az
	}
	aM = aL
aA:
	p = v
	q = aM + 1
	r = f
	goto b
q:
	ag = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(ag, float64(0)) != 0 {
		goto aB
	}
	aI = 2147483647
aC:
	if base.F64_ne(ag, ag) != 0 {
		goto aD
	}
	aJ = aI
aE:
	aK = aJ
	goto ay
aw:
	if base.F64_ge(af, bc) != 0 {
		goto q
	}
	aH = j + base.I32_trunc_sat_f64_u(base.F64_add(af, y))
	goto ax
aB:
	aI = -2147483648
	goto aC
aD:
	aJ = 0
	goto aE
az:
	aM = O
	goto aA
m:
	switch i + -10 {
	case 0:
		goto aF
	default:
	case 3:
		goto aG
	}
	if i&-2 == 8232 {
		goto aH
	}
	ah = f
	goto f
S:
	aO = P
	goto T
aG:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = 29276
	*(*uint16)(unsafe.Add(a, uint32(b+R)+4)) = uint16(bS)
	aR = -2
	if aR < R {
		goto aI
	}
	aS = aR
aJ:
	p = c
	q = aS + 2
	r = f
	goto b
aF:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = 28252
	*(*uint16)(unsafe.Add(a, uint32(b+Q)+4)) = uint16(bR)
	aP = -2
	if aP < Q {
		goto aK
	}
	aQ = aP
aL:
	p = c
	q = aQ + 2
	r = f
	goto b
aK:
	aQ = Q
	goto aL
aI:
	aS = R
	goto aJ
aH:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = 30044
	*(*uint16)(unsafe.Add(a, uint32(b+S)+4)) = uint16(bT)
	aT = -2
	if aT < S {
		goto aM
	}
	T = aT
aN:
	U = b + T
	bU = 50
	*(*uint8)(unsafe.Add(a, uint32(U+8))) = uint8(bU)
	if i == 8232 {
		goto aO
	}
	aU = 57
aP:
	*(*uint8)(unsafe.Add(a, uint32(U+9))) = uint8(aU)
	aV = 6
	bV = 12338
	*(*uint16)(unsafe.Add(a, uint32(U+aV))) = uint16(bV)
	p = c
	q = T + aV
	r = f
	goto b
aM:
	T = S
	goto aN
aO:
	aU = 56
	goto aP
ar:
	aX = V
	goto as
V:
	X = 2147483647
	goto W
J:
	Y = 2147483647
	goto K
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	z = Fn10151(m, b+192, b+176)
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
	C = Fn10151(m, b+160, b+144)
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
	K = Fn10151(m, b+96, b+80)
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
	Fn8929(m, b+224, b+64, b+48)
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
	Fn10120(m, b+320, H, b)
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
	Fn9290(m, b+272, b+128, b+112)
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
	Fn9290(m, b+256, b+32, b+16)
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
func Fn8910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, s, h, H, ao, t, u, o, I, J, p, z, K, L, A int32
	var N, O, P, i, j, Q, ap, v, w, q, R, S, r, B, T, U int32
	var C, V, W, X, k, aq, D, Y, Z, aa, e, ar, as, at, au, ab int32
	var ac, E, av, aw, ax, ay, az, ad, ae, F, af, aA int32
	var aB, x, l, c, aC, y, n, d, ag, aD, f, ah, aE, g, ai, G float64
	var aj, aF, aG, aH, ak, aI, aJ, aK, al, aL, aM, aN, am, aO, aP, aQ int64
	_ = aq
	an = m.G0
	b = an - 208
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = s + base.I32_trunc_sat_f64_u(aB)
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != -1 {
		i = H
		goto f
	}
	x = float64(0)
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = *(*int32)(unsafe.Add(a, uint32(s+(ao-t)+-4)))
	if u < 0 {
		c = x
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= o {
		goto r
	}
	p = 1
d:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < z {
		goto s
	}
	if u < t {
		c = x
		goto b
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(p)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	A = base.I32_trunc_sat_f64_s(l)
t:
	if A < 0 {
		c = x
		goto b
	}
	N = A
u:
	c = base.F64_convert_i32_u(N)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	i = base.I32_trunc_sat_f64_s(c)
f:
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = s + base.I32_trunc_sat_f64_u(aC)
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q != -1 {
		k = Q
		goto i
	}
	y = float64(0)
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	w = *(*int32)(unsafe.Add(a, uint32(s+(ap-v)+-4)))
	if w < 0 {
		d = y
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= q {
		goto v
	}
	r = 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < B {
		goto w
	}
	if w < v {
		d = y
		goto c
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(w-v), base.F64_convert_i32_u(r)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto j
	}
	C = base.I32_trunc_sat_f64_s(n)
x:
	if C < 0 {
		d = y
		goto c
	}
	V = C
y:
	d = base.F64_convert_i32_u(V)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto k
	}
	k = base.I32_trunc_sat_f64_s(d)
i:
	aq = base.B2i32(i < k)
	if i < k {
		goto z
	}
	D = k
A:
	if D < 1 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y|128 != 195 {
		goto B
	}
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = 0
C:
	if Y != 195 {
		goto D
	}
	ag = base.F64_convert_i32_u(e)
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(ag, base.F64_convert_i32_s(ar)) == 0 {
		goto E
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h+Z+e))))
	f = base.F64_convert_i32_u(as)
F:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto m
	}
	E = base.I32_trunc_sat_f64_s(f)
G:
	if aa == 67 {
		goto H
	}
	if aa != 195 {
		goto I
	}
	ah = base.F64_convert_i32_u(e)
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(ah, base.F64_convert_i32_s(av)) == 0 {
		goto J
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j+Z+e))))
	g = base.F64_convert_i32_u(aw)
K:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto n
	}
	F = base.I32_trunc_sat_f64_s(g)
L:
	if F <= E {
		goto M
	}
	G = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 208
	return
r:
	if !(85 <= uint32(o)) {
		p = 2
		goto d
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto d
	}
	if o == 90 {
		goto N
	}
	I = 8
O:
	if o == 89 {
		goto P
	}
	J = I
Q:
	p = J
	goto d
N:
	I = 4
	goto O
P:
	J = 2
	goto Q
g:
	if base.F64_lt(l, float64(0)) != 0 {
		goto R
	}
	K = 2147483647
S:
	if base.F64_ne(l, l) != 0 {
		goto T
	}
	L = K
U:
	A = L
	goto t
s:
	if z*p+t <= u {
		N = z
		goto u
	}
	c = x
	goto b
R:
	K = -2147483648
	goto S
T:
	L = 0
	goto U
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto V
	}
	O = 2147483647
W:
	if base.F64_ne(c, c) != 0 {
		goto X
	}
	P = O
Y:
	i = P
	goto f
V:
	O = -2147483648
	goto W
X:
	P = 0
	goto Y
v:
	if !(85 <= uint32(q)) {
		r = 2
		goto e
	}
	if !(87 <= uint32(q)) {
		r = 4
		goto e
	}
	if q == 90 {
		goto Z
	}
	R = 8
aa:
	if q == 89 {
		goto ab
	}
	S = R
ac:
	r = S
	goto e
Z:
	R = 4
	goto aa
ab:
	S = 2
	goto ac
j:
	if base.F64_lt(n, float64(0)) != 0 {
		goto ad
	}
	T = 2147483647
ae:
	if base.F64_ne(n, n) != 0 {
		goto af
	}
	U = T
ag:
	C = U
	goto x
w:
	if B*r+v <= w {
		V = B
		goto y
	}
	d = y
	goto c
ad:
	T = -2147483648
	goto ae
af:
	U = 0
	goto ag
k:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ah
	}
	W = 2147483647
ai:
	if base.F64_ne(d, d) != 0 {
		goto aj
	}
	X = W
ak:
	k = X
	goto i
ah:
	W = -2147483648
	goto ai
aj:
	X = 0
	goto ak
B:
	Fn10017(m, 42, 51968)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if i < k {
		goto al
	}
	ai = float64(0)
am:
	G = ai
	goto o
z:
	D = i
	goto A
an:
	G = float64(0)
	goto o
p:
	aD = *(*float64)(unsafe.Add(a, uint32(b)+192))
	f = aD
	goto F
D:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(e)
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn8877(m, b+192, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
E:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ag
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	Fn8876(m, b+192, b+80, b+64)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto p
	}
a:
	return
m:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ao
	}
	ab = 2147483647
ap:
	if base.F64_ne(f, f) != 0 {
		goto aq
	}
	ac = ab
ar:
	E = ac
	goto G
ao:
	ab = -2147483648
	goto ap
aq:
	ac = 0
	goto ar
q:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+192))
	g = aE
	goto K
H:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(e)
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	Fn8877(m, b+192, b+48, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto q
I:
	Fn10017(m, 42, 51968)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ah
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	Fn8876(m, b+192, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto q
n:
	if base.F64_lt(g, float64(0)) != 0 {
		goto as
	}
	ad = 2147483647
at:
	if base.F64_ne(g, g) != 0 {
		goto au
	}
	ae = ad
av:
	F = ae
	goto L
as:
	ad = -2147483648
	goto at
au:
	ae = 0
	goto av
M:
	if F < E {
		goto an
	}
	af = e + 1
	if D == af {
		goto l
	}
	e = af
	goto C
al:
	ai = float64(1)
	goto am
}
func Fn8928(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, H, aq, ar, as, at, au, av, i, I, u, J, l, v, aw, ax int32
	var ay, az, aA, aB, j, K, w, L, n, N, aC, c, aD, O, aE, aF int32
	var aG, aH, aI, aJ, P, Q, R, S, x, o, y, z, aK, aL, d, T int32
	var A, U, V, W, aM, X, Y, k, B, Z, aa, p, C, ab, ac, aN int32
	var aO, e, ad, D, ae, q, af, aP, r, aQ, aR, ag, s, aS, aT, aU int32
	var aV, aW, aX, aY, ah, ai, aj, f, ak, aZ, t, E, al, a0, a1, g int32
	var am, F, an, G, ao, h int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ap, be, bf, bg float64
	var bh, bi float64
	_, _, _, _, _, _, _, _ = aq, at, aw, az, aE, aH, aT, aW
	b = *(*int32)(unsafe.Add(a, _consts[83]))
	if l0 != 120 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	if H <= b {
		u = -1
		goto f
	}
	a2 = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(a2, float64(0)) != 0 {
		goto o
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, _consts[86]))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(a3)+b<<1)+4)))
	i = as
p:
	I = i + -48
	if uint32(I) < 10 {
		l = I
		goto g
	}
	if 5 < uint32(i+-97) {
		u = i
		goto f
	}
	l = i + -87
g:
	v = b + 1
	if H <= v {
		w = -1
		goto h
	}
	a5 = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto q
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, _consts[86]))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(a6)+v<<1)+4)))
	j = ay
r:
	K = j + -48
	if uint32(K) < 10 {
		n = K
		goto i
	}
	if 5 < uint32(j+-97) {
		w = j
		goto h
	}
	n = j + -87
i:
	N = -1
	if l < 0 {
		h = N
		goto b
	}
	if n < 0 {
		h = N
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = b + 2
	return n + l<<4
b:
	return h
n:
	aC = 0
	c = *(*int32)(unsafe.Add(a, _consts[84]))
	aD = *(*int32)(unsafe.Add(a, _consts[87]))
	O = aD & 144
	if O == aC {
		goto d
	}
	if c <= b {
		goto d
	}
	a8 = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(a8, float64(0)) != 0 {
		goto s
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, _consts[86]))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(a9)+b<<1)+4)))
	P = aG
t:
	if P != 123 {
		goto d
	}
	if c <= b+1 {
		goto c
	}
	Q = 0
	bb = *(*float64)(unsafe.Add(a, _consts[86]))
	R = base.I32_trunc_sat_f64_u(bb)
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, _consts[85]))
	x = R + b<<1 + S + 6
	o = Q
	y = -2 - b
	z = Q
u:
	if base.F64_eq(bc, float64(0)) != 0 {
		goto v
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	d = aK
w:
	if d == 125 {
		goto x
	}
	T = d + -48
	if uint32(T) < 10 {
		A = T
		goto j
	}
	if 5 < uint32(d+-97) {
		goto y
	}
	A = d + -87
j:
	U = A + z<<4
	if 1114111 < U {
		goto c
	}
	V = -1
	W = o + 1
	if c+(b^-1) != W {
		x = x + 2
		o = W
		y = y + V
		z = U
		goto u
	}
	h = V
	goto b
f:
	if uint32(u+-65) < 6 {
		goto z
	}
	J = -1
A:
	l = J
	goto g
o:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, _consts[86]))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+base.I32_trunc_sat_f64_u(a4)+b)+4)))
	i = av
	goto p
z:
	J = u + -55
	goto A
h:
	if uint32(w+-65) < 6 {
		goto B
	}
	L = -1
C:
	n = L
	goto i
q:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, _consts[86]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(a7)+v)+4)))
	j = aB
	goto r
B:
	L = w + -55
	goto C
d:
	if c < b {
		goto D
	}
	X = c
E:
	Y = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, _consts[86]))
	B = base.I32_trunc_sat_f64_u(bd)
	Z = k + B
	aa = 4
	ap = *(*float64)(unsafe.Add(a, _consts[85]))
	p = Y
	C = B + b<<1 + k + aa
	ab = Y
F:
	ac = -1
	if X-b == p {
		h = ac
		goto b
	}
	if base.F64_eq(ap, float64(0)) != 0 {
		goto G
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	e = aN
H:
	ad = e + -48
	if uint32(ad) < 10 {
		D = ad
		goto k
	}
	if 5 < uint32(e+-97) {
		goto I
	}
	D = e + -87
k:
	ae = 4
	q = D + ab<<(uint(ae)%32)
	af = p + 1
	if af != ae {
		p = af
		C = C + 2
		ab = q
		goto F
	}
	aP = 0
	r = b + 4
	*(*int32)(unsafe.Add(a, _consts[83])) = r
	if O == aP {
		goto a
	}
	if q&-1024 != 55296 {
		goto a
	}
	if c <= r {
		goto a
	}
	if base.F64_eq(ap, float64(0)) != 0 {
		goto J
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z+r<<1)+4)))
	ag = aQ
K:
	if ag != 92 {
		goto a
	}
	s = b + 5
	if c <= s {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[84]))
	if aS <= s {
		ah = -1
		goto l
	}
	be = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(be, float64(0)) != 0 {
		goto L
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, _consts[86]))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(bf)+s<<1)+4)))
	ai = aV
M:
	if ai != 117 {
		goto a
	}
	aj = 0
	f = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = f + 2
	bh = *(*float64)(unsafe.Add(a, _consts[86]))
	ak = base.I32_trunc_sat_f64_u(bh)
	bi = *(*float64)(unsafe.Add(a, _consts[85]))
	aZ = *(*int32)(unsafe.Add(a, _consts[84]))
	t = aj
	E = ak + f<<1 + k + 8
	al = aj
N:
	if aZ <= f+t+2 {
		goto e
	}
	if base.F64_eq(bi, float64(0)) != 0 {
		goto O
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	g = a0
P:
	am = g + -48
	if uint32(am) < 10 {
		F = am
		goto m
	}
	if 5 < uint32(g+-97) {
		goto Q
	}
	F = g + -87
m:
	an = 4
	G = F + al<<(uint(an)%32)
	ao = t + 1
	if ao != an {
		t = ao
		E = E + 2
		al = G
		goto N
	}
	if uint32(G+-57344) < 4294966272 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = f + 6
	return q<<10 + G + -56613888
s:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, _consts[86]))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(ba)+b)+4)))
	P = aJ
	goto t
c:
	return -1
x:
	if o == 0 {
		goto c
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aM - y
	return z
v:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(R+b+S+5+o))))
	d = aL
	goto w
y:
	if uint32(d+-71) < 4294967290 {
		goto c
	}
	A = d + -55
	goto j
D:
	X = b
	goto E
G:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B+b+k+aa+p))))
	e = aO
	goto H
I:
	if uint32(e+-71) < 4294967290 {
		h = ac
		goto b
	}
	D = e + -55
	goto k
a:
	h = q
	goto b
J:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+r)+4)))
	ag = aR
	goto K
l:
	ai = ah
	goto M
L:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*float64)(unsafe.Add(a, _consts[86]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(bg)+s)+4)))
	ah = aY
	goto l
e:
	*(*int32)(unsafe.Add(a, _consts[83])) = f
	goto a
O:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ak+k+6+t))))
	g = a1
	goto P
Q:
	if uint32(g+-71) < 4294967290 {
		goto e
	}
	F = g + -55
	goto m
}
func Fn9051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, ae, w, f, G, af, ag, ah, ai, h, H, I, aj, ak, al int64
	var am, an, J, ao, ap, aq, ar, as, at, au, av, aw, K, ax, ay int64
	var az, b, aA, g, aB, k, c, aC, o, p, L, N, O, l, x, P int32
	var Q, y, q, aD, aE, n, R, d, z, aF, aG, aH, aI, S, T, aJ int32
	var r, s, A, U, V, W, X, B, aK, aL, aM, aN, aO, Y, aP, aQ int32
	var aR, i, C, Z, aS, j, t, e, aa, ab, u, D, ac, ad, v float64
	E = 0
	az = m.G0
	b = az - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA != 0 {
		goto q
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l3))) = F
q:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_wrap_i64(ae)
	if uint32(g+-92) <= 4294967283 {
		goto r
	}
	aB = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = k + base.I32_trunc_sat_f64_u(aR)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(k+(aC-o)+-4)))
	if p < aB {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < L {
		q = L
		goto f
	}
	if 83 <= uint32(g) {
		goto s
	}
	l = 1
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < x {
		goto t
	}
	if p < o {
		goto e
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(l)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	y = base.I32_trunc_sat_f64_s(i)
u:
	if -1 < y {
		q = y
		goto f
	}
e:
	Fn10017(m, 42, 52488)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 256
	return
j:
	v = float64(1)
	goto c
r:
	Fn10017(m, 42, 52456)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD != 6 {
		goto v
	}
	if q != 0 {
		goto w
	}
	goto j
s:
	if !(85 <= uint32(g)) {
		l = 2
		goto g
	}
	if !(87 <= uint32(g)) {
		l = 4
		goto g
	}
	if g == 90 {
		goto x
	}
	N = 8
y:
	if g == 89 {
		goto z
	}
	O = N
A:
	l = O
	goto g
x:
	N = 4
	goto y
z:
	O = 2
	goto A
t:
	if p < x*l+o {
		goto e
	}
	q = x
	goto f
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto B
	}
	P = 2147483647
C:
	if base.F64_ne(i, i) != 0 {
		goto D
	}
	Q = P
E:
	y = Q
	goto u
B:
	P = -2147483648
	goto C
D:
	Q = 0
	goto E
w:
	n = g & 255
	R = 0
	d = R
	z = R
F:
	if 80 < n {
		goto G
	}
	if n == 67 {
		goto k
	}
	if base.B2i32(n == 72) == 0 {
		goto l
	}
	C = float64(0)
	w = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aF) <= uint32(d) {
		j = C
		h = w
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aG) <= uint32(d) {
		j = C
		h = w
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+(z+aH))))
	if f == 0 {
		j = C
		h = w
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto H
	}
	j = base.F64_reinterpret_i64(f)
	h = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = j
	u = base.F64_convert_i32_u(d)
h:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = u
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	Fn9933(m, b+176, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(K+-1) {
		goto I
	}
	D = float64(0)
	ac = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_gt(ac, D)|base.F64_lt(ac, D) != 1 {
		v = D
		goto c
	}
m:
	Y = d + 1
	if q == Y {
		goto j
	}
	d = Y
	z = z + 8
	goto F
v:
	Fn10017(m, 42, 55136)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	ab = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ab
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn9290(m, b+224, b+112, b+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	u = ab
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T != -1 {
		B = T
		goto n
	}
	t = float64(0)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(k+(aJ-r)+-4)))
	if s < 0 {
		e = t
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < A {
		goto K
	}
	if s < r {
		e = t
		goto d
	}
	U = s - r
	if 0 <= U {
		V = U
		goto o
	}
	e = t
d:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto p
	}
	B = base.I32_trunc_sat_f64_s(e)
n:
	if uint32(d) < uint32(B) {
		goto L
	}
	aa = float64(0)
	H = 0
M:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	u = base.F64_convert_i32_u(d)
	goto h
H:
	if f&4398046511104 == 0 {
		goto N
	}
	S = b + 224
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	j = aS
	h = ai
	goto b
k:
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	Z = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Z
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn9060(m, b+240, b+144, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	u = Z
	goto h
G:
	if n == 81 {
		goto J
	}
	if base.B2i32(n == 195) == 0 {
		goto l
	}
	goto k
N:
	j = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	h = int64(uint64(f)>>43) & 255
	goto b
o:
	e = base.F64_convert_i32_u(V)
	goto d
K:
	if s < A+r {
		e = t
		goto d
	}
	V = A
	goto o
p:
	if base.F64_lt(e, float64(0)) != 0 {
		goto O
	}
	W = 2147483647
P:
	if base.F64_ne(e, e) != 0 {
		goto Q
	}
	X = W
R:
	B = X
	goto n
O:
	W = -2147483648
	goto P
Q:
	X = 0
	goto R
L:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k+(d+aK)+4))))
	aa = base.F64_convert_i32_u(aL)
	H = 1
	goto M
I:
	ad = float64(0)
	if K == 0 {
		v = ad
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	aO = Fn10003(m, b)
	a = m.M
	if aO == 0 {
		v = ad
		goto c
	}
	goto m
	goto m
}
func Fn9068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, v, A, ag, B, ah, r, h, C, j, s, k, ai, D, E int32
	var F, G, w, x, H, I, t, aj, ak, al, am, an, y, J, ao, ap int32
	var aq, K, ar, as, z, L, at int32
	var l, au, g, av, u, N, aw, e, O, P, ax, ay, f, Q, R, az float64
	var aA, c float64
	var i, S, T, aB, aC, n, aD, aE, U, V, aF, aG, aH, aI, o, W int64
	var aJ, aK, p, X, Y, aL, aM, aN, aO, aP, aQ, Z, aa, ab, ac, aR int64
	var aS, q, ad, ae, aT, aU, aV, aW, aX, aY, d int64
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
	S = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	Fn9293(m, b+224, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+224))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	g = au
	n = aC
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
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	u = base.F64_convert_i64_u(base.I64_extend_i32_u(s)<<32 | aD)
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
	aF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
p:
	aw = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aw
	goto f
j:
	if !(3 <= uint32(h)) {
		u = base.F64_convert_i32_u(s)
		goto g
	}
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(j+-4))))
	U = base.I64_extend_i32_u(s)<<32 | aE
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
	av = Fn8645(m, base.F64_convert_i64_u(V|base.I64_extend_i32_u(t)), h<<5-k+-64)
	a = m.M
	u = av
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
	aH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	Fn9062(m, b+240, b+160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto p
m:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	K = Fn10049(m, aq, 35)
	a = m.M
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
w:
	c = f
	d = 35
	goto a
h:
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ax) == 87816 {
		c = e
		d = o
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = e
	X = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn9303(m, b+256, b+48, b+32, 132808088)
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
	ay = *(*float64)(unsafe.Add(a, uint32(b)+256))
	J = 0
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ay) != J) == J {
		c = e
		d = p
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	Fn9306(m, b+224, b+16, b)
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
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	am = Fn10003(m, b+64)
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
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(az) == 87816 {
		goto w
	}
	q = 35
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = f
	ad = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn9303(m, b+256, b+128, b+112, 132808088)
	a = m.M
	as = m.ExcPending
	if as != 0 {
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
	aA = *(*float64)(unsafe.Add(a, uint32(b)+256))
	L = 0
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aA) != L) == L {
		c = f
		d = q
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn9306(m, b+224, b+96, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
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
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	ar = Fn10003(m, b+144)
	a = m.M
	if ar == 0 {
		c = f
		d = ac
		goto a
	}
	goto e
	goto e
}
func Fn9193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, az, U, aA, aB, aC, aD, aE, aF, F, f, aG, aH, aI, aJ, aK int64
	var h, V, aL, W, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var X, aY, aZ, a0, G, a1, a2, a3, a4, a5, a6 int64
	var a7, b, l, H, s, I, Y, Z, a8, aa, t, a9, u, v, ab, n int32
	var ac, ad, o, J, ba, K, L, bb, ae, af, ag, ah, w, N, i, bc int32
	var bd, be, ai, j, bf, bg, bh, aj, bi, bj, bk, bl, bm, bn, bo, ak int32
	var al, bp, am, x, an, ao, ap, aq, bq, ar, y, br, z, A, as, p int32
	var at, au, q, O, bs, P, Q, bt, av, aw, bu, bv, bw int32
	var bx, c, g, by, B, bz, C, d, R, bA, k, bB, bC, ax, r, ay float64
	var bD, D, bE, E, e, S float64
	T = 0
	a7 = m.G0
	b = a7 - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < l {
		goto A
	}
	if l == 67 {
		goto j
	}
	if l != 72 {
		goto k
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = base.I32_trunc_sat_f64_u(bx)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	w = base.I32_trunc_sat_f64_s(c)
B:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	i = N + H
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bc) <= uint32(w) {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bd) <= uint32(w) {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int64)(unsafe.Add(a, uint32(N+be+w<<3)))
	if aF == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(H)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	j = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(j) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto n
	}
	R = float64(0)
	F = 0
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bf) <= uint32(j) {
		k = R
		h = F
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bg) <= uint32(j) {
		k = R
		h = F
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(N+bh+j<<3)))
	if f == 0 {
		k = R
		h = F
		goto a
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	k = base.F64_reinterpret_i64(f)
	h = 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
f:
	m.G0 = b + 224
	return
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto f
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn9290(m, b+192, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto g
E:
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto o
	}
	x = base.I32_trunc_sat_f64_u(r)
F:
	ay = float64(0)
	X = 0
	if base.F64_ne(r, base.F64_convert_i32_u(x)) != 0 {
		G = X
		S = ay
		goto p
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = an + base.I32_trunc_sat_f64_u(bD)
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != -1 {
		aw = ap
		goto G
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	aq = b + 112
	D = float64(0)
	bq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(aq)))
	y = ar + base.I32_trunc_sat_f64_u(bE)
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(ar+(br-z)+-4)))
	if A < bq {
		e = D
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < as {
		Q = as
		goto q
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	p = base.I32_wrap_i64(a0)
	if 83 <= p {
		goto H
	}
	q = 1
h:
	O = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < O {
		goto I
	}
	if A < z {
		e = D
		goto c
	}
	E = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(q)))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto r
	}
	P = base.I32_trunc_sat_f64_s(E)
J:
	if P < 0 {
		e = D
		goto c
	}
	Q = P
q:
	e = base.F64_convert_i32_u(Q)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto s
	}
	av = base.I32_trunc_sat_f64_s(e)
K:
	aw = av
G:
	if uint32(aw) <= uint32(x) {
		G = X
		S = ay
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(an+bu+x)+4)))
	G = 1
	S = base.F64_convert_i32_u(bv)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = S
	goto g
t:
	if (base.F64_lt(g, float64(0))|base.F64_ge(g, base.F64_convert_i32_s(af))^-1)&base.F64_eq(base.F64_trunc(ax), g) != 0 {
		goto L
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	Fn9290(m, b+208, b+144, b+128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
u:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	goto g
v:
	bC = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ax = bC
	goto t
M:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	Fn9062(m, b+208, b+160)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	goto v
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto N
	}
	ag = 2147483647
O:
	if base.F64_ne(c, c) != 0 {
		goto P
	}
	ah = ag
Q:
	w = ah
	goto B
j:
	az = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = base.I32_trunc_sat_f64_u(by)
	Y = *(*int32)(unsafe.Add(a, uint32(s+I)))
	if Y != -1 {
		af = Y
		goto R
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Z = b + 176
	B = float64(0)
	a8 = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(Z)))
	t = aa + base.I32_trunc_sat_f64_u(bz)
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	v = *(*int32)(unsafe.Add(a, uint32(aa+(a9-u)+-4)))
	if v < a8 {
		d = B
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if -1 < ab {
		L = ab
		goto w
	}
	aC = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	n = base.I32_wrap_i64(aC)
	if 83 <= n {
		goto S
	}
	o = 1
i:
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if -1 < J {
		goto T
	}
	if v < u {
		d = B
		goto d
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(v-u), base.F64_convert_i32_u(o)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto x
	}
	K = base.I32_trunc_sat_f64_s(C)
U:
	if K < 0 {
		d = B
		goto d
	}
	L = K
w:
	d = base.F64_convert_i32_u(L)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto y
	}
	ae = base.I32_trunc_sat_f64_s(d)
V:
	af = ae
R:
	if U == 1 {
		ax = g
		goto t
	}
	if base.I32_wrap_i64(U) != 1 {
		goto M
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	goto v
A:
	if l == 81 {
		goto E
	}
	if l != 195 {
		goto k
	}
	goto j
S:
	if !(85 <= uint32(n)) {
		o = 2
		goto i
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto i
	}
	if n == 90 {
		goto W
	}
	ac = 8
X:
	if n == 89 {
		goto Y
	}
	ad = ac
Z:
	o = ad
	goto i
W:
	ac = 4
	goto X
Y:
	ad = 2
	goto Z
x:
	ba = Fn10005(m, C)
	a = m.M
	K = ba
	goto U
T:
	if J*o+u <= v {
		L = J
		goto w
	}
	d = B
	goto d
y:
	bb = Fn10005(m, d)
	a = m.M
	ae = bb
	goto V
N:
	ag = -2147483648
	goto O
P:
	ah = 0
	goto Q
e:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(H)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	aL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	Fn9319(m, b+208, b+64)
	a = m.M
	bB = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_eq(bB, float64(0)) != 0 {
		goto aa
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ab
	}
	ai = 0
ac:
	j = ai
	goto C
ab:
	ai = -1
	goto ac
z:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+208))
	k = bA
	h = aK
	goto a
n:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn9290(m, b+208, b+96, b+80)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	goto z
D:
	if f&4398046511104 != 0 {
		aj = b + 208
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto z
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	h = int64(uint64(f)>>43) & 255
	goto a
b:
	return
aa:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn9290(m, l0, b+48, b+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto f
L:
	if az == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(base.F64_add(g, base.F64_convert_i32_u(I))))+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(bm<<3 + 704)
		goto u
	}
	bn = 1
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	ak = Fn10049(m, bo, 67)
	a = m.M
	al = s + ak
	*(*int32)(unsafe.Add(a, uint32(al))) = bn
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(g, g), base.F64_convert_i32_u(I))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(al)+4)) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ak)
	goto u
o:
	if base.F64_gt(r, float64(0)) != 0 {
		goto ad
	}
	am = 0
ae:
	x = am
	goto F
ad:
	am = -1
	goto ae
H:
	if !(85 <= uint32(p)) {
		q = 2
		goto h
	}
	if !(87 <= uint32(p)) {
		q = 4
		goto h
	}
	if p == 90 {
		goto af
	}
	at = 8
ag:
	if p == 89 {
		goto ah
	}
	au = at
ai:
	q = au
	goto h
af:
	at = 4
	goto ag
ah:
	au = 2
	goto ai
r:
	bs = Fn10005(m, E)
	a = m.M
	P = bs
	goto J
I:
	if O*q+z <= A {
		Q = O
		goto q
	}
	e = D
	goto c
s:
	bt = Fn10005(m, e)
	a = m.M
	av = bt
	goto K
}
func Fn9581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, b, e, x, i, ac, aW, y, z, ad, ae, r, H, af, ag, I int32
	var ah, ai, aj, f, ak, aX, al, am, an, s, A, B, J, K, L, ao int32
	var ap, aY, aq, aZ, N, ar, as, a0, at, c, h, au, a1, av, aw, j int32
	var t, u, a2, ax, a3, ay, O, a4, az, aA, k, C, P, Q, R, aB int32
	var aC, a5, a6, S, T, aD, a7, aE, aF, aG, a8, aH, aI, aJ, l, D int32
	var U, V, W, aK, aL, a9, ba, X, v, g, bb, aM, aN, n, E, Y int32
	var Z, aa, aO, aP, bc, bd, ab, w int32
	var aQ, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, F, bw, bx, by, bz int64
	var bA, G, o, d, aR, p, bB, bC, aS, q, aT, aU, bD float64
	aV = m.G0
	b = aV - 240
	m.G0 = b
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = x + base.I32_trunc_sat_f64_u(bA)
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if ac != -1 {
		f = ac
		goto f
	}
	G = float64(0)
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = *(*int32)(unsafe.Add(a, uint32(x+(aW-y)+-4)))
	if z < 0 {
		d = G
		goto b
	}
	if 83 <= e {
		goto q
	}
	r = 1
e:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < H {
		goto r
	}
	if z < y {
		d = G
		goto b
	}
	o = base.F64_floor(base.F64_div(base.F64_convert_i32_s(z-y), base.F64_convert_i32_u(r)))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto g
	}
	I = base.I32_trunc_sat_f64_s(o)
s:
	if I < 0 {
		d = G
		goto b
	}
	ah = I
t:
	d = base.F64_convert_i32_u(ah)
b:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	f = base.I32_trunc_sat_f64_s(d)
f:
	if f == 0 {
		goto u
	}
	ak = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l4)))
	if ak < f {
		goto v
	}
	v = ak
	g = base.I32_trunc_sat_f64_u(aR)
c:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	Fn9565(m, b+192, b+64, e, v, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	Fn10120(m, b+224, g, b+48)
	a = m.M
	bD = *(*float64)(unsafe.Add(a, uint32(b)+224))
	aM = base.I32_trunc_sat_f64_s(bD)
	aN = 0
	if aN < aM {
		goto w
	}
	n = aN
x:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = E + g
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) <= uint32(n) {
		ab = E
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(aa) <= uint32(n) {
		ab = E
		goto i
	}
	if uint32(Z) < uint32(aa) {
		goto y
	}
	aO = aa
z:
	aP = (aO - n) << 3
	if aP == 0 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryFill(m, E+bc+n<<3, int32(0), aP)
A:
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = bd
i:
	*(*int32)(unsafe.Add(a, uint32(ab+g))) = n
	w = g
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	m.G0 = b + 240
	return
q:
	if !(85 <= uint32(e)) {
		r = 2
		goto e
	}
	if !(87 <= uint32(e)) {
		r = 4
		goto e
	}
	if e == 90 {
		goto B
	}
	ad = 8
C:
	if e == 89 {
		goto D
	}
	ae = ad
E:
	r = ae
	goto e
B:
	ad = 4
	goto C
D:
	ae = 2
	goto E
g:
	if base.F64_lt(o, float64(0)) != 0 {
		goto F
	}
	af = 2147483647
G:
	if base.F64_ne(o, o) != 0 {
		goto H
	}
	ag = af
I:
	I = ag
	goto s
r:
	if H*r+y <= z {
		ah = H
		goto t
	}
	d = G
	goto b
F:
	af = -2147483648
	goto G
H:
	ag = 0
	goto I
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto J
	}
	ai = 2147483647
K:
	if base.F64_ne(d, d) != 0 {
		goto L
	}
	aj = ai
M:
	f = aj
	goto f
J:
	ai = -2147483648
	goto K
L:
	aj = 0
	goto M
v:
	bC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = x + base.I32_trunc_sat_f64_u(bC)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+6)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+4)))
	at = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = base.I32_trunc_sat_f64_u(aR)
	h = at
N:
	au = h
O:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	Fn8839(m, b+224, b+176, b+160, 2, au)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto j
	}
	j = base.I32_trunc_sat_f64_s(q)
P:
	if j == -1 {
		v = h
		g = c
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[89]))
	if f <= t {
		v = h
		g = c
		goto c
	}
	if j != h {
		goto Q
	}
	u = t + 1
	if base.B2i32(a0&144 == at)|base.B2i32(e != 67)|base.B2i32(f <= u) != 0 {
		O = u
		goto R
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(i+u<<1)+4)))
	if uint32((a2+8192)&65535) < 64512 {
		goto S
	}
	ax = t + 2
T:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(i+t<<1)+4)))
	if a3&64512 != 55296 {
		goto U
	}
	ay = ax
V:
	O = ay
R:
	if f <= O {
		v = h
		g = c
		goto c
	}
	au = O
	goto O
u:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	Fn8839(m, b+224, b+32, b+16, 2, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto k
	}
	an = base.I32_trunc_sat_f64_s(p)
W:
	bB = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = base.I32_trunc_sat_f64_u(bB)
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	J = B + s
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(K) <= uint32(A) {
		N = B
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(L) <= uint32(A) {
		N = B
		goto l
	}
	if uint32(K) < uint32(L) {
		goto X
	}
	ao = L
Y:
	ap = (ao - A) << 3
	if ap == 0 {
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aq = 0
	base.MemoryFill(m, B+aY+aq, aq, ap)
Z:
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aZ
l:
	*(*int32)(unsafe.Add(a, uint32(N+s))) = A
	if an != -1 {
		w = s
		goto d
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn10120(m, b+224, s, b)
	a = m.M
	w = s
	goto d
a:
	return
k:
	if base.F64_lt(p, float64(0)) != 0 {
		goto aa
	}
	al = 2147483647
ab:
	if base.F64_ne(p, p) != 0 {
		goto ac
	}
	am = al
ad:
	an = am
	goto W
aa:
	al = -2147483648
	goto ab
ac:
	am = 0
	goto ad
X:
	ao = K
	goto Y
ae:
	v = j
	g = c
	goto c
Q:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	Fn9565(m, b+192, b+144, e, h, t)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	Fn10120(m, b+224, c, b+128)
	a = m.M
	aT = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_le(aS, base.F64_trunc(aT)) != 0 {
		goto af
	}
	if as == 0 {
		goto m
	}
	T = x
	aD = as
ag:
	a7 = *(*int32)(unsafe.Add(a, _consts[90]))
	aE = T + a7
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == -1 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if aG == -1 {
		goto n
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	Fn9565(m, b+192, b+96, e, aF, aG)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	Fn10120(m, b+224, c, b+80)
	a = m.M
ah:
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_le(aS, base.F64_trunc(aU)) != 0 {
		goto ai
	}
	aH = aD + -1
	if aH == 0 {
		goto m
	}
	T = T + 8
	aD = aH
	goto ag
j:
	if base.F64_lt(q, float64(0)) != 0 {
		goto aj
	}
	av = 2147483647
ak:
	if base.F64_ne(q, q) != 0 {
		goto al
	}
	aw = av
am:
	j = aw
	goto P
aj:
	av = -2147483648
	goto ak
al:
	aw = 0
	goto am
S:
	ax = u
	goto T
U:
	ay = u
	goto V
m:
	if j < f {
		h = j
		goto N
	}
	goto ae
af:
	az = base.I32_trunc_sat_f64_s(aT)
	aA = 0
	if aA < az {
		goto an
	}
	k = aA
ao:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	P = C + c
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(Q) <= uint32(k) {
		S = C
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(R) <= uint32(k) {
		S = C
		goto o
	}
	if uint32(Q) < uint32(R) {
		goto ap
	}
	aB = R
aq:
	aC = (aB - k) << 3
	if aC == 0 {
		goto ar
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	base.MemoryFill(m, C+a5+k<<3, int32(0), aC)
ar:
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = a6
o:
	*(*int32)(unsafe.Add(a, uint32(S+c))) = k
	w = c
	goto d
an:
	k = az
	goto ao
ap:
	aB = Q
	goto aq
ai:
	aI = base.I32_trunc_sat_f64_s(aU)
	aJ = 0
	if aJ < aI {
		goto as
	}
	l = aJ
at:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	U = D + c
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(V) <= uint32(l) {
		X = D
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(W) <= uint32(l) {
		X = D
		goto p
	}
	if uint32(V) < uint32(W) {
		goto au
	}
	aK = W
av:
	aL = (aK - l) << 3
	if aL == 0 {
		goto aw
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	base.MemoryFill(m, D+a9+l<<3, int32(0), aL)
aw:
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	X = ba
p:
	*(*int32)(unsafe.Add(a, uint32(X+c))) = l
	w = c
	goto d
n:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn10120(m, b+224, c, b+112)
	a = m.M
	goto ah
as:
	l = aI
	goto at
au:
	aK = V
	goto av
w:
	n = aM
	goto x
y:
	aO = Z
	goto z
}
func Fn9922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, f, r, s, t, u, v, g, h, w, x, y, z int32
	var A, B, C, i, j, D, E, F, d, G, H, I, e, J, K, L int32
	var c, N, O, k, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0 int64
	var l, n, a1, a2 float64
	_, _ = H, K
	o = m.G0
	b = o - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 31 {
		goto g
	}
	if f != 12 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = O
	Fn8778(m, b+496, b+432)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(k+-1) {
		goto i
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto c
	}
d:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	Fn8757(m, b+544, b+208, b+192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
e:
	m.G0 = b + 2608
	return
a:
	return
k:
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(e))) = 33554836
	J = *(*int32)(unsafe.Add(a, _consts[80]))
	K = Fn9991(m, J, 33554854, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	G = *(*int32)(unsafe.Add(a, _consts[80]))
	H = Fn9991(m, G, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	Fn10157(m, b+512, b+176, 3120, 6361592)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if A == 6 {
		goto m
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn9923(m, b+480, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto e
g:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	Fn8808(m, l0, b+464, b+448)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	Fn10157(m, b+528, b+400, 3120, 6355760)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if t == 6 {
		goto n
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	Fn9923(m, b+480, b+384, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
o:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	goto j
i:
	if k == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	r = Fn10003(m, b+416)
	a = m.M
	if r == 0 {
		goto d
	}
	goto c
n:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	g = base.I32_trunc_sat_f64_u(a1)
	h = *(*int32)(unsafe.Add(a, uint32(v+g)))
	if 10033 <= uint32(h) {
		goto l
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	w = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[91])))
	m.T0[w].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+480, base.I64_extend_i32_u(g)|17179869184, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto o
m:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	i = base.I32_trunc_sat_f64_u(a2)
	j = *(*int32)(unsafe.Add(a, uint32(C+i)))
	if 10033 <= uint32(j) {
		goto k
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	D = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[91])))
	m.T0[D].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+480, base.I64_extend_i32_u(i)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
	goto f
}
