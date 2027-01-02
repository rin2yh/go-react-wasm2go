package p279

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p278"
	"unsafe"
)

func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, e, f, A, B, g, C, D, h, c, E, F, i int32
	var G, H, j, d, I, J, k, K, L, N, O, P, Q, R int32
	var l, n, S, T, U, V, W, X, Y, Z, aa, ab, o, ac, ad, ae int64
	var af, ag, p, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, q, as int64
	var r, s, t, u, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var v int64
	var aF, w, aG, aH, aI, aJ float64
	x = m.G0
	b = x - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	aF = *(*float64)(unsafe.Add(a, uint32(f)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aF
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	Fn10157(m, b+512, b+336, 487464, 6144864)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	B = Fn10129(m, b+320, 623968, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	if B != 0 {
		goto c
	}
	w = float64(1)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = w
	g = Fn10106(m, 0, 2)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Fn10157(m, b+464, b+304, 622144, 6144936)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	Fn10157(m, b+448, b+288, 128032, 6145008)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	h = 3
	Fn9120(m, b+448, h)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+448))
	c = e + base.I32_trunc_sat_f64_u(aH)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ab)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	F = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if i != 0 {
		goto e
	}
	G = Fn10115(m, 897552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(G)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	Fn9394(m, b+400, b+272, 2615712, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn10112(m, g, 0, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	j = 3
	Fn9120(m, b+432, j)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+432))
	d = e + base.I32_trunc_sat_f64_u(aI)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(I)
	J = 18439
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695956644029267968
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if k != 0 {
		goto g
	}
	K = Fn10115(m, 897592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(K)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn9394(m, b+400, b+224, 2615784, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn9876(m, b+400, b+192, b+176, b+160, b+144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aJ
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn10157(m, b+400, b+128, 376, 6145080)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn8763(m, b+368, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	u = 4695738597129584640
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn9218(m, b+496, b+96, b+80, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9876(m, b+400, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2592
		return
	}
a:
	return
c:
	w = float64(0)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto h
}
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, W, X, Y, s, c, h, Z, i, n, aa, t, u, v, ab int32
	var ac, ad, w, e, ae, j, o, af, x, y, z, A, ag, B, f, ah int32
	var k, p, ai, C, D, E, aj, ak, F, g, al, l, q, am, G, H int32
	var I, J, an, ao, ap int32
	var K, L, aq, ar, r, as, at, au, av, aw, N, O, d, P, Q, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, R, aH, aI, aJ, aK, aL, aM int64
	var S, T, aN, U, aO, aP, aQ, aR float64
	V = m.G0
	b = V - 2336
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto k
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 261288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(r) == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 0
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto m
	}
	h = s
n:
	if h == 0 {
		i = s
		goto o
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Z
o:
	if i == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[6])))
	if int32(uint32(n)>>16) != i {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	t = c + aa
	u = n & 65535
	v = u << 3
	*(*int64)(unsafe.Add(a, uint32(t+v+n&65528)+8)) = 0
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))) = uint8(ab)
p:
	N = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	Fn9121(m, b+240, b+128, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = r
	w = 0
	if r == 7 {
		goto q
	}
	e = w
r:
	if e == 0 {
		j = w
		goto s
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	j = ae
s:
	if j == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[7])))
	if int32(uint32(o)>>16) != j {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	af = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	x = c + af
	y = o & 65535
	z = 3
	A = y << (uint(z) % 32)
	aO = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(x+A+o&65528)+8)) = aO
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < uint32(z) {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 0
	B = 0
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto t
	}
	f = B
u:
	if f == 0 {
		k = B
		goto v
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	k = ah
v:
	if k == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[8])))
	if int32(uint32(p)>>16) != k {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	C = c + ai
	D = p & 65535
	E = D << 3
	*(*int64)(unsafe.Add(a, uint32(C+E+p&65528)+8)) = 0
	aj = 195
	*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))) = uint8(aj)
	Fn10056(m, f)
	a = m.M
w:
	F = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aG == 7 {
		goto x
	}
	g = F
y:
	if g == 0 {
		l = F
		goto z
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	l = al
z:
	if l == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[9])))
	if int32(uint32(q)>>16) != l {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + am
	H = q & 65535
	I = 3
	J = H << (uint(I) % 32)
	aR = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(G+J+q&65528)+8)) = aR
	*(*uint8)(unsafe.Add(a, uint32(G+H+J&524224))) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < uint32(I) {
		goto b
	}
	Fn10056(m, g)
	a = m.M
b:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	m.G0 = b + 2336
	return
k:
	if L == 0 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Y = Fn10003(m, b+176)
	a = m.M
	if Y == 0 {
		goto e
	}
	goto d
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = base.I32_trunc_sat_f64_u(aN)
	goto n
f:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn9166(m, b+2320, b+160, 46304, b+144, 2981184, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
q:
	e = base.I32_trunc_sat_f64_u(U)
	goto r
g:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn9166(m, b+2320, b+80, 261248, b+64, 2981256, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto h
t:
	f = base.I32_trunc_sat_f64_u(aP)
	goto u
i:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn9166(m, b+2320, b+48, 261264, b+32, 2981328, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
x:
	g = base.I32_trunc_sat_f64_u(aQ)
	goto y
j:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn9166(m, b+2320, b+16, 46304, b, 2981400, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, u, c, e, Q, f, o, R, v, w, x, S, g int32
	var T, y, h, U, i, p, V, z, A, B, W, X, C, Y, Z, aa int32
	var j, k, ab, D, ac, ad, ae, af int32
	var d, ag, ah, ai, aj, ak, al, am, an, E, ao, l, ap, aq, ar, as int64
	var F, G, at, q, H, au, av, I, aw, ax, ay, J, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, r, aR, aS, aT, s, t, K, L, aU, aV, n, aW float64
	N = m.G0
	b = N - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ai == 7 {
		goto h
	}
	e = u
i:
	if e == 0 {
		f = u
		goto j
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = Q
j:
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[10])))
	if int32(uint32(o)>>16) != f {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + R
	w = o & 65535
	x = w << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aj
	aP = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aP
k:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	g = c + l1
	aQ = *(*float64)(unsafe.Add(a, uint32(g)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aQ
	E = int64(*(*uint8)(unsafe.Add(a, uint32(g)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	Fn10157(m, b+320, b+208, 237816, 3070824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if l == 0 {
		goto l
	}
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	if l != 7 {
		q = l
		s = r
		goto e
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		q = l
		s = r
		goto e
	}
l:
	y = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ap == 7 {
		goto m
	}
	h = y
n:
	if h == 0 {
		i = y
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
o:
	if i == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[11])))
	if int32(uint32(p)>>16) != i {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + V
	A = p & 65535
	B = A << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aq
	aS = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aS
p:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	Fn10157(m, b+2432, b+176, 262944, 3070968)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	q = at
	s = aT
e:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = s
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(H+-1) {
		goto q
	}
	t = float64(0)
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(K, t)|base.F64_lt(K, t) == 1 {
		goto g
	}
	j = 7
	n = t
b:
	Fn9120(m, b+288, 2)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+288))
	k = c + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = n
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ab)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if D != 0 {
		goto r
	}
	ac = Fn10115(m, 266584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(ac)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9394(m, b+2432, b+112, 2213016, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
s:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	Fn9933(m, b+240, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn10015(m, b)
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
h:
	e = base.I32_trunc_sat_f64_u(aO)
	goto i
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	Fn9162(m, b+2432, b+224, 245448, 3070752)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
m:
	h = base.I32_trunc_sat_f64_u(aR)
	goto n
f:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn9162(m, b+2432, b+192, 245536, 3070896)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
g:
	aU = *(*float64)(unsafe.Add(a, uint32(g)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aU
	I = int64(*(*uint8)(unsafe.Add(a, uint32(g)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn9878(m, b+272, b+144, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	j = aa
	n = aV
	goto b
q:
	L = float64(0)
	C = 7
	if H == 0 {
		j = C
		n = L
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Y = Fn10003(m, b+160)
	a = m.M
	if Y == 0 {
		j = C
		n = L
		goto b
	}
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(D)
	goto s
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, n, c, d, H, e, g, I, o, p, q, J, K int32
	var r, L, N, s, O, P, Q, R, t, h, S, T, U, V, W, X int32
	var Y int32
	var f, Z, aa, ab, ac, i, ad, ae, af, j, ag, ah, u, v, w, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, k, au, x, av, aw int64
	var ax, ay, az, aA, aB, aC, y, z, aD, aE, A int64
	var aF, aG, aH, aI, l, aJ, B, C, D float64
	E = m.G0
	b = E - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto k
	}
	d = n
l:
	if d == 0 {
		e = n
		goto m
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = H
m:
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(g)>>16) != e {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + I
	p = g & 65535
	q = p << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	aG = *(*float64)(unsafe.Add(a, uint32(o+q+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aG
n:
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	if i == 0 {
		goto f
	}
	if i != 7 {
		goto o
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto f
	}
o:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	Fn10157(m, b+304, b+208, 262456, 2994576)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if j == 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+304))
	r = base.I32_trunc_sat_f64_u(aI)
	if j != 7 {
		goto p
	}
	if r == 0 {
		goto g
	}
p:
	if base.I32_wrap_i64(j) != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	L = *(*int32)(unsafe.Add(a, uint32(c+r)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(L)
r:
	l = *(*float64)(unsafe.Add(a, uint32(b)+320))
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if u != 1 {
		goto s
	}
	if base.F64_ne(l, float64(0)) != 0 {
		B = l
		goto h
	}
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2384
	return
a:
	return
k:
	d = base.I32_trunc_sat_f64_u(aF)
	goto l
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn9162(m, b+272, b+224, 245536, 2994504)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto n
t:
	Fn10017(m, 42, 96824)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96968)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96968)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn9872(m, b+320, b+192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto r
i:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn9878(m, b+288, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn10157(m, b+272, b+96, 262472, 2994648)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if k != 1 {
		goto u
	}
	if x != 1 {
		goto b
	}
	if base.F64_eq(D, C) != 0 {
		goto c
	}
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(B, float64(-1))
	goto i
s:
	s = base.I32_wrap_i64(u)
	switch s + -1 {
	case 0:
		goto v
	default:
	case 3:
		goto j
	}
w:
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn9067(m, b+272, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+272))
	B = aJ
	goto h
j:
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Fn9070(m, b+272, 1, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	goto i
v:
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto b
	}
	if s != 4 {
		goto w
	}
	goto j
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if U == 0 {
		goto t
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9166(m, b+272, b+16, 262472, b, 2994720, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
u:
	t = base.I32_wrap_i64(x)
	h = base.I32_wrap_i64(k)
	if h&-129 != 67 {
		goto x
	}
	if t&-129 == 67 {
		goto y
	}
x:
	if h != t {
		goto b
	}
	if h != 4 {
		goto z
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	S = Fn10146(m, b+80, b+64)
	a = m.M
	if S == 0 {
		goto c
	}
	goto b
y:
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	T = Fn10130(m, b+48, b+32)
	a = m.M
	if T == 0 {
		goto b
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(D) == base.I32_trunc_sat_f64_u(C) {
		goto c
	}
	goto b
	goto b
}
func Fn963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, F, p, G, H, I, J, f, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, X, Y, Z, r, aa, ab, ac, j, s, ad, ae, af, k int64
	var ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar, u, as, at int64
	var au, av, aw, ax, ay, az, v, w, x, aA, n, y, z, aB, aC, aD int64
	var aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, g, aO, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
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
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aJ
	aK = *(*float64)(unsafe.Add(a, uint32(l5)))
	aL = *(*float64)(unsafe.Add(a, uint32(l6)))
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	o = 3
	Fn9120(m, b+480, o)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aM)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Z)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693946599334739968
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aL
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aK
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 732040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn9394(m, b+368, b+296, 2486544, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aN = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	f = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	Fn8721(m, c+32, c+16)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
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
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aO))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn10157(m, b+416, b+120, 376, 5505216)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aA = Fn9997(m, g)
	a = m.M
	n = aA
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto q
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, g, h, s, t, u, i, v, w, x, j, y, z int32
	var A, B, C, D, E, F, G, H, I int32
	var c, k, J, K, L, N, O, P, Q, R, S, d, T, U, V, W int64
	var X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, ai, aj, l, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, f, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, n, o float64
	p = m.G0
	a = p - 2624
	m.G0 = a
	if 33030144 <= uint32(a+576) {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+576)) < 131073 {
		goto d
	}
	Fn8678(m, a+576)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	h = g + l1
	k = int64(*(*uint8)(unsafe.Add(b, uint32(h)+176)))
	aI = *(*float64)(unsafe.Add(b, uint32(h)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = k
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	Fn9878(m, a+544, a+384, a+368)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = O
	Fn10157(m, a+512, a+352, 348448, 6246456)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = S
	Fn9881(m, a+528, a+336, a+320)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	T = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = T
	if d == 0 {
		goto e
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+512))
	i = base.I32_trunc_sat_f64_u(aJ)
	if d != 7 {
		goto h
	}
	if i == 0 {
		goto e
	}
h:
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[18]))
	x = Fn10113(m, w+4255, v)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(x)
	j = base.I32_wrap_i64(d)
	if j == 81 {
		goto i
	}
	if j != 72 {
		goto j
	}
	y = *(*int32)(unsafe.Add(b, uint32(g+i)+12))
	if y == 0 {
		goto k
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	Fn10157(m, a+464, a+160, 97256, 4366896)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	Fn9870(m, a+480, a+144, a+128, a+112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
l:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ah
f:
	m.G0 = a + 2624
	return
a:
	return
g:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aH
	goto f
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f
	aC = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	Fn9106(m, a+480, a+208, a+192, a+176)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	au = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = av
	Fn10157(m, a+448, a+48, 97256, 6246528)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a))) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aB
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
i:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aj
	Fn8778(m, a+416, a+304)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(l+-1) {
		goto m
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+416))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto c
	}
	goto b
k:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e
	ac = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	Fn8733(m, a+480, a+96, a+80, a+64)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto l
c:
	am = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = an
	Fn10157(m, a+464, a+272, 97256, 4366968)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = at
	Fn9870(m, a+480, a+256, a+240, a+224)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
m:
	if l == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = al
	C = Fn10003(m, a+288)
	b = m.M
	if C == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, o, c, e, L, f, k, N, p, q, r, O, P int32
	var Q, R, s, g, S, h, l, T, t, u, v, U, V, W, X, w int32
	var i, Y, j, n, Z, x, y, z, aa, ab, ac, ad int32
	var d, ae, af, ag, ah, A, B, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, C, D, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, E, F, G, H, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT float64
	I = m.G0
	b = I - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = L
i:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[19])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + N
	q = k & 65535
	r = q << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	aP = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aP
j:
	A = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	Fn9881(m, b+352, b+224, b+208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto k
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	Fn9166(m, b+336, b+192, 124360, b+176, 3150744, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	s = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as == 7 {
		goto l
	}
	g = s
m:
	if g == 0 {
		h = s
		goto n
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = S
n:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[20])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + T
	u = l & 65535
	v = u << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	aR = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aR
o:
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	Fn9870(m, b+288, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if W == 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	Fn9166(m, b+272, b+96, 3152, b+80, 3150888, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	w = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto q
	}
	i = w
r:
	if i == 0 {
		j = w
		goto s
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Y
s:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[21])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + Z
	y = n & 65535
	z = y << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aT = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aT
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = 4681844755884146688
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		m.G0 = b + 2416
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aO)
	goto h
c:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn9162(m, b+272, b+240, 244960, 3150672)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
p:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g = base.I32_trunc_sat_f64_u(aQ)
	goto m
d:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn9162(m, b+272, b+160, 278768, 3150816)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto o
q:
	i = base.I32_trunc_sat_f64_u(aS)
	goto r
e:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	Fn9162(m, b+272, b+64, 245008, 3150960)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, h, R, S, T, i, j, U, k int32
	var l, n, V, o, p, W, X, Y, Z int32
	var c, aa, ab, ac, ad, ae, af, q, ag, ah, r, s, ai, aj, t, u int64
	var ak, al, am, v, an, ao, ap, aq, ar, as, at, au, w, x, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var y, z, aJ, aK, aL, d, A, f, B, e, C, g, D, E, F, G float64
	var H, I float64
	J = m.G0
	b = J - 2464
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	L = m.ExcPending
	if L != 0 {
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
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	Fn1746(m, b+2448, l1, b+272, b+256, b+240, float64(0))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(q+-1) {
		goto i
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto d
	}
e:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Q + l1
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aJ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	aK = *(*float64)(unsafe.Add(a, uint32(l7)))
	u = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	Fn10157(m, b+352, b+176, 442360, 3787944)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	Fn10157(m, b+336, b+160, 442392, 3788016)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if base.I32_wrap_i64(u) == 4 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if v&4294967295 == 4 {
		goto f
	}
	if u == 1 {
		d = aK
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn9067(m, b+2448, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	d = aL
j:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	if v == 1 {
		k = b + 336
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	Fn9067(m, b+2432, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = b + 2432
m:
	e = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
o:
	F = base.F64_convert_i32_s(n & j)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	G = float64(0)
	o = base.F64_gt(F, G)
	if o != 0 {
		goto q
	}
	H = G
r:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = H
	if o != 0 {
		goto g
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto s
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2464
	return
a:
	return
d:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto b
i:
	if q == 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	O = Fn10003(m, b+224)
	a = m.M
	if O == 0 {
		goto e
	}
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
g:
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn10157(m, b+304, b+48, 131160, 3788088)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	Y = Fn10129(m, b+32, 123896, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(Y)
	goto h
u:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	p = Fn10149(m, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	if p == 1 {
		goto v
	}
	I = float64(0)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = I
	if p != 1 {
		goto h
	}
	goto g
f:
	ar = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	Fn9070(m, b+2448, 6, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 0
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = x
	if w != x {
		goto u
	}
	F = E
	goto p
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		i = 0
		goto x
	}
	A = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), A)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto y
	}
	B = f
z:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
x:
	j = i
	goto l
y:
	B = base.F64_add(f, A)
	goto z
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		l = 0
		goto A
	}
	C = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), C)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto B
	}
	D = g
C:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
A:
	n = l
	goto o
B:
	D = base.F64_add(g, C)
	goto C
q:
	H = float64(1)
	goto r
v:
	I = float64(1)
	goto w
s:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto b
}
func Fn1797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, D, j, e, d, E, F, G, H, I, k, h, J, K int32
	var l, n, L, N, O, P, Q int32
	var c, o, f, R, S, T, U, V, W, p, X, Y, q, r, Z, aa int64
	var ab, ac, i, ad, s, ae, af, ag, ah, ai, aj, ak, al, am, g, t int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, u, v, ay, az int64
	var aA, w, x, y, z, A, aB float64
	B = m.G0
	b = B - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+448)) < 131073 {
		goto f
	}
	Fn8678(m, b+448)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = j + e
	aA = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aA
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	w = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = w
	f = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
j:
	if f != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto d
	}
k:
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	Fn10157(m, b+432, b+288, 97528, 4201872)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn9889(m, b+368, b+272, b+256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(p+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+368))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto g
	}
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn10157(m, b+336, b+192, 97528, 4201944)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l5)))
	A = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if i != 1 {
		goto m
	}
	if s != 1 {
		goto b
	}
	if base.F64_eq(A, z) != 0 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l)
	n = j + l
	am = int64(*(*uint8)(unsafe.Add(a, uint32(n)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	aB = *(*float64)(unsafe.Add(a, uint32(n)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aB
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	N = Fn10113(m, L+3746, e)
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(N)
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn9876(m, b+384, b+80, b+64, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto n
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2496
	return
a:
	return
i:
	if f == 0 {
		goto d
	}
	goto j
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto o
	}
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	Fn10004(m, l0, b+224, b+208)
	a = m.M
	goto c
l:
	if p == 0 {
		goto d
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	G = Fn10003(m, b+240)
	a = m.M
	if G == 0 {
		goto d
	}
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto p
	}
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto c
m:
	k = base.I32_wrap_i64(s)
	h = base.I32_wrap_i64(i)
	if h&-129 != 67 {
		goto q
	}
	if k&-129 == 67 {
		goto r
	}
q:
	if h != k {
		goto b
	}
	if h != 4 {
		goto s
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	J = Fn10146(m, b+176, b+160)
	a = m.M
	if J == 0 {
		goto e
	}
	goto b
s:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(z) {
		goto e
	}
	goto b
r:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	K = Fn10130(m, b+144, b+128)
	a = m.M
	if K == 0 {
		goto b
	}
	goto e
n:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
}
func Fn1969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, F, p, G, H, I, J, f, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, X, r, Y, Z, aa, j, s, ab, ac, ad, k, ae, af int64
	var ag, ah, ai, aj, t, ak, al, am, an, ao, ap, u, aq, ar, as, at int64
	var au, av, aw, ax, v, w, x, ay, n, y, z, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, g, aK, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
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
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 5
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aI)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = -1023228989
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694493743808512000
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 4694494224844849152
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 727256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	Fn9394(m, b+368, b+296, 2485104, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	f = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	Fn8721(m, c+32, c+16)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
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
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aK))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn10157(m, b+416, b+120, 376, 5502120)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ay = Fn9997(m, g)
	a = m.M
	n = ay
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn2042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, F, p, G, H, I, J, f, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, X, r, Y, Z, aa, j, s, ab, ac, ad, k, ae, af int64
	var ag, ah, ai, aj, t, ak, al, am, an, ao, ap, u, aq, ar, as, at int64
	var au, av, aw, ax, v, w, x, ay, n, y, z, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, g, aK, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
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
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 5
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aI)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = -1023228989
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694493743808512000
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 4694494774600663040
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 727320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	Fn9394(m, b+368, b+296, 2485176, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	f = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	Fn8721(m, c+32, c+16)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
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
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aK))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn10157(m, b+416, b+120, 376, 5502192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ay = Fn9997(m, g)
	a = m.M
	n = ay
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn2343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P int32
	var c, d, Q, R, e, f, S, T, g, h, U, V, i, j, W, X int64
	var k, l, Y, Z, n, o, aa, ab, p, q, ac, ad, r, s, ae, af int64
	var t, u, ag, ah, v, w, ai, aj, x, y, ak, al, am, an int64
	z = m.G0
	b = z - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	d = 4685274407529086976
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	Fn9166(m, b+528, b+336, 593960, b+320, 5846496, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	f = 4693816925682139136
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	Fn9166(m, b+528, b+304, 840032, b+288, 5846568, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	h = 4693845100667600896
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn9166(m, b+528, b+272, 840048, b+256, 5846640, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	j = 4693857470173413376
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	Fn9166(m, b+528, b+240, 840064, b+224, 5846712, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	l = 4693342280256323584
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn9166(m, b+528, b+208, 714480, b+192, 5846784, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	o = 4693850323347832832
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	Fn9166(m, b+528, b+176, 840080, b+160, 5846856, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = 4688265903790358528
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	Fn9166(m, b+528, b+144, 840104, b+128, 5846928, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = 4687676565557870592
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn9166(m, b+528, b+112, 840120, b+96, 5847000, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = 4693853415724285952
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn9166(m, b+528, b+80, 840136, b+64, 5847072, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = 4693791018439409664
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn9166(m, b+528, b+48, 840152, b+32, 5847144, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	y = 4689189630996643840
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn9166(m, b+528, b+16, 621512, b, 5847216, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 2592
	return
}
func Fn2442(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, n, c, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E float64
	var d, F, G, e, H, f, I, g, J, h, K, L, N, O, P, i int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	j = m.G0
	a = j - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+480)) < 131073 {
		goto b
	}
	Fn8678(m, a+480)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	c = n + l1
	y = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = y
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	F = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = F
	Fn10157(m, a+448, a+224, 316048, 4902288)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = z
	G = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = G
	A = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = A
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e
	H = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	Fn10157(m, a+400, a+208, 624312, 4902360)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = B
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	I = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	Fn10157(m, a+368, a+192, 599480, 4902432)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = C
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	J = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = J
	Fn10157(m, a+336, a+176, 459608, 4902504)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = D
	h = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	K = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	Fn10157(m, a+304, a+160, 597000, 4902576)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	Fn10157(m, a+288, a+144, 596928, 4902648)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	Fn10157(m, a+272, a+128, 263232, 4902720)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = E
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	Q = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Q
	Fn10157(m, a+240, a+112, 128032, 4902792)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	R = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = ae
	Fn5540(m, l0, w, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = a + 2528
		return
	}
a:
	return
}
func Fn2849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, g, s, t, u, h, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H int32
	var c, I, J, i, K, L, f, N, O, P, Q, R, S, T, U, d int64
	var V, W, X, Y, Z, aa, ab, ac, j, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, e, av, aw, ax, ay int64
	var az, aA, aB, aC int64
	var aD, aE, k, l float64
	n = m.G0
	a = n - 2592
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(o-(a+544)) < 131073 {
		goto d
	}
	Fn8678(m, a+544)
	b = m.M
	p = m.ExcPending
	if p != 0 {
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
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = J
	Fn10157(m, a+400, a+336, 146424, 3466464)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if i == 0 {
		goto e
	}
	if i != 7 {
		goto i
	}
	aD = *(*float64)(unsafe.Add(b, uint32(a)+400))
	if base.I32_trunc_sat_f64_u(aD) == 0 {
		goto e
	}
i:
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = L
	Fn10157(m, a+528, a+320, 146424, 3466536)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if f == 0 {
		goto f
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+528))
	g = base.I32_trunc_sat_f64_u(aE)
	if f != 7 {
		goto j
	}
	if g == 0 {
		goto f
	}
j:
	s = 0
	t = *(*int32)(unsafe.Add(b, _consts[18]))
	u = Fn10113(m, t+2166, s)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_convert_i32_u(u)
	h = base.I32_wrap_i64(f)
	if h == 81 {
		goto k
	}
	if h != 72 {
		goto l
	}
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	x = *(*int32)(unsafe.Add(b, uint32(w+g)+12))
	if x == v {
		goto m
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	Fn10157(m, a+464, a+160, 266656, 3467040)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = U
	Fn9870(m, a+480, a+144, a+128, a+112)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
n:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aa
g:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aC
o:
	m.G0 = a + 2592
	return
a:
	return
h:
	az = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aA
	goto g
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	av = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	Fn9629(m, a+448, a+208, a+192, a+176)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto o
l:
	an = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ao
	Fn10157(m, a+432, a+48, 266656, 6206496)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a))) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = au
	Fn9870(m, a+496, a+32, a+16, a)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
k:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ac
	Fn8778(m, a+368, a+304)
	b = m.M
	j = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(j+-1) {
		goto p
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+368))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto c
	}
	goto b
m:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	V = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	Fn9195(m, a+480, a+96, a+80, a+64)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto n
c:
	af = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ag
	Fn10157(m, a+416, a+272, 266656, 6206424)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = am
	Fn9870(m, a+448, a+256, a+240, a+224)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
p:
	if j == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ae
	B = Fn10003(m, a+288)
	b = m.M
	if B == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3194(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var z, a, A, B, C, D, E, F, G, H, I, J, K int32
	var f, j, L, N, d, k, O, P, e, Q, R, S, T, U, V, l int64
	var n, W, X, Y, Z, g, aa, ab, ac, ad, o, p, h, ae, af, q int64
	var ag, ah, ai, aj, r, ak, s, c, t, u, al, am int64
	var v, w, x, i, y, an, ao float64
	_ = D
	z = m.G0
	a = z - 2480
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(A-(a+416)) < 131073 {
		goto c
	}
	Fn8678(m, a+416)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f
	j = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if 1 < uint64(j+-1) {
		goto i
	}
	v = *(*float64)(unsafe.Add(b, uint32(l1)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4694667260487270400
j:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aj
k:
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4664559333583880192
	ak = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ak
	ao = *(*float64)(unsafe.Add(b, uint32(a)+352))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4683509416488599552
	Fn10143(m, a+400, 3, a+224)
	b = m.M
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = s
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	u = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	al = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = am
	Fn9511(m, l0, a+48, a+32, a+16, a)
	b = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = a + 2480
		return
	}
a:
	return
d:
	x = *(*float64)(unsafe.Add(b, uint32(l1)))
	d = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	D = base.B2i32(d == 0)
	if d == 0 {
		goto l
	}
	if d != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto f
	}
l:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = k
g:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = l
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = l
	Fn9072(m, a+352, a+112)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = X
	if d == 0 {
		goto b
	}
m:
	if d != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto b
	}
n:
	Y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	Fn10157(m, a+2464, a+96, 724936, 5522136)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if g == 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	if g != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 0
o:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ab
p:
	o = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4694667123048316928
	ae = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4683344489744433152
	Fn10143(m, a+2464, 5, a+272)
	b = m.M
	an = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	q = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = an
	if q&4294967167 == 67 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ah
	Fn9072(m, a+352, a+64)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
i:
	if j == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = N
	C = Fn10003(m, a+160)
	b = m.M
	if C == 0 {
		goto e
	}
	goto d
q:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ad
	Fn9072(m, a+352, a+80)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
h:
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = g
	if g&4294967167 != 67 {
		goto q
	}
	goto o
f:
	O = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Fn10157(m, a+2464, a+144, 725136, 5522064)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	i = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = i
	if e == 0 {
		goto g
	}
	if e != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto g
	}
r:
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = e
	if e&4294967167 == 67 {
		goto s
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	Fn9072(m, a+352, a+128)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
t:
	U = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = V
	goto m
s:
	S = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = T
	goto t
}
func Fn3412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, d, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P int32
	var e, f, Q, R, S, g, h, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, i, ad, ae, j, k, l, n, af, ag, o, ah, ai, c, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, p int64
	var aI, aJ, aK, q, r float64
	s = m.G0
	b = s - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+448)) < 131073 {
		goto d
	}
	Fn8678(m, b+448)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	d = v + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aI
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	Fn10157(m, b+400, b+304, 376, 3565104)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	Fn8763(m, b+352, b+288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	h = 4688575691191484416
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	Fn9218(m, b+384, b+272, b+256, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	Fn9870(m, b+320, b+224, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i == 0 {
		goto e
	}
	if i != 7 {
		goto f
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto e
	}
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn10157(m, b+432, b+176, 129200, 3565176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	Fn10157(m, b+320, b+160, 97528, 3565248)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	C = Fn10129(m, b+144, 102592, 25)
	a = m.M
	if C == 0 {
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	Fn10157(m, b+416, b+128, 207456, 3565320)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if o == 0 {
		goto b
	}
	if o != 7 {
		goto g
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto b
	}
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn10157(m, b+320, b+112, 244688, 3565392)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	if 1 < uint64(c+-1) {
		goto h
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+400))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2496
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn10157(m, b+320, b+80, 127936, 3565464)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	H = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if H == 0 {
		goto j
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	Fn9166(m, b+320, b+64, 127936, b+48, 3565536, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn10157(m, b+320, b+32, 133880, 3565608)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	K = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if K == 0 {
		goto i
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn9166(m, b+320, b+16, 129200, b, 3565680, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
h:
	if c == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	F = Fn10003(m, b+96)
	a = m.M
	if F != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, F, p, G, H, I, J, f, i int32
	var K, d, q, L, N, O, P, Q, R, S, T, U int32
	var c, V, W, X, r, Y, Z, aa, j, s, ab, ac, ad, k, ae, af int64
	var ag, ah, ai, aj, t, ak, al, am, an, ao, ap, u, aq, ar, as, at int64
	var au, av, aw, ax, v, w, x, ay, n, y, z, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, g, aK, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 6
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aI)
	F = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(e)+18)) = 117572291
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694536693481472000
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = c
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 732224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	Fn9394(m, b+368, b+296, 2486832, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	f = b + 320
	i = b + 152
	K = m.G0
	d = K - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an
	Fn8721(m, d+32, d+16)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	Fn8779(m, f, d)
	a = m.M
d:
	m.G0 = d + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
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
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aK))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn10157(m, b+416, b+120, 376, 5505648)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ay = Fn9997(m, g)
	a = m.M
	n = ay
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn3901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, F, p, G, H, I, J, f, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, X, Y, Z, r, aa, ab, ac, j, s, ad, ae, af, k int64
	var ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar, u, as, at int64
	var au, av, aw, ax, ay, az, v, w, x, aA, n, y, z, aB, aC, aD int64
	var aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, g, aO, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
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
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aJ
	aK = *(*float64)(unsafe.Add(a, uint32(l6)))
	aL = *(*float64)(unsafe.Add(a, uint32(l5)))
	Y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = 3
	Fn9120(m, b+480, o)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aM)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Z)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681419794640011264
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aL
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aK
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 732464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn9394(m, b+368, b+296, 2487192, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aN = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	f = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	Fn8721(m, c+32, c+16)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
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
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aO))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn10157(m, b+416, b+120, 376, 5506008)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aA = Fn9997(m, g)
	a = m.M
	n = aA
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto q
}
func Fn4072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, o, d, e, G, f, i, H, p, q, r, I, J int32
	var s, K, L, N, O, P, Q, R, t, g, S, h, j, T, u, v int32
	var w, U, V, W int32
	var c, X, Y, Z, aa, k, ab, ac, ad, x, ae, af, ag, ah, ai, y int64
	var z, aj, ak, al, am, an, ao, ap, aq, ar, as, A, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, l, n, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, B, C, aN, aO float64
	D = m.G0
	b = D - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X == 7 {
		goto i
	}
	e = o
j:
	if e == 0 {
		f = o
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = G
k:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + H
	q = i & 65535
	r = q << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	aK = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aK
l:
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	if k == 0 {
		goto e
	}
	if k != 7 {
		goto m
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto e
	}
m:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn10157(m, b+352, b+240, 262944, 3194736)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	s = d + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	aM = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aM
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	Fn10157(m, b+336, b+224, 376, 3194808)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	Fn8763(m, b+288, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	z = 4688556587176951808
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn9218(m, b+320, b+192, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn9870(m, l0, b+144, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(A+-1) {
		goto n
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto f
	}
b:
	m.G0 = b + 2448
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(aJ)
	goto j
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	Fn9162(m, b+304, b+256, 245536, 3194664)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
e:
	Fn10017(m, 42, 96968)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	Fn10157(m, b+384, b+80, 146680, 3194880)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	R = Fn10129(m, b+64, 97528, 4)
	a = m.M
	if R == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	t = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto o
	}
	g = t
p:
	if g == 0 {
		h = t
		goto q
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = S
q:
	if h == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[27])))
	if int32(uint32(j)>>16) != h {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	u = d + T
	v = j & 65535
	w = v << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aO = *(*float64)(unsafe.Add(a, uint32(u+w+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aO
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn9870(m, b+304, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
n:
	if A == 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	P = Fn10003(m, b+96)
	a = m.M
	if P == 0 {
		goto b
	}
	goto f
o:
	g = base.I32_trunc_sat_f64_u(aN)
	goto p
g:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn9162(m, b+304, b+48, 227976, 3194952)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, P, Q, R, r, c, d, S, e, j, T, s, t, u, U int32
	var V, W, v, f, X, g, k, Y, w, x, y, Z, aa, z, h, ab int32
	var i, l, ac, A, B, C, ad, ae, af int32
	var D, E, ag, ah, ai, aj, ak, al, F, G, H, am, an, ao, ap, aq int64
	var ar, as, at, n, o, au, av, aw, ax, ay, az, aA, aB, aC, aD, p int64
	var q, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, I int64
	var J, K, aO, aP, L, N, aQ, aR, aS, aT float64
	O = m.G0
	b = O - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(E+-1) {
		goto j
	}
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
b:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2368
	return
a:
	return
e:
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto k
	}
	d = r
l:
	if d == 0 {
		e = r
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = S
m:
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[28])))
	if int32(uint32(j)>>16) != e {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	s = c + T
	t = j & 65535
	u = t << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	aP = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aP
n:
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	Fn10157(m, b+288, b+208, 445024, 4004880)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(H+-1) {
		goto o
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+288))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto c
	}
	goto b
j:
	if E == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	R = Fn10003(m, b+240)
	a = m.M
	if R == 0 {
		goto b
	}
	goto e
k:
	d = base.I32_trunc_sat_f64_u(aO)
	goto l
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	Fn9162(m, b+272, b+224, 444352, 4004808)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	v = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto p
	}
	f = v
q:
	if f == 0 {
		g = v
		goto r
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = X
r:
	if g == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[29])))
	if int32(uint32(k)>>16) != g {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	w = c + Y
	x = k & 65535
	y = x << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	aR = *(*float64)(unsafe.Add(a, uint32(w+y+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aR
s:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn9876(m, b+256, b+160, b+144, b+128, b+112)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto t
	}
	h = z
u:
	if h == 0 {
		i = z
		goto v
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ab
v:
	if i == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[30])))
	if int32(uint32(l)>>16) != i {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	A = c + ac
	B = l & 65535
	C = B << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aT = *(*float64)(unsafe.Add(a, uint32(A+C+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aT
i:
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn10157(m, b+272, b+80, 442120, 4005096)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9933(m, b+256, b+64, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	if H == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	W = Fn10003(m, b+192)
	a = m.M
	if W != 0 {
		goto b
	}
	goto c
p:
	f = base.I32_trunc_sat_f64_u(aQ)
	goto q
g:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	Fn9162(m, b+256, b+176, 451224, 4004952)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto s
t:
	h = base.I32_trunc_sat_f64_u(aS)
	goto u
h:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	Fn9162(m, b+256, b+96, 441472, 4005024)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn4223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F int32
	var c, e, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var V, W, X, Y, f, g, h, i, d, j, k, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay int64
	var az float64
	l = m.G0
	b = l - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e == c {
		goto d
	}
	if e != 7 {
		goto c
	}
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(az) != 0 {
		goto c
	}
d:
	Fn10017(m, 42, 96968)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	Fn10157(m, b+528, b+368, 128016, 2962176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	Fn10157(m, b+496, b+352, 128040, 2962248)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	Fn10157(m, b+480, b+336, 128032, 2962320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	Fn10157(m, b+464, b+320, 244576, 2962392)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	Fn10157(m, b+448, b+304, 151256, 2962464)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	Fn10157(m, b+432, b+288, 3152, 2962536)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Fn10157(m, b+416, b+272, 80, 2962608)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	Fn10157(m, b+416, b+256, 376, 2962680)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn9311(m, l0, b+240, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	k = 4683955818209476608
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn9166(m, b+416, b+208, 97528, b+192, 2201784, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn9166(m, b+416, b+176, 128016, b+160, 2201856, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	Fn9166(m, b+416, b+144, 128040, b+128, 2201928, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn9166(m, b+416, b+112, 128032, b+96, 2202000, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn9166(m, b+416, b+80, 244576, b+64, 2202072, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn9166(m, b+416, b+48, 151256, b+32, 2202144, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9166(m, b+416, b+16, 3152, b, 2202216, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.G0 = b + 2608
	return
}
func Fn4526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var R, b, S, T, f, i, j, U, r, V, A, B, s, W, X, C int32
	var c, Y, D, Z, aa, ab, ac, ad, k, ae, af, E, ag, ah, ai int32
	var l, F, aj, ak, al, am, h, an, ao, n, G, d, ap, aq, o, p int64
	var H, I, g, J, ar, t, u, as, K, at, au, av, L, aw, ax, ay int64
	var az, aA, N, aB, aC, aD, aE, aF, aG, aH, aI, aJ, O int64
	var aK, P, aL, aM, v, w, e, x, q, aN, y, z, Q, aO, aP, aQ float64
	_ = U
	R = m.G0
	b = R - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn10114(m, l1, 2)
	a = m.M
	j = f + i
	aK = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = aK
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto g
	}
	Fn10056(m, i)
	a = m.M
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	P = *(*float64)(unsafe.Add(a, uint32(l6)))
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aL = *(*float64)(unsafe.Add(a, uint32(l4)))
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	U = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	r = base.I32_trunc_sat_f64_u(P)
	if h != 7 {
		goto h
	}
	if r == 0 {
		goto b
	}
h:
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	Fn10157(m, b+320, b+192, 707520, 5459784)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if n == 0 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if n != 7 {
		s = r
		d = n
		e = v
		goto e
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		s = r
		d = n
		e = v
		goto e
	}
b:
	A = 0
	B = Fn10106(m, A, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+B))) = A
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	w = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = w
	if h == 0 {
		p = G
		q = w
		goto c
	}
	s = base.I32_trunc_sat_f64_u(P)
	d = 72
	e = w
e:
	if h != 7 {
		goto i
	}
	if s == 0 {
		p = d
		q = e
		goto c
	}
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	Fn10157(m, b+288, b+176, 687072, 5459856)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if o == 0 {
		p = d
		q = e
		goto c
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if o != 7 {
		t = d
		y = x
		u = o
		z = e
		goto f
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		t = d
		y = x
		u = o
		z = e
		goto f
	}
	p = d
	q = e
c:
	H = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	Fn8869(m, b+288, b+160, b+144, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+288))
	t = p
	y = aN
	u = ar
	z = q
f:
	C = 6
	Fn9120(m, b+304, C)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	c = f + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(t)
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(al)
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aL
	aO = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aO
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = y
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	if D != 0 {
		goto j
	}
	Z = Fn10115(m, 713368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(Z)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	Fn9394(m, b+288, b+112, 2471712, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = Q
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto l
	}
	Fn10056(m, i)
	a = m.M
l:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn10157(m, b+288, b+80, 217536, 5459928)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	aP = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aP
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	ad = Fn10113(m, ac+8603, i)
	a = m.M
	Fn9120(m, b+288, 2)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	k = f + base.I32_trunc_sat_f64_u(aQ)
	ae = 6
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_convert_i32_u(ad)
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(af)
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if E != 0 {
		goto m
	}
	ag = Fn10115(m, 713648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	Fn9394(m, b+288, b+64, 2472072, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
n:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	Fn9870(m, b+288, b+32, b+16, b)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
		m.G0 = b + 2400
		return
	}
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	goto k
m:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(E)
	goto n
}
func Fn4577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, l, d, f, E, g, j, F, n, o, p, G, h int32
	var H, I, J, K, L, N, q, r, s, e, O, t, P, Q, R int32
	var c, S, T, U, V, W, X, u, v, w, x, Y, i, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, k, ak, al, am, an, ao, ap, y int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, z int64
	var aB, aC, aD, aE, A, aF, aG, aH float64
	B = m.G0
	b = B - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
		goto e
	}
	f = l
f:
	if f == 0 {
		g = l
		goto g
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = E
g:
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[35])))
	if int32(uint32(j)>>16) != g {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	n = d + F
	o = j & 65535
	p = o << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	aC = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aC
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	h = d + l1
	aD = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aD
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aE = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aE
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn9876(m, b+368, b+224, b+208, b+192, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn10157(m, b+352, b+160, 183536, 6129672)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	Fn10157(m, b+336, b+144, 111736, 6129744)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn9900(m, b+288, b+128, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if k == 0 {
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if k != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto d
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = A
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn9870(m, b+288, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
		*(*int64)(unsafe.Add(a, uint32(l0))) = z
		m.G0 = b + 2512
		return
	}
a:
	return
e:
	f = base.I32_trunc_sat_f64_u(aB)
	goto f
c:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Fn9162(m, b+288, b+240, 683432, 6129600)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn10157(m, b+288, b+96, 183536, 6129816)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn10157(m, b+288, b+80, 593160, 6129888)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+288))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	q = 0
	r = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+r))) = q
	s = 3
	Fn9120(m, b+304, s)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(aH)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(am)
	O = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aF
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aG
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(r)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if t != 0 {
		goto k
	}
	P = Fn10115(m, 896904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(P)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	Fn9394(m, b+288, b+64, 2614992, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto l
}
func Fn4688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, X, u, c, h, Y, i, o, Z, v, w, x, aa, ab int32
	var ac, y, j, ad, k, p, ae, z, A, B, af, ag, ah, q, ai, C int32
	var l, aj, n, r, ak, D, E, F, al, am, an, s int32
	var d, ao, ap, aq, ar, G, H, e, as, at, au, av, aw, ax, ay, I int64
	var az, J, aA, aB, f, aC, aD, aE, aF, aG, aH, K, L, N, aI, aJ int64
	var aK, aL, g, O, aM, aN, P, Q, t, R, S, aO, aP, T, U float64
	V = m.G0
	b = V - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+208)) < 131073 {
		goto d
	}
	Fn8678(m, b+208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao == 7 {
		goto l
	}
	h = u
m:
	if h == 0 {
		i = u
		goto n
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Y
n:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[37])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	v = c + Z
	w = o & 65535
	x = w << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ap
	aL = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = aL
o:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn10157(m, b+2256, b+128, 261352, 3382944)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	if 1 < uint64(e+-1) {
		goto p
	}
	O = float64(0)
	if base.F64_gt(g, O)|base.F64_lt(g, O) != 1 {
		goto b
	}
	f = e
	t = g
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	if 1 < uint64(f+-1) {
		goto q
	}
	R = *(*float64)(unsafe.Add(a, uint32(l0)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto g
	}
c:
	m.G0 = b + 2272
	return
a:
	return
l:
	h = base.I32_trunc_sat_f64_u(aK)
	goto m
e:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn9162(m, b+2256, b+144, 268120, 3382872)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
b:
	y = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au == 7 {
		goto r
	}
	j = y
s:
	if j == 0 {
		k = y
		goto t
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ad
t:
	if k == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[38])))
	if int32(uint32(p)>>16) != k {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	z = c + ae
	A = p & 65535
	B = A << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = av
	aN = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = aN
u:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	I = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	Fn10157(m, b+176, b+80, 261392, 3383088)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(J+-1) {
		goto v
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Q = float64(0)
	q = base.F64_gt(P, Q) | base.F64_lt(P, Q) ^ 1
i:
	f = 2
	t = base.F64_convert_i32_u(q)
	goto f
p:
	if e == 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	ac = Fn10003(m, b+112)
	a = m.M
	if ac != 0 {
		f = e
		t = g
		goto f
	}
	goto b
r:
	j = base.I32_trunc_sat_f64_u(aM)
	goto s
h:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9162(m, b+2256, b+96, 268120, 3383016)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto u
v:
	if base.B2i32(J == 0) != 0 {
		q = 1
		goto i
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	ah = Fn10003(m, b+64)
	a = m.M
	q = base.B2i32(ah == 0)
	goto i
g:
	C = 0
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto w
	}
	l = C
x:
	if l == 0 {
		n = C
		goto y
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aj
y:
	if n == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[39])))
	if int32(uint32(r)>>16) != n {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	D = c + ak
	E = r & 65535
	F = E << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aF
	aP = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = aP
z:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn10157(m, b+160, b+16, 261664, 3383232)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(N+-1) {
		goto A
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+160))
	U = float64(0)
	s = base.F64_gt(T, U) | base.F64_lt(T, U) ^ 1
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	goto c
q:
	if f == 0 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	ai = Fn10003(m, b+48)
	a = m.M
	if ai == 0 {
		goto c
	}
	goto g
w:
	l = base.I32_trunc_sat_f64_u(aO)
	goto x
j:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn9162(m, b+2256, b+32, 268120, 3383160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto z
A:
	if base.B2i32(N == 0) != 0 {
		s = 1
		goto k
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	an = Fn10003(m, b)
	a = m.M
	s = base.B2i32(an == 0)
	goto k
}
func Fn4986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var I, a, J, K, L, N, o, p, q, O, P, r, s, t, Q, R int32
	var u, v, S, T, U, V, W, X, Y, Z int32
	var c, w, aa, ab, ac, ad, i, x, ae, af, ag, ah, j, y, ai, aj int64
	var ak, al, g, z, am, an, ao, A, ap, aq, ar, as, h, at, au, av int64
	var aw, B, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var d, C, k, D, e, E, l, F, f, G, n, H, aI, aJ, aK float64
	I = m.G0
	a = I - 2560
	m.G0 = a
	if 33030144 <= uint32(a+512) {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(J-(a+512)) < 131073 {
		goto b
	}
	Fn8678(m, a+512)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = w
	aa = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	Fn9878(m, a+496, a+304, a+288)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ad
	Fn9419(m, a+384, a+272)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = i
	q = p << 16 & 16711680
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(q)
	x = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i
	ae = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	Fn9878(m, a+464, a+256, a+240)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ah
	Fn9419(m, a+384, a+224)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	t = s<<8&65280 | q
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(t)
	y = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = j
	ai = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	Fn9878(m, a+432, a+208, a+192)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = al
	Fn9419(m, a+384, a+176)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
i:
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(v&255 | t)
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	z = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	am = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = am
	Fn9422(m, a+480, a+160, a+144)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ao
	Fn9902(m, a+416, a+128)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = 4693252601339183104
	A = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if base.I32_wrap_i64(A) != 72 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = 1
	U = *(*int32)(unsafe.Add(b, _consts[0]))
	aI = *(*float64)(unsafe.Add(b, uint32(a)+416))
	V = *(*int32)(unsafe.Add(b, uint32(U+base.I32_trunc_sat_f64_u(aI))))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(V)
k:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h
	at = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	Fn9531(m, a+384, a+96, a+80, a+64)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = B
	ax = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ax
	if A != 1 {
		goto c
	}
	if B != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = 1
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+464))
	aK = *(*float64)(unsafe.Add(b, uint32(a)+416))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_add(aJ, aK)
l:
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if Z == 0 {
		goto m
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aF
	Fn10004(m, l0, a+16, a)
	b = m.M
n:
	m.G0 = a + 2560
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto o
	}
	C = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto p
	}
	D = k
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
o:
	p = o
	goto e
p:
	D = base.F64_add(k, C)
	goto q
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto r
	}
	E = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), E)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto s
	}
	F = l
t:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
r:
	s = r
	goto g
s:
	F = base.F64_add(l, E)
	goto t
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		u = 0
		goto u
	}
	G = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), G)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto v
	}
	H = n
w:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
u:
	v = u
	goto i
v:
	H = base.F64_add(n, G)
	goto w
j:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aq
	Fn9872(m, a+384, a+112)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = as
	goto k
c:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aB
	Fn9558(m, a+448, a+48, a+32)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
m:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aH
	goto n
}
func Fn5093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, h, v, w, x, i, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L int32
	var c, N, O, P, Q, g, R, S, T, U, V, W, X, Y, d, Z int64
	var aa, ab, ac, ad, ae, j, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, e, ax, ay, az, aA, aB, k, aC int64
	var aD, aE, aF, aG, aH int64
	var f, l, n, aI, o, p, aJ, q float64
	r = m.G0
	b = r - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+496)) < 131073 {
		goto d
	}
	Fn8678(m, b+496)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if N&4294967167 == 67 {
		goto g
	}
	f = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = f
	l = float64(0)
	if base.F64_gt(f, l)|base.F64_lt(f, l) != 0 {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Fn8719(m, b+416, b+352)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(n, float64(0)) != 0 {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	q = n
	k = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = q
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto l
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn10004(m, l0, b+16, b)
	a = m.M
m:
	m.G0 = b + 2544
	return
a:
	return
g:
	f = float64(1)
	goto h
j:
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g == 0 {
		goto e
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = base.I32_trunc_sat_f64_u(aI)
	if g != 7 {
		goto n
	}
	if h == 0 {
		goto e
	}
n:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = Fn10113(m, w+4313, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(x)
	i = base.I32_wrap_i64(g)
	if i == 81 {
		goto o
	}
	if i != 72 {
		goto p
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z+h)+12))
	if A == y {
		goto q
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	Fn10157(m, b+448, b+192, 269488, 4376184)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn9870(m, b+416, b+176, b+160, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = aJ
	k = aB
	goto k
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	Fn9051(m, b+416, b+240, b+224, b+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
e:
	Fn10017(m, 42, 97192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	Fn10157(m, b+432, b+80, 269488, 6247176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn9870(m, b+416, b+64, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
o:
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	Fn8778(m, b+384, b+336)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(j+-1) {
		goto r
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+384))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto f
	}
	goto c
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	Fn9187(m, b+416, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	Fn10157(m, b+448, b+304, 269488, 4376256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	Fn9870(m, b+416, b+288, b+272, b+256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
r:
	if j == 0 {
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	E = Fn10003(m, b+320)
	a = m.M
	if E == 0 {
		goto c
	}
	goto f
l:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto m
}
func Fn5698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, c, g, B, C, D, E, F, h, G, H, I int32
	var J, K, L, N int32
	var d, O, i, j, P, Q, R, k, S, T, U, V, W, X, Y, Z int64
	var l, aa, n, o, p, ab, ac, ad, ae, af, q, ag, ah, ai, aj, ak int64
	var al, am, an, e, f, r, ao, ap, aq, s, ar, t, u, as, at, au int64
	var av, aw, ax int64
	var ay, v, w, az, aA, aB, aC, aD, aE, aF float64
	x = m.G0
	b = x - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	c = A + l1
	g = b + 272
h:
	ay = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ay
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	Fn9886(m, b+368, b+240, b+224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(k+-1) {
		goto i
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+368))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto c
	}
d:
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aE
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn9887(m, b+352, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aF
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	Fn10157(m, b+432, b+64, 641632, 5103960)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn10157(m, b+400, b+48, 674048, 5104032)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn9870(m, b+352, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 2512
		return
	}
a:
	return
c:
	if i&4294967167 != 67 {
		goto j
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
k:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	az = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	Fn9067(m, b+416, b+176)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+416))
	n = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if base.I32_wrap_i64(n) != 4 {
		goto l
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	p = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	Fn9085(m, b+384, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	h = base.B2i32(ab == 1)
m:
	if n != 1 {
		goto e
	}
	if h == 0 {
		goto e
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_add(aA, aB)
f:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if ag&4294967167 != 67 {
		goto n
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
g:
	aD = *(*float64)(unsafe.Add(a, uint32(b)+352))
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	am = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(g))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = an
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	Fn10143(m, l0, 5, b+256)
	a = m.M
	goto h
i:
	if k == 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	C = Fn10003(m, b+208)
	a = m.M
	if C == 0 {
		goto d
	}
	goto c
j:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Fn9072(m, b+352, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	h = 1
	goto m
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn9558(m, b+352, b+144, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aC
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, l1)
	a = m.M
	goto f
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn9072(m, b+352, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, F, G, f, l, H, n, I, J, K, j, o int32
	var d, L, N, p, O, P, q, e, r, Q, R, S, T int32
	var c, U, V, k, W, X, Y, Z, s, aa, t, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, u, v, ak, al, am, an, ao, w, x, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, h int64
	var y, aD, aE, g, z, A, aF, aG, aH, i float64
	B = m.G0
	b = B - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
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
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	k = 195
	E = Fn10129(m, b+256, 703928, 2)
	a = m.M
	if E != 0 {
		h = k
		i = float64(703936)
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	y = float64(703968)
	F = Fn10129(m, b+240, 490784, 2)
	a = m.M
	if F != 0 {
		h = k
		i = y
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	G = Fn10129(m, b+224, 493840, 2)
	a = m.M
	if G != 0 {
		h = k
		i = y
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	l = f + l1
	aD = *(*float64)(unsafe.Add(a, uint32(l)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aD
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn10157(m, b+384, b+208, 487464, 5385552)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		g = float64(0)
		goto d
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.B2i32(t != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	if n == 1 {
		goto e
	}
	g = base.F64_convert_i32_u(n)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = g
	z = float64(0)
	if base.F64_gt(g, z)|base.F64_lt(g, z) != 1 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	Fn10157(m, b+352, b+160, 704032, 5385696)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if ah&4294967167 == 67 {
		goto g
	}
	A = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = A
f:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	j = Fn10106(m, 0, 2)
	a = m.M
	o = 3
	Fn9120(m, b+336, o)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d = f + base.I32_trunc_sat_f64_u(aF)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(L)
	N = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	if p != 0 {
		goto i
	}
	O = Fn10115(m, 704104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(O)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn9394(m, b+288, b+144, 2464440, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
j:
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	Fn10112(m, j, 0, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+j))) = 1
	q = 4
	Fn9120(m, b+320, q)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+320))
	e = f + base.I32_trunc_sat_f64_u(aG)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 122161091
	w = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694295007081791488
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = w
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	if r != 0 {
		goto k
	}
	Q = Fn10115(m, 704144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(Q)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	Fn9394(m, b+288, b+96, 2464512, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	Fn9876(m, b+288, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn10157(m, b+288, b, 704032, 5385768)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+288))
	h = aC
	i = aH
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2464
	return
a:
	return
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	Fn10157(m, b+368, b+192, 139696, 5385624)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	J = Fn10129(m, b+176, 704000, 22)
	a = m.M
	g = base.F64_convert_i32_s(J)
	goto d
g:
	A = float64(1)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto l
}
func Fn5929(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, I, g, l, i, c, n, J, K, o, L, j int32
	var N, O, P, p, Q, R, S, h, T, q, k, U, V, W, X, Y int32
	var Z int32
	var d, r, aa, ab, ac, ad, e, ae, af, ag, ah, f, s, t, ai, aj int64
	var ak, al, am, u, v, w, an, x, ao, ap, aq, y, z, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, A, B, aF, C, D float64
	E = m.G0
	b = E - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+320)) < 131073 {
		goto j
	}
	Fn8678(m, b+320)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if r == 72 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn9115(m, b+304, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn10116(m, b+160)
	a = m.M
k:
	I = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	l = base.I32_trunc_sat_f64_u(aD)
	i = g + l
	c = I
l:
	if r != 72 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n <= c {
		goto c
	}
	if uint32(n) <= uint32(c) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(J) <= uint32(c) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+K+c<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	if base.I32_wrap_i64(w) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(l)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn9424(m, b+272, b+96, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
o:
	h = c + 1
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn5926(m, b+256, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+256))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	D = *(*float64)(unsafe.Add(a, uint32(b)+288))
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if z != 1 {
		goto p
	}
	if y != 1 {
		goto b
	}
	if base.F64_ne(C, D) != 0 {
		goto b
	}
g:
	Fn5927(m, b+240, l1)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		c = h
		goto l
	}
a:
	return
q:
	Fn5927(m, b+272, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn5930(m, b+192, l1, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	Fn10015(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	goto e
c:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ak != 0 {
		goto r
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto s
	}
r:
	Fn10117(m)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn9116(m, b+240, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
s:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2368
	return
m:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	Fn9207(m, b+240, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	aE = *(*float64)(unsafe.Add(a, uint32(b)+304))
	j = g + base.I32_trunc_sat_f64_u(aE)
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(N) < 3 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(O) <= 2 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+P)+16))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(t+-1) {
		goto u
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+208))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		h = c
		goto f
	}
	goto c
n:
	if e&4398046511104 != 0 {
		o = b + 240
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	goto i
t:
	if f&4398046511104 != 0 {
		p = b + 208
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto i
u:
	if t == 0 {
		h = c
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Q = Fn10003(m, b+128)
	a = m.M
	if Q == 0 {
		h = c
		goto f
	}
	goto c
b:
	goto q
p:
	q = base.I32_wrap_i64(y)
	k = base.I32_wrap_i64(z)
	if k&-129 != 67 {
		goto v
	}
	if q&-129 == 67 {
		goto w
	}
v:
	if k != q {
		goto b
	}
	if k != 4 {
		goto x
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	U = Fn10146(m, b+80, b+64)
	a = m.M
	if U != 0 {
		goto b
	}
	goto g
x:
	if base.I32_trunc_sat_f64_u(C) != base.I32_trunc_sat_f64_u(D) {
		goto b
	}
	goto g
w:
	av = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	V = Fn10130(m, b+48, b+32)
	a = m.M
	if V != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn6162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, q, c, k, r, e, T, f, l, U, s, t, u int32
	var V, W, X, v, g, Y, h, n, Z, w, x, y, aa, ab, ac, ad int32
	var ae, af, i, ag, j, o, ah, z, A, B, ai, aj, ak, al, am int32
	var d, C, an, ao, ap, aq, D, ar, as, at, au, av, E, aw, ax, ay int64
	var az, aA, aB, F, G, p, aC, H, aD, aE, aF, aG, aH, aI, aJ, I int64
	var J, K, L, N int64
	var aK, aL, aM, O, P, aN, aO, aP, aQ, aR float64
	Q = m.G0
	b = Q - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10114(m, q, 1)
	a = m.M
	r = c + k
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = aK
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto j
	}
	Fn10056(m, k)
	a = m.M
j:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto k
	}
	e = 0
l:
	if e == 0 {
		f = q
		goto m
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = T
m:
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[42])))
	if int32(uint32(l)>>16) != f {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + U
	t = l & 65535
	u = t << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	aM = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aM
n:
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	if base.I32_wrap_i64(D) == 0 {
		goto o
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	Fn9166(m, b+208, b+144, 124552, b+128, 3014304, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(E+-1) {
		goto p
	}
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto e
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2288
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(aL)
	goto l
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	Fn9162(m, b+176, b+160, 245536, 3014232)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
f:
	Fn10017(m, 42, 97192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto q
	}
	g = v
r:
	if g == 0 {
		h = v
		goto s
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Y
s:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[43])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + Z
	x = n & 65535
	y = x << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aO = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aO
t:
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn10157(m, b+176, b+80, 263288, 3014448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	aC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	if p == 0 {
		goto f
	}
	if p != 7 {
		goto u
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto f
	}
u:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = Fn10113(m, ad+1553, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ae)
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	Fn9892(m, b+176, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto v
	}
	i = 0
w:
	if i == 0 {
		j = ac
		goto x
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ag
x:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[44])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + ah
	A = o & 65535
	B = A << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aR = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aR
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	Fn10157(m, b+176, b+16, 263288, 3014664)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9908(m, b+176, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	if E == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	X = Fn10003(m, b+112)
	a = m.M
	if X == 0 {
		goto b
	}
	goto e
q:
	g = base.I32_trunc_sat_f64_u(aN)
	goto r
g:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9162(m, b+176, b+96, 245536, 3014376)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto t
v:
	i = base.I32_trunc_sat_f64_u(aQ)
	goto w
h:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn9162(m, b+176, b+32, 245536, 3014592)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn6293(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, r, c, e, R, f, n, S, s, t, u, T, v int32
	var g, U, h, o, V, w, x, y, W, X, Y, z, i, Z, j, p int32
	var aa, A, B, C, ab, D, k, ac, l, q, ad, E, F, G, ae, af int32
	var ag int32
	var d, ah, ai, aj, ak, al, am, an, ao, ap, aq, H, I, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, J, K, L int64
	var N, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW float64
	O = m.G0
	b = O - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto h
	}
	e = r
i:
	if e == 0 {
		f = r
		goto j
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = R
j:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[45])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + S
	t = n & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aQ = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aQ
k:
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	v = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto l
	}
	g = v
m:
	if g == 0 {
		h = v
		goto n
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = U
n:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[46])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + V
	x = o & 65535
	y = x << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	aS = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aS
o:
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	Fn10157(m, b+272, b+176, 245768, 3260832)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	Fn9870(m, b+320, b+160, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 0
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ax == 7 {
		goto p
	}
	i = z
q:
	if i == 0 {
		j = z
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Z
r:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[47])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + aa
	B = p & 65535
	C = B << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	aU = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aU
s:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	D = 0
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aD == 7 {
		goto t
	}
	k = D
u:
	if k == 0 {
		l = D
		goto v
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ac
v:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[48])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + ad
	F = q & 65535
	G = F << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aW = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aW
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	Fn10157(m, b+256, b+80, 262944, 3261048)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = 4681951958267854848
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		m.G0 = b + 2384
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aP)
	goto i
c:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	Fn9162(m, b+240, b+208, 269176, 3260688)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aR)
	goto m
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	Fn9162(m, b+240, b+192, 245536, 3260760)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto o
p:
	i = base.I32_trunc_sat_f64_u(aT)
	goto q
e:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	Fn9162(m, b+240, b+112, 244400, 3260904)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
t:
	k = base.I32_trunc_sat_f64_u(aV)
	goto u
f:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	Fn9162(m, b+240, b+96, 245536, 3260976)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var r, a, s, t, f, e, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I int32
	var c, J, g, K, L, N, O, P, h, Q, R, i, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, j, d, k, l, n, o, ar, as, at, au, av int64
	var aw, ax, ay int64
	var az, p, q, aA, aB float64
	r = m.G0
	a = r - 2640
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(s-(a+592)) < 131073 {
		goto b
	}
	Fn8678(m, a+592)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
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
	J = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if J&4294967167 == 67 {
		goto e
	}
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 37
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	e = f + l1
	az = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = az
	g = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	K = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = K
	Fn10157(m, a+528, a+352, 521192, 4453296)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = P
	Fn9906(m, a+576, a+336, a+320)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if 1 < uint64(h+-1) {
		goto f
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+576))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = 0
g:
	I = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if I == 0 {
		goto h
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aw
	Fn10004(m, l0, a+96, a+80)
	b = m.M
i:
	m.G0 = a + 2640
	return
a:
	return
e:
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = j
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	k = 7
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = k
	l = 4692719063321804800
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	o = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn9118(m, a+432, a+64, a+48, a+32, a+16)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a))) = as
	Fn10015(m, a)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	aA = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	S = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = S
	Fn10157(m, a+512, a+288, 522104, 4453368)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(a)+584))
	if y != 72 {
		goto j
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+576))
	z = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(aB))+12))
	if z == 0 {
		goto k
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = U
	Fn10157(m, a+464, a+224, 212544, 4453440)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Fn9881(m, a+480, a+208, a+192)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
l:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ac
m:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aq
	Fn9876(m, a+560, a+160, a+144, a+128, a+112)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
f:
	if h == 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = R
	w = Fn10003(m, a+304)
	b = m.M
	if w == 0 {
		goto d
	}
	goto c
j:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ae
	Fn10157(m, a+448, a+272, 212544, 6252576)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ai
	Fn9881(m, a+496, a+256, a+240)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
k:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aa
	Fn8734(m, a+480, a+176)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto l
h:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ay
	goto i
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64, l6 float64) {
	a := m.M
	var y, b, z, A, f, B, C, D, d, e, E, i, F, G, j, H int32
	var g, I, J, K, L, k, N, h, O, P, Q int32
	var c, R, S, l, n, T, U, V, W, X, Y, o, p, Z, aa, ab int64
	var q, ac, ad, ae, r, af, ag, ah, s, ai, aj, ak, al, am, t, an int64
	var ao, ap, u, aq, ar, as, at, au, v, w, av, aw, ax, ay, az, aA int64
	var aB, aC int64
	var aD, aE, aF, x, aG float64
	y = m.G0
	b = y - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	f = Fn10114(m, l1, 1)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	Fn10157(m, b+608, b+352, 641656, 5296848)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	Fn9870(m, b+576, b+336, b+320, b+304)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Fn10157(m, b+432, b+288, 368, 5296920)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+432))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + d
	o = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aD
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	i = d + E
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))))
	aE = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn10157(m, b+592, b+272, 189392, 5296992)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	j = d + G
	aF = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aF
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	Fn10157(m, b+544, b+256, 179232, 5297064)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = Fn10106(m, 0, 2)
	a = m.M
	Fn6973(m, b+416, f, l5)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn10112(m, g, 0, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+g))) = 1
	x = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = x
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn9212(m, b+432, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = x
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	ai = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	Fn9870(m, b+512, b+192, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	k = d + L
	aG = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aG
	t = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn10157(m, b+480, b+144, 179232, 5297424)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = Fn10106(m, 0, 2)
	a = m.M
	Fn6973(m, b+384, f, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	Fn10112(m, h, 0, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(h)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	Fn9870(m, b+448, b+112, b+96, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
}
func Fn7135(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, c, g, I, J, K, L, p, N, i, O, P, q int32
	var e, Q, R, r, S, T, s, f, t, U, V, W, X, Y, j, Z int32
	var aa int32
	var d, u, ab, k, v, ac, ad, w, ae, x, af, ag, h, l, y, ah int64
	var ai, aj, ak, al, z, A, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, B, ax, ay, az, C int64
	var aA, D, aB, aC, E, aD, aE, n, o, aF, aG, aH float64
	F = m.G0
	b = F - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aA = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	Fn10157(m, b+416, b+224, 142488, 5449488)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = *(*int64)(unsafe.Add(a, uint32(b)+424))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(c+J)))
	L = *(*int32)(unsafe.Add(a, uint32(c+K)))
	p = c + L
	aB = *(*float64)(unsafe.Add(a, uint32(p)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = D
	v = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	Fn10157(m, b+272, b+208, 487464, 5449560)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	aC = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aC
	if base.B2i32(k == 0) == 0 {
		goto e
	}
	E = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = E
	i = Fn10106(m, 0, 2)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aD
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn10157(m, b+320, b+192, 97168, 5449632)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if x == 0 {
		goto b
	}
	if x != 7 {
		goto g
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aE) == 0 {
		goto b
	}
g:
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn10157(m, b+272, b+176, 128032, 5449704)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if h == 0 {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if h != 7 {
		l = h
		o = n
		goto d
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		l = h
		o = n
		goto d
	}
b:
	l = 7
	o = float64(0)
d:
	q = 3
	Fn9120(m, b+304, q)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = c + base.I32_trunc_sat_f64_u(aF)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(l)
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Q)
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if r != 0 {
		goto h
	}
	S = Fn10115(m, 711936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(S)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn9394(m, b+272, b+160, 2470632, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
i:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn10112(m, i, 0, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+i))) = 1
	s = 4
	Fn9120(m, b+288, s)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = c + base.I32_trunc_sat_f64_u(aG)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 122161091
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694362352168992768
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = z
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if t != 0 {
		goto j
	}
	U = Fn10115(m, 711976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(U)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	Fn9394(m, b+272, b+112, 2470704, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	Fn9876(m, b+272, b+80, b+64, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+X)))
	j = c + Y
	aH = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aH
	B = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn7118(m, b+272, Z, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(a, uint32(l0))) = C
		m.G0 = b + 2480
		return
	}
a:
	return
e:
	E = base.F64_convert_i32_u(base.B2i32(k != 7) | base.B2i32(base.I32_trunc_sat_f64_u(D) != 0))
	goto f
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto k
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, g, h, s, t, u, i, v, w, x, j, y, z int32
	var A, B, C, D, E, F, G, H, I int32
	var c, k, J, K, L, N, O, P, Q, R, S, d, T, U, V, W int64
	var X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, ai, aj, l, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, f, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, n, o float64
	p = m.G0
	a = p - 2624
	m.G0 = a
	if 33030144 <= uint32(a+576) {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+576)) < 131073 {
		goto d
	}
	Fn8678(m, a+576)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	h = g + l1
	k = int64(*(*uint8)(unsafe.Add(b, uint32(h)+176)))
	aI = *(*float64)(unsafe.Add(b, uint32(h)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = k
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	Fn9878(m, a+544, a+384, a+368)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = O
	Fn10157(m, a+512, a+352, 348448, 6246312)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = S
	Fn9881(m, a+528, a+336, a+320)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	T = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = T
	if d == 0 {
		goto e
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+512))
	i = base.I32_trunc_sat_f64_u(aJ)
	if d != 7 {
		goto h
	}
	if i == 0 {
		goto e
	}
h:
	v = 0
	w = *(*int32)(unsafe.Add(b, _consts[18]))
	x = Fn10113(m, w+4253, v)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(x)
	j = base.I32_wrap_i64(d)
	if j == 81 {
		goto i
	}
	if j != 72 {
		goto j
	}
	y = *(*int32)(unsafe.Add(b, uint32(g+i)+12))
	if y == 0 {
		goto k
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	Fn10157(m, a+464, a+160, 97256, 4366680)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	Fn9870(m, a+480, a+144, a+128, a+112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
l:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ah
f:
	m.G0 = a + 2624
	return
a:
	return
g:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aH
	goto f
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f
	aC = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	Fn9106(m, a+480, a+208, a+192, a+176)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	au = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = av
	Fn10157(m, a+448, a+48, 97256, 6246384)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a))) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aB
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
i:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aj
	Fn8778(m, a+416, a+304)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(l+-1) {
		goto m
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+416))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto c
	}
	goto b
k:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e
	ac = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	Fn8733(m, a+480, a+96, a+80, a+64)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto l
c:
	am = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = an
	Fn10157(m, a+464, a+272, 97256, 4366752)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = at
	Fn9870(m, a+480, a+256, a+240, a+224)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
m:
	if l == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = al
	C = Fn10003(m, a+288)
	b = m.M
	if C == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var u, b, v, w, x, g, y, z, A, B, C, D, E, F, G, H int32
	var c, i, I, J, K, j, L, N, O, P, Q, R, S, T, U, d int64
	var k, V, W, X, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai int64
	var aj, l, n, h, ak, al, am, an, f, o, p, q, ao, ap, aq, ar int64
	var as, at, r int64
	var au, s, t, av float64
	u = m.G0
	b = u - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+672)) < 131073 {
		goto c
	}
	Fn8678(m, b+672)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	g = x + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	au = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	I = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn9889(m, b+528, b+256, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(j+-1) {
		goto d
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+528))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto b
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
g:
	m.G0 = b + 2720
	return
a:
	return
b:
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if O&4294967167 != 67 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Q
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	av = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = av
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	Fn8818(m, b+608, b+192, b+176, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if W&4294967167 != 67 {
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Y
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	Fn8818(m, b+576, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if af&4294967167 != 67 {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
m:
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4683580334988591104
	ak = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4683608922290913280
	am = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4683583083767660544
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	Fn10143(m, b+544, 7, b+336)
	a = m.M
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	q = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn9125(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn10015(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if j == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	z = Fn10003(m, b+224)
	a = m.M
	if z != 0 {
		goto e
	}
	goto b
h:
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	Fn9072(m, b+592, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn9072(m, b+560, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn9072(m, b+448, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto m
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn7336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, F, p, G, H, I, J, f, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, X, r, Y, Z, aa, j, s, ab, ac, ad, k, ae, af int64
	var ag, ah, ai, aj, t, ak, al, am, an, ao, ap, u, aq, ar, as, at int64
	var au, av, aw, ax, v, w, x, ay, n, y, z, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, g, aK, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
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
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 5
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aI)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = -1023228989
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694493743808512000
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 4694495324356476928
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 727384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	Fn9394(m, b+368, b+296, 2485248, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	f = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	Fn8721(m, c+32, c+16)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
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
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aK))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn10157(m, b+416, b+120, 376, 5502264)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ay = Fn9997(m, g)
	a = m.M
	n = ay
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn7390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, b, D, E, l, f, o, e, F, p, G, H, I, J, g, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, X, Y, r, Z, aa, ab, j, s, ac, ad, ae, k, af int64
	var ag, ah, ai, aj, ak, al, am, t, an, ao, ap, aq, u, ar, as, at int64
	var au, av, aw, ax, ay, v, w, x, az, n, y, z, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, h, aO, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + l1
	aI = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	aJ = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aJ
	aK = *(*float64)(unsafe.Add(a, uint32(l5)))
	aL = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 3
	Fn9120(m, b+480, o)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aM)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Y)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4682411554128265216
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aL
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aK
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 725928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn9394(m, b+368, b+296, 2482728, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aN = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	Fn8721(m, c+32, c+16)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	Fn8779(m, g, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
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
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aO))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn10157(m, b+416, b+120, 376, 5496072)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	az = Fn9997(m, h)
	a = m.M
	n = az
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto q
}
func Fn7611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, o, h, i, p, q, e, H, I, r, J, K, L int32
	var N, f, j, O, c, s, P, Q, R, S, T, U, V, W, X int32
	var d, Y, Z, aa, t, ab, ac, ad, k, u, ae, af, ag, l, ah, ai int64
	var aj, ak, al, am, v, an, ao, ap, aq, ar, as, w, at, au, av, aw int64
	var ax, ay, az, aA, x, y, z, aB, n, A, B, aC, aD, aE, aF, aG int64
	var aH, aI, aJ int64
	var aK, aL, aM, g, aN, C, D float64
	E = m.G0
	b = E - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	d = 0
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
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	o = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + l1
	aK = *(*float64)(unsafe.Add(a, uint32(i)+1608))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aK
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+p))) = o
	q = 3
	Fn9120(m, b+480, q)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = h + base.I32_trunc_sat_f64_u(aL)
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(H)
	I = 18434
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(p)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	if r != 0 {
		goto h
	}
	J = Fn10115(m, 731912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(J)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	Fn9394(m, b+368, b+296, 2486256, b+280)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	aM = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aM
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	u = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	f = b + 320
	j = b + 152
	O = m.G0
	c = O - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s == 6 {
		goto j
	}
	if s != 33 {
		goto k
	}
	ap = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(j)))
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
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(w+-1) {
		goto l
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(aN))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[17]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn10157(m, b+416, b+120, 376, 5504784)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = v + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	y = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(y) {
		goto n
	}
	z = y
o:
	n = z
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto p
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if w == 0 {
		goto f
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	S = Fn10003(m, b+136)
	a = m.M
	if S == 0 {
		goto f
	}
	goto e
b:
	n = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aB = Fn9997(m, g)
	a = m.M
	n = aB
	goto g
n:
	z = 9221120237041090560
	goto o
p:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto q
}
func Fn7954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, j, d, J, e, c, K, k, f, L, l, N int32
	var O, P, Q, R, S, n, T, o, p, U, V, q, W, X, Y, Z int32
	var aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am float64
	var r, an, ao, ap, s, t, aq, ar, as, at, au, av, aw, ax, ay, u int64
	var g, az, v, w, h, aA, x, y, i, aB, z, A, B, C, aC, aD int64
	var aE, aF, D, aG, aH, aI, aJ, E int64
	_ = I
	F = m.G0
	b = F - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = 0
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	d = Fn10114(m, l1, 4)
	a = m.M
	J = Fn10113(m, j+1143, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + e
	K = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(J)
	Fn10056(m, d)
	a = m.M
	k = 2
	Fn9120(m, b+384, k)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = e + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(L)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	if l != 0 {
		goto c
	}
	N = Fn10115(m, 211552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(N)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	Fn9394(m, b+400, b+256, 2189328, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	Fn9304(m, b+400, b+224, b+208, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ae
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q == 0 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn9166(m, b+336, b+176, 6328, b+160, 2924592, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	n = e + S
	u = int64(*(*uint8)(unsafe.Add(a, uint32(n)+160)))
	af = *(*float64)(unsafe.Add(a, uint32(n)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	Fn9881(m, b+336, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+336))
	v = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = e + o
	w = int64(*(*uint8)(unsafe.Add(a, uint32(p)+656)))
	ah = *(*float64)(unsafe.Add(a, uint32(p)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	Fn9881(m, b+336, b+112, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+336))
	x = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ai
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	q = e + V
	y = int64(*(*uint8)(unsafe.Add(a, uint32(q)+816)))
	aj = *(*float64)(unsafe.Add(a, uint32(q)+808))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn9881(m, b+336, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+336))
	z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ak
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	al = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = al
	if A == 0 {
		goto i
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn9166(m, b+336, b+48, 211608, b+32, 2924664, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	am = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = am
	Y = Fn10113(m, j+1144, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(Y)
	if D == 0 {
		goto j
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn9166(m, b+336, b+16, 211576, b, 2925024, 1)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
		*(*int64)(unsafe.Add(a, uint32(l0))) = E
		m.G0 = b + 2464
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, F, p, G, H, I, J, f, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, X, Y, Z, r, aa, ab, ac, j, s, ad, ae, af, k int64
	var ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar, u, as, at int64
	var au, av, aw, ax, ay, az, v, w, x, aA, n, y, z, aB, aC, aD int64
	var aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, g, aO, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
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
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aJ = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aJ
	aK = *(*float64)(unsafe.Add(a, uint32(l6)))
	aL = *(*float64)(unsafe.Add(a, uint32(l5)))
	Y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = 3
	Fn9120(m, b+480, o)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aM)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Z)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694469004796887040
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aL
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aK
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 732736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn9394(m, b+368, b+296, 2487768, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aN = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	f = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	Fn8721(m, c+32, c+16)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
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
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aO))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn10157(m, b+416, b+120, 376, 5506584)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aA = Fn9997(m, g)
	a = m.M
	n = aA
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto q
}
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, t, c, f, W, g, l, X, u, v, w, Y, Z int32
	var aa, x, y, z, A, h, ab, i, n, ac, B, C, D, ad, ae, E int32
	var j, af, k, o, ag, F, G, H, ah, I, ai, aj int32
	var d, ak, al, am, an, p, ao, J, K, ap, aq, ar, as, at, au, av int64
	var aw, q, ax, ay, az, aA, aB, aC, aD, aE, aF, L, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, N int64
	var aP, aQ, aR, e, O, r, P, s, Q, aS, aT, R, S, aU, aV, aW float64
	T = m.G0
	b = T - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak == 7 {
		goto i
	}
	f = t
j:
	if f == 0 {
		g = t
		goto k
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = W
k:
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[60])))
	if int32(uint32(l)>>16) != g {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + X
	v = l & 65535
	w = v << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	aQ = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aQ
l:
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	if base.I32_wrap_i64(p) != 4 {
		goto m
	}
	J = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn9070(m, b+208, 6, b+144, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+208))
	s = aR
n:
	Q = float64(0)
	if base.F64_gt(s, Q)|base.F64_lt(s, Q) != 0 {
		goto b
	}
	A = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto o
	}
	h = A
p:
	if h == 0 {
		i = A
		goto q
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ab
q:
	if i == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[61])))
	if int32(uint32(n)>>16) != i {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + ac
	C = n & 65535
	D = C << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	aT = *(*float64)(unsafe.Add(a, uint32(B+D+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aT
r:
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	ax = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	if 1 < uint64(q+-1) {
		goto s
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+272))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto c
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2352
	return
a:
	return
i:
	f = base.I32_trunc_sat_f64_u(aP)
	goto j
e:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9162(m, b+208, b+176, 244056, 3391152)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
m:
	if p == 1 {
		x = b + 288
		goto t
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9067(m, b+208, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = b + 208
t:
	e = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
v:
	s = base.F64_convert_i32_u(z & 8)
	goto n
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		y = 0
		goto w
	}
	O = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(r, float64(0)) != 0 {
		goto x
	}
	P = r
y:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
w:
	z = y
	goto v
x:
	P = base.F64_add(r, O)
	goto y
o:
	h = base.I32_trunc_sat_f64_u(aS)
	goto p
f:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	Fn9162(m, b+208, b+112, 261352, 3391224)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
c:
	E = 0
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto z
	}
	j = E
A:
	if j == 0 {
		k = E
		goto B
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = af
B:
	if k == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[62])))
	if int32(uint32(o)>>16) != k {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + ag
	G = o & 65535
	H = G << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aV = *(*float64)(unsafe.Add(a, uint32(F+H+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aV
h:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	I = c + l1
	aW = *(*float64)(unsafe.Add(a, uint32(I)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aW
	L = int64(*(*uint8)(unsafe.Add(a, uint32(I)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	aG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn10157(m, b+224, b+64, 222680, 3391368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn9876(m, b+208, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	if q == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	ae = Fn10003(m, b+96)
	a = m.M
	if ae != 0 {
		goto b
	}
	goto c
z:
	j = base.I32_trunc_sat_f64_u(aU)
	goto A
g:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn9162(m, b+208, b+80, 245448, 3391296)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn9053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, Z, w, e, aa, ab, ac, ad, ae, g, G, af, ag, ah, ai int64
	var aj, ak, H, al, am, an, ao, ap, aq, ar, as, at, I, au, av int64
	var aw, b, ax, f, ay, j, c, az, o, p, J, K, L, k, x, N int32
	var O, y, l, aA, n, q, z, r, aB, aC, aD, aE, P, Q, aF, s int32
	var t, A, R, S, T, U, B, aG, aH, aI, aJ, aK, V, aL, aM, aN int32
	var aO, h, u, C, aP, i, v, d, W, X, Y, D float64
	E = 0
	aw = m.G0
	b = aw - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax != 0 {
		goto q
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l3))) = F
q:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_wrap_i64(Z)
	if uint32(f+-92) <= 4294967283 {
		goto r
	}
	ay = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = j + base.I32_trunc_sat_f64_u(aO)
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(j+(az-o)+-4)))
	if p < ay {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < J {
		l = J
		goto f
	}
	if 83 <= uint32(f) {
		goto s
	}
	k = 1
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < x {
		goto t
	}
	if p < o {
		goto e
	}
	h = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(k)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto i
	}
	y = base.I32_trunc_sat_f64_s(h)
u:
	if -1 < y {
		l = y
		goto f
	}
e:
	Fn10017(m, 42, 52488)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 55104)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 52456)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA != 6 {
		goto v
	}
	if l == 0 {
		goto j
	}
	n = f & 255
	q = l + 1
	z = l<<3 + -8
w:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	r = q + -2
	u = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = u
	if 80 < n {
		goto x
	}
	if n == 67 {
		goto k
	}
	if base.B2i32(n == 72) == 0 {
		goto l
	}
	C = float64(0)
	w = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aB) <= uint32(r) {
		i = C
		g = w
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aC) <= uint32(r) {
		i = C
		g = w
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+(z+aD))))
	if e == 0 {
		i = C
		g = w
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto y
	}
	i = base.F64_reinterpret_i64(e)
	g = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = i
h:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = u
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	Fn9933(m, b+176, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(I+-1) {
		goto z
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto c
	}
	D = u
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 240
	return
s:
	if !(85 <= uint32(f)) {
		k = 2
		goto g
	}
	if !(87 <= uint32(f)) {
		k = 4
		goto g
	}
	if f == 90 {
		goto A
	}
	K = 8
B:
	if f == 89 {
		goto C
	}
	L = K
D:
	k = L
	goto g
A:
	K = 4
	goto B
C:
	L = 2
	goto D
t:
	if p < x*k+o {
		goto e
	}
	l = x
	goto f
i:
	if base.F64_lt(h, float64(0)) != 0 {
		goto E
	}
	N = 2147483647
F:
	if base.F64_ne(h, h) != 0 {
		goto G
	}
	O = N
H:
	y = O
	goto u
E:
	N = -2147483648
	goto F
G:
	O = 0
	goto H
j:
	D = float64(-1)
	goto m
l:
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	Fn9290(m, b+192, b+112, b+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	goto h
I:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != -1 {
		B = Q
		goto n
	}
	v = float64(0)
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(j+(aF-s)+-4)))
	if t < 0 {
		d = v
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < A {
		goto J
	}
	if t < s {
		d = v
		goto d
	}
	R = t - s
	if 0 <= R {
		S = R
		goto o
	}
	d = v
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	B = base.I32_trunc_sat_f64_s(d)
n:
	if uint32(r) < uint32(B) {
		goto K
	}
	W = float64(0)
	G = 0
L:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = W
	goto h
y:
	if e&4398046511104 == 0 {
		goto M
	}
	P = b + 192
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+192))
	i = aP
	g = ae
	goto b
k:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn9060(m, b+208, b+144, b+128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto h
x:
	if n == 81 {
		goto I
	}
	if base.B2i32(n == 195) == 0 {
		goto l
	}
	goto k
a:
	return
M:
	i = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	g = int64(uint64(e)>>43) & 255
	goto b
o:
	d = base.F64_convert_i32_u(S)
	goto d
J:
	if t < A+s {
		d = v
		goto d
	}
	S = A
	goto o
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto N
	}
	T = 2147483647
O:
	if base.F64_ne(d, d) != 0 {
		goto P
	}
	U = T
Q:
	B = U
	goto n
N:
	T = -2147483648
	goto O
P:
	U = 0
	goto Q
K:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j+(q+aG)+2))))
	W = base.F64_convert_i32_u(aH)
	G = 1
	goto L
c:
	V = q + -1
	if 1 < uint32(V) {
		q = V
		z = z + -8
		goto w
	}
	goto j
z:
	if I == 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aK = Fn10003(m, b)
	a = m.M
	if aK != 0 {
		D = u
		goto m
	}
	goto c
	goto c
}
func Fn9429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, c, d, V, n, o, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var p, q, r, s, t, af, ag, ah, ai, aj, u, v, w, x, ak, e int32
	var y, z, al, A, h, i, j, B, k, am, an int32
	var ao, ap, aq, ar, as, C, D, f, at, au, av, aw, E, F, g, ax float64
	var ay, az, aA, aB, G, aC, aD, aE, aF, aG, l, H, aH, I, J, aI int64
	var aJ, aK, K, aL, aM, L, aN, aO, aP, aQ, N, O, aR, aS, aT, P int64
	var aU, aV, Q, aW, aX, aY, aZ, a0, R, S, a1, a2, a3, a4, T int64
	U = m.G0
	b = U - 272
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = c + base.I32_trunc_sat_f64_u(ao)
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + V
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	X = Fn9426(m, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(X)
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Z = Fn8756(m, b+160, b+144, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+W+Z<<2))) = -1
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H = l & 4294967295
	if H != 4 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4620693217682128896
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = I & 4294967295
	if J == 4 {
		K = J
		goto i
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	Fn9067(m, b+224, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+232)))
	K = aK
i:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn9067(m, b+256, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	if base.I32_wrap_i64(L) != 4 {
		goto c
	}
	if K != 4 {
		goto c
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn9010(m, b+208, 2, ap, aq)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+208))
	D = ar
j:
	f = base.F64_add(D, base.F64_convert_i32_s(o))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto d
	}
	s = base.I32_trunc_sat_f64_s(f)
k:
	*(*int64)(unsafe.Add(a, uint32(c+s))) = -1
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+t)+4))
	if H != 4 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4620693217682128896
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = N & 4294967295
	if O == 4 {
		P = O
		goto n
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	Fn9067(m, b+224, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+232)))
	P = aT
n:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn9067(m, b+256, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	if base.I32_wrap_i64(Q) != 4 {
		goto e
	}
	if P != 4 {
		goto e
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+224))
	au = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn9010(m, b+256, 2, at, au)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	av = *(*float64)(unsafe.Add(a, uint32(b)+208))
	F = av
o:
	g = base.F64_add(F, base.F64_convert_i32_s(af))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto f
	}
	x = base.I32_trunc_sat_f64_s(g)
p:
	*(*int64)(unsafe.Add(a, uint32(c+x))) = -2251799813685248
l:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak + 1
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(e)
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	ax = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	y = Fn10151(m, b+16, b)
	a = m.M
	if y != 2 {
		A = y
		goto q
	}
	if S == 2 {
		goto b
	}
	if S&4294967167 != 67 {
		goto b
	}
	if e != 0 {
		goto b
	}
	z = base.I32_trunc_sat_f64_u(ax)
	if z == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+z)))
	A = base.B2i32(al == 0)
q:
	if A == 0 {
		goto b
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if h <= e {
		k = e
		goto g
	}
	i = e
	j = c + (o + e<<3)
s:
	a4 = *(*int64)(unsafe.Add(a, uint32(j)))
	if a4 != -1 {
		k = i
		goto g
	}
	B = i + 1
	if h != B {
		i = B
		j = j + 8
		goto s
	}
	k = h
g:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 272
	return
a:
	return
e:
	Fn10017(m, 42, 6552)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 6552)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l == 1 {
		p = l3
		goto t
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	Fn9067(m, b+256, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = b + 256
t:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	as = *(*float64)(unsafe.Add(a, uint32(p)))
	C = base.F64_mul(as, float64(8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = C
	D = C
	goto j
d:
	if base.F64_lt(f, float64(0)) != 0 {
		goto u
	}
	q = 2147483647
v:
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	r = q
x:
	s = r
	goto k
u:
	q = -2147483648
	goto v
w:
	r = 0
	goto x
m:
	if l == 1 {
		u = l3
		goto y
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn9067(m, b+256, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = b + 256
y:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	aw = *(*float64)(unsafe.Add(a, uint32(u)))
	E = base.F64_mul(aw, float64(8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = E
	F = E
	goto o
f:
	if base.F64_lt(g, float64(0)) != 0 {
		goto z
	}
	v = 2147483647
A:
	if base.F64_ne(g, g) != 0 {
		goto B
	}
	w = v
C:
	x = w
	goto p
z:
	v = -2147483648
	goto A
B:
	w = 0
	goto C
}
func Fn9644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, o, p, g, z, q, A, B, C, h, r, i, D int32
	var E, F, G, H, I, J, s, K, L, N, O, P, Q int32
	var d, t, R, S, T, U, V, e, W, X, Y, j, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, k, ai, aj, ak, al, am, an, ao, ap, u, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, f, aJ, c, aK, l, aL, n, v float64
	w = m.G0
	b = w - 2480
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	o = 0
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p+g))) = o
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 195 {
		goto f
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = g + base.I32_trunc_sat_f64_u(aH)
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if A < 1 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	f = base.F64_convert_i32_u(B)
	e = 1
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = g + base.I32_trunc_sat_f64_u(aJ)
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = base.I32_wrap_i64(e)
	c = float64(0)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	if r != 72 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	l = base.F64_convert_i32_u(D)
	j = 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if Z != 1 {
		goto g
	}
	if j != 1 {
		goto g
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_lt(aL, l) != 0 {
		goto h
	}
m:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	Fn9877(m, b+368, b+224, b+208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	Fn9643(m, b+2464, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = b + 2480
		return
	}
a:
	return
f:
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	Fn9869(m, b+2464, b+304, b+288)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	f = aI
	e = V
	goto i
k:
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn9872(m, b+2464, b+272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	l = aK
	j = Y
	goto l
h:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = c
	if r != 195 {
		goto d
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(c, base.F64_convert_i32_s(H)) == 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(c))+4)))
	v = base.F64_convert_i32_u(I)
n:
	if e != 1 {
		goto b
	}
	if base.F64_eq(v, f) != 0 {
		goto c
	}
b:
	c = base.F64_add(c, float64(1))
	goto j
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	F = Fn10149(m, b+256, b+240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto m
	}
	goto h
c:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = c
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn9874(m, b+320, b+64, b+48, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9643(m, b+2464, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(c, float64(1))
	goto b
o:
	s = base.I32_wrap_i64(k)
	if s&-129 != 67 {
		goto p
	}
	if i&-129 == 67 {
		goto q
	}
p:
	if s != i {
		goto b
	}
	if i != 4 {
		goto r
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	K = Fn10146(m, b+128, b+112)
	a = m.M
	if K == 0 {
		goto c
	}
	goto b
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn9869(m, b+2464, b+160, b+144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	if k != 1 {
		goto o
	}
	v = n
	goto n
q:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	L = Fn10130(m, b+96, b+80)
	a = m.M
	if L == 0 {
		goto b
	}
	goto c
r:
	if base.I32_trunc_sat_f64_u(n) == base.I32_trunc_sat_f64_u(f) {
		goto c
	}
	goto b
	goto b
}
func Fn9675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, o, p, j, q, g, h, F, G, H, I, J, K int32
	var r, e, L, N, O, s, P, Q, R, t, i, S int32
	var d, T, U, u, v, w, V, W, X, Y, Z, aa, x, ab, ac, ad int64
	var ae, af, ag, ah, ai, f, aj, k, y, ak, al, l, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, c, z, A, aF, B, aG, n, aH float64
	_ = F
	C = m.G0
	b = C - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+304)) < 131073 {
		goto d
	}
	Fn8678(m, b+304)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	o = 0
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p+j))) = o
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(aE)
	g = j + q
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = base.B2i32(h != 72)
	c = float64(0)
m:
	if h != 72 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	A = base.F64_convert_i32_u(G)
o:
	if base.F64_lt(c, A) == 0 {
		goto e
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	if h != 72 {
		goto f
	}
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
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(L) <= uint32(e) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(N) <= uint32(e) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+O+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto q
	}
	n = base.F64_reinterpret_i64(f)
	l = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = n
c:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	i = base.I32_trunc_sat_f64_u(c)
r:
	if 2147483646 < uint32(i) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn10112(m, base.I32_trunc_sat_f64_u(aH), i, b)
	a = m.M
l:
	c = base.F64_add(c, float64(1))
	goto m
a:
	return
e:
	m.G0 = b + 2384
	return
s:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	Fn9878(m, b+2368, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	goto c
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto t
	}
	r = 0
u:
	e = r
	goto p
f:
	if h&-129 != 67 {
		goto s
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn9060(m, b+2368, b+128, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	goto c
v:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	I = Fn10149(m, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto e
	}
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	goto f
n:
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn9872(m, b+2368, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = z
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = v
	if u != v {
		goto v
	}
	A = z
	goto o
t:
	r = -1
	goto u
h:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn9878(m, b+240, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(q)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn9424(m, b+2368, b+64, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	n = aG
	l = al
	goto i
q:
	if f&4398046511104 == 0 {
		goto w
	}
	s = b + 2368
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	B = aF
	k = aj
x:
	if base.I32_wrap_i64(k) != 0 {
		n = B
		l = k
		goto i
	}
	goto b
w:
	B = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	k = int64(uint64(f)>>43) & 255
	goto x
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto y
	}
	t = 0
z:
	i = t
	goto r
y:
	t = -1
	goto z
k:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	Fn9292(m, b+2368, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn17967(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
