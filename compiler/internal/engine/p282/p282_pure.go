package p282

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p281"
	"unsafe"
)

func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, U, r, V, W, X, j, s, Y, Z, aa, k, ab, ac, ad int64
	var ae, af, ag, t, ah, ai, aj, ak, al, am, u, an, ao, ap, aq, ar int64
	var as, at, au, v, w, x, av, n, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	var aI, aJ, aK, aL, g, aM, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	h = l + l1
	aI = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aI
	aJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aK)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683224642977005568
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 732504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn9394(m, b+368, b+296, 2487264, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aL = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	Fn8721(m, c+32, c+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aM))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn10157(m, b+416, b+120, 376, 5506080)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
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
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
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
	av = Fn9997(m, g)
	a = m.M
	n = av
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
func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, o, c, d, O, e, k, P, p, q, r, Q, R int32
	var S, T, s, f, U, g, l, V, t, u, v, W, X, w, h, Y int32
	var i, n, Z, x, y, z, aa, ab, ac, ad int32
	var j, ae, af, ag, ah, ai, aj, A, B, C, D, ak, al, am, an, E int64
	var ao, ap, aq, ar, as, at, F, G, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, H int64
	var aM, aN, I, J, aO, aP, aQ, aR float64
	K = m.G0
	b = K - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(L-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ag == 7 {
		goto h
	}
	d = o
i:
	if d == 0 {
		e = o
		goto j
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = O
j:
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[6])))
	if int32(uint32(k)>>16) != e {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + P
	q = k & 65535
	r = q << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	aN = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aN
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	C = 4683223543465377792
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	Fn9870(m, b+240, b+192, b+176, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn10157(m, b+304, b+144, 141216, 3800256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(E+-1) {
		goto l
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+304))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto e
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad == 0 {
		goto m
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
n:
	m.G0 = b + 2368
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(aM)
	goto i
d:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn9162(m, b+240, b+208, 444072, 3800184)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto k
e:
	s = 0
	aO = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto o
	}
	f = s
p:
	if f == 0 {
		g = s
		goto q
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = U
q:
	if g == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[7])))
	if int32(uint32(l)>>16) != g {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	t = c + V
	u = l & 65535
	v = u << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	aP = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aP
r:
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn9881(m, b+240, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto s
	}
	h = w
t:
	if h == 0 {
		i = w
		goto u
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Y
u:
	if i == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[8])))
	if int32(uint32(n)>>16) != i {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	x = c + Z
	y = n & 65535
	z = y << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	aR = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aR
v:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	Fn10157(m, b+256, b+48, 141216, 3800472)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	if E == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	T = Fn10003(m, b+128)
	a = m.M
	if T == 0 {
		goto b
	}
	goto e
o:
	f = base.I32_trunc_sat_f64_u(aO)
	goto p
f:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	Fn9162(m, b+240, b+112, 444040, 3800328)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto r
s:
	h = base.I32_trunc_sat_f64_u(aQ)
	goto t
g:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	Fn9162(m, b+240, b+64, 443768, 3800400)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto v
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto n
}
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, l, n, L, N, O, o, p, P, Q, q, g, h, e, r int32
	var R, S, s, T, t, U, u, v, w, V, x, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, ah, ai, aj, z, A, i, B, C, ak int32
	var j, al int32
	var c, D, am, f, an, ao, ap, aq, E, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, F, G, k, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, H, I, J, d, aM, aN, aO, aP, aQ int64
	var aR, aS float64
	_, _, _, _, _ = O, Q, R, Y, aa
	K = m.G0
	b = K - 2592
	m.G0 = b
	l = -1
	n = 0
f:
	if l == 1 {
		w = n
		goto b
	}
	if 33030144 <= uint32(b+544) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(L-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = o + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	if o < P {
		t = p
		goto d
	}
	Q = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	if q <= g {
		r = g
		goto g
	}
	h = g
h:
	if h != 0 {
		goto i
	}
	e = 8
j:
	if e < q {
		h = e
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = e
	r = e
g:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	s = Fn8674(m, S, r*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = s
	if s != 0 {
		goto k
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto l
a:
	aj = int32(m.ExcTag)
	aQ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aj == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
b:
	if w != 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	x = V + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(x)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	aR = *(*float64)(unsafe.Add(a, uint32(x)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	Fn10157(m, b+512, b+56, 489584, 4378992)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn9870(m, l0, b+40, b+24, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = Z + -1
	m.G0 = b + 2592
	return
d:
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	u = U + t*164 + -164
	v = b + 252
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = 0
	goto b
k:
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	t = T
	goto d
i:
	e = h << 1
	goto j
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = ab + -1
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ac + l1
	aS = *(*float64)(unsafe.Add(a, uint32(y)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aS
	E = int64(*(*uint8)(unsafe.Add(a, uint32(y)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	Fn10157(m, b+512, b+232, 487344, 4379064)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if as&4294967167 != 67 {
		goto r
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
s:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az&4294967167 != 67 {
		goto t
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
u:
	F = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4687006138342834176
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4692377252644519936
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4687074857819570176
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	Fn10143(m, b+464, 5, b+320)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	Fn9870(m, b+448, b+184, b+168, b+152)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	Fn9118(m, b+304, b+136, b+120, b+104, b+88)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	Fn10015(m, b+72)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto m
r:
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	Fn9072(m, b+416, b+216)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
t:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	Fn9072(m, b+400, b+200)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto u
n:
	z = int32(aQ)
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	B = b + 252
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if C == 0 {
		goto e
	}
	if B == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak == B {
		goto v
	}
	j = 0
w:
	if j != 0 {
		goto x
	}
	Fn66(m, i, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	l = j
	n = A
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j = C
	goto w
}
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, p, c, e, N, f, l, O, q, r, s, P, Q int32
	var R, t, g, S, h, n, T, u, v, w, U, V, W, X, x, i int32
	var Y, j, o, Z, y, z, A, aa, ab, ac int32
	var d, ad, ae, af, ag, B, C, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, D, E, k, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, F, G, H, I, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO float64
	J = m.G0
	b = J - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(K-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad == 7 {
		goto g
	}
	e = p
h:
	if e == 0 {
		f = p
		goto i
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = N
i:
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(l)>>16) != f {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + O
	r = l & 65535
	s = r << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	aK = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aK
j:
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn9881(m, b+368, b+224, b+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn9907(m, b+336, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	t = 0
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap == 7 {
		goto k
	}
	g = t
l:
	if g == 0 {
		h = t
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = S
m:
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[13])))
	if int32(uint32(n)>>16) != h {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + T
	v = n & 65535
	w = v << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	aM = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aM
n:
	D = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	Fn9876(m, b+304, b+160, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if W == 0 {
		goto o
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn9166(m, b+288, b+96, 141216, b+80, 3105168, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB == 7 {
		goto p
	}
	i = x
q:
	if i == 0 {
		j = x
		goto r
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Y
r:
	if j == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[14])))
	if int32(uint32(o)>>16) != j {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + Z
	z = o & 65535
	A = z << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aO = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aO
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = 4682098193314349056
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aJ)
	goto h
c:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn9162(m, b+336, b+240, 244960, 3105024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(aL)
	goto l
d:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	Fn9162(m, b+288, b+176, 269568, 3105096)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = base.I32_trunc_sat_f64_u(aN)
	goto q
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9162(m, b+288, b+64, 245008, 3105240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, D, E, F, i, g, G, H, I, j, c, k, J int32
	var K, L, N, O int32
	var d, l, P, Q, n, R, S, T, U, V, W, o, h, p, X, Y int64
	var Z, aa, q, r, s, e, t, ab, u, v, f, w, ac, ad, x, ae int64
	var af, ag, ah, ai, aj, ak, al, am, y int64
	var an, z, ao, ap, aq, ar, as, at, au, av, aw float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if l == d {
		goto c
	}
	if l != 7 {
		goto e
	}
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto c
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	Fn10157(m, b+480, b+272, 111736, 5860032)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+488))
	z = *(*float64)(unsafe.Add(a, uint32(b)+480))
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	Fn10157(m, b+496, b+256, 139696, 5860104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+496))
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	Fn10157(m, b+480, b+240, 622176, 5860176)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+480))
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	g = i + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ar = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ar
	p = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn9876(m, b+464, b+224, b+208, b+192, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if q == 0 {
		goto d
	}
	if q != 7 {
		goto f
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = z
	r = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	Fn8869(m, b+400, b+160, b+144, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	au = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	Fn8869(m, b+400, b+112, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	j = 6
	Fn9120(m, b+432, j)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(b)+432))
	c = i + base.I32_trunc_sat_f64_u(aw)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ap
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = at
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = au
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = av
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if k != 0 {
		goto g
	}
	J = Fn10115(m, 842320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(J)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9394(m, b+400, b+64, 2538888, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn9901(m, b+400, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 2560
		return
	}
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto h
}
func Fn1617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, h, d, e, D, f, g int32
	var E, i, j, k, F, G, H, I, l, J, K, L, N int32
	var c, O, P, Q, R, n, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var o, as, at, au, p, q, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, r int64
	var s, t, aH, aI, aJ float64
	u = m.G0
	b = u - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(v-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	Fn10157(m, b+432, b+320, 133880, 3609960)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	Fn1615(m, b+2496, b+304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(n+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto b
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto h
	}
	e = h
i:
	if e == 0 {
		f = h
		goto j
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = D
j:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[18])))
	if int32(uint32(g)>>16) != f {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + E
	j = g & 65535
	k = j << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ad
	aI = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = aI
f:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	Fn10157(m, b+368, b+208, 133880, 3610248)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn9876(m, b+2496, b+192, b+176, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
k:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2512
	return
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	l = I + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	aJ = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn10157(m, b+384, b+128, 376, 3610320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn8763(m, b+352, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	q = 4687670243366010880
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn9218(m, b+368, b+96, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn9876(m, b+2496, b+48, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
b:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	Fn10157(m, b+416, b+272, 133880, 3610032)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Fn10157(m, b+400, b+256, 97528, 3610104)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	C = Fn10129(m, b+240, 102344, 23)
	a = m.M
	if C == 0 {
		goto l
	}
	goto d
g:
	if n == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	z = Fn10003(m, b+288)
	a = m.M
	if z != 0 {
		goto d
	}
	goto b
h:
	e = base.I32_trunc_sat_f64_u(aH)
	goto i
e:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	Fn9162(m, b+2496, b+224, 245352, 3610176)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, j, k, i, e, L, N, O, P, c, l, Q int32
	var f, R, S, T, n, U, V, W, o, X, Y, Z, p, aa int32
	var d, q, r, ab, ac, s, t, u, ad, ae, af, ag, g, ah, v, ai int64
	var aj, w, x, y, ak, al, am, an, h, ao, z, ap, aq, A, B, C int64
	var ar, as, at, au, D, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, E, aE, aF, F, aG, aH, G float64
	H = m.G0
	b = H - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(I-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	K = 3
	j = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[20]))))
	i = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if uint32(L) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))) = e + k
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	O = 72
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(e)>>4)))) = uint8(O)
	c = e
d:
	l = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Q + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	Fn9878(m, b+528, b+304, b+288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_wrap_i64(s) != 4 {
		goto e
	}
	t = 4679239875398991872
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	Fn9070(m, b+448, 3, b+256, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+448))
	E = aC
f:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_mul(E, float64(255))
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn10112(m, c, 0, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn9878(m, b+512, b+208, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(w) != 4 {
		goto g
	}
	x = 4679239875398991872
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn9070(m, b+448, 3, b+160, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+448))
	F = aE
h:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_mul(F, float64(255))
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	Fn10112(m, c, 1, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	z = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Fn9878(m, b+496, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(A) != 4 {
		goto i
	}
	B = 4679239875398991872
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn9070(m, b+448, 3, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+448))
	G = aG
j:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_mul(G, float64(255))
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(c)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2592
	return
a:
	return
c:
	P = Fn10019(m, k, 72)
	a = m.M
	c = P
	goto d
e:
	if s == 1 {
		n = b + 528
		goto m
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	Fn9067(m, b+448, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = b + 448
m:
	aD = *(*float64)(unsafe.Add(a, uint32(n)))
	E = base.F64_div(aD, float64(65535))
	goto f
g:
	if w == 1 {
		o = b + 512
		goto n
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9067(m, b+448, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = b + 448
n:
	aF = *(*float64)(unsafe.Add(a, uint32(o)))
	F = base.F64_div(aF, float64(65535))
	goto h
i:
	if A == 1 {
		p = b + 496
		goto o
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	Fn9067(m, b+448, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = b + 448
o:
	aH = *(*float64)(unsafe.Add(a, uint32(p)))
	G = base.F64_div(aH, float64(65535))
	goto j
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto l
}
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, b, H, I, l, d, e, J, f, j, K, n, o, p, L, N int32
	var O, q, g, P, h, k, Q, r, s, t, R, S, u, T, i, U int32
	var v, V, W, X int32
	var c, Y, Z, aa, ab, w, x, ac, ad, ae, af, ag, ah, ai, aj, y int64
	var ak, al, am, an, ao, ap, z, A, B, aq, ar, C, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, D int64
	var aF, aG, E, F, aH, aI, aJ, aK, aL float64
	G = m.G0
	b = G - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(H-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = 0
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
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
		goto g
	}
	e = l
h:
	if e == 0 {
		f = l
		goto i
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = J
i:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[24])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	n = d + K
	o = j & 65535
	p = o << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	aG = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aG
j:
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	Fn9933(m, b+288, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(y+-1) {
		goto k
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+288))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
b:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2464
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aF)
	goto h
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	Fn9162(m, b+304, b+256, 261832, 2985576)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
e:
	q = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if am == 7 {
		goto l
	}
	g = q
m:
	if g == 0 {
		h = q
		goto n
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = P
n:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[25])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + Q
	s = k & 65535
	t = s << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	aI = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aI
o:
	z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn10157(m, b+368, b+128, 245448, 2985720)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = d + l1
	aJ = *(*float64)(unsafe.Add(a, uint32(u)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aJ
	B = int64(*(*uint8)(unsafe.Add(a, uint32(u)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	Fn10157(m, b+336, b+112, 238328, 2985792)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+320, 2)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(b)+320))
	i = d + base.I32_trunc_sat_f64_u(aL)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aK
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(U)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if v != 0 {
		goto p
	}
	V = Fn10115(m, 261856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	Fn9394(m, b+304, b+96, 2210496, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
q:
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9933(m, b+304, b+64, b+48, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
k:
	if y == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	O = Fn10003(m, b+160)
	a = m.M
	if O == 0 {
		goto b
	}
	goto e
l:
	g = base.I32_trunc_sat_f64_u(aH)
	goto m
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	Fn9162(m, b+304, b+144, 221424, 2985648)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(v)
	goto q
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, g, c, h, d, r, i, s, t, u, v int32
	var j, w, x, k, y, z, A, e, l, n, B, C, D, E, F, G int64
	var f, H, I, J, K, L, N int64
	var O, P, Q float64
	o = m.G0
	a = o - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(p-(a+336)) < 131073 {
		goto b
	}
	Fn8678(m, a+336)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	c = g + l1
	w = int64(*(*uint8)(unsafe.Add(b, uint32(c)+192)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = w
	O = *(*float64)(unsafe.Add(b, uint32(c)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = O
	x = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	P = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = P
	h = 2
	Fn9120(m, a+288, h)
	b = m.M
	Fn9120(m, a+272, h)
	b = m.M
	Q = *(*float64)(unsafe.Add(b, uint32(a)+272))
	d = g + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(h)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4607182418800017408
	r = 1
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(r)
	i = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[27])))
	if i != 0 {
		goto c
	}
	s = Fn10115(m, 715232)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = k
	y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn9394(m, a+224, a+160, 2472864, a+144)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	l = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	D = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	F = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	Fn9933(m, a+256, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	H = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2384
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(i)
	goto d
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, y, e, z, A, f, B, C, D, g, E, F int32
	var G, d, h, j, k, H, I, J, i, K, L, N int32
	var c, O, P, l, Q, n, R, S, T, U, V, W, X, Y, Z, o int64
	var aa, p, ab, ac, ad, ae, af, q, ag, ah, ai, aj, ak, r, al, s int64
	var am, an, ao, ap, aq, ar, as, at, au, t int64
	var av, aw, ax, ay, az, aA, aB float64
	u = m.G0
	b = u - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(v-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 72 {
		goto d
	}
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(av))+12))
	if z == y {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Fn10157(m, b+528, b+192, 111680, 2980752)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = e + l1
	aw = *(*float64)(unsafe.Add(a, uint32(f)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aw
	l = int64(*(*uint8)(unsafe.Add(a, uint32(f)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	Fn10157(m, b+480, b+176, 246024, 2980824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(f)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ax
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+432, b+160, 245992, 2980896)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn9876(m, b+400, b+144, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2592
	return
a:
	return
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	Fn10157(m, b+416, b+304, 111680, 6198216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	i = J + l1
	aA = *(*float64)(unsafe.Add(a, uint32(i)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aA
	r = int64(*(*uint8)(unsafe.Add(a, uint32(i)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	Fn10157(m, b+384, b+288, 246024, 6198288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(i)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aB
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	Fn10157(m, b+352, b+272, 245992, 6198360)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	Fn9876(m, b+320, b+256, b+240, b+224, b+208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	g = e + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+320)))
	ay = *(*float64)(unsafe.Add(a, uint32(g)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn10157(m, b+512, b+80, 246024, 2980968)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(g)+320)))
	az = *(*float64)(unsafe.Add(a, uint32(g)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn10157(m, b+464, b+64, 245992, 2981040)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	d = Fn10049(m, G, 72)
	a = m.M
	h = e + d
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	j = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d + j
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	ac = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn10109(m, d, k, b+48)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn10109(m, d, 1, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(d)
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	Fn9301(m, b+400, b+j, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var S, a, T, U, V, g, W, X, Y, Z, aa, ab, o, p, ac, q int32
	var r, s, ad, t, u, ae, v, w, x, af, ag, ah, y, ai int32
	var h, z, A, aj, ak, al, B, am, C, an, ao, D, ap, aq, ar, as int64
	var at, au, av, aw, ax, E, i, ay, az, aA, aB, aC, aD, aE, aF, F int64
	var G, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, c, H, j, I, e, J, k, K, aV, d, L float64
	var l, N, f, O, n, P, Q, R float64
	S = m.G0
	a = S - 2464
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(T-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	V = *(*int32)(unsafe.Add(b, _consts[0]))
	g = V + l1
	aQ = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	aR = *(*float64)(unsafe.Add(b, uint32(l7)))
	z = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	A = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = A
	aj = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aj
	Fn10157(m, a+352, a+240, 442360, 3788952)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = al
	Fn10157(m, a+336, a+224, 182800, 3789024)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = aS
	B = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = B
	am = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = am
	aT = *(*float64)(unsafe.Add(b, uint32(a)+336))
	C = *(*int64)(unsafe.Add(b, uint32(a)+344))
	Fn10157(m, a+304, a+208, 442360, 3789096)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ao
	Fn10157(m, a+288, a+192, 442424, 3789168)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.I32_wrap_i64(C) == 4 {
		goto d
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if D&4294967295 != 4 {
		goto e
	}
d:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = as
	Fn9070(m, a+272, 7, a+144, a+128)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+280))
	i = at
f:
	if base.I32_wrap_i64(z) == 4 {
		goto c
	}
	if i&4294967295 == 4 {
		goto c
	}
	if z == 1 {
		d = aR
		goto g
	}
	ay = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = az
	Fn9067(m, a+2448, a+112)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	d = aV
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	if i == 1 {
		v = a + 272
		goto j
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aB
	Fn9067(m, a+2432, a+96)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = a + 2432
j:
	f = *(*float64)(unsafe.Add(b, uint32(v)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
l:
	R = base.F64_convert_i32_s(x & u)
m:
	y = base.F64_gt(R, float64(0))
n:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(y)
	ai = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ai == 0 {
		goto o
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aN
	Fn10004(m, l0, a+16, a)
	b = m.M
p:
	m.G0 = a + 2464
	return
a:
	return
e:
	if C == 1 {
		c = aT
		goto q
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = av
	Fn9067(m, a+2448, a+176)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	c = aU
q:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
s:
	if D == 1 {
		q = a + 288
		goto t
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ax
	Fn9067(m, a+2432, a+160)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = a + 2432
t:
	e = *(*float64)(unsafe.Add(b, uint32(q)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
v:
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_s(s | p)
	i = E
	goto f
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto w
	}
	H = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), H)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto x
	}
	I = j
y:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
w:
	p = o
	goto s
x:
	I = base.F64_add(j, H)
	goto y
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto z
	}
	J = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto A
	}
	K = k
B:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
z:
	s = r
	goto v
A:
	K = base.F64_add(k, J)
	goto B
C:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aJ
	ag = Fn10149(m, a+48, a+32)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = base.B2i32(ag == 1)
	goto n
c:
	aC = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aF
	Fn9070(m, a+2448, 6, a+80, a+64)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	F = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = F
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 0
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = G
	if F != G {
		goto C
	}
	R = Q
	goto m
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto D
	}
	L = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), L)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto E
	}
	N = l
F:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
D:
	u = t
	goto i
E:
	N = base.F64_add(l, L)
	goto F
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		w = 0
		goto G
	}
	O = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), O)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto H
	}
	P = n
I:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
G:
	x = w
	goto l
H:
	P = base.F64_add(n, O)
	goto I
o:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aP
	goto p
}
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var A, a, B, C, D, E, F, G, H, e, I, J, K, f, L, N int32
	var g, O, P, Q, R int32
	var c, h, i, S, T, j, U, V, W, X, k, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, l, n, ah, ai, aj, ak, al, am, o, an, ao, ap int64
	var aq, ar, as, at, p, au, av, q, d, r, s, t, u, aw, ax, v int64
	var w, x, ay, az, aA, aB, y, z float64
	A = m.G0
	a = A - 2608
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(B-(a+560)) < 131073 {
		goto c
	}
	Fn8678(m, a+560)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	h = 4681370866372575232
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h
	Fn9239(m, a+544, a+336, -498112278)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if E != 6 {
		goto g
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = T
	Fn8778(m, a+432, a+240)
	b = m.M
	j = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(j+-1) {
		goto h
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+432))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto d
	}
e:
	N = *(*int32)(unsafe.Add(b, _consts[0]))
	g = N + l1
	o = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	aB = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = o
	an = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	ap = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ar
	Fn9870(m, a+512, a+128, a+112, a+96)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	as = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = at
j:
	p = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if 1 < uint64(p+-1) {
		goto k
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+528))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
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
	af = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ag
	Fn10157(m, a+464, a+320, 96720, 6211968)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(b, uint32(a)+464))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = az
	l = *(*int64)(unsafe.Add(b, uint32(a)+472))
	K = *(*int32)(unsafe.Add(b, _consts[0]))
	f = K + l1
	aA = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	n = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	ah = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	ai = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = n
	ak = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = am
	Fn9876(m, a+528, a+304, a+288, a+272, a+256)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
d:
	W = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = X
	Fn10157(m, a+496, a+208, 96720, 3669000)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	e = H + l1
	ay = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = ay
	k = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = k
	Y = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	ac = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ae
	Fn9876(m, a+512, a+192, a+176, a+160, a+144)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
h:
	if j == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = V
	F = Fn10003(m, a+224)
	b = m.M
	if F == 0 {
		goto e
	}
	goto d
b:
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = r
	s = 4689210246839664640
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	u = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn9118(m, a+416, a+64, a+48, a+32, a+16)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = ax
	Fn10015(m, a)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if p == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = av
	P = Fn10003(m, a+80)
	b = m.M
	if P == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn2654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var S, a, T, U, V, g, W, X, Y, Z, aa, ab, o, p, ac, q int32
	var r, s, ad, t, u, ae, v, w, x, af, ag, ah, y, ai int32
	var h, z, A, aj, ak, al, B, am, C, an, ao, D, ap, aq, ar, as int64
	var at, au, av, aw, ax, E, i, ay, az, aA, aB, aC, aD, aE, aF, F int64
	var G, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, c, H, j, I, e, J, k, K, aV, d, L float64
	var l, N, f, O, n, P, Q, R float64
	S = m.G0
	a = S - 2464
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(T-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	V = *(*int32)(unsafe.Add(b, _consts[0]))
	g = V + l1
	aQ = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	aR = *(*float64)(unsafe.Add(b, uint32(l7)))
	z = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	A = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = A
	aj = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aj
	Fn10157(m, a+352, a+240, 442360, 3788232)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = al
	Fn10157(m, a+336, a+224, 182800, 3788304)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = aS
	B = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = B
	am = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = am
	aT = *(*float64)(unsafe.Add(b, uint32(a)+336))
	C = *(*int64)(unsafe.Add(b, uint32(a)+344))
	Fn10157(m, a+304, a+208, 442360, 3788376)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ao
	Fn10157(m, a+288, a+192, 442424, 3788448)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.I32_wrap_i64(C) == 4 {
		goto d
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if D&4294967295 != 4 {
		goto e
	}
d:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = as
	Fn9070(m, a+272, 7, a+144, a+128)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+280))
	i = at
f:
	if base.I32_wrap_i64(z) == 4 {
		goto c
	}
	if i&4294967295 == 4 {
		goto c
	}
	if z == 1 {
		d = aR
		goto g
	}
	ay = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = az
	Fn9067(m, a+2448, a+112)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	d = aV
g:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
i:
	if i == 1 {
		v = a + 272
		goto j
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aB
	Fn9067(m, a+2432, a+96)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = a + 2432
j:
	f = *(*float64)(unsafe.Add(b, uint32(v)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
l:
	R = base.F64_convert_i32_s(x & u)
m:
	y = base.F64_gt(R, float64(0))
n:
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(y)
	ai = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ai == 0 {
		goto o
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aN
	Fn10004(m, l0, a+16, a)
	b = m.M
p:
	m.G0 = a + 2464
	return
a:
	return
e:
	if C == 1 {
		c = aT
		goto q
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = av
	Fn9067(m, a+2448, a+176)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	c = aU
q:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
s:
	if D == 1 {
		q = a + 288
		goto t
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ax
	Fn9067(m, a+2432, a+160)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = a + 2432
t:
	e = *(*float64)(unsafe.Add(b, uint32(q)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
v:
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_s(s | p)
	i = E
	goto f
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto w
	}
	H = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), H)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto x
	}
	I = j
y:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
w:
	p = o
	goto s
x:
	I = base.F64_add(j, H)
	goto y
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto z
	}
	J = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto A
	}
	K = k
B:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
z:
	s = r
	goto v
A:
	K = base.F64_add(k, J)
	goto B
C:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aJ
	ag = Fn10149(m, a+48, a+32)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = base.B2i32(ag == 1)
	goto n
c:
	aC = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aF
	Fn9070(m, a+2448, 6, a+80, a+64)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	F = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = F
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 0
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = G
	if F != G {
		goto C
	}
	R = Q
	goto m
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto D
	}
	L = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), L)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto E
	}
	N = l
F:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
D:
	u = t
	goto i
E:
	N = base.F64_add(l, L)
	goto F
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		w = 0
		goto G
	}
	O = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), O)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto H
	}
	P = n
I:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
G:
	x = w
	goto l
H:
	P = base.F64_add(n, O)
	goto I
o:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aP
	goto p
}
func Fn2706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var A, b, B, C, i, j, g, k, l, e, D, E, F, n, G, H int32
	var I, J, K, L, N, O, P int32
	var c, f, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, o, p, ag, q, ah, ai, aj, r, s, ak, al, t, u, am int64
	var an, ao, ap, aq, ar, v, as, at int64
	var w, au, d, x, y, z, h float64
	A = m.G0
	b = A - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+304)) < 131073 {
		goto f
	}
	Fn8678(m, b+304)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	w = float64(0)
	if base.F64_gt(l3, w) == 0 {
		h = w
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = base.I32_trunc_sat_f64_u(au)
	g = i + j
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = float64(0)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = d
	if k != 72 {
		goto k
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(d)
l:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(D) <= uint32(e) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(E) <= uint32(e) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+F+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	if base.I32_wrap_i64(p) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(j)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn9424(m, b+240, b+96, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
n:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn10157(m, b+272, b+80, 317016, 4141968)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn10157(m, b+2352, b+64, 97528, 4142040)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	Fn10157(m, b+224, b+48, 453312, 4142112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	Fn2705(m, b+2352, b+32, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(v+-1) {
		goto o
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
p:
	h = float64(1)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2368
	return
a:
	return
q:
	h = float64(0)
	goto g
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = o
	goto d
k:
	if k&-129 != 67 {
		goto r
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn9060(m, b+2352, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	goto e
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto s
	}
	l = 0
t:
	e = l
	goto l
s:
	l = -1
	goto t
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9878(m, b+256, b+128, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
m:
	if f&4398046511104 != 0 {
		n = b + 2352
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
r:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	Fn9878(m, b+2352, b+192, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	goto e
b:
	z = base.F64_add(d, float64(1))
	if base.F64_lt(z, l3) != 0 {
		d = z
		goto j
	}
	goto q
o:
	if v == 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	P = Fn10003(m, b)
	a = m.M
	if P != 0 {
		goto p
	}
	goto b
	goto b
}
func Fn3409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, T, U, r, c, d, V, g, l, W, s, t, u, X int32
	var Y, Z, h, n, aa, v, w, x, ab, ac, y, e, ad, i, o, ae int32
	var z, A, B, C, af, ag, p, ah, j, q, ai, D, E, F, aj, ak int32
	var al, am int32
	var G, an, ao, f, H, ap, aq, ar, as, I, at, au, av, aw, ax, J int64
	var ay, az, aA, aB, K, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var L, N, k, aK, aL, O, P, Q float64
	R = m.G0
	b = R - 2256
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(S-(b+160)) < 131073 {
		goto b
	}
	Fn8678(m, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(G+-1) {
		goto l
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 245872)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(f) == 0 {
		goto m
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = k
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == 7 {
		goto n
	}
	d = r
o:
	if d == 0 {
		g = r
		goto p
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = V
p:
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[29])))
	if int32(uint32(l)>>16) != g {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	s = c + W
	t = l & 65535
	u = t << 3
	*(*int64)(unsafe.Add(a, uint32(s+u+l&65528)+8)) = 0
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))) = uint8(X)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = k
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = I
	if d != 0 {
		goto r
	}
	h = 0
s:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[30])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	v = c + aa
	w = n & 65535
	x = w << 3
	*(*int64)(unsafe.Add(a, uint32(v+x+n&65528)+8)) = 0
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))) = uint8(ab)
t:
	y = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto u
	}
	e = y
v:
	if e == 0 {
		i = y
		goto w
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	i = ad
w:
	if i == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[31])))
	if int32(uint32(o)>>16) != i {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + ae
	A = o & 65535
	B = 3
	C = A << (uint(B) % 32)
	aL = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(z+C+o&65528)+8)) = aL
	*(*uint8)(unsafe.Add(a, uint32(z+A+C&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(B) {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(K+-1) {
		goto x
	}
	O = *(*float64)(unsafe.Add(a, uint32(l4)))
	P = float64(0)
	p = base.F64_gt(O, P) | base.F64_lt(O, P)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 2
	Q = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = Q
	if d != 0 {
		goto y
	}
	j = 0
z:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[32])))
	if int32(uint32(q)>>16) != j {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	D = c + ai
	E = q & 65535
	F = E << 3
	*(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8)) = Q
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))) = uint8(aj)
k:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	m.G0 = b + 2256
	return
l:
	if G == 0 {
		goto d
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	U = Fn10003(m, b+144)
	a = m.M
	if U == 0 {
		goto d
	}
	goto c
m:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = base.I32_trunc_sat_f64_u(k)
	goto o
e:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn9166(m, b+2240, b+128, 241168, b+112, 2975424, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	h = Z
	goto s
f:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Fn9166(m, b+2240, b+96, 245848, b+80, 2975496, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto t
u:
	e = base.I32_trunc_sat_f64_u(aK)
	goto v
g:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn9166(m, b+2240, b+64, 241168, b+48, 2975568, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto h
x:
	if base.B2i32(K == 0) != 0 {
		p = 0
		goto i
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	ag = Fn10003(m, b+32)
	a = m.M
	p = ag
	goto i
y:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = ah
	goto z
j:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn9166(m, b+2240, b+16, 245848, b, 2975640, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, j, c, z, A, B, e, C, n, D, E, F, G int32
	var H int32
	var d, o, p, I, J, K, L, N, O, P, k, q, f, Q, R, S int64
	var T, l, U, V, W, r, X, Y, Z, aa, ab, g, ac, ad, ae, af int64
	var ag, ah, ai, aj, h, ak, al, s, t, i, am, an, ao, ap, aq, ar int64
	var as, at, au, u, av, v, aw, ax, ay, az float64
	w = m.G0
	b = w - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(x-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	as = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = as
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	at = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	I = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	Fn9876(m, b+608, b+352, b+336, b+320, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	au = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = au
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = u
	av = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = av
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	Fn9876(m, b+448, b+288, b+272, b+256, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if l == 0 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if l != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = v
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	ac = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	Fn9933(m, b+448, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn9881(m, l0, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ay
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	az = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = az
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	am = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9933(m, b+448, b+64, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
c:
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	Fn10157(m, b+448, b+224, 111736, 6132912)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+448))
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	Fn9120(m, b+480, 2)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = j + base.I32_trunc_sat_f64_u(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aw
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	n = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	if n != 0 {
		goto f
	}
	D = Fn10115(m, 897112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(D)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	Fn9394(m, b+448, b+208, 2615352, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(n)
	goto g
}
func Fn3678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var U, b, V, W, X, c, t, Y, i, Z, j, l, aa, u, v, w int32
	var ab, x, ac, ad int32
	var ae, af, d, e, f, g, h float64
	var y, ag, ah, z, A, B, C, ai, aj, ak, al, n, k, D, E, F int64
	var am, o, G, H, I, an, p, J, K, L, ao, q, N, O, P, ap int64
	var r, Q, R, S, aq, s, ar, as, at, au, av, aw, ax, ay, T int64
	U = m.G0
	b = U - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(V-(b+208)) < 131073 {
		goto g
	}
	Fn8678(m, b+208)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	t = c + l1
	ae = *(*float64)(unsafe.Add(a, uint32(t)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ae
	y = int64(*(*uint8)(unsafe.Add(a, uint32(t)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn10157(m, b+176, b+72, 6328, 3741720)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ah == 7 {
		goto n
	}
	i = 0
o:
	if i == 0 {
		j = X
		goto p
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Z
p:
	z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	d = *(*float64)(unsafe.Add(a, uint32(l6)))
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	if j == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[36])))
	if int32(uint32(l)>>16) != j {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	u = c + aa
	v = l & 65535
	w = v << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	x = u + w + l&65528 + 8
	n = ai
q:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	h = *(*float64)(unsafe.Add(a, uint32(x)))
	D = C + -1
	if 3 < uint64(D) {
		goto b
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	E = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(E) {
		goto s
	}
	F = E
t:
	o = F
i:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	G = B + -1
	if 3 < uint64(G) {
		goto c
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	H = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(H) {
		goto v
	}
	I = H
w:
	p = I
j:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	J = A + -1
	if 3 < uint64(J) {
		goto d
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto x
	}
	K = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(K) {
		goto y
	}
	L = K
z:
	q = L
k:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	N = z + -1
	if 3 < uint64(N) {
		goto e
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	O = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(O) {
		goto B
	}
	P = O
C:
	r = P
l:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Q = n + -1
	if 3 < uint64(Q) {
		goto f
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	R = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(R) {
		goto E
	}
	S = R
F:
	s = S
m:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	Fn9895(m, b+160, b+40, b+24, b+8, 5, b+88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto G
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
H:
	m.G0 = b + 2256
	return
a:
	return
n:
	i = base.I32_trunc_sat_f64_u(af)
	goto o
h:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	Fn9162(m, b+160, b+56, 430584, 3741792)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+168))
	x = b + 160
	n = al
	goto q
b:
	o = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
I:
	am = Fn9997(m, g)
	a = m.M
	o = am
	goto i
s:
	F = 9221120237041090560
	goto t
c:
	p = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
u:
	if base.F64_ge(f, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
J:
	an = Fn9997(m, f)
	a = m.M
	p = an
	goto j
v:
	I = 9221120237041090560
	goto w
d:
	q = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
x:
	if base.F64_ge(e, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
K:
	ao = Fn9997(m, e)
	a = m.M
	q = ao
	goto k
y:
	L = 9221120237041090560
	goto z
e:
	r = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
A:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	ap = Fn9997(m, d)
	a = m.M
	r = ap
	goto l
B:
	P = 9221120237041090560
	goto C
f:
	s = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto m
D:
	if base.F64_ge(h, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
M:
	aq = Fn9997(m, h)
	a = m.M
	s = aq
	goto m
E:
	S = 9221120237041090560
	goto F
G:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto H
}
func Fn3860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, g, o, j, L, k, l, p, n, c, q, N int32
	var O, r, P, Q, R, S, s, T, U, V, W, i, t, u, X, Y int32
	var h, Z, aa, ab, ac, ad, ae, e, af, ag, ah, ai, f, v, w, aj int64
	var ak, al, am, an, ao, ap, x, y, z, aq, A, ar, as, at, B, au int64
	var av, aw, d, C, ax, ay, az int64
	var D, aA, E, F, G float64
	H = m.G0
	b = H - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(I-(b+384)) < 131073 {
		goto h
	}
	Fn8678(m, b+384)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	K = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	o = g + l1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	D = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_extend_i32_u(j)
	if j == 72 {
		k = K
		goto i
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn9115(m, b+336, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	Fn10116(m, b+160)
	a = m.M
	aA = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = base.I32_trunc_sat_f64_u(aA)
i:
	l = g + k
	p = base.I32_trunc_sat_f64_u(D)
	n = g + p
	c = 0
j:
	if j != 72 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if q <= c {
		goto b
	}
	if uint32(q) <= uint32(c) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(N) <= uint32(c) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+O+c<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	if base.I32_wrap_i64(z) != 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(p)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn9424(m, b+304, b+96, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
m:
	i = c + 1
e:
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	t = 0
	u = Fn10106(m, t, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+u))) = t
	G = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = G
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn9212(m, b+288, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn9894(m, b+288, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		c = i
		goto j
	}
a:
	return
c:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	goto d
b:
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if al != 0 {
		goto n
	}
	if k == 0 {
		goto o
	}
n:
	Fn10117(m)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	Fn9116(m, b+288, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
o:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
q:
	m.G0 = b + 2432
	return
k:
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn9207(m, b+288, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(Q) < 3 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(R) <= 2 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+S)+16))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
g:
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(w+-1) {
		goto s
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+256))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		i = c
		goto e
	}
	goto b
l:
	if e&4398046511104 != 0 {
		r = b + 288
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
f:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	goto g
r:
	if f&4398046511104 != 0 {
		s = b + 256
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
s:
	if w == 0 {
		i = c
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	T = Fn10003(m, b+128)
	a = m.M
	if T == 0 {
		i = c
		goto e
	}
	goto b
p:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto q
}
func Fn4177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, p, l, R, S, c, f, T, U, q, g, V, h int32
	var n, W, r, s, t, X, Y, Z, u, aa, ab, v, w, o, i, ac int32
	var ad, ae, af, d, x, ag, j, y, k, ah, z, ai, aj, ak int32
	var e, A, B, al, am, an, ao, ap, aq, ar, as, C, at, au, av, D int64
	var aw, ax, E, ay, az, aA, aB, aC, F, aD, aE, aF, aG, aH, G, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, H int64
	var I, J, aV, K, L, N, aW, aX, aY float64
	O = m.G0
	b = O - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(P-(b+416)) < 131073 {
		goto d
	}
	Fn8678(m, b+416)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	I = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B != 1 {
		goto g
	}
	if A != 1 {
		goto a
	}
	if base.F64_eq(I, J) != 0 {
		goto c
	}
a:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2464
	return
b:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + l1
	aV = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aV
	C = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	Fn9878(m, b+320, b+208, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(D+-1) {
		goto h
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+320))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto e
	}
	goto a
g:
	p = base.I32_wrap_i64(A)
	l = base.I32_wrap_i64(B)
	if l&-129 != 67 {
		goto i
	}
	if p&-129 == 67 {
		goto j
	}
i:
	if l != p {
		goto a
	}
	if l != 4 {
		goto k
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	R = Fn10146(m, b+272, b+256)
	a = m.M
	if R == 0 {
		goto c
	}
	goto a
j:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	S = Fn10130(m, b+240, b+224)
	a = m.M
	if S == 0 {
		goto a
	}
	goto c
k:
	if base.I32_trunc_sat_f64_u(I) == base.I32_trunc_sat_f64_u(J) {
		goto c
	}
	goto a
e:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	N = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = N
	q = 0
	if E == 7 {
		goto l
	}
	g = q
m:
	if g == 0 {
		h = q
		goto n
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = V
n:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[37])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + W
	s = n & 65535
	t = s << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	aW = *(*float64)(unsafe.Add(a, uint32(r+t+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aW
o:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+Y)))
	u = c + Z
	aX = *(*float64)(unsafe.Add(a, uint32(u)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aX
	F = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn10157(m, b+352, b+144, 302280, 3489072)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = 2
	v = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[20]))))
	o = v * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	if uint32(ac) <= uint32(i) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21]))) = i + w
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = 72
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(i)>>4)))) = uint8(ae)
	d = i
q:
	x = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ag + d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	Fn10109(m, d, 0, b+128)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	y = 1
	Fn10109(m, d, y, b+112)
	a = m.M
	Fn9120(m, b+336, 2)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = c + base.I32_trunc_sat_f64_u(aY)
	ah = 72
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_convert_i32_u(d)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if z != 0 {
		goto r
	}
	ai = Fn10115(m, 305152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(ai)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	Fn9394(m, b+304, b+96, 2223168, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
s:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9933(m, b+304, b+64, b+48, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
h:
	if D == 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	U = Fn10003(m, b+176)
	a = m.M
	if U == 0 {
		goto a
	}
	goto e
l:
	g = base.I32_trunc_sat_f64_u(N)
	goto m
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	Fn9162(m, b+304, b+160, 245448, 3489000)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto o
p:
	af = Fn10019(m, w, 72)
	a = m.M
	d = af
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(z)
	goto s
}
func Fn4296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var s, a, t, u, v, w, x, y, z, A, B, C, D, E, k, F int32
	var G, H, e, I, l, J int32
	var c, h, K, d, n, L, N, O, P, Q, R, S, T, U, V, W int64
	var X, o, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, p, ak int64
	var al, am, an, ao, ap, aq, ar, as, i, at, au, av, aw, ax, ay int64
	var az, q, f, g, r, aA, aB, aC, j float64
	s = m.G0
	a = s - 2496
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(t-(a+432)) < 131073 {
		goto c
	}
	Fn8678(m, a+432)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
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
	v = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if v != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(l3))) = 4621819117588971520
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = 4694608367895707648
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 0
	K = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	az = *(*float64)(unsafe.Add(b, uint32(l3)))
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	q = float64(0)
	d = h
	f = q
	g = q
f:
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = g
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = n
	if K != n {
		goto g
	}
	if base.F64_lt(g, az) != 0 {
		goto d
	}
h:
	if d&-129 != 67 {
		goto i
	}
	e = -32
j:
	I = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[39])))
	if I != base.I32_trunc_sat_f64_u(f) {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[40]))) = 0
k:
	l = e + 4
	if l != 0 {
		e = l
		goto j
	}
i:
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = f
	J = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if J == 0 {
		goto l
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aw
	Fn10004(m, l0, a+240, a+224)
	b = m.M
m:
	m.G0 = a + 2496
	return
a:
	return
d:
	Q = *(*int64)(unsafe.Add(b, _consts[41]))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Q
	R = *(*int64)(unsafe.Add(b, _consts[42]))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = R
	Fn10157(m, a+384, a+208, 432344, 5516160)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	Fn10157(m, a+368, a+192, 458096, 5516232)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = X
	Fn9881(m, a+352, a+176, a+160)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 1
	C = *(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[43])))
	r = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = r
	o = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if base.I32_wrap_i64(o) != 4 {
		goto n
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	Fn9070(m, a+320, 2, a+128, a+112)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
o:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = af
	Fn9075(m, a+304, a+96)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aj
	Fn9060(m, a+288, a+80, a+64)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if d&4294967167 != 67 {
		goto p
	}
	if p&4294967167 != 67 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	Fn10122(m, a+2480, a+16, a)
	b = m.M
q:
	as = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	aC = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	i = as
	j = aC
r:
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = j
	d = i
	f = j
	g = base.F64_add(g, float64(1))
	goto f
g:
	L = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = P
	x = Fn10149(m, a+272, a+256)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != -1 {
		goto h
	}
	goto d
n:
	if o == 1 {
		k = a + 352
		goto s
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ad
	Fn9067(m, a+2480, a+144)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = a + 2480
s:
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = 1
	aA = *(*float64)(unsafe.Add(b, uint32(k)))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_mul(aA, r)
	goto o
b:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ar
	Fn9559(m, a+2480, a+48, a+32)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto q
p:
	if d != 1 {
		goto b
	}
	if p != 1 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+288))
	i = 1
	j = base.F64_add(f, aB)
	goto r
l:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ay
	goto m
}
func Fn4902(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y int32
	var c, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, f, g, d, h, aq int64
	var ar, e, as, at, au, av int64
	i = m.G0
	a = i - 2592
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(j-(a+544)) < 131073 {
		goto b
	}
	Fn8678(m, a+544)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if l != 5 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4691297532226043904
e:
	m.G0 = a + 2592
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	Fn10157(m, a+528, a+176, 128016, 6057384)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	Fn10157(m, a+512, a+160, 222232, 6057456)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if D&4294967167 != 67 {
		goto f
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = F
g:
	I = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = L
	Fn10157(m, a+480, a+128, 128016, 6057528)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	Fn10157(m, a+464, a+112, 222240, 6057600)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if P&4294967167 != 67 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = R
i:
	U = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Fn10157(m, a+432, a+80, 128040, 6057672)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	Fn10157(m, a+416, a+64, 222232, 6057744)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if aa&4294967167 != 67 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ac
k:
	af = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ai
	Fn10157(m, a+384, a+32, 128040, 6057816)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ak
	Fn10157(m, a+368, a+16, 222240, 6057888)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if al&4294967167 != 67 {
		goto l
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = an
c:
	f = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	aq = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	e = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e
	as = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	au = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	Fn10143(m, l0, 9, a+192)
	b = m.M
	goto e
f:
	G = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = H
	Fn9072(m, a+448, a+144)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	S = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = T
	Fn9072(m, a+400, a+96)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto i
j:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ae
	Fn9072(m, a+352, a+48)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
l:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ap
	Fn9072(m, a+336, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, l, c, e, F, f, i, G, n, o, p, H, q int32
	var g, I, h, j, J, r, s, t, K, L, N, O, P, Q, k, R int32
	var S, T, U, V, W int32
	var d, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, u int64
	var v, al, am, w, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var x, az, aA, aB, aC, y, z, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, A, B float64
	C = m.G0
	b = C - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(D-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto h
	}
	e = l
i:
	if e == 0 {
		f = l
		goto j
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = F
j:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + G
	o = i & 65535
	p = o << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	aI = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aI
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	q = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad == 7 {
		goto l
	}
	g = q
m:
	if g == 0 {
		h = q
		goto n
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = I
n:
	if h == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[45])))
	if int32(uint32(j)>>16) != h {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + J
	s = j & 65535
	t = s << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	aK = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aK
o:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	aL = *(*float64)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aL))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(N)
	k = b + 288
f:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	aM = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_add(aM, float64(-1))
q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn9878(m, b+320, b+128, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn10157(m, b+304, b+96, 267024, 3076224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn9881(m, l0, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(x+-1) {
		goto r
	}
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto b
	}
g:
	m.G0 = b + 2384
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aH)
	goto i
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	Fn9162(m, b+256, b+224, 97064, 3076080)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aJ)
	goto m
e:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	Fn9162(m, b+256, b+208, 97064, 3076152)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
p:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	Fn9872(m, b+288, b+192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if base.I32_wrap_i64(u) != 4 {
		goto s
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	Fn9070(m, b+272, 1, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
s:
	if u == 1 {
		k = b + 288
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	Fn9067(m, b+256, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = b + 256
	goto f
b:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn10157(m, b+256, b+32, 267064, 3076296)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9881(m, b+256, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto g
r:
	if x == 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	U = Fn10003(m, b+48)
	a = m.M
	if U != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, o, c, d, S, f, j, T, p, q int32
	var r, s, U, V, W, X, Y, t, u, e, Z, g, k, aa, v, w int32
	var x, y, ab, ac int32
	var z, A, B, ad, ae, af, C, ag, ah, D, ai, E, aj, ak, al, am int64
	var h, an, ao, ap, aq, F, G, ar, as, l, at, H, I, au, av, aw int64
	var J, ax, ay, i, az, aA, aB, aC, aD, K int64
	var aE, aF, aG, aH, aI, n, aJ float64
	L = m.G0
	b = L - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(N-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto g
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	B = 4691376697063243776
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	Fn9303(m, b+352, b+240, b+224, -1075212282)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if af != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(aE, float64(1))
i:
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto j
	}
	d = o
k:
	if d == 0 {
		f = o
		goto l
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	f = S
l:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[46])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	T = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + T
	q = j & 65535
	r = 3
	s = q << (uint(r) % 32)
	aG = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(p+s+j&65528)+8)) = aG
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < uint32(r) {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn9870(m, b+2432, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	G = 4691376697063243776
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	Fn9303(m, b+2432, b+96, b+80, -1075212282)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	at = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	if base.I32_wrap_i64(l) != 4 {
		goto m
	}
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn9070(m, b+2432, 1, b+48, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	i = aw
	n = aH
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = n
	u = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto o
	}
	e = u
p:
	if e == 0 {
		g = u
		goto q
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	g = Z
q:
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[47])))
	if int32(uint32(k)>>16) != g {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + aa
	w = k & 65535
	x = 3
	y = w << (uint(x) % 32)
	*(*float64)(unsafe.Add(a, uint32(v+y+k&65528)+8)) = n
	*(*uint8)(unsafe.Add(a, uint32(v+w+y&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(x) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
b:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2448
	return
a:
	return
g:
	Fn10017(m, 42, 96824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn9558(m, b+320, b+208, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	d = base.I32_trunc_sat_f64_u(aF)
	goto k
d:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn9166(m, b+2432, b+176, 444304, b+160, 5558568, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
m:
	J = 1
	if l == J {
		t = b + 352
		goto r
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	Fn9067(m, b+2432, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = b + 2432
r:
	aI = *(*float64)(unsafe.Add(a, uint32(t)))
	i = J
	n = base.F64_add(aI, float64(-1))
	goto n
o:
	e = base.I32_trunc_sat_f64_u(aJ)
	goto p
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9166(m, b+2432, b+16, 444304, b, 5558640, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, U, r, V, W, X, j, s, Y, Z, aa, k, ab, ac, ad int64
	var ae, af, ag, t, ah, ai, aj, ak, al, am, u, an, ao, ap, aq, ar int64
	var as, at, au, v, w, x, av, n, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	var aI, aJ, aK, aL, g, aM, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	h = l + l1
	aI = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aI
	aJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aK)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694478831682060288
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 732536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn9394(m, b+368, b+296, 2487336, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aL = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	Fn8721(m, c+32, c+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aM))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn10157(m, b+416, b+120, 376, 5506152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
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
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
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
	av = Fn9997(m, g)
	a = m.M
	n = av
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
func Fn5454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, C, D, j, d, E, F, k, g, G, H, e, I int32
	var J, K, l, L, N, O, n, h, P, Q, f int32
	var c, R, S, T, U, o, V, p, W, X, q, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, r, ak, al, am, an, ao, ap, aq, ar int64
	var s, t, as, at, au, av, aw, ax, ay, az int64
	var aA, u, v, i, w, aB, aC, x, y float64
	z = m.G0
	b = z - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(A-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	Fn10157(m, b+464, b+272, 183536, 6018000)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	Fn10157(m, b+448, b+256, 593888, 6018072)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	aA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aA
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	u = *(*float64)(unsafe.Add(a, uint32(b)+448))
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	Fn10157(m, b+416, b+240, 183536, 6018144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Fn10157(m, b+400, b+224, 593888, 6018216)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	v = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if p != 1 {
		goto e
	}
	e = base.B2i32(q == 1) & base.F64_eq(u, v)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	i = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	w = float64(0)
	if base.F64_gt(i, w)|base.F64_lt(i, w) != 0 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn10157(m, b+384, b+144, 183536, 6018288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn10157(m, b+368, b+128, 593888, 6018360)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aB
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	l = j + K
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	aC = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aC
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn10157(m, b+320, b+112, 183536, 6018432)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn10157(m, b+304, b+96, 593888, 6018504)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn9900(m, b+288, b+80, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+368))
	s = *(*int64)(unsafe.Add(a, uint32(b)+296))
	y = *(*float64)(unsafe.Add(a, uint32(b)+288))
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if t != 1 {
		goto g
	}
	f = base.B2i32(s == 1) & base.F64_eq(x, y)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(f)
f:
	m.G0 = b + 2528
	return
a:
	return
e:
	k = base.I32_wrap_i64(q)
	g = base.I32_wrap_i64(p)
	if g&-129 != 67 {
		goto h
	}
	if k&-129 == 67 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
		G = Fn10130(m, b+176, b+160)
		a = m.M
		e = G
		goto b
	}
h:
	if g != k {
		e = 0
		goto b
	}
	if g == 4 {
		ac = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
		H = Fn10146(m, b+208, b+192)
		a = m.M
		e = base.B2i32(H == 0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(v))
	goto b
g:
	n = base.I32_wrap_i64(s)
	h = base.I32_wrap_i64(t)
	if h&-129 != 67 {
		goto i
	}
	if n&-129 == 67 {
		as = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
		at = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
		au = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b))) = au
		av = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
		P = Fn10130(m, b+16, b)
		a = m.M
		f = P
		goto c
	}
i:
	if h != n {
		f = 0
		goto c
	}
	if h == 4 {
		aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
		Q = Fn10146(m, b+48, b+32)
		a = m.M
		f = base.B2i32(Q == 0)
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(x) == base.I32_trunc_sat_f64_u(y))
	goto c
}
func Fn5460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var p, a, q, r, s, g, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F int32
	var c, h, G, e, H, I, J, K, i, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, d, af, ag, ah int64
	var ai, aj, ak, al, am, an, j, k, f, l, ao, ap, aq, ar, as, at int64
	var au, av int64
	var aw, n, o float64
	_ = C
	p = m.G0
	a = p - 2640
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(q-(a+592)) < 131073 {
		goto b
	}
	Fn8678(m, a+592)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	g = s + l2
	h = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	aw = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = h
	G = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = G
	Fn10157(m, a+560, a+256, 104176, 2898312)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	H = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = K
	Fn9870(m, a+416, a+240, a+224, a+208)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(i+-1) {
		goto e
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+416))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto c
	}
d:
	S = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = T
	Fn10157(m, a+528, a+160, 111736, 2898456)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = V
	Fn10157(m, a+512, a+144, 368, 2898528)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if W&4294967167 != 67 {
		goto f
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = Y
g:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ae
	Fn10157(m, a+480, a+112, 161104, 2898600)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, _consts[49]))
	C = Fn10113(m, B+1077, l2)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	af = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ai
	Fn5460(m, a+448, a+96, l2, a+80, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if aj&4294967167 != 67 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = al
i:
	j = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = k
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = l
	ao = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	Fn10143(m, a+544, 5, a+272)
	b = m.M
j:
	F = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if F == 0 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = as
	at = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = at
	Fn10004(m, l0, a+16, a)
	b = m.M
l:
	m.G0 = a + 2640
	return
a:
	return
c:
	O = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = P
	Fn10157(m, a+528, a+176, 368, 2898384)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = R
	goto j
e:
	if i == 0 {
		goto d
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = N
	v = Fn10003(m, a+192)
	b = m.M
	if v == 0 {
		goto d
	}
	goto c
f:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	Fn9072(m, a+464, a+128)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	am = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = an
	Fn9072(m, a+352, a+32)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
k:
	au = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(l0))) = av
	goto l
}
func Fn6069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, l, e, f, A, g, h, B, n, o, p, C, D int32
	var E, F, G, H, I, J, K, L, N int32
	var d, O, P, Q, R, S, T, i, j, U, V, W, X, q, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, r, an, ao int64
	var ap, aq, s, t, k, ar, as, c, u, v, w, at, au, av, aw int64
	var ax, ay, az, aA float64
	x = m.G0
	b = x - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(y-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q == 7 {
		goto f
	}
	f = l
g:
	if f == 0 {
		g = l
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = A
h:
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[50])))
	if int32(uint32(h)>>16) != g {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	n = e + B
	o = h & 65535
	p = o << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = R
	ay = *(*float64)(unsafe.Add(a, uint32(n+p+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = ay
i:
	i = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Fn9870(m, l0, b+208, b+192, b+176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto j
	}
	if q != 7 {
		goto d
	}
	az = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(az) != 0 {
		goto d
	}
j:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn10157(m, b+464, b+160, 111736, 5892360)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aa&4294967167 != 67 {
		goto k
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ac
l:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	Fn10157(m, b+432, b+128, 128032, 5892432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if H != 5 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4695663349302558720
e:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
n:
	s = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4695663143144128512
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	Fn10143(m, b+400, 5, b+304)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	w = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn9118(m, b+288, b+64, b+48, b+32, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn10015(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	f = base.I32_trunc_sat_f64_u(ax)
	goto g
c:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn9162(m, b+2528, b+224, 863304, 5892288)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
d:
	m.G0 = b + 2544
	return
k:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn9072(m, b+2528, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
o:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	Fn9072(m, b+384, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
m:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn10157(m, b+416, b+112, 128032, 5892504)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn6065(m, b+2528, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = aA
	if r&4294967167 != 67 {
		goto o
	}
	goto e
	goto e
}
func Fn6077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, R, S, T, j, d, e, U int32
	var f, g, V, k, l, n, W, X int32
	var c, o, p, Y, Z, q, aa, ab, r, s, ac, ad, ae, af, h, ag int64
	var ah, ai, t, u, aj, ak, i, al, am, an, v, w, ao, ap, x, aq int64
	var ar, as, at, au, av, y, z, aw, ax, ay, az, aA, aB int64
	var A, B, C, D, E, F, G, H, aC, aD float64
	I = m.G0
	b = I - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(J-(b+384)) < 131073 {
		goto f
	}
	Fn8678(m, b+384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	o = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	Fn9906(m, b+368, b+224, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(q+-1) {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto b
	}
g:
	h = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	if 1 < uint64(h+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+368))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
h:
	i = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	if 1 < uint64(i+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+352))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto d
	}
i:
	m.G0 = b + 2432
	return
a:
	return
b:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	s = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	Fn9906(m, b+352, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	goto g
m:
	if q == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	N = Fn10003(m, b+192)
	a = m.M
	if N != 0 {
		goto g
	}
	goto b
c:
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	u = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn9906(m, b+352, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
n:
	if h == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	P = Fn10003(m, b+144)
	a = m.M
	if P != 0 {
		goto h
	}
	goto c
d:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	w = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn9906(m, b+336, b+80, b+64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(x+-1) {
		goto p
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+336))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto j
	}
e:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto i
o:
	if i == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	R = Fn10003(m, b+96)
	a = m.M
	if R != 0 {
		goto i
	}
	goto d
j:
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as == 7 {
		goto q
	}
	e = j
r:
	if e == 0 {
		f = j
		goto s
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = U
s:
	if f == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[51])))
	if int32(uint32(g)>>16) != f {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + V
	l = g & 65535
	n = l << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	aD = *(*float64)(unsafe.Add(a, uint32(k+n+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aD
l:
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn9881(m, b+240, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	goto e
p:
	if x == 0 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	T = Fn10003(m, b+48)
	a = m.M
	if T == 0 {
		goto e
	}
	goto j
q:
	e = base.I32_trunc_sat_f64_u(aC)
	goto r
k:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn9162(m, b+240, b+32, 267976, 3428520)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn6110(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, h, e, y, z, A, B, C, D, E, F, G, k int32
	var c, H, I, l, J, K, L int32
	var d, n, N, O, P, Q, R, S, T, U, V, i, W, X, Y, Z int64
	var aa, ab, o, ac, ad, ae, af, ag, f, ah, ai, aj, ak, al, am, an int64
	var p, q, r, g, ao, s, ap, aq, ar, as, at, au, av, aw, ax, t int64
	var ay, j, u, az, aA, aB float64
	v = m.G0
	b = v - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(w-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))))
	ay = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	Fn10157(m, b+416, b+256, 710216, 5439696)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn9870(m, b+448, b+240, b+224, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn10157(m, b+2512, b+192, 710232, 5439768)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = j
	if 1 < uint64(i+-1) {
		goto e
	}
	u = float64(0)
	if base.F64_gt(j, u)|base.F64_lt(j, u) == 1 {
		goto c
	}
d:
	o = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	az = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn10157(m, b+2512, b+144, 710904, 5439912)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn10157(m, b+400, b+128, 268376, 5439984)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn6105(m, b+384, l1, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if aj&4294967167 != 67 {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = al
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	Fn10143(m, b+2512, 3, b+288)
	a = m.M
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	k = 4
	Fn9120(m, b+352, k)
	a = m.M
	aB = *(*float64)(unsafe.Add(a, uint32(b)+352))
	c = h + base.I32_trunc_sat_f64_u(aB)
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ao)
	I = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(I)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4694356029977133056
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	if l != 0 {
		goto h
	}
	J = Fn10115(m, 711248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(J)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	Fn9394(m, b+2512, b+64, 2470344, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn9870(m, b+2512, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
j:
	m.G0 = b + 2528
	return
a:
	return
c:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn10157(m, b+432, b+160, 433376, 5439840)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto j
e:
	if i == 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	B = Fn10003(m, b+176)
	a = m.M
	if B == 0 {
		goto d
	}
	goto c
f:
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn9072(m, b+2512, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto i
}
func Fn6114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, h, e, A, B, C, D, E, F, G, H, I, k int32
	var c, J, K, l, L, N, O int32
	var d, n, P, o, p, Q, R, S, T, U, V, i, W, X, Y, Z int64
	var aa, ab, q, ac, ad, ae, f, af, ag, ah, ai, aj, ak, al, r, s int64
	var t, g, am, u, an, ao, ap, aq, ar, as, at, au, av, v int64
	var aw, j, w, ax, ay, az float64
	x = m.G0
	b = x - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(y-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))))
	aw = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	Fn10157(m, b+432, b+256, 710216, 5439336)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn9870(m, b+464, b+240, b+224, b+208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn10157(m, b+2528, b+192, 710232, 5439408)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = j
	if 1 < uint64(i+-1) {
		goto e
	}
	w = float64(0)
	if base.F64_gt(j, w)|base.F64_lt(j, w) == 1 {
		goto c
	}
d:
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	ax = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn10157(m, b+416, b+144, 710904, 5439552)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn10157(m, b+400, b+128, 268376, 5439624)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn6105(m, b+384, l1, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if ah&4294967167 != 67 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aj
g:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	Fn10143(m, b+2528, 3, b+288)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	am = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	k = 4
	Fn9120(m, b+352, k)
	a = m.M
	az = *(*float64)(unsafe.Add(a, uint32(b)+352))
	c = h + base.I32_trunc_sat_f64_u(az)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(am)
	K = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(K)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4694355411501842432
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	if l != 0 {
		goto h
	}
	L = Fn10115(m, 711112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(L)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn9394(m, b+2528, b+64, 2470272, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9870(m, b+2528, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
j:
	m.G0 = b + 2544
	return
a:
	return
c:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn10157(m, b+448, b+160, 433376, 5439480)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto j
e:
	if i == 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	D = Fn10003(m, b+176)
	a = m.M
	if D == 0 {
		goto d
	}
	goto c
f:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	Fn9072(m, b+2528, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto i
}
func Fn6203(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var x, a, y, z, A, B, C, D, E, F, G, H, I int32
	var c, e, J, K, L, N, f, O, P, Q, R, S, T, U, g, h int64
	var i, j, V, W, X, Y, Z, aa, k, ab, ac, ad, ae, af, ag, ah int64
	var l, n, o, p, ai, aj, ak, al, q, r, d, am, an, s int64
	var ao, t, u, ap, v, w, aq float64
	x = m.G0
	a = x - 2448
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(y-(a+384)) < 131073 {
		goto b
	}
	Fn8678(m, a+384)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto c
	}
i:
	J = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	Fn10157(m, a+368, a+112, 232304, 2957064)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = N
	Fn10157(m, a+352, a+96, 227976, 2957136)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(f+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+352))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = 0
k:
	X = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Y
l:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aa
	k = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(k+-1) {
		goto m
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+368))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = 0
n:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = al
o:
	q = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4687222467255599104
	am = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = s
	Fn10143(m, l0, 5, a+128)
	b = m.M
	m.G0 = a + 2448
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if Q&4294967167 != 67 {
		goto p
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = S
q:
	g = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4687223291889319936
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4687074857819570176
	Fn10143(m, a+2432, 3, a+272)
	b = m.M
	ap = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	j = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = ap
	if j&4294967167 == 67 {
		goto k
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	Fn9072(m, a+256, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
j:
	if f == 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	C = Fn10003(m, a+80)
	b = m.M
	if C == 0 {
		goto e
	}
	goto d
p:
	T = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	Fn9072(m, a+2432, a+64)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto q
f:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if ad&4294967167 != 67 {
		goto r
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = af
h:
	l = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = 4687223566767226880
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4683926956029247488
	Fn10143(m, a+2432, 3, a+208)
	b = m.M
	aq = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	p = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = aq
	if p&4294967167 == 67 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a))) = aj
	Fn9072(m, a+256, a)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto o
m:
	if k == 0 {
		goto g
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ac
	G = Fn10003(m, a+32)
	b = m.M
	if G == 0 {
		goto g
	}
	goto f
r:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	Fn9072(m, a+2432, a+16)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, k, f, l, r, s, c, t, n, N, O, P int32
	var u, Q, R, S, T, U, V, W int32
	var g, h, X, Y, Z, v, w, x, d, aa, o, y, ab, ac, p, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, z, ar, as int64
	var A, i, B, at, au, av, aw, ax, ay, az, aA, aB, C int64
	var j, D, aC, E, e, aD, aE, F, aF, q, G, H, aG float64
	I = m.G0
	b = I - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(J-(b+336)) < 131073 {
		goto f
	}
	Fn8678(m, b+336)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = j
	if 1 < uint64(h+-1) {
		goto l
	}
	D = float64(0)
	if base.F64_gt(j, D)|base.F64_lt(j, D) == 1 {
		goto g
	}
h:
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = aC
	w = v
	x = v
m:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l4))) = E
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(l) & 255
	r = base.I32_wrap_i64(x)
	if r != 72 {
		goto n
	}
	if l&255 != 1 {
		goto c
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	c = base.I32_trunc_sat_f64_u(e)
o:
	if 2147483646 < uint32(c) {
		goto j
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = base.I32_trunc_sat_f64_u(aD)
	n = k + t
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(N) <= uint32(c) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(O) <= uint32(c) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+P+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	q = base.F64_reinterpret_i64(d)
	p = 1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn10157(m, b+288, b+112, 487888, 4366464)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	G = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = G
	if base.I32_wrap_i64(z) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(G) == 0 {
		goto q
	}
e:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn10157(m, b+288, b+96, 5336, 4366536)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+288))
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aG = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = aG
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	B = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	at = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn9924(m, b+288, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = H
	if base.I32_wrap_i64(A) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto e
	}
q:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2400
	return
a:
	return
g:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = j
	w = h
	x = Z
	goto m
l:
	if h == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	L = Fn10003(m, b+240)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
c:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn9878(m, b+304, b+192, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
n:
	if r&-129 != 67 {
		goto c
	}
	if l&255 != 1 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn9060(m, b+304, b+224, b+208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto r
	}
	s = 0
s:
	c = s
	goto o
r:
	s = -1
	goto s
j:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(t)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn9424(m, b+288, b+128, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	q = aF
	p = ac
	goto k
p:
	if d&4398046511104 == 0 {
		goto t
	}
	u = b + 288
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+288))
	F = aE
	o = aa
u:
	if base.I32_wrap_i64(o) != 0 {
		q = F
		p = o
		goto k
	}
	goto b
t:
	F = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	o = int64(uint64(d)>>43) & 255
	goto u
}
func Fn6287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, I, c, f, J, g, j, K, o, p, q, L int32
	var N, O, r, h, P, i, k, Q, s, t, u, R, S, T, d, v int32
	var U, V, W, X int32
	var e, w, Y, Z, aa, ab, l, n, ac, ad, ae, af, x, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, y, aw, ax int64
	var ay, z, A, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, B int64
	var aJ, aK, aL, C, D, aM, aN, aO float64
	E = m.G0
	b = E - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(F-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if w != e {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	d = H
b:
	v = d + l1
	aO = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aO
	y = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	Fn10157(m, b+368, b+112, 376, 2963112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn8763(m, b+304, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	A = 4687644679720665088
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn9218(m, b+352, b+80, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	Fn9870(m, b+336, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2448
	return
a:
	return
g:
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if w != 7 {
		goto i
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		d = c
		goto b
	}
i:
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
		goto j
	}
	f = 0
k:
	if f == 0 {
		g = I
		goto l
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = J
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[58])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	o = c + K
	p = j & 65535
	q = p << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	aL = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aL
m:
	l = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn9870(m, b+320, b+256, b+240, b+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(x+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		d = c
		goto b
	}
o:
	r = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ai == 7 {
		goto p
	}
	h = r
q:
	if h == 0 {
		i = r
		goto r
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = P
r:
	if i == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[59])))
	if int32(uint32(k)>>16) != i {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	s = c + Q
	t = k & 65535
	u = t << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	aN = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aN
f:
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	Fn10157(m, b+352, b+176, 3152, 2963040)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	Fn9870(m, b+336, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
j:
	f = base.I32_trunc_sat_f64_u(aK)
	goto k
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	Fn9162(m, b+336, b+272, 106240, 2962896)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	if x == 0 {
		d = c
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	O = Fn10003(m, b+208)
	a = m.M
	if O == 0 {
		d = c
		goto b
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(aM)
	goto q
e:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn9162(m, b+336, b+192, 244608, 2962968)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, o, d, e, H, f, i, I, p, q, r, J, K int32
	var L, N, s, O, P, Q, t, u, j, v, g, R, w, S, T, U int32
	var V int32
	var c, W, X, Y, Z, x, y, aa, ab, ac, ad, z, ae, af, ag, ah int64
	var A, ai, h, aj, ak, al, am, an, k, ao, ap, B, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, C, D, aH, l, aI, n, aJ float64
	E = m.G0
	b = E - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(F-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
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
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if W == 7 {
		goto f
	}
	e = o
g:
	if e == 0 {
		f = o
		goto h
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = H
h:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[60])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	p = d + I
	q = i & 65535
	r = q << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	aG = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aG
i:
	x = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	Fn9870(m, b+320, b+256, b+240, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(z+-1) {
		goto j
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto b
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 2480
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aF)
	goto g
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn9162(m, b+336, b+272, 245184, 3071040)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
b:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn10155(m, b+416, b+192, 245448, 3071112, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = d + l1
	aH = *(*float64)(unsafe.Add(a, uint32(s)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aH
	A = int64(*(*uint8)(unsafe.Add(a, uint32(s)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn10157(m, b+384, b+176, 236216, 3071184)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if h == 0 {
		goto l
	}
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	if h != 7 {
		k = h
		n = l
		goto e
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		k = h
		n = l
		goto e
	}
l:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	Fn10155(m, b+368, b+160, 245536, 3071256, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	Fn10157(m, b+336, b+144, 262944, 3071328)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = an
	n = aI
e:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = n
	t = 0
	u = 2
	j = Fn10106(m, t, u)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	Fn10109(m, j, t, b+128)
	a = m.M
	v = 1
	*(*int32)(unsafe.Add(a, uint32(d+j))) = v
	Fn9120(m, b+352, u)
	a = m.M
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = d + base.I32_trunc_sat_f64_u(aJ)
	R = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(j)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	if w != 0 {
		goto m
	}
	S = Fn10115(m, 266608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(S)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	Fn9394(m, b+336, b+112, 2213088, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	Fn9933(m, b+288, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	Fn10015(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if z == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	L = Fn10003(m, b+208)
	a = m.M
	if L != 0 {
		goto k
	}
	goto b
m:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(w)
	goto n
}
func Fn6803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, j, k, i, e, L, N, O, P, c, l, Q int32
	var f, R, S, T, n, U, V, W, o, X, Y, Z, p, aa int32
	var d, q, r, ab, ac, s, t, u, ad, ae, af, ag, g, ah, v, ai int64
	var aj, w, x, y, ak, al, am, an, h, ao, z, ap, aq, A, B, C int64
	var ar, as, at, au, D, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, E, aE, aF, F, aG, aH, G float64
	H = m.G0
	b = H - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(I-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	K = 3
	j = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[20]))))
	i = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if uint32(L) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))) = e + k
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	O = 72
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(e)>>4)))) = uint8(O)
	c = e
d:
	l = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Q + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	Fn9878(m, b+528, b+304, b+288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_wrap_i64(s) != 4 {
		goto e
	}
	t = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	Fn9070(m, b+448, 3, b+256, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+448))
	E = aC
f:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_mul(E, float64(65535))
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn10112(m, c, 0, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn9878(m, b+512, b+208, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(w) != 4 {
		goto g
	}
	x = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn9070(m, b+448, 3, b+160, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+448))
	F = aE
h:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_mul(F, float64(65535))
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	Fn10112(m, c, 1, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	z = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Fn9878(m, b+496, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(A) != 4 {
		goto i
	}
	B = 4643176031446892544
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn9070(m, b+448, 3, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+448))
	G = aG
j:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_mul(G, float64(65535))
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(c)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2592
	return
a:
	return
c:
	P = Fn10019(m, k, 72)
	a = m.M
	c = P
	goto d
e:
	if s == 1 {
		n = b + 528
		goto m
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	Fn9067(m, b+448, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = b + 448
m:
	aD = *(*float64)(unsafe.Add(a, uint32(n)))
	E = base.F64_div(aD, float64(255))
	goto f
g:
	if w == 1 {
		o = b + 512
		goto n
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9067(m, b+448, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = b + 448
n:
	aF = *(*float64)(unsafe.Add(a, uint32(o)))
	F = base.F64_div(aF, float64(255))
	goto h
i:
	if A == 1 {
		p = b + 496
		goto o
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	Fn9067(m, b+448, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = b + 448
o:
	aH = *(*float64)(unsafe.Add(a, uint32(p)))
	G = base.F64_div(aH, float64(255))
	goto j
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto l
}
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, R, c, s, f, d, S, t, g, T, h, n, U int32
	var u, v, w, V, W, x, i, X, j, o, Y, y, z, A, Z, aa int32
	var ab, ac, ad, k, ae, l, p, af, B, C, D, ag, ah int32
	var e, E, q, F, ai, aj, ak, al, G, H, am, an, ao, r, ap, aq int64
	var ar, as, at, au, I, av, aw, ax, ay, az, aA, aB, aC, aD, J, K int64
	var L, N, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ float64
	O = m.G0
	b = O - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(P-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	R = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	s = 3
	f = Fn10114(m, R, s)
	a = m.M
	d = c + f
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aI
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < uint32(s) {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if q != 0 {
		goto i
	}
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4607182418800017408
c:
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if F != 0 {
		r = F
		goto j
	}
	t = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto k
	}
	g = t
l:
	if g == 0 {
		h = t
		goto m
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = T
m:
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[62])))
	if int32(uint32(n)>>16) != h {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + U
	v = n & 65535
	w = v << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	aL = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aL
n:
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn9881(m, l3, b+160, b+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = ao
j:
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aM
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto o
	}
	Fn10056(m, f)
	a = m.M
o:
	x = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap == 7 {
		goto p
	}
	i = x
q:
	if i == 0 {
		j = x
		goto r
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = X
r:
	if j == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[63])))
	if int32(uint32(o)>>16) != j {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + Y
	z = o & 65535
	A = z << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	aO = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aO
s:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[49]))
	ac = Fn10113(m, ab+2288, f)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ac)
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn9870(m, b+208, b+112, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto t
	}
	k = 0
u:
	if k == 0 {
		l = aa
		goto v
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ae
v:
	if l == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[64])))
	if int32(uint32(p)>>16) != l {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	B = c + af
	C = p & 65535
	D = C << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aQ = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aQ
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = 4682310948814323712
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aJ
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
	goto c
k:
	g = base.I32_trunc_sat_f64_u(aK)
	goto l
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	Fn9162(m, b+208, b+176, 244960, 3528600)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
p:
	i = base.I32_trunc_sat_f64_u(aN)
	goto q
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn9162(m, b+208, b+128, 307448, 3528672)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto s
t:
	k = base.I32_trunc_sat_f64_u(aP)
	goto u
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn9162(m, b+208, b+64, 245008, 3528960)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, e, k, H, f, I, o, l, J, K, d, L, g int32
	var N, O, p, P, h, Q, R, S int32
	var c, q, r, s, T, U, V, W, t, X, Y, Z, aa, ab, ac, ad int64
	var ae, i, u, v, af, ag, ah, ai, j, w, x, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, y int64
	var z, aw, ax, A, n, B, ay, az, aA, C, aB, aC, aD, D float64
	E = m.G0
	b = E - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(F-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = e + l1
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	f = e + H
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aw = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	s = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))))
	ax = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	Fn9876(m, b+400, b+304, b+288, b+272, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	A = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if r != 1 {
		goto e
	}
	d = base.B2i32(t == 1) & base.F64_eq(z, A)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	n = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	B = float64(0)
	if base.F64_gt(n, B)|base.F64_lt(n, B) != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	g = e + L
	ay = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ay
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	az = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = az
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn9876(m, b+368, b+176, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if O != 7 {
		goto d
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+368))
	p = base.I32_trunc_sat_f64_u(aA)
	if p != 0 {
		goto d
	}
	if p != 0 {
		goto g
	}
	C = float64(0)
h:
	y = 2
	D = C
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l0))) = D
f:
	m.G0 = b + 2592
	return
a:
	return
e:
	o = base.I32_wrap_i64(t)
	l = base.I32_wrap_i64(r)
	if l&-129 != 67 {
		goto j
	}
	if o&-129 == 67 {
		X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
		Y = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
		J = Fn10130(m, b+208, b+192)
		a = m.M
		d = J
		goto b
	}
j:
	if l != o {
		d = 0
		goto b
	}
	if l == 4 {
		ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
		ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
		K = Fn10146(m, b+240, b+224)
		a = m.M
		d = base.B2i32(K == 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(z) == base.I32_trunc_sat_f64_u(A))
	goto b
d:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	h = e + P
	aB = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aB
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	aC = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aC
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn9876(m, b+432, b+112, b+96, b+80, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn10157(m, b+416, b+48, 886960, 6045792)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn9870(m, b+320, b+32, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = av
	D = aD
	goto i
g:
	C = float64(1)
	goto h
}
func Fn7022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, U, r, V, W, X, j, s, Y, Z, aa, k, ab, ac, ad int64
	var ae, af, ag, t, ah, ai, aj, ak, al, am, u, an, ao, ap, aq, ar int64
	var as, at, au, v, w, x, av, n, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	var aI, aJ, aK, aL, g, aM, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	h = l + l1
	aI = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aI
	aJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aK)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683572088651382784
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 721408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn9394(m, b+368, b+296, 2475744, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aL = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	Fn8721(m, c+32, c+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aM))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn10157(m, b+416, b+120, 376, 5484264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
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
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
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
	av = Fn9997(m, g)
	a = m.M
	n = av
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
func Fn7325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, k, f, l, r, s, c, t, n, N, O, P int32
	var u, Q, R, S, T, U, V, W int32
	var g, h, X, Y, Z, v, w, x, d, aa, o, y, ab, ac, p, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, z, ar, as int64
	var A, i, B, at, au, av, aw, ax, ay, az, aA, aB, C int64
	var j, D, aC, E, e, aD, aE, F, aF, q, G, H, aG float64
	I = m.G0
	b = I - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(J-(b+336)) < 131073 {
		goto f
	}
	Fn8678(m, b+336)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = j
	if 1 < uint64(h+-1) {
		goto l
	}
	D = float64(0)
	if base.F64_gt(j, D)|base.F64_lt(j, D) == 1 {
		goto g
	}
h:
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = aC
	w = v
	x = v
m:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l4))) = E
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	e = *(*float64)(unsafe.Add(a, uint32(f)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(l) & 255
	r = base.I32_wrap_i64(x)
	if r != 72 {
		goto n
	}
	if l&255 != 1 {
		goto c
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	c = base.I32_trunc_sat_f64_u(e)
o:
	if 2147483646 < uint32(c) {
		goto j
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = base.I32_trunc_sat_f64_u(aD)
	n = k + t
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(N) <= uint32(c) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(O) <= uint32(c) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+P+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	q = base.F64_reinterpret_i64(d)
	p = 1
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn10157(m, b+288, b+112, 151160, 4366320)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	G = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = G
	if base.I32_wrap_i64(z) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(G) == 0 {
		goto q
	}
e:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn10157(m, b+288, b+96, 487968, 4366392)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+288))
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aG = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = aG
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	B = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	at = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn9924(m, b+288, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = H
	if base.I32_wrap_i64(A) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto e
	}
q:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2400
	return
a:
	return
g:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = j
	w = h
	x = Z
	goto m
l:
	if h == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	L = Fn10003(m, b+240)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
c:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn9878(m, b+304, b+192, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
n:
	if r&-129 != 67 {
		goto c
	}
	if l&255 != 1 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn9060(m, b+304, b+224, b+208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto r
	}
	s = 0
s:
	c = s
	goto o
r:
	s = -1
	goto s
j:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(t)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	Fn9424(m, b+288, b+128, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	q = aF
	p = ac
	goto k
p:
	if d&4398046511104 == 0 {
		goto t
	}
	u = b + 288
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+288))
	F = aE
	o = aa
u:
	if base.I32_wrap_i64(o) != 0 {
		q = F
		p = o
		goto k
	}
	goto b
t:
	F = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	o = int64(uint64(d)>>43) & 255
	goto u
}
func Fn7402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, o, c, e, T, f, k, U, p, q, r, V, W int32
	var s, g, X, h, l, Y, t, u, v, Z, aa, ab, w, i, ac, j int32
	var n, ad, x, y, z, ae, af, ag, ah int32
	var d, ai, aj, ak, al, A, B, am, an, ao, ap, aq, ar, C, D, E int64
	var F, as, at, G, au, av, aw, ax, ay, az, H, I, aA, aB, J, aC int64
	var aD, aE, aF, aG, aH, K int64
	var aI, aJ, aK, aL, L, N, aM, aN, O, P float64
	Q = m.G0
	b = Q - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(R-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto i
	}
	e = o
j:
	if e == 0 {
		f = o
		goto k
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = T
k:
	if f == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[70])))
	if int32(uint32(k)>>16) != f {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + U
	q = k & 65535
	r = q << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	aJ = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aJ
l:
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn9881(m, b+320, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao == 7 {
		goto m
	}
	g = s
n:
	if g == 0 {
		h = s
		goto o
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = X
o:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[71])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + Y
	u = l & 65535
	v = u << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aL = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aL
p:
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = 4637933560005656576
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn9870(m, b+240, b+128, b+112, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(G+-1) {
		goto q
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+240))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto g
	}
b:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
r:
	m.G0 = b + 2384
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(aI)
	goto j
e:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn9162(m, b+256, b+192, 269720, 3527664)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(aK)
	goto n
f:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn9162(m, b+256, b+144, 267832, 3527736)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto p
g:
	w = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw == 7 {
		goto s
	}
	i = w
t:
	if i == 0 {
		j = w
		goto u
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ac
u:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[72])))
	if int32(uint32(n)>>16) != j {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + ad
	y = n & 65535
	z = y << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	aN = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aN
v:
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(J+-1) {
		goto w
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+208))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto b
	}
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn9907(m, b+256, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto r
q:
	if G == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	ab = Fn10003(m, b+80)
	a = m.M
	if ab == 0 {
		goto b
	}
	goto g
s:
	i = base.I32_trunc_sat_f64_u(aM)
	goto t
h:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	Fn9162(m, b+256, b+64, 267976, 3527808)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
w:
	if J == 0 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	ag = Fn10003(m, b+16)
	a = m.M
	if ag != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, U, r, V, W, X, j, s, Y, Z, aa, k, ab, ac, ad int64
	var ae, af, ag, t, ah, ai, aj, ak, al, am, u, an, ao, ap, aq, ar int64
	var as, at, au, v, w, x, av, n, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	var aI, aJ, aK, aL, g, aM, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	h = l + l1
	aI = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aI
	aJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aK)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694487765214035968
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 733360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn9394(m, b+368, b+296, 2488344, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aL = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	Fn8721(m, c+32, c+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aM))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn10157(m, b+416, b+120, 376, 5508384)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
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
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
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
	av = Fn9997(m, g)
	a = m.M
	n = av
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
func Fn7535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, e, i, c, j, l, O, n, o, P, p, k, Q int32
	var R, S, q, T, U, r, V, W, s, X, Y, Z, aa, ab, t, ac int32
	var ad int32
	var d, u, v, w, f, x, ae, af, ag, y, ah, ai, aj, ak, al, am int64
	var an, ao, z, ap, aq, ar, as, at, A, B, C, au, av, aw, D, ax int64
	var ay, az, E, F, aA, aB, aC, g, G, aD, aE, aF, H int64
	var aG, I, aH, h, aI, J, aJ, aK, aL, aM, aN float64
	K = m.G0
	b = K - 2496
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(L-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn10114(m, l1, 1)
	a = m.M
	c = e + i
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aG
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto f
	}
	Fn10056(m, i)
	a = m.M
f:
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(v) == 6 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	l = e + j
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = w
	I = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(l3))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(j)
	f = w
	n = j
	h = I
h:
	o = e + n
	aI = *(*float64)(unsafe.Add(a, uint32(o)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aI
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn9878(m, b+336, b+288, b+272)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	J = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if f != 1 {
		goto i
	}
	if y != 1 {
		goto b
	}
	if base.F64_ne(h, J) != 0 {
		goto b
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	t = e + ab
	aN = *(*float64)(unsafe.Add(a, uint32(t)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aN
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	G = int64(*(*uint8)(unsafe.Add(a, uint32(t)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn9870(m, b+2480, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
		*(*int64)(unsafe.Add(a, uint32(l0))) = H
		m.G0 = b + 2496
		return
	}
a:
	return
g:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = v
	n = O
	h = aH
	goto h
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	q = e + S
	aJ = *(*float64)(unsafe.Add(a, uint32(q)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aJ
	z = int64(*(*uint8)(unsafe.Add(a, uint32(q)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn9873(m, b+2480, b+192, b+176, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	r = e + U
	aK = *(*float64)(unsafe.Add(a, uint32(r)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aK
	B = int64(*(*uint8)(unsafe.Add(a, uint32(r)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn9873(m, b+2480, b+144, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	s = e + W
	D = int64(*(*uint8)(unsafe.Add(a, uint32(s)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	aL = *(*float64)(unsafe.Add(a, uint32(s)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aL
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn9878(m, b+368, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if E == 0 {
		goto e
	}
	if E != 7 {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto e
	}
j:
	Y = *(*int32)(unsafe.Add(a, _consts[49]))
	Z = Fn10113(m, Y+4246, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(Z)
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9892(m, b+2480, b+64, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
i:
	p = base.I32_wrap_i64(y)
	k = base.I32_wrap_i64(f)
	if k&127 != 67 {
		goto k
	}
	if p&-129 == 67 {
		goto l
	}
k:
	if k != p {
		goto b
	}
	if k != 4 {
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	Q = Fn10146(m, b+256, b+240)
	a = m.M
	if Q != 0 {
		goto b
	}
	goto c
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	R = Fn10130(m, b+224, b+208)
	a = m.M
	if R != 0 {
		goto c
	}
	goto b
m:
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(J) {
		goto b
	}
	goto c
	goto c
}
func Fn8434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, h, f, i, j, u, v, k, w, x, y, z int32
	var A, B, C, D, E, F, G, H int32
	var c, l, g, I, J, K, L, N, O, P, Q, d, R, S, T, U int64
	var V, W, X, Y, n, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, e, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC int64
	var aD, aE, o, p float64
	q = m.G0
	b = q - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(r-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	s = m.ExcPending
	if s != 0 {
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
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, t, 1)
	a = m.M
	i = h + f
	aD = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aD
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g == 0 {
		goto d
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = base.I32_trunc_sat_f64_u(aE)
	if g != 7 {
		goto i
	}
	if j == 0 {
		goto d
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[49]))
	v = Fn10113(m, u+5949, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(v)
	k = base.I32_wrap_i64(g)
	if k == 81 {
		goto j
	}
	if k != 72 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+j)+12))
	if w == 0 {
		goto l
	}
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	Fn10157(m, b+416, b+192, 97256, 5515944)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	P = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn9870(m, b+432, b+176, b+160, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
m:
	V = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto n
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2528
	return
a:
	return
f:
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	goto e
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	Fn9106(m, b+432, b+240, b+224, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 97192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn10157(m, b+400, b+80, 97256, 6293472)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	Fn9870(m, b+448, b+64, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
j:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Fn8778(m, b+368, b+336)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(n+-1) {
		goto p
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+368))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto g
	}
	goto b
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	Fn8733(m, b+432, b+128, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto m
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	Fn10157(m, b+416, b+304, 97256, 5516016)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn9870(m, b+432, b+288, b+272, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
p:
	if n == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	A = Fn10003(m, b+320)
	a = m.M
	if A == 0 {
		goto b
	}
	goto g
n:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto o
}
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, l, e, d, f, K, o, L, N, O, P, Q, R int32
	var S, T, c, p, q, U, r, s, V, t, u, W, v, w, X, Y int32
	var Z, aa int32
	var g, ab, ac, x, ad, ae, af, y, z, ag, ah, ai, aj, ak, al, am int64
	var an, A, h, ao, B, C, i, ap, D, j, aq, E, k, ar, F, as int64
	var at, n, au, G int64
	var av, aw, ax, ay, az, aA, aB, aC float64
	H = m.G0
	b = H - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(I-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	l = 2
	e = Fn10114(m, l1, l)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	Fn9120(m, b+400, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(b)+400))
	f = d + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(K)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if o != 0 {
		goto d
	}
	L = Fn10115(m, 465272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(L)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	Fn9394(m, b+336, b+240, 2278824, b+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	z = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	Fn9304(m, b+336, b+208, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	R = Fn10113(m, Q+3711, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S == P {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn9166(m, b+416, b+160, 430616, b+144, 4186320, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	c = d + e
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(p)
	q = d + p
	A = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2672)))
	aw = *(*float64)(unsafe.Add(a, uint32(q)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	Fn9881(m, b+336, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+336))
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ax
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(r)
	s = d + r
	C = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2432)))
	ay = *(*float64)(unsafe.Add(a, uint32(s)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn9881(m, b+336, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(t)
	u = d + t
	D = int64(*(*uint8)(unsafe.Add(a, uint32(u)+576)))
	az = *(*float64)(unsafe.Add(a, uint32(u)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn9881(m, b+368, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(v)
	w = d + v
	E = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1776)))
	aA = *(*float64)(unsafe.Add(a, uint32(w)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn9881(m, b+336, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if F == 0 {
		goto c
	}
	if F != 7 {
		goto h
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto c
	}
h:
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn10157(m, b+336, b, 128408, 4186392)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	aC = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aC
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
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
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, U, r, V, W, X, j, s, Y, Z, aa, k, ab, ac, ad int64
	var ae, af, ag, t, ah, ai, aj, ak, al, am, u, an, ao, ap, aq, ar int64
	var as, at, au, v, w, x, av, n, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	var aI, aJ, aK, aL, g, aM, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	h = l + l1
	aI = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aI
	aJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aK)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4659096959817089024
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 732776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn9394(m, b+368, b+296, 2487840, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aL = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	Fn8721(m, c+32, c+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aM))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn10157(m, b+416, b+120, 376, 5506656)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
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
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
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
	av = Fn9997(m, g)
	a = m.M
	n = av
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
func Fn8587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, B, C, l, h, o, e, D, p, E, F, G, H, f, i int32
	var I, c, q, J, K, L, N, O, P, Q, R, S int32
	var d, T, U, r, V, W, X, j, s, Y, Z, aa, k, ab, ac, ad int64
	var ae, af, ag, t, ah, ai, aj, ak, al, am, u, an, ao, ap, aq, ar int64
	var as, at, au, v, w, x, av, n, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	var aI, aJ, aK, aL, g, aM, y, z float64
	A = m.G0
	b = A - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	h = l + l1
	aI = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aI
	aJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aK)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693946599334739968
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	if p != 0 {
		goto h
	}
	E = Fn10115(m, 733464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn9394(m, b+368, b+296, 2488560, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aL = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	f = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	Fn8721(m, c+32, c+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aM))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn10157(m, b+416, b+120, 376, 5508600)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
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
	m.G0 = b + 2560
	return
l:
	if u == 0 {
		goto f
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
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
	av = Fn9997(m, g)
	a = m.M
	n = av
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
func Fn8933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, L, b, i, e, g, N, O, r, P, h, Q, R, s, t, S int32
	var T, k, U, V, W, u, v, X, l, Y int32
	var f, w, c, x, Z, aa, y, d, z, ab, ac, A, B, ad, ae, af int64
	var ag, ah, ai, aj, C, ak, al, D, E, am, an, F, G, ao, ap, j int64
	var n, H, I, o, aq, ar int64
	var as, at, p, J, au, av, q float64
	K = 0
	f = 0
	L = m.G0
	b = L - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = i + base.I32_trunc_sat_f64_u(as)
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == K {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N != 0 {
		goto j
	}
i:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	h = g
a:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	if uint32(h) < 2 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(Q) {
		goto l
	}
k:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
b:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	t = 0
	S = Fn10106(m, t, t)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(S)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn9894(m, b+304, b+176, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if k&-129 == 67 {
		goto e
	}
	if k < 6 {
		goto e
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(at) == 0) != 0 {
		goto e
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	D = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9303(m, b+288, b+112, b+96, 931225541)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(E+-1) {
		goto m
	}
	p = float64(0)
	J = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_gt(J, p)|base.F64_lt(J, p) != 1 {
		goto f
	}
	q = p
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 336
	return
j:
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+O)))
	if c == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
		h = g
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
		h = g
		goto a
	}
	if c&4398046511104 != 0 {
		r = b + 320
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		P = *(*int32)(unsafe.Add(a, uint32(e)))
		h = P
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	h = g
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+R)+8))
	if d == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		s = b + 320
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	return
e:
	Fn10017(m, 42, 58160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn9303(m, b+320, b+64, b+48, 344506837)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	n = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	o = j & 4294967295
	au = *(*float64)(unsafe.Add(a, uint32(b)+288))
	u = Fn10151(m, b+32, b+16)
	a = m.M
	if u != 2 {
		l = u
		goto h
	}
	if o == 2 {
		goto d
	}
	if o&4294967167 != 67 {
		goto d
	}
	v = base.I32_trunc_sat_f64_u(au)
	if v != 0 {
		goto n
	}
	l = 1
h:
	if o != 1 {
		goto d
	}
	if l == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
d:
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn10112(m, base.I32_trunc_sat_f64_u(av), 0, b)
	a = m.M
	q = float64(1)
	goto g
m:
	if E == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	V = Fn10003(m, b+80)
	a = m.M
	if V != 0 {
		q = float64(0)
		goto g
	}
	goto f
n:
	X = *(*int32)(unsafe.Add(a, uint32(i+v)))
	l = base.B2i32(X == 0)
	goto h
}
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, u, v, w, Z, aa, ab, ac, ad, ae, i, af, ag, ah, ai, x int64
	var aj, ak, y, al, am, an, d, z, k, ao, ap, aq, A, B, C, ar int64
	var as, at, au, av, aw, ax, D, ay, az, j, aA, aB, aC, aD, aE, E int64
	var l, aF, aG int64
	var aH, b, n, aI, o, aJ, F, p, e, G, H, aK, c, f, I, aL int32
	var aM, J, K, L, q, aN, aO, aP, aQ, N, aR, aS, aT, r, O, aU int32
	var aV, aW, aX, aY, aZ int32
	var a0, a1, a2, P, Q, a3, g, R, a4, S, s, T, U, V, W, X float64
	var a5, Y, t float64
	_ = aV
	h = 0
	aH = m.G0
	b = aH - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n&-129 == 67 {
		goto b
	}
	if n < 6 {
		goto b
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a0) == 0) != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI != 6 {
		goto k
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	if o&-129 == 67 {
		goto c
	}
	if o < 6 {
		goto c
	}
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a1) == 0) != 0 {
		goto c
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	w = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn9303(m, b+336, b+208, b+192, 1083501751)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	F = b + 304
	p = b + 176
	e = b + 160
	G = 1
	H = 0
	aK = m.G0
	c = aK - 128
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = i
	f = Fn10106(m, H, 6)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ag
	Fn10112(m, f, H, c+64)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ai
	Fn10112(m, f, G, c+48)
	a = m.M
	x = 2
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	Fn10112(m, f, 2, c+32)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if I != 54 {
		goto l
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I32_trunc_sat_f64_u(a2) == 89768 {
		goto m
	}
	P = float64(0)
n:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 6 {
		goto o
	}
	Q = float64(0)
p:
	g = Q
q:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto f
	}
	J = base.I32_trunc_sat_f64_s(g)
r:
	if J&1 != 0 {
		goto s
	}
	R = base.F64_convert_i32_s(G)
t:
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = R
	y = 1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	al = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn10112(m, f, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(f)
	m.G0 = c + 128
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	K = base.I32_trunc_sat_f64_u(a4)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(K)
	if l3 == 1 {
		goto u
	}
	S = float64(0)
v:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	q = L + K
	s = float64(0)
w:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn9207(m, b+272, b+144)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aO) < 3 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aP) <= 2 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(L+aQ)+16))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
e:
	k = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	if 1 < uint64(k+-1) {
		goto y
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+256))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto g
	}
h:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn8979(m, b+240, b+112, b+96, b+80, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(D+-1) {
		goto z
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+240))
	W = float64(0)
	r = base.F64_gt(V, W) | base.F64_lt(V, W)
i:
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	X = base.F64_convert_i32_s(r)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	O = Fn10151(m, b+32, b+16)
	a = m.M
	if O == 2 {
		goto A
	}
	if O != 0 {
		goto B
	}
A:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9116(m, b+336, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aV = base.B2i32(l3 == 2)
	if l3 == 2 {
		goto C
	}
	Y = X
D:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if l3 == 2 {
		goto E
	}
	E = 2
F:
	t = Y
	l = E
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 352
	return
b:
	Fn10017(m, 42, 60712)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn8980(m, b+336, b+224)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn10017(m, 42, 60752)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 60800)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	Fn9024(m, c+80, I, c+16)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+80))
	g = a3
	goto q
m:
	P = float64(1)
	goto n
o:
	Q = P
	goto p
f:
	aM = Fn10005(m, g)
	a = m.M
	J = aM
	goto r
s:
	R = float64(4)
	goto t
u:
	S = float64(1)
	goto v
d:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	goto e
x:
	if d&4398046511104 != 0 {
		N = b + 336
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto e
B:
	s = base.F64_add(s, float64(1))
	goto w
g:
	A = 2
	switch l3 {
	case 0:
		B = A
		goto G
	case 1:
		t = float64(1)
		l = A
		goto j
	default:
	}
	B = 0
G:
	t = float64(0)
	l = B
	goto j
y:
	if k == 0 {
		goto h
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	aR = Fn10003(m, b+128)
	a = m.M
	if aR == 0 {
		goto h
	}
	goto g
z:
	if base.B2i32(D == 0) != 0 {
		r = 0
		goto i
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aT = Fn10003(m, b+48)
	a = m.M
	r = aT
	goto i
C:
	Y = a5
	goto D
E:
	E = aE
	goto F
}
func Fn9662(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var x, a, y, z, A, B, p, i, q, r, g, h, C, D, E, F int32
	var G, s, d, H, I, J, t, K, L, N, O, P, Q, R int32
	var f, S, T, U, u, V, W, X, Y, j, Z, aa, ab, ac, ad, e int64
	var ae, k, v, af, ag, l, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, c, aG, n, aH, aI, w, aJ, o float64
	_ = C
	x = m.G0
	a = x - 2416
	m.G0 = a
	if 33030144 <= uint32(a+352) {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(y-(a+352)) < 131073 {
		goto d
	}
	Fn8678(m, a+352)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = T
	Fn9672(m, a+2400, a+240)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(l2)+8)) = U
	u = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(l2))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = u
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = V
	Fn9772(m, a+336, a+224)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 0
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	q = Fn10106(m, p, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(i+q))) = p
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(q)
	aF = *(*float64)(unsafe.Add(b, uint32(a)+336))
	r = base.I32_trunc_sat_f64_u(aF)
	g = i + r
	h = *(*int32)(unsafe.Add(b, uint32(a)+344))
	C = base.B2i32(h != 72)
	c = float64(0)
j:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = c
	if h != 72 {
		goto k
	}
	D = *(*int32)(unsafe.Add(b, uint32(g)))
	n = base.F64_convert_i32_u(D)
	j = 1
l:
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = n
	Z = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if Z != 1 {
		goto e
	}
	if j != 1 {
		goto e
	}
	aH = *(*float64)(unsafe.Add(b, uint32(a)+304))
	if base.F64_lt(aH, n) != 0 {
		goto f
	}
m:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aC
	Fn9766(m, a+304, a+160)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aE
	Fn9675(m, l0, a+144)
	b = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = a + 2416
		return
	}
a:
	return
k:
	W = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Fn9872(m, a+2400, a+208)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	aG = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	n = aG
	j = Y
	goto l
f:
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = c
	if h != 72 {
		goto n
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	d = base.I32_trunc_sat_f64_u(c)
o:
	if 2147483646 < uint32(d) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(H) <= uint32(d) {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if uint32(I) <= uint32(d) {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(g)+4))
	e = *(*int64)(unsafe.Add(b, uint32(i+J+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto p
	}
	o = base.F64_reinterpret_i64(e)
	l = 1
i:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = o
c:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aA
	Fn9643(m, a+2400, a+16, a)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto j
e:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ad
	F = Fn10149(m, a+192, a+176)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto m
	}
	goto f
n:
	if h&-129 != 67 {
		goto q
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ao
	Fn9060(m, a+2400, a+96, a+80)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aq
	goto c
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto r
	}
	s = 0
s:
	d = s
	goto o
r:
	s = -1
	goto s
h:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ak
	Fn9878(m, a+272, a+64, a+48)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(r)
	v = 72
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	af = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	Fn9424(m, a+2400, a+32, d)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	o = aJ
	l = ag
	goto i
p:
	if e&4398046511104 == 0 {
		goto t
	}
	t = a + 2400
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	aI = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	w = aI
	k = ae
u:
	if base.I32_wrap_i64(k) != 0 {
		o = w
		l = k
		goto i
	}
	goto b
t:
	w = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	k = int64(uint64(e)>>43) & 255
	goto u
q:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = au
	Fn9878(m, a+2400, a+128, a+112)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aw
	goto c
}
