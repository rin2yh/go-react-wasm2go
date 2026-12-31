package p31

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p30"
	"math"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, x, R, d, S, T, U, y, V, e, f, g, W int32
	var h, i, j, X, k, l, n, Y, o, p, q, Z, r, s, t, aa int32
	var u, v, w, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj float64
	var z, A, ak, al, am, an, B, C, ao, ap, aq, ar, D, E, as, at int64
	var au, av, F, G, aw, ax, ay, az, H, I, aA, aB, aC, aD, J, K int64
	var aE, aF, aG, aH, c, L, N, aI, aJ int64
	O = m.G0
	b = O - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+448)) < 131073 {
		goto c
	}
	Fn465(m, b+448)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x|128 != 195 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = R + base.I32_trunc_sat_f64_u(ad)
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S != 1 {
		goto d
	}
	if x != 195 {
		goto k
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = T
l:
	switch y&65535 + -10 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	case 24:
		goto o
	case 29:
		goto p
	case 34:
		goto q
	case 49:
		goto r
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	L = 4680847498837753856
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn742(m, b+336, b+64, b+48, b+32, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn1981(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	m.G0 = b + 2496
	return
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680845299814498304
	goto a
k:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	y = U
	goto l
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto t
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	K = 4680644089186615296
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	u = b + 256
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto e
	}
	if v&2147483519 == 67 {
		goto e
	}
	aj = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != 0) != 0 {
		w = u
		goto u
	}
e:
	w = b + 240
u:
	aG = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto v
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	I = 4680643539430801408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	r = b + 224
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto f
	}
	if s&2147483519 == 67 {
		goto f
	}
	ai = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0) != 0 {
		t = r
		goto w
	}
f:
	t = b + 208
w:
	aC = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto a
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto x
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	G = 4680846949081939968
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	o = b + 192
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p < 6 {
		goto g
	}
	if p&2147483519 == 67 {
		goto g
	}
	ah = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		q = o
		goto y
	}
g:
	q = b + 176
y:
	ay = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto a
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto z
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	E = 4680846399326126080
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	k = b + 160
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto h
	}
	if l&2147483519 == 67 {
		goto h
	}
	ag = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0) != 0 {
		n = k
		goto A
	}
h:
	n = b + 144
A:
	au = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto B
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	C = 4680845849570312192
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	h = b + 128
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto i
	}
	if i&2147483519 == 67 {
		goto i
	}
	af = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		j = h
		goto C
	}
i:
	j = b + 112
C:
	aq = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto a
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto s
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	A = 4680845299814498304
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	e = b + 96
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto j
	}
	if f&2147483519 == 67 {
		goto j
	}
	ae = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0) != 0 {
		g = e
		goto D
	}
j:
	g = b + 80
D:
	am = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680845849570312192
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680846399326126080
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680846949081939968
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680643539430801408
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680644089186615296
	goto a
}
func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, c, L, h, N, O, P, f, Q, R, i, S int32
	var T, U, g, V, W, o, X, p, Y, Z, aa, ab, ac int32
	var d, q, ad, r, ae, af, j, s, ag, t, ah, ai, aj, u, ak, al int64
	var k, am, an, v, e, ao, ap, aq, ar, as, at, au, w, x, av, aw int64
	var ax, ay, y int64
	var az, z, A, B, C, l, aA, aB, D, E, F, G, n, aC, aD, aE float64
	var aF float64
	H = m.G0
	b = H - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+416)) < 131073 {
		goto e
	}
	Fn465(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	c = K + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	az = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn2092(m, b+384, b+208, 100776, 1204560)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(r+-1) {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+384))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	aF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aF
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn295(m, b+256, aa, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
k:
	m.G0 = b + 2464
	return
a:
	return
f:
	aA = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aA
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn2092(m, b+352, b+176, 104104, 1204632)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aB
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn1316(m, b+320, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+320))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
	goto b
i:
	if r == 0 {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	h = b + 192
	j = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if j != 1 {
		goto m
	}
	B = *(*float64)(unsafe.Add(a, uint32(h)))
	C = float64(0)
	f = base.F64_gt(B, C) | base.F64_lt(B, C)
c:
	if f == 0 {
		goto g
	}
	goto f
m:
	l = *(*float64)(unsafe.Add(a, uint32(h)))
	if j&-129 == 67 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[1]))
		P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(l))))
		f = base.B2i32(P != N)
		goto c
	}
	if j == 4 {
		f = base.F64_ne(l, float64(0))
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(l) != 0)
	goto c
h:
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aC
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aD
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Fn1963(m, V, 6)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + X
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 302
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(o)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	Fn277(m, b+256, b+112, Y, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	if u == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	i = b + 128
	k = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if k != 1 {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(i)))
	G = float64(0)
	g = base.F64_gt(F, G) | base.F64_lt(F, G)
d:
	if g == 0 {
		goto b
	}
	goto h
n:
	n = *(*float64)(unsafe.Add(a, uint32(i)))
	if k&-129 == 67 {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[1]))
		U = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(n))))
		g = base.B2i32(U != S)
		goto d
	}
	if k == 4 {
		g = base.F64_ne(n, float64(0))
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(n) != 0)
	goto d
j:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto k
}
func Fn118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aX, b, aY, aZ, x, a0, a1, a2, k, a3, e, L, N, y, l, a4 int32
	var a5, a6, a7, c, a8, n, O, P, a9, Q, ba, R, S, bb, o, T int32
	var bc, U, bd, V, W, be, bf, X, Y, z, p, bg, bh, bi, bj, h int32
	var bk, Z, q, aa, ab, bl, ac, bm, ad, ae, bn, bo, bp, A, af, bq int32
	var ag, ah, ai, br, aj, ak, bs, al, am, B, r, bt, bu, bv, bw, s int32
	var bx, by, t, an, ao, ap, g, bz, aq, bA, bB, f, bC, i, C, ar int32
	var D, bD, bE, bF, E, F, G, bG, bH, as, at, bI, au, d, bJ, u int32
	var H, bK, av, aw, ax, ay, bL, az, bM, aA, aB, bN, bO, bP, bQ, aC int32
	var bR, aD, bS, v, I, bT, aE, aF, aG, bU, bV, aH, bW, aI, aJ, bX int32
	var bY, bZ, b0, b1 int32
	var aK, aL, b2, b3, J, aM, j, b4, b5, b6, b7, aN, aO, aP, b8, aQ int64
	var b9, ca, cb, aR, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp int64
	var aS, aT, aU, aV, K, w, cq, cr, aW float64
	aX = m.G0
	b = aX - 2240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+144)) < 131073 {
		goto f
	}
	Fn465(m, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aL+-1) {
		goto l
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto g
	}
h:
	Fn1983(m, 42, 107696)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	a3 = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[4]))))
	y = L * 12
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if uint32(a4) <= uint32(l) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5]))) = l + N
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	a6 = 37
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(l)>>4)))) = uint8(a6)
	c = l
n:
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a8+c))) = a3
	n = c + 32
	O = 0
o:
	P = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = a9 + n
	*(*uint8)(unsafe.Add(a, uint32(Q+-16))) = uint8(P)
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(Q+-24))) = aM
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	R = ba + n
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(R+-8))) = aM
	S = O + 2
	if 2 != S {
		n = n + 32
		O = S
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bb+c)+4)) = 2
	o = e + c
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = w
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(j)
	T = base.I32_wrap_i64(j)
	if uint32(T) < 3 {
		goto d
	}
	bc = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	if U == bc {
		goto d
	}
	if uint32(c) < uint32(U) {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	V = int32(uint32(c) >> 5)
	W = bd + V&134217472 + V&224
	b4 = *(*int64)(unsafe.Add(a, uint32(W)))
	b5 = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if b4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(b5^-1) == 0 {
		goto d
	}
p:
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(c)>>9)))) = uint8(bf)
d:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[4]))))
	z = X * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	if uint32(bg) <= uint32(p) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5]))) = p + Y
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	bi = 72
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(p)>>4)))) = uint8(bi)
	h = p
r:
	bk = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Z + h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	aa = h + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	base.MemoryFill(m, Z+aa, int32(0), int32(32))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e+h))) = ab
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = base.F64_convert_i32_u(h)
	bl = 72
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bl)
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	if ac == ab {
		goto i
	}
	if uint32(c) < uint32(ac) {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = int32(uint32(c) >> 5)
	ae = bm + ad&134217472 + ad&224
	b6 = *(*int64)(unsafe.Add(a, uint32(ae)))
	b7 = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(b7^-1) == 0 {
		goto i
	}
s:
	bn = *(*int32)(unsafe.Add(a, _consts[10]))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(c)>>9)))) = uint8(bo)
i:
	bp = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	af = Fn1963(m, bp, 6)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = af + bq
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ag))) = A + 379
	ah = 0
	ai = Fn1963(m, ah, 6)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = ai + br
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 380
	ak = b + 128
	bs = 4
	al = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[4]))))
	B = al * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	bt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	if uint32(bt) <= uint32(r) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5]))) = r + am
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	bv = 7
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(r)>>4)))) = uint8(bv)
	s = r
u:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(s)
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	t = by + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bs)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bx)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	an = s + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto v
	}
	ap = ao
w:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ap
	cq = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = e + base.I32_trunc_sat_f64_u(cq)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 101056514
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = base.F64_convert_i32_u(ai)
	bz = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bz)
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if aq != 0 {
		goto x
	}
	bA = 0
	bB = m.G0
	f = bB - 32
	m.G0 = f
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[14])))
	C = Fn2053(m, i, i)
	a = m.M
	ar = i << 3
	if ar == bA {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*int32)(unsafe.Add(a, uint32(D+C)+4))
	base.MemoryCopy(m, D+bD, D+107664, ar)
y:
	if i < 1 {
		goto z
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	E = 107664
	F = bE
	G = bF
A:
	aO = *(*int64)(unsafe.Add(a, uint32(G+E)))
	if aO&-8796093022208 != -1618481116086272 {
		as = G
		goto B
	}
	bG = Fn2062(m, base.I32_wrap_i64(aO))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bG)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aP
	b8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = b8
	Fn2059(m, C, F, f)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	as = bH
B:
	at = F + 1
	if i != at {
		E = E + 8
		F = at
		G = as
		goto A
	}
z:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(C)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	Fn994(m, b+2224, b+80, 1064376, b+64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
C:
	if T == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = w
	au = 0
	if j == 7 {
		goto E
	}
	d = au
F:
	if d == 0 {
		u = au
		goto G
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	u = bJ
G:
	if u == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+u<<2&28)+uint32(_consts[15])))
	if int32(uint32(H)>>16) != u {
		goto j
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bK = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	av = e + bK
	aw = H & 65535
	ax = 3
	ay = aw << (uint(ax) % 32)
	cr = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(av+ay+H&65528)+8)) = cr
	*(*uint8)(unsafe.Add(a, uint32(av+aw+ay&524224))) = uint8(aR)
	if uint32(base.I32_wrap_i64(aR)) < uint32(ax) {
		goto b
	}
	bL = 0
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	if az == bL {
		goto b
	}
	if uint32(d) < uint32(az) {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = int32(uint32(d) >> 5)
	aB = bM + aA&134217472 + aA&224
	cc = *(*int64)(unsafe.Add(a, uint32(aB)))
	cd = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	if cc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cd^-1) == 0 {
		goto b
	}
H:
	bN = *(*int32)(unsafe.Add(a, _consts[10]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
b:
	bQ = 0
	aC = Fn1963(m, bQ, 6)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = aC + bR
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aD))) = A + 381
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 6
	aW = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = aW
	if d != 0 {
		goto I
	}
	v = 0
J:
	if v == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+v<<2&28)+uint32(_consts[16])))
	if int32(uint32(I)>>16) != v {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	aE = e + bT
	aF = I & 65535
	aG = aF << 3
	*(*float64)(unsafe.Add(a, uint32(aE+aG+I&65528)+8)) = aW
	bU = 6
	*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))) = uint8(bU)
	bV = 0
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	if aH == bV {
		goto c
	}
	if uint32(d) < uint32(aH) {
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	aI = int32(uint32(d) >> 5)
	aJ = bW + aI&134217472 + aI&224
	ci = *(*int64)(unsafe.Add(a, uint32(aJ)))
	cj = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	if ci&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cj^-1) == 0 {
		goto c
	}
K:
	bX = *(*int32)(unsafe.Add(a, _consts[10]))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(d)>>9)))) = uint8(bY)
c:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
	m.G0 = b + 2240
	return
l:
	if aL == 0 {
		goto h
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	x = b + 96
	J = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if J != 1 {
		goto L
	}
	aU = *(*float64)(unsafe.Add(a, uint32(x)))
	aV = float64(0)
	k = base.F64_gt(aU, aV) | base.F64_lt(aU, aV)
e:
	if k == 0 {
		goto h
	}
	goto g
L:
	K = *(*float64)(unsafe.Add(a, uint32(x)))
	if J&-129 == 67 {
		a0 = 0
		a1 = *(*int32)(unsafe.Add(a, _consts[1]))
		a2 = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(K))))
		k = base.B2i32(a2 != a0)
		goto e
	}
	if J == 4 {
		k = base.F64_ne(K, float64(0))
		goto e
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(K) != 0)
	goto e
m:
	a7 = Fn1985(m, N, 37)
	a = m.M
	c = a7
	goto n
q:
	bj = Fn1985(m, Y, 72)
	a = m.M
	h = bj
	goto r
t:
	bw = Fn1985(m, am, 7)
	a = m.M
	s = bw
	goto u
v:
	ap = an
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aq)
	goto C
D:
	Fn1983(m, 42, 72808)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	d = base.I32_trunc_sat_f64_u(w)
	goto F
j:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	Fn718(m, b+2224, b+48, 106528, b+32, 1244952, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
I:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	v = bS
	goto J
k:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	Fn718(m, b+2224, b+16, 90768, b, 1245456, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, c, L, h, N, O, P, f, Q, R, i, S int32
	var T, U, g, V, W, o, X, p, Y, Z, aa, ab, ac int32
	var d, q, ad, r, ae, af, j, s, ag, t, ah, ai, aj, u, ak, al int64
	var k, am, an, v, e, ao, ap, aq, ar, as, at, au, w, x, av, aw int64
	var ax, ay, y int64
	var az, z, A, B, C, l, aA, aB, D, E, F, G, n, aC, aD, aE float64
	var aF float64
	H = m.G0
	b = H - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+416)) < 131073 {
		goto e
	}
	Fn465(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	c = K + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	az = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn2092(m, b+384, b+208, 100776, 1231128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(r+-1) {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+384))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto f
	}
g:
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	aF = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aF
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn295(m, b+256, aa, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
k:
	m.G0 = b + 2464
	return
a:
	return
f:
	aA = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aA
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn2092(m, b+352, b+176, 104104, 1231200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aB
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn1316(m, b+320, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+320))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
	goto b
i:
	if r == 0 {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	h = b + 192
	j = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if j != 1 {
		goto m
	}
	B = *(*float64)(unsafe.Add(a, uint32(h)))
	C = float64(0)
	f = base.F64_gt(B, C) | base.F64_lt(B, C)
c:
	if f == 0 {
		goto g
	}
	goto f
m:
	l = *(*float64)(unsafe.Add(a, uint32(h)))
	if j&-129 == 67 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[1]))
		P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(l))))
		f = base.B2i32(P != N)
		goto c
	}
	if j == 4 {
		f = base.F64_ne(l, float64(0))
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(l) != 0)
	goto c
h:
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	aC = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aC
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aD
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Fn1963(m, V, 6)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + X
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 302
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(o)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	Fn277(m, b+256, b+112, Y, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	if u == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	i = b + 128
	k = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if k != 1 {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(i)))
	G = float64(0)
	g = base.F64_gt(F, G) | base.F64_lt(F, G)
d:
	if g == 0 {
		goto b
	}
	goto h
n:
	n = *(*float64)(unsafe.Add(a, uint32(i)))
	if k&-129 == 67 {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[1]))
		U = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(n))))
		g = base.B2i32(U != S)
		goto d
	}
	if k == 4 {
		g = base.F64_ne(n, float64(0))
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(n) != 0)
	goto d
j:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto k
}
func Fn160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, h, Q, R, S, T, U int32
	var i, j, g, e, V, W, X, Y, d, Z, k, f, l, aa, ab int32
	var c, ac, ad, n, ae, af, o, ag, ah, ai, p, aj, ak, al, am, an int64
	var ao, ap, q, r, aq, ar, s, t, u, v, w, as, at, au, x, y int64
	var z, av, aw, ax, A, B, C, D, ay, az, E int64
	var F, aA, aB, aC, aD float64
	G = m.G0
	b = G - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+480)) < 131073 {
		goto c
	}
	Fn465(m, b+480)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	Fn2092(m, b+384, b+256, 88856, 1194696)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l1))) = F
	if base.I32_wrap_i64(n) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto b
	}
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn2092(m, b+464, b+240, 89584, 1194768)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag
	if base.I32_wrap_i64(o) != 7 {
		goto e
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		goto b
	}
e:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	Fn2092(m, b+448, b+224, 89600, 1194840)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aj
	if base.I32_wrap_i64(p) != 7 {
		goto f
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto b
	}
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	Fn2092(m, b+432, b+208, 89640, 1194912)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	Fn1289(m, l1, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P != 0 {
		goto g
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto b
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 72 {
		goto h
	}
	if h == 0 {
		goto i
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn718(m, b+416, b+112, 304, b+96, 1194984, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[4]))))
	g = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	if uint32(V) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = e + j
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(e)>>4)))) = uint8(X)
	d = e
l:
	Z = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	l = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	base.MemoryFill(m, k+l, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(U+d))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(d)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	y = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1294(m, b+384, b+80, b+64, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1294(m, b+384, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2528
	return
a:
	return
i:
	Fn1983(m, 42, 72808)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aD))
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	t = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn700(m, b+384, b+160, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	Y = Fn1985(m, j, 72)
	a = m.M
	d = Y
	goto l
}
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bW, b, bX, bY, at, au, bZ, av, aw, X, j, b0, b1, b2, b3, k int32
	var b4, b5, l, ax, ay, az, aA, b6, aB, aC, Y, n, b7, b8, b9, ca int32
	var o, cb, cc, p, aD, aE, aF, aG, cd, aH, aI, Z, q, ce, cf, cg int32
	var ch, r, ci, cj, s, aJ, aK, aL, aM, ck, aN, aO, aa, t, cl, cm int32
	var cn, co, u, cp, cq, v, aP, aQ, aR, aS, cr, aT, aU, ab, w, cs int32
	var ct, cu, cv, x, cw, cx, y, aV, aW, aX, aY, cy, aZ, a0, ac, z int32
	var cz, cA, cB, cC, A, cD, cE, B, a1, a2, a3, C, d, cF, a4, a5 int32
	var a6, cG, cH, e, cI, g, ad, a7, ae, cJ, cK, cL, af, ag, ah, cM int32
	var cN, a8, a9, cO, ba, cP, bb, bc, ai, D, cQ, cR, cS, cT, E, cU int32
	var cV, F, bd, be, bf, bg, cW, bh, bi, aj, G, cX, cY, cZ, c0, H int32
	var c1, c2, I, bj, bk, bl, bm, c3, bn, bo, ak, J, c4, c5, c6, c7 int32
	var K, c8, c9, L, bp, bq, br, bs, da, bt, bu, al, N, db, dc, dd int32
	var de, O, df, dg, P, bv, bw, bx, by, dh, bz, bA, am, Q, di, dj int32
	var dk, dl, R, dm, dn, S, bB, bC, bD, do, bE, bF, an, T, dp, dq int32
	var dr, ds, U, dt, du, V, bG, bH, bI, c, dv, dw, dx, dy, bJ, dz int32
	var dA, f, dB, h, ao, bK, ap, dC, dD, dE, aq, ar, as, dF, dG, bL int32
	var bM, dH int32
	var W, dI, dJ, dK, dL, dM, dN, dO, dP, bN, bO, dQ, bP, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, i, bQ, bR, d0, bS, d1, d2, d3 int64
	var d4, d5, d6, bT, d7, d8, d9, ea, eb, bU, bV, ec, ed, ee, ef, eg float64
	var eh float64
	bW = m.G0
	b = bW - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bX-(b+128)) < 131073 {
		goto b
	}
	Fn465(m, b+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	d4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	d6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = b + 96
	bZ = 2
	av = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[4]))))
	X = av * 12
	j = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	b0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	if uint32(b0) <= uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5]))) = j + aw
	b1 = *(*int32)(unsafe.Add(a, _consts[7]))
	b2 = 7
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(j)>>4)))) = uint8(b2)
	k = j
d:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(k)
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	l = b5 + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(bZ)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(b4)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	ax = k + 16
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto e
	}
	az = ay
f:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = az
	dL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aA = b + 96
	b6 = 2
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[4]))))
	Y = aB * 12
	n = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[6])))
	if uint32(b7) <= uint32(n) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))) = n + aC
	b8 = *(*int32)(unsafe.Add(a, _consts[7]))
	b9 = 7
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(n)>>4)))) = uint8(b9)
	o = n
h:
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_convert_i32_u(o)
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	p = cc + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(b6)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	aD = o + 16
	aE = 2147483647
	if uint32(aD) < uint32(aE) {
		goto i
	}
	aF = aE
j:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aF
	dM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aG = b + 96
	cd = 2
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[4]))))
	Z = aH * 12
	q = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(ce) <= uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))) = q + aI
	cf = *(*int32)(unsafe.Add(a, _consts[7]))
	cg = 7
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(q)>>4)))) = uint8(cg)
	r = q
l:
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_convert_i32_u(r)
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	s = cj + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(cd)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	aJ = r + 16
	aK = 2147483647
	if uint32(aJ) < uint32(aK) {
		goto m
	}
	aL = aK
n:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aL
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aM = b + 96
	ck = 2
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[4]))))
	aa = aN * 12
	t = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	if uint32(cl) <= uint32(t) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5]))) = t + aO
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	cn = 7
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(t)>>4)))) = uint8(cn)
	u = t
p:
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_convert_i32_u(u)
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	v = cq + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(ck)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	aP = u + 16
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto q
	}
	aR = aQ
r:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aR
	ea = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aS = b + 96
	cr = 2
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[4]))))
	ab = aT * 12
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	if uint32(cs) <= uint32(w) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5]))) = w + aU
	ct = *(*int32)(unsafe.Add(a, _consts[7]))
	cu = 7
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(w)>>4)))) = uint8(cu)
	x = w
t:
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_convert_i32_u(x)
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	y = cx + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(cr)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cw)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aV = x + 16
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto u
	}
	aX = aW
v:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aX
	eb = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aY = b + 112
	cy = 3
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[4]))))
	ac = aZ * 12
	z = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	if uint32(cz) <= uint32(z) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5]))) = z + a0
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	cB = 7
	*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(z)>>4)))) = uint8(cB)
	A = z
x:
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_convert_i32_u(A)
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	B = cE + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(cy)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cD)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	a1 = A + 16
	a2 = 2147483647
	if uint32(a1) < uint32(a2) {
		goto y
	}
	a3 = a2
z:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a3
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = C + base.I32_trunc_sat_f64_u(bU)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(dO)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(dN)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(dP)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = d9
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ea
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = eb
	cF = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cF)
	a4 = at | base.I32_trunc_sat_f64_u(bT)
	if a4 != 0 {
		goto A
	}
	bV = float64(0)
B:
	if a4 != 0 {
		goto C
	}
	a5 = -61
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[17])))
	if a6 != 0 {
		goto E
	}
	cG = 0
	cH = m.G0
	e = cH - 32
	m.G0 = e
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[21])))
	ad = Fn2053(m, g, g)
	a = m.M
	a7 = g << 3
	if a7 == cG {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = *(*int32)(unsafe.Add(a, uint32(ae+ad)+4))
	base.MemoryCopy(m, ae+cJ, ae+100408, a7)
F:
	if g < 1 {
		goto G
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	af = 100408
	ag = cK
	ah = cL
H:
	bN = *(*int64)(unsafe.Add(a, uint32(ah+af)))
	if bN&-8796093022208 != -1618481116086272 {
		a8 = ah
		goto I
	}
	cM = Fn2062(m, base.I32_wrap_i64(bN))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(cM)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bO
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dQ
	Fn2059(m, ad, ag, e)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = cN
I:
	a9 = ag + 1
	if g != a9 {
		af = af + 8
		ag = a9
		ah = a8
		goto H
	}
G:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(ad)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	dR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dT
	Fn994(m, b+96, b+48, 1057248, b+32)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
J:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ba = b + 96
	cP = 2
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[4]))))
	ai = bb * 12
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	if uint32(cQ) <= uint32(D) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[5]))) = D + bc
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	cS = 7
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(D)>>4)))) = uint8(cS)
	E = D
L:
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_convert_i32_u(E)
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	F = cV + E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(cP)
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(cU)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 65536
	bd = E + 16
	be = 2147483647
	if uint32(bd) < uint32(be) {
		goto M
	}
	bf = be
N:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bf
	ec = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bg = b + 96
	cW = 2
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[4]))))
	aj = bh * 12
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	if uint32(cX) <= uint32(G) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5]))) = G + bi
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	cZ = 7
	*(*uint8)(unsafe.Add(a, uint32(cY+int32(uint32(G)>>4)))) = uint8(cZ)
	H = G
P:
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_convert_i32_u(H)
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	I = c2 + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(cW)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(c1)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	bj = H + 16
	bk = 2147483647
	if uint32(bj) < uint32(bk) {
		goto Q
	}
	bl = bk
R:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bl
	ed = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bm = b + 96
	c3 = 2
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[4]))))
	ak = bn * 12
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	if uint32(c4) <= uint32(J) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5]))) = J + bo
	c5 = *(*int32)(unsafe.Add(a, _consts[7]))
	c6 = 7
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(J)>>4)))) = uint8(c6)
	K = J
T:
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bm))) = base.F64_convert_i32_u(K)
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	L = c9 + K
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(c3)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(c8)
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 65536
	bp = K + 16
	bq = 2147483647
	if uint32(bp) < uint32(bq) {
		goto U
	}
	br = bq
V:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = br
	ee = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bs = b + 96
	da = 2
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[4]))))
	al = bt * 12
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[5])))
	db = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	if uint32(db) <= uint32(N) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[5]))) = N + bu
	dc = *(*int32)(unsafe.Add(a, _consts[7]))
	dd = 7
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(N)>>4)))) = uint8(dd)
	O = N
X:
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_convert_i32_u(O)
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	P = dg + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(da)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(df)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	bv = O + 16
	bw = 2147483647
	if uint32(bv) < uint32(bw) {
		goto Y
	}
	bx = bw
Z:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bx
	ef = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	by = b + 96
	dh = 2
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<1)+uint32(_consts[4]))))
	am = bz * 12
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5])))
	di = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	if uint32(di) <= uint32(Q) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5]))) = Q + bA
	dj = *(*int32)(unsafe.Add(a, _consts[7]))
	dk = 7
	*(*uint8)(unsafe.Add(a, uint32(dj+int32(uint32(Q)>>4)))) = uint8(dk)
	R = Q
ab:
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(by))) = base.F64_convert_i32_u(R)
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	S = dn + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(dh)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(dm)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	bB = R + 16
	bC = 2147483647
	if uint32(bB) < uint32(bC) {
		goto ac
	}
	bD = bC
ad:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bD
	eg = *(*float64)(unsafe.Add(a, uint32(b)+96))
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	do = 24
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[4]))))
	an = bE * 12
	T = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	dp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	if uint32(dp) <= uint32(T) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5]))) = T + bF
	dq = *(*int32)(unsafe.Add(a, _consts[7]))
	dr = 7
	*(*uint8)(unsafe.Add(a, uint32(dq+int32(uint32(T)>>4)))) = uint8(dr)
	U = T
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(U)
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	V = du + U
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(do)
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(dt)
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65536
	bG = U + 16
	bH = 2147483647
	if uint32(bG) < uint32(bH) {
		goto ag
	}
	bI = bH
ah:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bI
	eh = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = C + base.I32_trunc_sat_f64_u(eh)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = d4
	dv = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(dv)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d5
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dI)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = d6
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(dJ)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(dK)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	dw = 513
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(dw)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = d7
	dx = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(dx)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = d8
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(dL)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(dM)
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(dU)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(dW)
	*(*uint8)(unsafe.Add(a, uint32(c)+94)) = uint8(dX)
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(dY)
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(dZ)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bU
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = ec
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = ed
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = ee
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = ef
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = eg
	dy = 17
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dy)
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	if bJ != 0 {
		goto ai
	}
	dz = 0
	dA = m.G0
	f = dA - 32
	m.G0 = f
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[20])))
	ao = Fn2053(m, h, h)
	a = m.M
	bK = h << 3
	if bK == dz {
		goto aj
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+dC, ap+100544, bK)
aj:
	if h < 1 {
		goto ak
	}
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = 100544
	ar = dD
	as = dE
al:
	bQ = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if bQ&-8796093022208 != -1618481116086272 {
		bL = as
		goto am
	}
	dF = Fn2062(m, base.I32_wrap_i64(bQ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(dF)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bR
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bR
	d0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = d0
	Fn2059(m, ao, ar, f)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = dG
am:
	bM = ar + 1
	if h != bM {
		aq = aq + 8
		ar = bM
		as = bL
		goto al
	}
ak:
	m.G0 = f + 32
	bS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(ao)
	d1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn994(m, b+96, b+16, 1057320, b)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
an:
	m.G0 = b + 2176
	return
a:
	return
c:
	b3 = Fn1985(m, aw, 7)
	a = m.M
	k = b3
	goto d
e:
	az = ax
	goto f
g:
	ca = Fn1985(m, aC, 7)
	a = m.M
	o = ca
	goto h
i:
	aF = aD
	goto j
k:
	ch = Fn1985(m, aI, 7)
	a = m.M
	r = ch
	goto l
m:
	aL = aJ
	goto n
o:
	co = Fn1985(m, aO, 7)
	a = m.M
	u = co
	goto p
q:
	aR = aP
	goto r
s:
	cv = Fn1985(m, aU, 7)
	a = m.M
	x = cv
	goto t
u:
	aX = aV
	goto v
w:
	cC = Fn1985(m, a0, 7)
	a = m.M
	A = cC
	goto x
y:
	a3 = a1
	goto z
A:
	bV = bT
	goto B
C:
	a5 = at
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(a6)
	goto J
K:
	cT = Fn1985(m, bc, 7)
	a = m.M
	E = cT
	goto L
M:
	bf = bd
	goto N
O:
	c0 = Fn1985(m, bi, 7)
	a = m.M
	H = c0
	goto P
Q:
	bl = bj
	goto R
S:
	c7 = Fn1985(m, bo, 7)
	a = m.M
	K = c7
	goto T
U:
	br = bp
	goto V
W:
	de = Fn1985(m, bu, 7)
	a = m.M
	O = de
	goto X
Y:
	bx = bv
	goto Z
aa:
	dl = Fn1985(m, bA, 7)
	a = m.M
	R = dl
	goto ab
ac:
	bD = bB
	goto ad
ae:
	ds = Fn1985(m, bF, 7)
	a = m.M
	U = ds
	goto af
ag:
	bI = bG
	goto ah
ai:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bJ)
	goto an
}
func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, d, w, x, e, y, z, f, A, B, C, D int32
	var E, F, G int32
	var c, g, H, I, J, h, i, K, L, N, O, j, k, P, Q, l int64
	var R, S, n, T, U, o, V, W, p, q, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, r, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq float64
	s = m.G0
	b = s - 4560
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+432)) < 131073 {
		goto d
	}
	Fn465(m, b+432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	d = v + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1024)))
	al = *(*float64)(unsafe.Add(a, uint32(d)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	Fn1289(m, l0, b+256, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto e
	}
	am = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 6 {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(an) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	i = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	Fn651(m, b+416, b+224, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	k = 4680907422221467648
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	Fn888(m, b+400, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if f < 6 {
		goto c
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ao) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	n = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn651(m, b+384, b+160, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	p = 4680907971977281536
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	Fn888(m, b+368, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2512) {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+2512)) < 131073 {
		goto f
	}
	Fn465(m, b+2512)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	ap = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = ap
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	X = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn2092(m, b+2480, b+96, 86240, 1089360)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn1291(m, b+272, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	aq = *(*float64)(unsafe.Add(a, uint32(d)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aq
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1024)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn1296(m, b+2512, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	m.G0 = b + 4560
	return
a:
	return
b:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	goto g
c:
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	goto h
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, ao, ap, aq, ar, C, D, h, E, as, F, G, H int32
	var n, at, o, p, au, av, aw, ax, ay, az, f, q, aA, aB, aC, i int32
	var r, aD, aE, aF, I, J, s, j, aG, aH, aI, aJ, k, aK, aL, l int32
	var K, L, N, O, c, aM, aN, P, aO, aP, d, aQ, g, t, Q, u int32
	var aR, aS, aT, v, w, x, aU, aV, R, S, aW int32
	var T, aX, aY, aZ, a0, a1, a2, U, a3, a4, a5, V, a6, a7, a8, a9 int64
	var W, y, ba, bb, bc, z, bd, be, X, Y, bf, bg, bh, bi, Z, aa int64
	var bj, ab, bk, bl, bm int64
	var e, ac, A, ad, ae, af, bn, ag, ah, ai, aj, ak, B, bo, bp, bq float64
	al = m.G0
	b = al - 2288
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+208)) < 131073 {
		goto e
	}
	Fn465(m, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	Fn2092(m, b+192, b+160, 102032, 1184472)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	Fn38(m, l2, b+144)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	Fn2092(m, b+2272, b+128, 101816, 1184544)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	if U == 1 {
		C = b + 192
		goto g
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn773(m, b+2272, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = b + 2272
g:
	e = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
i:
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if V == 7 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4607182418800017408
k:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	Fn2092(m, b+176, b+96, 102672, 1184616)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	F = b + 80
	G = 102624
	H = 4
	W = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if W&-129 == 67 {
		goto l
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2
	if f != 0 {
		goto m
	}
	ag = float64(1)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ag
o:
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	ba = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	if 1 < uint64(y+-1) {
		goto p
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+192))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto c
	}
	r = h | 80
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	Fn2092(m, b+2272, b+48, 90312, 1184688)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn2092(m, b+2272, b+32, 102008, 1184760)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+176))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aF = 4
	I = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[4]))))
	s = I * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	if uint32(aG) <= uint32(j) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = j + J
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = 7
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(j)>>4)))) = uint8(aI)
	k = j
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	l = aL + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	K = k + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto s
	}
	N = L
t:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = O + base.I32_trunc_sat_f64_u(bq)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bo
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bp
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_s(r)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ae
	aN = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aN)
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
	if P != 0 {
		goto u
	}
	aO = 0
	aP = m.G0
	d = aP - 32
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[23])))
	t = Fn2053(m, g, g)
	a = m.M
	Q = g << 3
	if Q == aO {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*int32)(unsafe.Add(a, uint32(u+t)+4))
	base.MemoryCopy(m, u+aR, u+102072, Q)
v:
	if g < 1 {
		goto w
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	v = 102072
	w = aS
	x = aT
x:
	Z = *(*int64)(unsafe.Add(a, uint32(x+v)))
	if Z&-8796093022208 != -1618481116086272 {
		R = x
		goto y
	}
	aU = Fn2062(m, base.I32_wrap_i64(Z))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aU)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aa
	bj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bj
	Fn2059(m, t, w, d)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	R = aV
y:
	S = w + 1
	if g != S {
		v = v + 8
		w = S
		x = R
		goto x
	}
w:
	m.G0 = d + 32
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(t)
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn994(m, b+2256, b+16, 1058328, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
z:
	m.G0 = b + 2288
	return
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		D = 0
		goto A
	}
	ac = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ac)), e)
	if base.F64_lt(A, float64(0)) != 0 {
		goto B
	}
	ad = A
C:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
A:
	h = D
	goto i
B:
	ad = base.F64_add(A, ac)
	goto C
j:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2
	E = base.I32_trunc_sat_f64_u(ae)
	if E != 0 {
		goto D
	}
	af = float64(0)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = af
	if E == 0 {
		goto o
	}
	goto k
D:
	af = float64(1)
	goto E
l:
	bn = *(*float64)(unsafe.Add(a, uint32(F)))
	n = base.I32_trunc_sat_f64_u(bn)
	if G == n {
		f = 1
		goto b
	}
	at = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + n
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if au != H {
		goto F
	}
	if W == 195 {
		goto G
	}
	av = Fn2073(m, G, n, H)
	a = m.M
	f = av
	goto b
F:
	f = at
	goto b
G:
	aw = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	ay = *(*int32)(unsafe.Add(a, uint32(p+4)))
	az = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	f = base.B2i32(aw == ax) & base.B2i32(ay == az)
	goto b
m:
	ag = float64(0)
	goto n
c:
	r = h | 16
	goto f
p:
	if y == 0 {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	q = b + 64
	z = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if z != 1 {
		goto H
	}
	aj = *(*float64)(unsafe.Add(a, uint32(q)))
	ak = float64(0)
	i = base.F64_gt(aj, ak) | base.F64_lt(aj, ak)
d:
	if i == 0 {
		goto c
	}
	r = h | 80
	goto f
H:
	B = *(*float64)(unsafe.Add(a, uint32(q)))
	if z&-129 == 67 {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[1]))
		aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(B))))
		i = base.B2i32(aC != aA)
		goto d
	}
	if z == 4 {
		i = base.F64_ne(B, float64(0))
		goto d
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(B) != 0)
	goto d
q:
	aJ = Fn1985(m, J, 7)
	a = m.M
	k = aJ
	goto r
s:
	N = K
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(P)
	goto z
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var z, a, A, B, C, D, E, j, F, G, k, l, n, H, o, p int32
	var q, I, J int32
	var e, K, L, N, O, P, Q, r, s, f, t, R, S, T, U, V int64
	var W, X, g, u, Y, Z, aa, ab, ac, ad, ae int64
	var af, c, v, h, w, ag, d, x, i, y, ah, ai float64
	z = m.G0
	a = z - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(A-(a+336)) < 131073 {
		goto b
	}
	Fn465(m, a+336)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = L
	Fn2092(m, a+304, a+160, 99592, 1138392)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Q
	Fn2092(m, a+288, a+144, 88568, 1138464)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = s
	E = *(*int32)(unsafe.Add(b, _consts[1]))
	j = E + l1
	af = *(*float64)(unsafe.Add(b, uint32(j)+2248))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = af
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	t = int64(*(*uint8)(unsafe.Add(b, uint32(j)+2256)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = r
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = R
	Fn1291(m, a+272, a+128, a+112, a+96)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if S == 1 {
		k = a + 304
		goto e
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = U
	Fn773(m, a+208, a+80)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = a + 208
e:
	c = *(*float64)(unsafe.Add(b, uint32(k)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	V = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if V == 1 {
		o = a + 272
		goto h
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = X
	Fn773(m, a+192, a+64)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = a + 192
h:
	ag = *(*float64)(unsafe.Add(b, uint32(o)))
	d = base.F64_add(base.F64_sub(float64(32), ag), float64(-1))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_s(n & base.I32_rotl(int32(-2), q))
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	u = 4629700416936869888
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	Y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Y
	Fn1023(m, a+240, a+48, a+32)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+248))
	if Z != 1 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if aa != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	ah = *(*float64)(unsafe.Add(b, uint32(a)+240))
	ai = *(*float64)(unsafe.Add(b, uint32(a)+320))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(ah, ai)
d:
	m.G0 = a + 2384
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto k
	}
	v = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto l
	}
	w = h
m:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
k:
	n = l
	goto g
l:
	w = base.F64_add(h, v)
	goto m
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		p = 0
		goto n
	}
	x = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), x)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto o
	}
	y = i
p:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
n:
	q = p
	goto j
o:
	y = base.F64_add(i, x)
	goto p
c:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ae
	Fn602(m, l0, a+16, a)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, S, T, U, c, l, n, V, W, X, h, w, e, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, o, ao int32
	var ap, aq, i, ar, as, x, at, au, av, f, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, y, aQ int32
	var z, A, aR, aS, aT int32
	var d, p, aU, aV, q, B, C, aW, r, aX, aY, aZ, a0, a1, a2, D int64
	var a3, a4, a5, a6, s, E, F, j, G, H, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, I int64
	var g, J, K, L, t, k, N, O, u, v, P, bi, Q float64
	R = m.G0
	b = R - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+368)) < 131073 {
		goto e
	}
	Fn465(m, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	c = U + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = g
	p = base.I64_extend_i32_u(l) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	if 1 < uint32((l+-1)&255) {
		goto l
	}
	J = float64(0)
	if base.F64_gt(g, J)|base.F64_lt(g, J) == 1 {
		goto f
	}
	v = g
m:
	P = float64(0)
	if base.F64_gt(v, P)|base.F64_lt(v, P) != 1 {
		goto b
	}
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn2092(m, b+352, b+160, 88192, 1123344)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	bi = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bi
	if D != 81 {
		goto o
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	Fn726(m, b+320, b+128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	Q = *(*float64)(unsafe.Add(a, uint32(c)+120))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if s&127 != 67 {
		goto h
	}
	f = base.I32_trunc_sat_f64_u(Q)
	aw = *(*int32)(unsafe.Add(a, _consts[25]))
	if aw != f {
		goto p
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = ax
p:
	ay = *(*int32)(unsafe.Add(a, _consts[27]))
	if ay != f {
		goto q
	}
	az = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = az
q:
	aA = *(*int32)(unsafe.Add(a, _consts[29]))
	if aA != f {
		goto r
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = aB
r:
	aC = *(*int32)(unsafe.Add(a, _consts[31]))
	if aC != f {
		goto s
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = aD
s:
	aE = *(*int32)(unsafe.Add(a, _consts[33]))
	if aE != f {
		goto t
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = aF
t:
	aG = *(*int32)(unsafe.Add(a, _consts[35]))
	if aG != f {
		goto u
	}
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aH
u:
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	if aI != f {
		goto v
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = aJ
v:
	aK = *(*int32)(unsafe.Add(a, _consts[39]))
	if aK != f {
		goto h
	}
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = aL
h:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Q
	E = 4678818899884507136
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	Fn1130(m, b+288, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	Fn1291(m, b+2432, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 0
	aP = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	if y == aP {
		goto i
	}
	if uint32(l1) < uint32(y) {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	z = int32(uint32(l1) >> 5)
	A = aQ + z&134217472 + z&224
	bg = *(*int64)(unsafe.Add(a, uint32(A)))
	bh = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bh^-1) == 0 {
		goto i
	}
w:
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(l1)>>9)))) = uint8(aS)
i:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
b:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2448
	return
a:
	return
j:
	v = base.F64_convert_i32_u(x)
	goto m
k:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	ar = Fn2087(m, b+192, b+176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = base.B2i32(ar == -1)
	goto j
x:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	o = b + 208
	r = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if r != 1 {
		goto y
	}
	N = *(*float64)(unsafe.Add(a, uint32(o)))
	O = float64(0)
	i = base.F64_gt(N, O) | base.F64_lt(N, O)
c:
	if i == 0 {
		goto b
	}
	goto n
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	B = base.I64_extend_i32_u(w)
	C = B & 255
	k = *(*float64)(unsafe.Add(a, uint32(c)+120))
	if B&127 != 67 {
		goto z
	}
	e = base.I32_trunc_sat_f64_u(k)
	Y = *(*int32)(unsafe.Add(a, _consts[25]))
	if Y != e {
		goto A
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = Z
A:
	aa = *(*int32)(unsafe.Add(a, _consts[27]))
	if aa != e {
		goto B
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = ab
B:
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	if ac != e {
		goto C
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = ad
C:
	ae = *(*int32)(unsafe.Add(a, _consts[31]))
	if ae != e {
		goto D
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = af
D:
	ag = *(*int32)(unsafe.Add(a, _consts[33]))
	if ag != e {
		goto E
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ah
E:
	ai = *(*int32)(unsafe.Add(a, _consts[35]))
	if ai != e {
		goto F
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = aj
F:
	ak = *(*int32)(unsafe.Add(a, _consts[37]))
	if ak != e {
		goto G
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = al
G:
	am = *(*int32)(unsafe.Add(a, _consts[39]))
	if am != e {
		goto H
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = an
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = k
	goto k
l:
	if l&255 == 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	n = b + 224
	q = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if q != 1 {
		goto I
	}
	K = *(*float64)(unsafe.Add(a, uint32(n)))
	L = float64(0)
	h = base.F64_gt(K, L) | base.F64_lt(K, L)
d:
	if h == 0 {
		goto x
	}
	goto f
I:
	t = *(*float64)(unsafe.Add(a, uint32(n)))
	if q&-129 == 67 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[1]))
		X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(t))))
		h = base.B2i32(X != V)
		goto d
	}
	if q == 4 {
		h = base.F64_ne(t, float64(0))
		goto d
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(t) != 0)
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = k
	if w&255 != 1 {
		goto k
	}
	x = base.F64_gt(k, float64(0))
	goto j
y:
	u = *(*float64)(unsafe.Add(a, uint32(o)))
	if r&-129 == 67 {
		ao = 0
		ap = *(*int32)(unsafe.Add(a, _consts[1]))
		aq = *(*int32)(unsafe.Add(a, uint32(ap+base.I32_trunc_sat_f64_u(u))))
		i = base.B2i32(aq != ao)
		goto c
	}
	if r == 4 {
		i = base.F64_ne(u, float64(0))
		goto c
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(u) != 0)
	goto c
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn2092(m, b+320, b+144, 88176, 1123416)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, y, z, d, e, A, B, g, C, D, E, f, F int32
	var G, H, I, J, K, L, h, i, j int32
	var c, N, n, O, P, Q, R, S, T, o, U, V, k, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL int64
	var p, aM, aN, q, r, s, t, u, l, aO float64
	v = m.G0
	b = v - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+480)) < 131073 {
		goto c
	}
	Fn465(m, b+480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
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
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	d = z + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(e)
	if e == y {
		goto d
	}
	if e != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto d
	}
h:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	aM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aM
	aN = *(*float64)(unsafe.Add(a, uint32(d)+40))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = aN
	if n != 1 {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
j:
	q = *(*float64)(unsafe.Add(a, uint32(b)+352))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_add(q, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = q
	if e != 6 {
		goto k
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	Fn572(m, b+336, b+208)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(o+-1) {
		goto l
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+336))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
f:
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	Fn1298(m, b+400, b+80, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
n:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto o
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto g
	}
	if i&2147483519 == 67 {
		goto g
	}
	aO = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aO) != 0) != 0 {
		j = h
		goto p
	}
g:
	j = b
p:
	aI = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
q:
	m.G0 = b + 2544
	return
a:
	return
d:
	Fn1983(m, 42, 73624)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	Fn740(m, b+352, b+320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	Fn2092(m, b+368, b+304, 72288, 1250208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	Fn1921(m, b+416, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto n
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn2092(m, b+384, b+176, 72288, 1069848)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn1921(m, b+400, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
l:
	if o == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	g = b + 192
	k = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if k != 1 {
		goto r
	}
	t = *(*float64)(unsafe.Add(a, uint32(g)))
	u = float64(0)
	f = base.F64_gt(t, u) | base.F64_lt(t, u)
b:
	if f == 0 {
		goto f
	}
	goto e
r:
	l = *(*float64)(unsafe.Add(a, uint32(g)))
	if k&-129 == 67 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[1]))
		E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(l))))
		f = base.B2i32(E != C)
		goto b
	}
	if k == 4 {
		f = base.F64_ne(l, float64(0))
		goto b
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(l) != 0)
	goto b
o:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto q
}
func Fn378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a0, b, a1, a2, A, a3, a4, a5, k, T, U, B, l, a6, a7, a8 int32
	var a9, d, ba, V, bb, W, bc, X, bd, Y, Z, C, n, be, bf, bg int32
	var bh, o, bi, bj, p, aa, ab, ac, c, q, bk, bl, ad, bm, bn, e int32
	var bo, i, D, ae, E, bp, bq, br, F, G, H, bs, bt, af, ag, bu int32
	var ah, r, bv, ai, bw, aj, ak, bx, by, bz, al, f, bA, s, I, bB int32
	var am, an, ao, ap, bC, aq, bD, ar, as, bE, bF, bG, bH, bI, at, bJ int32
	var au, av, bK, aw, ax, J, t, bL, bM, bN, bO, u, bP, bQ, v, ay int32
	var az, aA, w, bR, bS, aB, bT, bU, g, bV, j, K, aC, L, bW, bX int32
	var bY, N, O, P, bZ, b0, aD, aE, b1, b2, aF, h, b3, x, Q, b4 int32
	var aG, aH, aI, aJ, b5, aK, b6, aL, aM, b7, b8, b9, ca, cb, cc int32
	var y, aN, cd, ce, R, aO, aP, cf, aQ, cg, ch, ci, aR, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, aS, aT, cu, aU, cv, cw, cx, cy int64
	var aV, cz, cA, cB, cC, cD, cE, cF, cG int64
	var aW, aX, aY, aZ, S, z, cH, cI, cJ, cK float64
	a0 = m.G0
	b = a0 - 2288
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a1-(b+208)) < 131073 {
		goto f
	}
	Fn465(m, b+208)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aN+-1) {
		goto k
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto g
	}
h:
	Fn1983(m, 42, 107456)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[4]))))
	B = T * 12
	l = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	if uint32(a6) <= uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5]))) = l + U
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = 37
	*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(l)>>4)))) = uint8(a8)
	d = l
m:
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ba+d))) = l1
	V = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	W = bb + d + V
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+16)) = uint8(V)
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bc+d)+4)) = 1
	X = b + 192
	bd = 2
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[4]))))
	C = Y * 12
	n = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	be = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	if uint32(be) <= uint32(n) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5]))) = n + Z
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	bg = 7
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(n)>>4)))) = uint8(bg)
	o = n
o:
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_convert_i32_u(o)
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	p = bj + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bd)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	aa = o + 16
	ab = 2147483647
	if uint32(aa) < uint32(ab) {
		goto p
	}
	ac = ab
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	q = c + base.I32_trunc_sat_f64_u(z)
	bk = 7
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bk)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 0
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bl)
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if ad != 0 {
		goto r
	}
	bm = 0
	bn = m.G0
	e = bn - 32
	m.G0 = e
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[43])))
	D = Fn2053(m, i, i)
	a = m.M
	ae = i << 3
	if ae == bm {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bp, E+107400, ae)
s:
	if i < 1 {
		goto t
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	F = 107400
	G = bq
	H = br
u:
	aO = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aO&-8796093022208 != -1618481116086272 {
		af = H
		goto v
	}
	bs = Fn2062(m, base.I32_wrap_i64(aO))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bs)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aP
	cf = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cf
	Fn2059(m, D, G, e)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	af = bt
v:
	ag = G + 1
	if i != ag {
		F = F + 8
		G = ag
		H = af
		goto u
	}
t:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(D)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	cg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	Fn994(m, b+2272, b+112, 1064160, b+96)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
w:
	ah = c + d
	aR = *(*int64)(unsafe.Add(a, uint32(b)+200))
	r = base.I32_wrap_i64(aR)
	*(*uint8)(unsafe.Add(a, uint32(ah)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(ah)+8)) = z
	if uint32(r) < 3 {
		goto d
	}
	bv = 0
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	if ai == bv {
		goto d
	}
	if uint32(d) < uint32(ai) {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = int32(uint32(d) >> 5)
	ak = bw + aj&134217472 + aj&224
	cj = *(*int64)(unsafe.Add(a, uint32(ak)))
	ck = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	if cj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ck^-1) == 0 {
		goto d
	}
x:
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(d)>>9)))) = uint8(by)
d:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = z
	al = 0
	cH = *(*float64)(unsafe.Add(a, uint32(l3)))
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cl == 7 {
		goto z
	}
	f = al
A:
	if f == 0 {
		s = al
		goto B
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	s = bA
B:
	if s == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[44])))
	if int32(uint32(I)>>16) != s {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	am = c + bB
	an = I & 65535
	ao = 3
	ap = an << (uint(ao) % 32)
	*(*float64)(unsafe.Add(a, uint32(am+ap+I&65528)+8)) = z
	*(*uint8)(unsafe.Add(a, uint32(am+an+ap&524224))) = uint8(r)
	if uint32(r) < uint32(ao) {
		goto c
	}
	bC = 0
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	if aq == bC {
		goto c
	}
	if uint32(f) < uint32(aq) {
		goto C
	}
	bD = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = int32(uint32(f) >> 5)
	as = bD + ar&134217472 + ar&224
	cm = *(*int64)(unsafe.Add(a, uint32(as)))
	cn = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if cm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(cn^-1) == 0 {
		goto c
	}
C:
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(bE+int32(uint32(f)>>9)))) = uint8(bF)
c:
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	at = Fn1963(m, bH, 6)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	au = at + bJ
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(au))) = bI + 374
	av = b + 176
	bK = 2
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[4]))))
	J = aw * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	if uint32(bL) <= uint32(t) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5]))) = t + ax
	bM = *(*int32)(unsafe.Add(a, _consts[7]))
	bN = 7
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(t)>>4)))) = uint8(bN)
	u = t
E:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_convert_i32_u(u)
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bQ + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(bK)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bP)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ay = u + 16
	az = 2147483647
	if uint32(ay) < uint32(az) {
		goto F
	}
	aA = az
G:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aA
	cI = *(*float64)(unsafe.Add(a, uint32(b)+176))
	w = c + base.I32_trunc_sat_f64_u(cI)
	bR = 6
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(bR)
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = base.F64_convert_i32_u(at)
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bS)
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if aB != 0 {
		goto H
	}
	bT = 0
	bU = m.G0
	g = bU - 32
	m.G0 = g
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[46])))
	K = Fn2053(m, j, j)
	a = m.M
	aC = j << 3
	if aC == bT {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(L+K)+4))
	base.MemoryCopy(m, L+bW, L+107448, aC)
I:
	if j < 1 {
		goto J
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	N = 107448
	O = bX
	P = bY
K:
	aS = *(*int64)(unsafe.Add(a, uint32(P+N)))
	if aS&-8796093022208 != -1618481116086272 {
		aD = P
		goto L
	}
	bZ = Fn2062(m, base.I32_wrap_i64(aS))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bZ)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aT
	cu = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = cu
	Fn2059(m, K, O, g)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = b0
L:
	aE = O + 1
	if j != aE {
		N = N + 8
		O = aE
		P = aD
		goto K
	}
J:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(K)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	cv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	Fn994(m, b+2272, b+48, 1064304, b+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b2 == 0 {
		goto N
	}
	aF = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cy == 7 {
		goto O
	}
	h = aF
P:
	if h == 0 {
		x = aF
		goto Q
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	x = b3
Q:
	if x == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[47])))
	if int32(uint32(Q)>>16) != x {
		goto j
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aG = c + b4
	aH = Q & 65535
	aI = 3
	aJ = aH << (uint(aI) % 32)
	cK = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(aG+aJ+Q&65528)+8)) = cK
	*(*uint8)(unsafe.Add(a, uint32(aG+aH+aJ&524224))) = uint8(aV)
	if uint32(base.I32_wrap_i64(aV)) < uint32(aI) {
		goto b
	}
	b5 = 0
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	if aK == b5 {
		goto b
	}
	if uint32(h) < uint32(aK) {
		goto R
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[9]))
	aL = int32(uint32(h) >> 5)
	aM = b6 + aL&134217472 + aL&224
	cz = *(*int64)(unsafe.Add(a, uint32(aM)))
	cA = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	if cz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(cA^-1) == 0 {
		goto b
	}
R:
	b7 = *(*int32)(unsafe.Add(a, _consts[10]))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(h)>>9)))) = uint8(b8)
b:
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	m.G0 = b + 2288
	return
k:
	if aN == 0 {
		goto h
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	A = b + 128
	R = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if R != 1 {
		goto S
	}
	aY = *(*float64)(unsafe.Add(a, uint32(A)))
	aZ = float64(0)
	k = base.F64_gt(aY, aZ) | base.F64_lt(aY, aZ)
e:
	if k == 0 {
		goto h
	}
	goto g
S:
	S = *(*float64)(unsafe.Add(a, uint32(A)))
	if R&-129 == 67 {
		a3 = 0
		a4 = *(*int32)(unsafe.Add(a, _consts[1]))
		a5 = *(*int32)(unsafe.Add(a, uint32(a4+base.I32_trunc_sat_f64_u(S))))
		k = base.B2i32(a5 != a3)
		goto e
	}
	if R == 4 {
		k = base.F64_ne(S, float64(0))
		goto e
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(S) != 0)
	goto e
l:
	a9 = Fn1985(m, U, 37)
	a = m.M
	d = a9
	goto m
n:
	bh = Fn1985(m, Z, 7)
	a = m.M
	o = bh
	goto o
p:
	ac = aa
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(ad)
	goto w
N:
	Fn1983(m, 42, 72808)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1983(m, 42, 72808)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	f = base.I32_trunc_sat_f64_u(cH)
	goto A
i:
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	Fn718(m, b+2272, b+80, 77808, b+64, 1244448, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto c
D:
	bO = Fn1985(m, ax, 7)
	a = m.M
	u = bO
	goto E
F:
	aA = ay
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(aB)
	goto M
O:
	h = base.I32_trunc_sat_f64_u(cJ)
	goto P
j:
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	Fn718(m, b+2272, b+16, 87984, b, 1244592, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, b, ah, ai, l, h, aj, ak, c, C, q, al, am, an, D, E int32
	var F, G, r, ao, s, t, ap, aq, ar, as, at, au, j, i, av, aw int32
	var d, H, u, ax, ay, az, I, J, K, L, v, aA, w, x, aB, aC int32
	var k, y, N, n, o, aD, p, z, aE, O, P, Q, aF, R, aG, aH int32
	var aI, aJ, aK int32
	var S, A, aL, aM, T, f, U, V, aN, aO, aP, aQ, aR, W, aS, aT int64
	var X, g, Y, Z, aU, aV, aW, aX, aY, aa, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, B, a8, ab, ac, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, ad, e, ae, af, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv float64
	ag = m.G0
	b = ag - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+448)) < 131073 {
		goto g
	}
	Fn465(m, b+448)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	l = base.I32_wrap_i64(A)
	if l != 33 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	h = b + 400
	aj = 0
	ak = m.G0
	c = ak - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(b+256)))
	q = C + base.I32_trunc_sat_f64_u(bn)
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if al == aj {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if am != 0 {
		goto n
	}
m:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
b:
	V = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aN
	D = base.I32_wrap_i64(V)
	if D == 33 {
		goto o
	}
	if D != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
h:
	m.G0 = c + 48
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	E = b + 240
	F = 7664
	G = 6
	W = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if W&-129 == 67 {
		goto q
	}
	j = 0
c:
	if j != 0 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	i = b + 384
	av = 0
	aw = m.G0
	d = aw - 48
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(b+224)))
	u = H + base.I32_trunc_sat_f64_u(bq)
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if ax == av {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ay != 0 {
		goto s
	}
r:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = X
e:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Z
	aU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU
	I = base.I32_wrap_i64(Z)
	if I == 33 {
		goto t
	}
	if I != 6 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
i:
	m.G0 = d + 48
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	J = b + 208
	K = 7648
	L = 8
	aa = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if aa&-129 == 67 {
		goto v
	}
	k = 0
f:
	y = base.B2i32(k == 0)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(y)
	if A == 0 {
		goto d
	}
	if y == 0 {
		goto d
	}
	if A != 7 {
		goto j
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bt) != 0 {
		goto j
	}
d:
	N = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto x
	}
	o = N
y:
	if o == 0 {
		p = N
		goto z
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(n+o)+6)))
	p = aD
z:
	if p == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+p<<2&28)+uint32(_consts[48])))
	if int32(uint32(z)>>16) != p {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n+o)+12))
	O = n + aE
	P = z & 65535
	Q = P << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	B = a4
	R = O + Q + z&65528 + 8
A:
	bv = *(*float64)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn2092(m, b+416, b+96, 72720, 1065672)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = 4679746887698350080
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn1922(m, b+288, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto B
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
C:
	m.G0 = b + 2496
	return
a:
	return
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	ae = 4679747987209977856
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn742(m, b+368, b+192, b+176, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn1981(m, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if uint32(l&-5) < 3 {
		goto D
	}
	if l&-129 != 67 {
		goto d
	}
D:
	y = base.B2i32(l != 6)
	goto w
n:
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(C+an)))
	if f == 0 {
		U = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn1964(m, c+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto h
o:
	aO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bo = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bo))
	goto h
q:
	bp = *(*float64)(unsafe.Add(a, uint32(E)))
	r = base.I32_trunc_sat_f64_u(bp)
	if F == r {
		j = 1
		goto c
	}
	ao = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = s + r
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap != G {
		goto E
	}
	if W == 195 {
		goto F
	}
	aq = Fn2073(m, F, r, G)
	a = m.M
	j = aq
	goto c
E:
	j = ao
	goto c
F:
	ar = *(*int32)(unsafe.Add(a, uint32(t+4)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	at = *(*int32)(unsafe.Add(a, uint32(t+6)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	j = base.B2i32(ar == as) & base.B2i32(at == au)
	goto c
s:
	az = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(H+az)))
	if g == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn1964(m, d+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto i
t:
	aV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aW
	Fn1036(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	br = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(br))
	goto i
v:
	bs = *(*float64)(unsafe.Add(a, uint32(J)))
	v = base.I32_trunc_sat_f64_u(bs)
	if K == v {
		k = 1
		goto f
	}
	aA = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = w + v
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB != L {
		goto G
	}
	if aa == 195 {
		goto H
	}
	aC = Fn2073(m, K, v, L)
	a = m.M
	k = aC
	goto f
G:
	k = aA
	goto f
H:
	aZ = *(*int64)(unsafe.Add(a, uint32(x+4)))
	a0 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	a1 = *(*int64)(unsafe.Add(a, uint32(x+4)))
	a2 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	k = base.B2i32(aZ == a0) & base.B2i32(a1 == a2)
	goto f
x:
	o = base.I32_trunc_sat_f64_u(bu)
	goto y
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	Fn716(m, b+288, b+112, 72872, 1065600)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	B = a7
	R = b + 288
	goto A
B:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto C
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, x, aa, y, z, p, h, ab, ac, ad, ae, i int32
	var af, ag, j, A, B, C, q, c, ah, ai, aj, ak, D, al, am, d int32
	var an, f, r, E, s, ao, ap, aq, t, u, v, ar, as, F, G, at int32
	var au, av, aw, H, ax, ay, az, aA, I, J, w, k, aB, aC, aD, aE int32
	var g, aF, K, l, L, aG, aH, aI int32
	var e, aJ, n, N, O, aK, P, aL, aM, aN, aO, aP, Q, aQ, aR, R int64
	var aS, S, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, T, a3, a4, a5 int64
	var U, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, o, V, bh float64
	W = m.G0
	b = W - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+272)) < 131073 {
		goto b
	}
	Fn465(m, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	Fn399(m, b+2320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	x = b + 256
	aa = 6
	y = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[4]))))
	p = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	if uint32(ab) <= uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5]))) = h + z
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(h)>>4)))) = uint8(ad)
	i = h
e:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(i)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	j = ag + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	A = i + 16
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto f
	}
	C = B
g:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = q + base.I32_trunc_sat_f64_u(be)
	ah = 1793
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aJ)
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ai)
	aj = 1794
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(aj)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = n
	ak = 6
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ak)
	D = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	if D != 0 {
		goto h
	}
	al = 0
	am = m.G0
	d = am - 32
	m.G0 = d
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[54])))
	r = Fn2053(m, f, f)
	a = m.M
	E = f << 3
	if E == al {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+ao, s+103544, E)
i:
	if f < 1 {
		goto j
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 103544
	u = ap
	v = aq
k:
	N = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if N&-8796093022208 != -1618481116086272 {
		F = v
		goto l
	}
	ar = Fn2062(m, base.I32_wrap_i64(N))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ar)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	Fn2059(m, r, u, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	F = as
l:
	G = u + 1
	if f != G {
		t = t + 8
		u = G
		v = F
		goto k
	}
j:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(r)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn994(m, b+2320, b+192, 1059048, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
m:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if Q != 7 {
		goto c
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		goto c
	}
	o = float64(0)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	V = float64(0)
	if base.F64_gt(o, V)|base.F64_lt(o, V) != 1 {
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	Fn2092(m, b+240, b+112, 88688, 1059120)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ay != 1 {
		goto p
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = a0
q:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_add(bh, float64(1))
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	Fn718(m, b+2320, b+80, 88688, b+64, 1059192, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[4]))))
	w = I * 12
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	if uint32(aB) <= uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5]))) = k + J
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = 72
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(aD)
	g = k
s:
	aF = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	l = K + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	L = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, K+L, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(q+g))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(g)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn718(m, b+2320, b+48, 88784, b+32, 1059264, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if Q == 0 {
		goto t
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn718(m, b+2320, b+16, 4208, b, 1176408, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
o:
	m.G0 = b + 2336
	return
a:
	return
d:
	ae = Fn1985(m, z, 7)
	a = m.M
	i = ae
	goto e
f:
	C = A
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	goto m
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn2092(m, b+2320, b+160, 88688, 1176336)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = S
	if R != S {
		goto u
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+256))
	H = base.F64_gt(bg, float64(0))
v:
	o = base.F64_convert_i32_u(H)
	goto n
u:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	av = Fn2087(m, b+144, b+128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = base.B2i32(av == -1)
	goto v
t:
	Fn1983(m, 42, 72808)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	Fn740(m, b+2320, b+96)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto q
r:
	aE = Fn1985(m, J, 72)
	a = m.M
	g = aE
	goto s
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn512(m *base.Module, l0 int32) {
	a := m.M
	var r, S, b, s, k, t, T, U, V, g, W, X, Y, u, v, Z int32
	var aa, w, l, n, e, x, ab, ac, y, ad, z, ae, A, B, d, C int32
	var af, ag, D, E, o, h, ah, ai, aj, ak, f, al, F, i, G, am int32
	var an, ao, ap, aq, ar, as, at, au, H, I, p, J, K, av, q, aw int32
	var ax int32
	var c, ay, az, aA, aB, aC, aD, L, aE, aF, aG, j, N, aH, aI, aJ int64
	var aK, aL, aM, aN, O, P, aO, aP, aQ, aR, aS, Q int64
	var aT, R float64
	_, _, _ = Y, aa, ab
	r = 0
	S = m.G0
	b = S - 2496
	m.G0 = b
	s = -1
	k = r
	t = r
f:
	if s == 1 {
		d = k
		C = t
		goto b
	}
	if 33030144 <= uint32(b+432) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+432)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = k
	Fn465(m, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	aT = *(*float64)(unsafe.Add(a, uint32(b)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	V = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = V
	g = b + 408
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	Fn508(m, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	Fn508(m, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = v
	Z = *(*int32)(unsafe.Add(a, _consts[57]))
	if u < Z {
		z = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	aa = 0
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	l = *(*int32)(unsafe.Add(a, _consts[57]))
	if w <= l {
		x = l
		goto g
	}
	n = l
h:
	if n != 0 {
		goto i
	}
	e = 8
j:
	if e < w {
		n = e
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = e
	x = e
g:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[58]))
	y = Fn461(m, ac, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = y
	if y != 0 {
		goto k
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2496
	return
a:
	au = int32(m.ExcTag)
	aS = int64(m.ExcVals[0])
	m.ExcPending = 0
	if au == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
b:
	if C != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	ay = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn2092(m, b+352, b+168, 70256, 1051408)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn1292(m, b+336, b+152, b+136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	D = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[4]))))
	o = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	if uint32(ah) <= uint32(h) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = h + E
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = 72
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(aj)
	f = h
q:
	al = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	i = F + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	G = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, F+G, int32(0), int32(32))
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(an+f))) = am
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	R = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	Fn1177(m, b+272, b+120, b+104)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	aL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn1928(m, b+256, b+88, b+72, b+56, b+40)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
r:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = ar + -1
	*(*int32)(unsafe.Add(a, _consts[61])) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn507(m, b+208, b+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn507(m, b+192, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
d:
	ae = *(*int32)(unsafe.Add(a, _consts[58]))
	A = ae + z*164 + -164
	B = b + 188
	if B == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	d = g
	C = 0
	goto b
k:
	ad = *(*int32)(unsafe.Add(a, _consts[56]))
	z = ad
	goto d
i:
	e = n << 1
	goto j
s:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	goto r
p:
	ak = Fn1985(m, E, 72)
	a = m.M
	f = ak
	goto q
m:
	H = int32(aS)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 188
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if K == 0 {
		goto e
	}
	if J == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if av == J {
		goto t
	}
	q = 0
u:
	if q != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(b)+2492))
		s = q
		k = aw
		t = I
		goto f
	}
	Fn23(m, p, I)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	q = K
	goto u
}
func Fn530(m *base.Module, l0 int32) int32 {
	a := m.M
	var a9, D, ba, U, V, W, bb, q, b, E, i, r, k, j, bc, bd int32
	var be, X, l, bf, bg, F, Y, Z, bh, G, aa, ab, ac, s, bi, t int32
	var bj, bk, ad, bl, ae, f, H, bm, af, ag, ah, ai, aj, ak, bn, bo int32
	var al, bp, am, bq, I, g, br, n, J, bs, o, an, ao, K, bt, ap int32
	var aq, ar, L, as, h, bu, u, at, au, bv, av, aw, ax, bw, ay, az int32
	var v, N, aA, aB, aC, bx, aD, O, aE, aF, aG, aH, by, P, bz, aI int32
	var bA, Q, bB, aJ, bC, aK, aL, aM, aN, aO, bD, bE, aP, bF, p, aQ int32
	var aR, bG, aS, bH, aT, bI, bJ, bK, aU, bL, aV, aW, bM, c, aX, bN int32
	var aY, bO, bP, bQ, R, w, x, y, z, S, aZ, a0, a1 int32
	var bR, A, bS, a2, e, T, bT, bU, bV, bW, bX, a3, a4, bY, d, bZ int64
	var b0, b1, a5 int64
	var a6, B, a7, C, a8, b2, b3 float64
	_, _, _, _, _, _ = ba, bc, br, bG, bL, bO
	a9 = m.G0
	D = a9 - 80
	m.G0 = D
	ba = 4
	U = *(*int32)(unsafe.Add(a, _consts[64]))
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1 <= U+V {
		goto m
	}
	a0 = D
	a1 = 0
n:
	m.G0 = a0 + 80
	return a1
m:
	W = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	q = l0
	b = D
	E = U
	i = V
	r = W
	k = bb
	j = W
o:
	bc = base.B2i32(i <= j)
	if i <= j {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, _consts[66]))
	X = bd + j<<2
q:
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, _consts[67]))
	if l == bf {
		R = q
		w = b
		x = E
		y = i
		z = r
		S = k
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, _consts[68]))
	if l == bg {
		R = q
		w = b
		x = E
		y = i
		z = r
		S = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	if i <= j {
		ae = l
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(k+l)))
	Y = b + 44
	if F != 0 {
		goto s
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	ad = Z
t:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bl == 0 {
		aY = r
		goto u
	}
	ae = ad
r:
	f = r
	H = 0
v:
	e = *(*int64)(unsafe.Add(a, uint32(k+ae+H<<3)))
	if e == -1 {
		c = f
		goto a
	}
	if uint64(e) < 18444492273895866368 {
		goto w
	}
	if e&4398046511104 != 0 {
		goto x
	}
	T = int64(uint64(e)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	a6 = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = a6
	bT = int64(*(*int32)(unsafe.Add(a, _consts[69])))
	if T != bT {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = a6
f:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	ah = b + 24
	B = *(*float64)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ai != 4 {
		a7 = B
		goto y
	}
	if base.F64_lt(B, float64(2.251799813685248e+15)) != 0 {
		goto g
	}
	a7 = base.F64_add(B, float64(-2.251799813685248e+15))
y:
	aj = 1
	ak = base.I32_trunc_sat_f64_s(a7)
	if ak < aj {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ak) < uint32(bn) {
		al = aj
		goto z
	}
g:
	bo = Fn2021(m, B, ai)
	a = m.M
	al = bo
z:
	if al != 0 {
		c = f
		goto a
	}
	bp = 0
	am = *(*int32)(unsafe.Add(a, _consts[70]))
	if am == bp {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, _consts[71]))
	v = am
	N = bq
h:
	aA = N + -1
	aB = aA & base.I32_wrap_i64(int64(uint64(e*-7046029254386353131)>>40))
	aC = *(*int32)(unsafe.Add(a, uint32(v+aB<<2)))
	if aC == 0 {
		c = f
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[72]))
	aD = aB
	O = aC
B:
	aE = O << 3
	bY = *(*int64)(unsafe.Add(a, uint32(bx+aE)))
	if bY == e {
		goto C
	}
	aF = (aD + 1) & aA
	aG = *(*int32)(unsafe.Add(a, uint32(v+aF<<2)))
	if aG != 0 {
		aD = aF
		O = aG
		goto B
	}
	c = f
a:
	aX = H + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aX) < uint32(bN) {
		f = c
		H = aX
		goto v
	}
	aY = c
u:
	bO = 4
	bP = *(*int32)(unsafe.Add(a, _consts[64]))
	bQ = *(*int32)(unsafe.Add(a, _consts[65]))
	R = q
	w = b
	x = bP
	y = bQ
	z = aY
	S = k
e:
	aZ = j + 1
	if aZ < x+y {
		q = R
		b = w
		E = x
		i = y
		r = z
		k = S
		j = aZ
		goto o
	}
	a0 = w
	a1 = z
	goto n
p:
	be = *(*int32)(unsafe.Add(a, _consts[73]))
	X = be + (j-i)<<2
	goto q
s:
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	G = bh + F
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(aa) < uint32(ab) {
		goto D
	}
	ac = ab
E:
	s = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if s == F+16 {
		goto b
	}
	if s < 1 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	t = bi + int32(uint32(s)>>5)&67108832
	bR = *(*int64)(unsafe.Add(a, uint32(t)))
	A = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(s)>>4))) % 64)
	if bR&A == 0 {
		goto b
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[74]))
	if bk == bj {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bS&A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
F:
	a2 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if a2&A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = a2 | A
b:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ac
	ad = s
	goto t
D:
	ac = aa
	goto E
x:
	af = b + 48
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bV = int64(*(*int32)(unsafe.Add(a, _consts[69])))
	if bU != bV {
		c = f
		goto a
	}
	ag = b + 64
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	goto f
w:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	bm = *(*int32)(unsafe.Add(a, _consts[69]))
	if bm != 1 {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	goto f
A:
	I = *(*int32)(unsafe.Add(a, _consts[76]))
	g = 64
G:
	if uint32(g) < uint32(I<<1) {
		g = g << 1
		goto G
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = g
	a3 = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(a3)>>32)) != 0 {
		goto H
	}
	n = base.I32_wrap_i64(a3)
	J = Fn459(m, n+16, 4)
	a = m.M
	if J != 0 {
		goto I
	}
H:
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = 48
	h = bs
d:
	*(*int32)(unsafe.Add(a, _consts[70])) = h
	if uint32(I) < 2 {
		v = h
		N = g
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, _consts[72]))
	u = 1
J:
	a4 = *(*int64)(unsafe.Add(a, uint32(bu+u<<3)))
	if a4 == 0 {
		goto K
	}
	at = (g + 16777215) & base.I32_wrap_i64(int64(uint64(a4*-7046029254386353131)>>40))
	au = h + at<<2
	bv = *(*int32)(unsafe.Add(a, uint32(au)))
	if bv == 0 {
		ay = au
		goto L
	}
	av = at
M:
	aw = (av + 1) & (g + -1)
	ax = h + aw<<2
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bw != 0 {
		av = aw
		goto M
	}
	ay = ax
L:
	*(*int32)(unsafe.Add(a, uint32(ay))) = u
K:
	az = u + 1
	if az != I {
		u = az
		goto J
	}
	v = h
	N = g
	goto h
I:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(n)<<5 | 4
	o = J + 16
	if n == 0 {
		h = o
		goto d
	}
	an = n & 7
	if an == 0 {
		ar = o
		goto N
	}
	ao = an
	K = o
O:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bt)
	ap = K + 1
	aq = ao + -1
	if aq != 0 {
		ao = aq
		K = ap
		goto O
	}
	ar = ap
N:
	if uint32(n) < 8 {
		h = o
		goto d
	}
	L = ar
P:
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	as = L + 8
	if as != o+n {
		L = as
		goto P
	}
	h = o
	goto d
C:
	aH = q + O
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if by != 0 {
		c = f
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(P)
	bz = 0
	aI = *(*int32)(unsafe.Add(a, _consts[78]))
	if aI == bz {
		c = P
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(l) < uint32(bA) {
		c = P
		goto a
	}
	Q = 1
	bB = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(l)>>4)<<(uint(Q)%32)))))
	*(*int32)(unsafe.Add(a, _consts[79])) = aJ
	if aJ == bB {
		c = Q
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[72]))
	d = *(*int64)(unsafe.Add(a, uint32(bC+aE)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
i:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	aL = b + 8
	C = *(*float64)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if aM != 4 {
		a8 = C
		goto R
	}
	if base.F64_lt(C, float64(2.251799813685248e+15)) != 0 {
		goto j
	}
	a8 = base.F64_add(C, float64(-2.251799813685248e+15))
R:
	aN = 1
	aO = base.I32_trunc_sat_f64_s(a8)
	if aO < aN {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(aO) < uint32(bD) {
		aP = aN
		goto S
	}
j:
	bE = Fn2021(m, C, aM)
	a = m.M
	aP = bE
S:
	if aP != 0 {
		goto c
	}
	bF = m.G0
	p = bF - 16
	m.G0 = p
	if uint64(d) < 18444492273895866368 {
		goto k
	}
	if d&4398046511104 == 0 {
		goto T
	}
	Fn1964(m, p, d)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a5 = b1
U:
	aQ = base.I32_wrap_i64(a5)
	if uint32(aQ) < 3 {
		goto k
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(p)))
	Fn1995(m, b2, aQ)
	a = m.M
k:
	m.G0 = p + 16
c:
	aR = *(*int32)(unsafe.Add(a, _consts[80]))
	if aR < 1 {
		goto V
	}
	bG = 0
	aS = aR + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = aS
	bH = *(*int32)(unsafe.Add(a, _consts[81]))
	aT = bH + aS<<3
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Fn1997(m, bI, bJ)
	a = m.M
	goto c
Q:
	if d&4398046511104 != 0 {
		aK = b + 64
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto i
T:
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	a5 = int64(uint64(d)>>43) & 255
	goto U
l:
	c = Q
	goto a
V:
	bK = 0
	aU = *(*int32)(unsafe.Add(a, _consts[82]))
	if aU == bK {
		goto l
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = aU + -1
	aV = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (aV + 1) & 15
	aW = aV << 4
	b3 = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[84])))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[85])))
	Fn1998(m, b3, bM)
	a = m.M
	goto c
	goto l
}
func Fn575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, r, k, d, H, I, J, K, s, t, i, u, L, N, O, v int64
	var w, P, Q, R, x, S, T, U, y, V, W, X, Y int64
	var Z, b, aa, l, ab, ac, ad, ae, af, ag, ah, z, ai, aj, A, ak int32
	var al int32
	var am, n, an, o, p, ao, ap, h, q, B, C, c, j, D, e, aq float64
	var E, F, G, f float64
	g = 0
	Z = m.G0
	b = Z - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa != 0 {
		goto h
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l3))) = r
h:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto e
	}
	if k != 7 {
		goto i
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(am) == 0 {
		goto e
	}
i:
	l = base.I32_wrap_i64(k)
	if uint32(l+-1) < 2 {
		goto f
	}
	if l == 195 {
		goto f
	}
	if l != 67 {
		goto j
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	Fn1124(m, b+256, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
k:
	s = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	Fn695(m, b+336, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(n, float64(0)) != 0 {
		f = float64(-1)
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(an))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ae)
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	o = float64(-1)
	p = base.F64_add(n, o)
	af = Fn2086(m, b+128, b+112)
	a = m.M
	if af != 1 {
		c = p
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag != 1 {
		goto l
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = ao
m:
	q = float64(0)
	if base.F64_gt(h, q)|base.F64_lt(h, q) != 1 {
		c = q
		goto d
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	c = h
d:
	if base.F64_eq(c, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		f = o
		goto b
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto o
	}
	if base.F64_gt(c, p) == 0 {
		j = c
		goto g
	}
	j = p
g:
	if base.F64_ge(j, float64(0)) == 0 {
		f = o
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = base.I32_wrap_i64(v)
	e = j
p:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = e
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	R = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	Fn698(m, b+336, b+80, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(aq, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn648(m, b+208, b+48, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+208))
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if y != 1 {
		goto q
	}
	if v != 1 {
		goto c
	}
	if base.F64_ne(E, D) != 0 {
		goto c
	}
	f = e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 352
	return
e:
	Fn1983(m, 42, 5024)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	goto k
a:
	return
l:
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn740(m, b+336, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+336))
	h = ap
	goto m
n:
	B = float64(0)
	C = base.F64_trunc(h)
	if base.F64_eq(C, B) != 0 {
		c = B
		goto d
	}
	c = C
	goto d
o:
	j = base.F64_add(n, c)
	goto g
r:
	f = F
	goto b
c:
	F = float64(-1)
	G = base.F64_add(e, F)
	if base.F64_ge(G, float64(0)) != 0 {
		e = G
		goto p
	}
	goto r
q:
	A = base.I32_wrap_i64(y)
	if A&-129 != 67 {
		goto s
	}
	if z&-129 == 67 {
		goto t
	}
s:
	if A != z {
		goto c
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(D) {
		goto c
	}
	f = e
	goto b
t:
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	ak = Fn2075(m, b+16, b)
	a = m.M
	if ak == 0 {
		goto c
	}
	f = e
	goto b
}
func Fn590(m *base.Module, l0 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Y = Fn2088(m, b+64, b+48)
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
	ac = Fn2088(m, b+32, b+16)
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
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn773(m, b+80, b)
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
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn605(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, b, as, G, c, r, H, n, I, at, J, K, s, t, au, L int32
	var u, e, N, O, P, v, h, w, i, Q, R, j, x, av, S, aw int32
	var T, y, z, o, U, V, W, p, A, q, ax, X, k, Y, Z, ay int32
	var aa, ab, az, ac, B, aA, aB, ad, C, ae, af, l, ag, aC, aD, D int32
	var E, F, aE, ah, aF, f, aG, ai, aH, g int32
	var aI, aJ, aj, aK, ak, al, am, aL, an, ao, ap, aM int64
	var aq, d, aN float64
	ar = m.G0
	b = ar - 144
	m.G0 = b
	aI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn653(m, b+128, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	G = 304
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+304))
	H = r + G
	if r < 4 {
		s = G
		t = 374761393
		goto g
	}
	n = 308
	I = 374761393
h:
	at = *(*int32)(unsafe.Add(a, uint32(c+n)))
	J = base.I32_rotl(at*-1028477379+I, int32(17)) * 668265263
	K = n + 4
	if K <= H {
		n = K
		I = J
		goto h
	}
	s = n + 0
	t = J
g:
	aq = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if s == H {
		u = t
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+s)+4))
	L = -1
	u = base.I32_rotl(au&int32(int64(L<<(uint(r<<3)%32))^int64(L))*-1028477379+t, int32(17)) * 668265263
i:
	e = 0
	N = base.I32_trunc_sat_f64_u(aq)
	if N == e {
		g = e
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	O = (int32(uint32(u)>>15) ^ u) * -2048144777
	P = (int32(uint32(O)>>13) ^ O) * -1028477379
	v = int32(uint32(P)>>16) ^ P
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn712(m, b+128, b+64)
	a = m.M
	h = c + N
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Q&8 != 0 {
		goto j
	}
	R = w * 20
	if R < 1 {
		g = e
		goto a
	}
	j = i
k:
	x = c + j
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av != v {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if S == 304 {
		f = j
		goto b
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(S)
	al = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	aL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aw = Fn2075(m, b+16, b)
	a = m.M
	if aw != 0 {
		f = j
		goto b
	}
l:
	T = j + 20
	if T < R+i {
		j = T
		goto k
	}
	g = e
a:
	m.G0 = b + 144
	return g
f:
	return 0
b:
	if f == 0 {
		g = e
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aN))))
	ai = c + f
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+17)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(ai)+8)) = base.F64_convert_i32_u(aG)
	g = f
	goto a
j:
	if Q&32 == 0 {
		goto m
	}
	y = c + i
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	o = z & 31
	U = int32(1) << (uint(z) % 32)
	if U < 16 {
		p = 0
		goto c
	}
	if 15 < uint32(o) {
		goto n
	}
	d = base.F64_convert_i32_u(int32(5) << (uint(o) % 32))
o:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(d)
c:
	A = int32(int64(y) + int64(int32(20)<<(uint(z)%32)))
	if p == 0 {
		goto p
	}
	base.MemoryFill(m, A, int32(0), p)
p:
	if w < 1 {
		goto q
	}
	q = 0
r:
	ax = *(*int32)(unsafe.Add(a, uint32(y+q*20)))
	X = ax
s:
	k = X & int32(int64(int32(2)<<(uint(o)%32))+int64(int32(-1)))
	if U < 32769 {
		goto t
	}
	Y = 2
	Z = A + int32(uint32(k)>>(uint(Y)%32))*20 + k<<(uint(Y)%32)&12
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ay != 0 {
		goto e
	}
	aa = q + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	B = aa
u:
	if B != w {
		q = B
		goto r
	}
q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aB = aA & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aB)
m:
	ad = c + i
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+19)))
	ae = int32(int64(ad) + int64(int32(20)<<(uint(C)%32)))
	af = v
v:
	l = af & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if int32(1)<<(uint(C)%32) < 32769 {
		goto w
	}
	ag = 2
	aC = *(*int32)(unsafe.Add(a, uint32(ae+int32(uint32(l)>>(uint(ag)%32))*20+l<<(uint(ag)%32)&12)))
	D = aC
x:
	if D == 0 {
		g = e
		goto a
	}
	E = i + -20 + D*20
	F = c + E
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if aE != v {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ah == 304 {
		f = E
		goto b
	}
	an = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(ah)
	ao = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aF = Fn2075(m, b+48, b+32)
	a = m.M
	if aF != 0 {
		f = E
		goto b
	}
y:
	af = l + 1
	goto v
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto z
	}
	V = 2147483647
A:
	if base.F64_ne(d, d) != 0 {
		goto B
	}
	W = V
C:
	p = W
	goto c
n:
	d = base.F64_convert_i32_s(int32(10) << (uint(o) % 32))
	goto o
z:
	V = -2147483648
	goto A
B:
	W = 0
	goto C
D:
	ac = q + 1
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(ac)
	B = ac
	goto u
e:
	X = k + 1
	goto s
t:
	ab = A + k>>3*20 + k<<1&14
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if az == 0 {
		goto D
	}
	goto e
w:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ae+l>>3*20+l<<1&14))))
	D = aD
	goto x
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, R, r, e, S, T, U, V, W, f, B, X, C, Y, Z, aa int64
	var ab, D, s, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, b, E, t, F, G, l, u, g, an, ao, ap, H, h, aq, ar int32
	var as, I, at, au, J, n, v, j, K, av, o, p, w, L, N, O int32
	var P, x, aw, ax, ay, az int32
	var aA, c, y, aB, i, aC, k, Q, aD, q, d, z float64
	A = 0
	am = m.G0
	b = am - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch E + -67 {
	case 0:
		goto f
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto q
	case 5:
		goto r
	case 14:
		goto s
	default:
	}
	if E == 195 {
		goto f
	}
q:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn647(m, b+160, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
g:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
d:
	m.G0 = b + 176
	return
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn688(m, b+160, b+128, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto g
s:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto h
	}
	n = base.I32_trunc_sat_f64_u(k)
t:
	Q = float64(0)
	D = 0
	if base.F64_ne(k, base.F64_convert_i32_u(n)) != 0 {
		s = D
		z = Q
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = v + base.I32_trunc_sat_f64_u(aD)
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if K != -1 {
		x = K
		goto j
	}
	q = float64(0)
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = *(*int32)(unsafe.Add(a, uint32(j)+8))
	p = *(*int32)(unsafe.Add(a, uint32(v+(av-o)+-4)))
	if p < 0 {
		d = q
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < w {
		goto u
	}
	if p < o {
		d = q
		goto c
	}
	L = p - o
	if 0 <= L {
		N = L
		goto k
	}
	d = q
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	x = base.I32_trunc_sat_f64_s(d)
j:
	if uint32(x) <= uint32(n) {
		s = D
		z = Q
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(v+aw+n)+4)))
	s = 1
	z = base.F64_convert_i32_u(ax)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = z
	goto g
r:
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(aA)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	l = base.I32_trunc_sat_f64_s(c)
v:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	g = u + t
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(an) <= uint32(l) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ao) <= uint32(l) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int64)(unsafe.Add(a, uint32(u+ap+l<<3)))
	if R == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(t)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(c)
w:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	y = float64(0)
	r = 0
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aq) <= uint32(h) {
		i = y
		f = r
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ar) <= uint32(h) {
		i = y
		f = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(u+as+h<<3)))
	if e == 0 {
		i = y
		f = r
		goto a
	}
	if 18444492273895866367 < uint64(e) {
		goto x
	}
	i = base.F64_reinterpret_i64(e)
	f = 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	goto d
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto y
	}
	F = 2147483647
z:
	if base.F64_ne(c, c) != 0 {
		goto A
	}
	G = F
B:
	l = G
	goto v
y:
	F = -2147483648
	goto z
A:
	G = 0
	goto B
e:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(t)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn658(m, b+144, b+64)
	a = m.M
	aC = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto C
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto d
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto D
	}
	H = 0
E:
	h = H
	goto w
D:
	H = -1
	goto E
p:
	W = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+144))
	i = aB
	f = W
	goto a
o:
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn647(m, b+144, b+96, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto p
x:
	if e&4398046511104 != 0 {
		I = b + 144
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto p
	}
	i = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	f = int64(uint64(e)>>43) & 255
	goto a
b:
	return
C:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn647(m, l0, b+48, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto d
h:
	if base.F64_gt(k, float64(0)) != 0 {
		goto F
	}
	J = 0
G:
	n = J
	goto t
F:
	J = -1
	goto G
k:
	d = base.F64_convert_i32_u(N)
	goto c
u:
	if p < w+o {
		d = q
		goto c
	}
	N = w
	goto k
l:
	if base.F64_lt(d, float64(0)) != 0 {
		goto H
	}
	O = 2147483647
I:
	if base.F64_ne(d, d) != 0 {
		goto J
	}
	P = O
K:
	x = P
	goto j
H:
	O = -2147483648
	goto I
J:
	P = 0
	goto K
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, e, l, d, u, T, U, V, W, v, X, Y, w, Z, n int32
	var aa, ab, ac, f, ad, ae, af, ag, ah, ai, aj, o, g, x, p, ak int32
	var y, z, A, al, am, B, an, ao, ap, aq, ar, as int32
	var h, C, D, E, at, au, av, aw, ax, ay, az, i, aA, F, aB, G int64
	var aC, aD, H, aE, aF, q, aG, aH, c, aI, aJ, I, aK, J, aL, r int64
	var aM, aN, aO, aP, aQ, aR int64
	var aS, K, aT, aU, s, aV, L, N, O, P, Q, t, aW, j, k, aX float64
	var aY, R float64
	S = m.G0
	b = S - 192
	m.G0 = b
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto f
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aS)
	if h != 7 {
		goto l
	}
	if e == 0 {
		goto f
	}
l:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = base.I32_wrap_i64(C)
	if l < 6 {
		goto g
	}
	if l&-129 == 67 {
		goto g
	}
	d = base.I32_wrap_i64(h)
	if d&-129 == 67 {
		goto b
	}
	if d < 6 {
		goto b
	}
	D = h & 4294967295
	if base.B2i32(D == 7)&base.B2i32(e == 0) != 0 {
		goto b
	}
	if d == 33 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	u = base.I32_wrap_i64(E)
	if u == 7 {
		goto h
	}
	if u != 33 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	Fn655(m, b+160, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = aw
	s = aT
n:
	if base.I32_wrap_i64(i) == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = s
	F = i
	L = s
o:
	if l != base.I32_wrap_i64(F) {
		goto p
	}
	if base.I32_trunc_sat_f64_u(K) == base.I32_trunc_sat_f64_u(L) {
		goto b
	}
p:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	w = base.I32_wrap_i64(G)
	if w == 7 {
		goto j
	}
	if w != 33 {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn782(m, b+176, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(H+-1) {
		goto r
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+176))
	O = float64(0)
	j = base.F64_convert_i32_u(base.F64_gt(N, O) | base.F64_lt(N, O) ^ 1)
d:
	if base.F64_ne(j, float64(0)) != 0 {
		goto s
	}
t:
	ah = Fn966(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if D != 7 {
		goto u
	}
	if ah == e {
		goto v
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	c = C
	k = K
w:
	o = base.I32_trunc_sat_f64_u(k)
	if c != 7 {
		goto x
	}
	if o == 0 {
		goto c
	}
x:
	if c != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = k
	p = 1
z:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn653(m, b+176, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	if base.I32_wrap_i64(I) == 7 {
		goto A
	}
	B = p
B:
	Fn1030(m, b+128, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+128))
	r = aL
	R = aY
C:
	if r != 0 {
		c = r
		k = R
		goto w
	}
c:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn672(m, b+176, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	m.G0 = b + 192
	return
f:
	Fn1983(m, 42, 3408)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1983(m, 42, 3448)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1983(m, 42, 3496)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1983(m, 42, 3552)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1030(m, b+144, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+144))
	F = aA
	L = aV
	goto o
h:
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+176))
	v = W + base.I32_trunc_sat_f64_u(aU)
	az = int64(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	X = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = az
	s = base.F64_convert_i32_s(X)
	goto n
m:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn653(m, b+176, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if V != 7 {
		goto i
	}
	goto h
a:
	return
j:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+160))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(aW))+4)))
	j = base.F64_convert_i32_u(ag & 1)
	goto d
q:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn653(m, b+160, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ae != 7 {
		goto t
	}
	goto j
r:
	if base.B2i32(H == 0) != 0 {
		j = base.F64_convert_i32_u(int32(1))
		goto d
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	n = b + 64
	q = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if q != 1 {
		goto D
	}
	P = *(*float64)(unsafe.Add(a, uint32(n)))
	Q = float64(0)
	f = base.F64_gt(P, Q) | base.F64_lt(P, Q)
e:
	j = base.F64_convert_i32_u(base.B2i32(f == 0))
	goto d
D:
	t = *(*float64)(unsafe.Add(a, uint32(n)))
	if q&-129 == 67 {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[1]))
		ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(t))))
		f = base.B2i32(ac != aa)
		goto e
	}
	if q == 4 {
		f = base.F64_ne(t, float64(0))
		goto e
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(t) != 0)
	goto e
E:
	Fn1983(m, 42, 3600)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = aj + y
	J = int64(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if J == 0 {
		B = z
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(A)+8))
	r = J
	R = base.F64_convert_i32_s(al)
	goto C
y:
	g = base.I32_wrap_i64(c)
	if g != d {
		goto F
	}
	if o == e {
		goto E
	}
F:
	if g == 33 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = k
	x = 7
	if g == x {
		y = o
		z = x
		goto k
	}
	p = g
	goto z
A:
	aX = *(*float64)(unsafe.Add(a, uint32(b)+160))
	y = base.I32_trunc_sat_f64_u(aX)
	z = p
	goto k
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, u, f, A, B, j, C, v, ab, ac, ad, D, k, ae, E int32
	var l, af, ag, ah, F, n, G, H, I, J, ai, K, o, aj, p, L int32
	var ak, q, N, g, O, P, h, w, al, x, y, am, Q, R, S, an int32
	var T, U, ao, ap int32
	var r, aq, ar, as, at, au, av, aw, ax, ay, V, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, W int64
	var a2, c, X, a3, a4, a5, e, i, a6, a7, s, t, d, Y, z, Z float64
	aa = m.G0
	b = aa - 320
	m.G0 = b
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 72 {
		goto p
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(a2)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	j = base.I32_trunc_sat_f64_s(c)
q:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	v = C + f
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(ab) <= uint32(j) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(ac) <= uint32(j) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int64)(unsafe.Add(a, uint32(C+ad+j<<3)))
	if aq == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	k = base.I32_trunc_sat_f64_u(c)
r:
	if 2147483646 < uint32(k) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto i
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn2059(m, f, k, b+128)
	a = m.M
a:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 320
	return
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	Fn650(m, b+272, b+96, b+80, b+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
p:
	if 11 < uint32(u+-80) {
		goto e
	}
	if u != 81 {
		goto s
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aI != 1 {
		goto t
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = a4
u:
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(i, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto j
	}
	n = base.I32_trunc_sat_f64_u(i)
v:
	if base.F64_ne(i, base.F64_convert_i32_u(n)) != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = G + base.I32_trunc_sat_f64_u(a6)
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != -1 {
		S = I
		goto w
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	J = b + 192
	ai = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(J)))
	o = K + base.I32_trunc_sat_f64_u(a7)
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	L = aj - p + K
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if ak&2147483647 == 2147483646 {
		Q = ai
		goto k
	}
	s = float64(0)
	q = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	if q < 0 {
		d = s
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < N {
		y = N
		goto l
	}
	aP = *(*int64)(unsafe.Add(a, uint32(J)+8))
	g = base.I32_wrap_i64(aP)
	if 83 <= g {
		goto x
	}
	h = 1
f:
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if -1 < w {
		goto y
	}
	if q < p {
		d = s
		goto c
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(h)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto m
	}
	x = base.I32_trunc_sat_f64_s(t)
z:
	if x < 0 {
		d = s
		goto c
	}
	y = x
l:
	d = base.F64_convert_i32_u(y)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	R = base.I32_trunc_sat_f64_s(d)
A:
	S = R
w:
	if uint32(S) <= uint32(n) {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
C:
	*(*uint8)(unsafe.Add(a, uint32(G+an+n)+4)) = uint8(U)
	goto a
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto D
	}
	A = 2147483647
E:
	if base.F64_ne(c, c) != 0 {
		goto F
	}
	B = A
G:
	j = B
	goto q
D:
	A = -2147483648
	goto E
F:
	B = 0
	goto G
d:
	X = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = X
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn658(m, b+272, b+112)
	a = m.M
	if base.F64_le(c, float64(2.147483646e+09)) == 0 {
		goto e
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(a3, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = X
	if base.F64_gt(c, float64(-1)) == 0 {
		goto H
	}
	l = base.I32_trunc_sat_f64_u(c)
I:
	if 2147483646 < uint32(l) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto o
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn2059(m, f, l, b)
	a = m.M
	goto a
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto J
	}
	D = 0
K:
	k = D
	goto r
J:
	D = -1
	goto K
i:
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	Fn650(m, b+288, b+176, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto a
	}
b:
	return
H:
	if base.F64_gt(c, float64(0)) != 0 {
		goto L
	}
	E = 0
M:
	l = E
	goto I
L:
	E = -1
	goto M
o:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	Fn650(m, b+272, b+48, b+32, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
s:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	Fn650(m, b+304, b+256, b+240, b+224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag != 1 {
		goto N
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
O:
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	e = a5
	goto u
N:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn740(m, b+272, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto O
j:
	if base.F64_gt(i, float64(0)) != 0 {
		goto P
	}
	F = 0
Q:
	n = F
	goto v
P:
	F = -1
	goto Q
k:
	R = Q
	goto A
x:
	if !(85 <= uint32(g)) {
		h = 2
		goto f
	}
	if !(87 <= uint32(g)) {
		h = 4
		goto f
	}
	if g == 90 {
		goto R
	}
	O = 8
S:
	if g == 89 {
		goto T
	}
	P = O
U:
	h = P
	goto f
R:
	O = 4
	goto S
T:
	P = 2
	goto U
m:
	al = Fn1972(m, t)
	a = m.M
	x = al
	goto z
y:
	if w*h+p <= q {
		y = w
		goto l
	}
	d = s
	goto c
n:
	am = Fn1972(m, d)
	a = m.M
	Q = am
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		T = 0
		goto V
	}
	Y = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), Y)), e)
	if base.F64_lt(z, float64(0)) != 0 {
		goto W
	}
	Z = z
X:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
V:
	U = T
	goto C
W:
	Z = base.F64_add(z, Y)
	goto X
}
func Fn725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, aV, b, p, c, q, W, r, s, B, aW, aX, aY, X, aZ, Y int32
	var Z, k, aa, ab, ac, ad, a0, g, l, a1, a2, a3, C, a4, ae, D int32
	var t, a5, a6, af, a7, a8, a9, ba, ag, E, ah, ai, F, u, bb, bc int32
	var bd, aj, be, h, n, bf, bg, bh, G, bi, ak, H, v, bj, bk, al int32
	var bl, bm, bn, bo, w, x, I, J, am, i, y, K, bp, bq, br, an int32
	var bs, ao, ap, aq, ar, as, at, au, av, L, aw, bt, bu, ax, ay, bv int32
	var bw int32
	var bx, by, az, o, bz, aA, d, j float64
	var e, bA, N, bB, bC, aB, bD, bE, bF, bG, aC, O, bH, bI, aD, aE int64
	var P, aF, Q, aG, aH, z, aI, aJ, aK, bJ, bK, bL, aL, R, bM, bN int64
	var aM, aN, S, aO, T, aP, aQ, A, aR, aS, aT, bO, f, bP, U, bQ int64
	var bR, aU, bS, bT int64
	_, _, _, _, _, _ = a2, a7, ba, bg, bl, bo
	V = 0
	aV = m.G0
	b = aV - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = p + base.I32_trunc_sat_f64_u(bx)
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < 1 {
		ag = V
		E = V
		goto e
	}
	W = 0
	r = W
	s = W
	B = p
n:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aW) <= uint32(r) {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aX) <= uint32(r) {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(B+aY)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
p:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
q:
	o = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(o, base.F64_trunc(o)) != 0 {
		goto r
	}
	if base.F64_lt(o, float64(0)) != 0 {
		goto f
	}
	if base.F64_gt(o, float64(1.114111e+06)) != 0 {
		goto f
	}
	if base.F64_le(o, float64(65535)) == 0 {
		goto s
	}
	Y = s + 1
	if Y < s {
		goto t
	}
	Z = Y
u:
	k = Z
v:
	aa = r + 1
	if q != aa {
		r = aa
		s = k
		B = B + 8
		goto n
	}
	ab = k << 1
	ac = ab + 6
	if uint32(ac) < 8193 {
		ag = ab
		E = k
		goto e
	}
	ad = 67
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	l = ac
g:
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a1 != 0 {
		goto w
	}
	Fn1987(m)
	a = m.M
	goto g
f:
	Fn1983(m, 45, 28888)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1983(m, 45, 28888)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = 0
	J = p + x
	if I < w {
		goto x
	}
	am = I
y:
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	if q < 1 {
		goto z
	}
	i = I
	y = 0
	K = p
A:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bp) <= uint32(y) {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bq) <= uint32(y) {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(K+br)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
C:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
D:
	d = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_le(d, float64(65535)) == 0 {
		goto E
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	aq = base.I32_trunc_sat_f64_s(d)
G:
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(J+i<<(uint(ar)%32))+4)) = uint16(aq)
	as = i + ar
	if as < i {
		goto H
	}
	at = as
I:
	ax = at
J:
	ay = y + 1
	if q != ay {
		i = ax
		y = ay
		K = K + 8
		goto A
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(x)
	m.G0 = b + 64
	return
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag+13)>>3))+uint32(_consts[86]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[4]))))
	F = ah * 12
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6])))
	if uint32(bb) <= uint32(u) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5]))) = u + ai
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	bd = 67
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(u)>>4)))) = uint8(bd)
	w = E
	x = u
	goto c
h:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	Fn740(m, b+32, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto q
b:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	goto h
o:
	if e&4398046511104 == 0 {
		goto L
	}
	X = b + 48
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	by = *(*float64)(unsafe.Add(a, uint32(b)+48))
	N = bA
	az = by
M:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	if base.I32_wrap_i64(N) != 1 {
		goto h
	}
	goto p
L:
	N = int64(uint64(e)>>43) & 255
	az = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto M
a:
	return
s:
	k = s + 2
	goto v
t:
	Z = 2147483647
	goto u
N:
	w = k
	x = af
	goto c
O:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	bJ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bJ) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[89]))
	ba = Fn1957(m, a9, 33561946, g)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5]))) = t + ae
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(t)>>4)))) = uint8(ad)
	af = t
	goto i
w:
	a2 = 0
	bF = *(*int64)(unsafe.Add(a, _consts[90]))
	bG = *(*int64)(unsafe.Add(a, _consts[91]))
	aC = bF + bG
	O = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bH = *(*int64)(unsafe.Add(a, _consts[93]))
	if bH < 51 {
		Q = O
		goto Q
	}
	bI = *(*int64)(unsafe.Add(a, _consts[94]))
	aD = bI << 1
	aE = 134217728
	if aD < aE {
		goto R
	}
	P = aE
S:
	if O < P {
		goto T
	}
	aF = O
U:
	Q = aF
Q:
	aG = 134217728
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(aH) < uint64(aG) {
		goto V
	}
	z = 0
W:
	aI = 1048576
	if uint64(aI) < uint64(z) {
		goto X
	}
	aJ = aI
Y:
	if uint64(z) < uint64(Q) {
		goto Z
	}
	aK = Q
aa:
	if aC < aK {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, aC)
	a = m.M
ab:
	if uint32(l) < 8193 {
		goto ac
	}
	a3 = Fn2007(m, l, ad)
	a = m.M
	af = a3
	goto i
R:
	P = aD
	goto S
T:
	aF = P
	goto U
V:
	z = int64(uint64(aG-aH) >> 2)
	goto W
X:
	aJ = z
	goto Y
Z:
	aK = aJ
	goto aa
ac:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[86]))))
	a4 = Fn2005(m, C)
	a = m.M
	if a4 == 0 {
		goto O
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[4]))))
	D = C * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	if uint32(a5) <= uint32(t) {
		l = ae
		goto g
	}
	goto P
K:
	aj = 67
	be = m.G0
	h = be - 32
	m.G0 = h
	n = ai
j:
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	if bf != 0 {
		goto ad
	}
	Fn1987(m)
	a = m.M
	goto j
ae:
	w = E
	x = al
	goto c
af:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	bO = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bO) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[89]))
	bo = Fn1957(m, bn, 33561946, h)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))) = v + ak
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(v)>>4)))) = uint8(aj)
	al = v
	goto k
ad:
	bg = 0
	bK = *(*int64)(unsafe.Add(a, _consts[90]))
	bL = *(*int64)(unsafe.Add(a, _consts[91]))
	aL = bK + bL
	R = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bM = *(*int64)(unsafe.Add(a, _consts[93]))
	if bM < 51 {
		T = R
		goto ah
	}
	bN = *(*int64)(unsafe.Add(a, _consts[94]))
	aM = bN << 1
	aN = 134217728
	if aM < aN {
		goto ai
	}
	S = aN
aj:
	if R < S {
		goto ak
	}
	aO = R
al:
	T = aO
ah:
	aP = 134217728
	aQ = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(aQ) < uint64(aP) {
		goto am
	}
	A = 0
an:
	aR = 1048576
	if uint64(aR) < uint64(A) {
		goto ao
	}
	aS = aR
ap:
	if uint64(A) < uint64(T) {
		goto aq
	}
	aT = T
ar:
	if aL < aT {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, aL)
	a = m.M
as:
	if uint32(n) < 8193 {
		goto at
	}
	bh = Fn2007(m, n, aj)
	a = m.M
	al = bh
	goto k
ai:
	S = aM
	goto aj
ak:
	aO = S
	goto al
am:
	A = int64(uint64(aP-aQ) >> 2)
	goto an
ao:
	aS = A
	goto ap
aq:
	aT = aS
	goto ar
at:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[86]))))
	bi = Fn2005(m, G)
	a = m.M
	if bi == 0 {
		goto af
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[4]))))
	H = G * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	if uint32(bj) <= uint32(v) {
		n = ak
		goto j
	}
	goto ag
x:
	am = w
	goto y
l:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	Fn740(m, b+32, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto D
d:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	goto l
B:
	if f&4398046511104 == 0 {
		goto au
	}
	an = b + 48
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+48))
	U = bP
	aA = bz
av:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	if base.I32_wrap_i64(U) != 1 {
		goto l
	}
	goto C
au:
	U = int64(uint64(f)>>43) & 255
	aA = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto av
E:
	j = base.F64_add(d, float64(-65536))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto m
	}
	L = base.I32_trunc_sat_f64_s(j)
aw:
	aw = J + i<<1
	bt = L&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aw)+6)) = uint16(bt)
	bu = int32(uint32(L)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(aw)+4)) = uint16(bu)
	ax = i + 2
	goto J
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ax
	}
	ao = 2147483647
ay:
	if base.F64_ne(d, d) != 0 {
		goto az
	}
	ap = ao
aA:
	aq = ap
	goto G
ax:
	ao = -2147483648
	goto ay
az:
	ap = 0
	goto aA
H:
	at = 2147483647
	goto I
m:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aB
	}
	au = 2147483647
aC:
	if base.F64_ne(j, j) != 0 {
		goto aD
	}
	av = au
aE:
	L = av
	goto aw
aB:
	au = -2147483648
	goto aC
aD:
	av = 0
	goto aE
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, af, ag, ah, ai, aj, ak, al, am, an, v, h, ao, i, I, J int64
	var ap, aq, ar, as, at, K, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, b, e, aE, aF, aG, w, l, L, n, o, N, aH, O, P, x int32
	var p, aI, aJ, aK, aL, f, Q, R, q, S, r, y, z, A, T, U int32
	var aM, aN, B, aO, k, c, aP, aQ, aR, V, W, g, C, aS, aT, aU int32
	var X, Y, aV, s, t, D, Z, aa, ab, ac, E, aW, aX, aY, aZ, ad int32
	var a0 int32
	var a1, F, G, a2, j, u, d, ae float64
	H = 0
	aD = m.G0
	b = aD - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	e = Fn721(m, b+128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4674799085373358080
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto l
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah&4294967167 != 67 {
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
n:
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
l:
	w = 0
	if w < e {
		goto o
	}
	l = w
p:
	L = 4
	if L < l {
		goto q
	}
	n = L
r:
	if 16777217 <= l {
		goto s
	}
	o = n << 3
	N = o + 16
	if uint32(N) < 8193 {
		goto t
	}
	aH = Fn1985(m, N, 72)
	a = m.M
	f = aH
e:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	q = R + f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	S = f + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	if o == Q {
		goto u
	}
	base.MemoryFill(m, R+S, int32(0), o)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(f)
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	y = r + f
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(z) <= uint32(e) {
		B = r
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(A) <= uint32(e) {
		B = r
		goto f
	}
	if uint32(z) < uint32(A) {
		goto v
	}
	T = A
w:
	U = (T - e) << 3
	if U == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	base.MemoryFill(m, r+aM+e<<3, int32(0), U)
x:
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aN
f:
	*(*int32)(unsafe.Add(a, uint32(B+f))) = e
	aO = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = k + base.I32_trunc_sat_f64_u(a1)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(aP-aQ+k+-4)))
	if aR < aO {
		goto g
	}
	if e == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = 0
	g = W
	F = float64(0)
	C = W
y:
	switch V + -67 {
	case 0:
		goto h
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto z
	case 5:
		goto A
	case 14:
		goto B
	default:
	}
	if V == 195 {
		goto h
	}
z:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(g)
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn647(m, b+176, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
d:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn2059(m, f, g, b+32)
	a = m.M
	ad = g + 1
	if e != ad {
		g = ad
		F = base.F64_add(F, float64(1))
		C = C + 8
		goto y
	}
g:
	az = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	Fn761(m, l0, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		m.G0 = b + 240
		return
	}
b:
	return
m:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn566(m, b+208, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto n
o:
	l = e
	goto p
q:
	n = l
	goto r
s:
	Fn2052(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[86]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[4]))))
	x = O * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	if !(uint32(aI) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5]))) = p + P
		aJ = *(*int32)(unsafe.Add(a, _consts[7]))
		aK = 72
		*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
		f = p
		goto e
	}
	aL = Fn1985(m, P, 72)
	a = m.M
	f = aL
	goto e
v:
	T = z
	goto w
h:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = F
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn688(m, b+192, b+96, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto d
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != -1 {
		E = Y
		goto i
	}
	u = float64(0)
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k+(aV-s)+-4)))
	if t < 0 {
		d = u
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < D {
		goto C
	}
	if t < s {
		d = u
		goto c
	}
	Z = t - s
	if 0 <= Z {
		aa = Z
		goto j
	}
	d = u
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto k
	}
	E = base.I32_trunc_sat_f64_s(d)
i:
	if uint32(g) < uint32(E) {
		goto D
	}
	ae = float64(0)
	I = 0
E:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ae
	goto d
A:
	G = float64(0)
	v = 0
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aS) <= uint32(g) {
		j = G
		i = v
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aT) <= uint32(g) {
		j = G
		i = v
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(k+(C+aU))))
	if h == 0 {
		j = G
		i = v
		goto a
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	j = base.F64_reinterpret_i64(h)
	i = 1
a:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = j
	goto d
F:
	if h&4398046511104 != 0 {
		X = b + 176
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		ao = *(*int64)(unsafe.Add(a, uint32(b)+184))
		a2 = *(*float64)(unsafe.Add(a, uint32(b)+176))
		j = a2
		i = ao
		goto a
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	i = int64(uint64(h)>>43) & 255
	goto a
j:
	d = base.F64_convert_i32_u(aa)
	goto c
C:
	if t < D+s {
		d = u
		goto c
	}
	aa = D
	goto j
k:
	if base.F64_lt(d, float64(0)) != 0 {
		goto G
	}
	ab = 2147483647
H:
	if base.F64_ne(d, d) != 0 {
		goto I
	}
	ac = ab
J:
	E = ac
	goto i
G:
	ab = -2147483648
	goto H
I:
	ac = 0
	goto J
D:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k+(g+aW)+4))))
	ae = base.F64_convert_i32_u(aX)
	I = 1
	goto E
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	F = 40
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[4]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 40
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn604(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn653(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn662(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn946(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 40
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1985(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn566(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1963(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 62328 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn662(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn672(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	F = 45
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[4]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 45
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn604(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn653(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn662(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn946(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 45
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1985(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn566(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1963(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 62392 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn662(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn672(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	F = 43
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[4]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 43
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn604(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn653(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn662(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn946(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 43
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1985(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn566(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1963(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 62400 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn662(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn672(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	F = 44
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[4]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 44
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn604(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn653(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn662(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn946(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 44
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1985(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn566(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1963(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 62440 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn662(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn672(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	F = 42
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[4]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 42
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn604(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn653(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn662(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn946(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 42
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1985(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn566(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1963(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 62448 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn662(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn672(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, S, T, U, V, W, q, r, s, t, u, e, v, w, X, Y int64
	var Z, aa, x, y, ab, ac, z, A, ad, ae, af, ag, B, ah, ai, h int64
	var C, D, aj, ak, al, am, an, ao int64
	var ap, b, aq, E, F, G, i, f, ar, as, at, j, au, av, aw, H int32
	var ax, k, I, J, ay, l, K, az, aA, aB, aC, n, aD, aE, aF, g int32
	var aG, o, L, aH int32
	var N, aI, c, aJ, aK, O, P, Q, R, p, aL, aM float64
	d = 0
	ap = m.G0
	b = ap - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	aq = 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	F = 47
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(aq)%32))+uint32(_consts[4]))))
	i = E * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	if uint32(ar) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = f + G
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>4)))) = uint8(F)
	j = f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 47
	N = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = N
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au != 0 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ay+j))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != K) == K {
		goto c
	}
	v = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn604(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn653(m, l0, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn662(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn946(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 47
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(B+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
a:
	m.G0 = b + 368
	return
j:
	at = Fn1985(m, G, F)
	a = m.M
	j = at
	goto k
g:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S&4294967167 != 67 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
n:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	r = q + -1
	if 3 < uint64(r) {
		goto e
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto o
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto p
	}
	t = s
q:
	e = t
	goto d
m:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	Fn566(m, b+272, b+208)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto n
	}
b:
	return
e:
	e = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto e
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	e = base.I64_extend_i32_u(J) | -2212217395085312
	goto d
p:
	t = 9221120237041090560
	goto q
i:
	aw = 0
	H = Fn1963(m, aw, 4)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	k = H + ax
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto t
	}
	I = 2
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	J = H
	goto s
t:
	I = 1
	goto u
h:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aL) == 62464 {
		goto a
	}
	C = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn662(m, b+352, b+48, b+32, 132808088)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto a
	}
	if o < 6 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+352))
	L = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aM) != L) == L {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn672(m, b+320, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
l:
	if B == 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	n = b + 64
	h = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if h != 1 {
		goto v
	}
	Q = *(*float64)(unsafe.Add(a, uint32(n)))
	R = float64(0)
	g = base.F64_gt(Q, R) | base.F64_lt(Q, R)
f:
	if g == 0 {
		goto a
	}
	goto h
v:
	p = *(*float64)(unsafe.Add(a, uint32(n)))
	if h&-129 == 67 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(p))))
		g = base.B2i32(aF != aD)
		goto f
	}
	if h == 4 {
		g = base.F64_ne(p, float64(0))
		goto f
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(p) != 0)
	goto f
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn2088(m, b+240, b+224)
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
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn662(m, b+320, b+208, b+192, 1769632442)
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
	Fn1302(m, l0, b+144, b+128)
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
	y = Fn2088(m, b+112, b+96)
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
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn662(m, b+352, b+80, b+64, -1308455042)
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
	Fn1302(m, b+352, b+16, b)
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
	Fn1983(m, 42, 2456)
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
	Fn662(m, b+320, b+176, b+160, -1308455042)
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
	Fn662(m, b+352, b+48, b+32, 1769632442)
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
func Fn776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, D, E, af, ag, F, ah, ai, aj, ak, al, am, an, ao, G, H int64
	var ap, aq, v, I, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, J, aF, aG, aH, aI, aJ, aK, K, L, aL, aM, aN, aO int64
	var aP, b, w, aQ, aR, aS, aT, N, O, P, aU, Q, j, aV, k, l int32
	var R, e, S, T, f, x, aW, y, z, aX, U, V, W, X, aY, Y int32
	var n, aZ, o, p, Z, g, aa, ab, h, A, a0, B, C, a1, ac, ad int32
	var a2, ae, q, a3 int32
	var a4, a5, a6, a7, r, a8, s, c, a9, t, ba, u, d float64
	i = 0
	aP = m.G0
	b = aP - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&-129 == 67 {
		goto d
	}
	if w < 6 {
		goto d
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a4) == 0) != 0 {
		goto d
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn662(m, b+288, b+192, b+176, -2059810993)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	if base.I32_wrap_i64(F) != 0 {
		goto g
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4674608869861752832
p:
	G = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn662(m, b+336, b+144, b+128, 1841185875)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	if base.I32_wrap_i64(v) != 0 {
		goto h
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
q:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(a7))))
	if O != -1 {
		V = O
		goto r
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	P = b + 96
	r = float64(0)
	aU = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*float64)(unsafe.Add(a, uint32(P)))
	j = Q + base.I32_trunc_sat_f64_u(a8)
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(Q+(aV-k)+-4)))
	if l < aU {
		c = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if -1 < R {
		z = R
		goto i
	}
	aA = *(*int64)(unsafe.Add(a, uint32(P)+8))
	e = base.I32_wrap_i64(aA)
	if 83 <= e {
		goto s
	}
	f = 1
e:
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < x {
		goto t
	}
	if l < k {
		c = r
		goto b
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(l-k), base.F64_convert_i32_u(f)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto j
	}
	y = base.I32_trunc_sat_f64_s(s)
u:
	if y < 0 {
		c = r
		goto b
	}
	z = y
i:
	c = base.F64_convert_i32_u(z)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	U = base.I32_trunc_sat_f64_s(c)
v:
	V = U
r:
	if V != 0 {
		goto w
	}
	q = b + 272
l:
	aN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 352
	return
d:
	Fn1983(m, 42, 33096)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if ai&4294967167 != 67 {
		goto x
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
y:
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	goto p
x:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	Fn566(m, b+336, b+160)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto y
h:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if ar&4294967167 != 67 {
		goto z
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
A:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	goto q
z:
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	Fn566(m, b+336, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto A
s:
	if !(85 <= uint32(e)) {
		f = 2
		goto e
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto e
	}
	if e == 90 {
		goto B
	}
	S = 8
C:
	if e == 89 {
		goto D
	}
	T = S
E:
	f = T
	goto e
B:
	S = 4
	goto C
D:
	T = 2
	goto E
j:
	aW = Fn1972(m, s)
	a = m.M
	y = aW
	goto u
t:
	if x*f+k <= l {
		z = x
		goto i
	}
	c = r
	goto b
k:
	aX = Fn1972(m, c)
	a = m.M
	U = aX
	goto v
w:
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	W = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(a9))))
	if W != -1 {
		ad = W
		goto F
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	X = b + 80
	t = float64(0)
	aY = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*float64)(unsafe.Add(a, uint32(X)))
	n = Y + base.I32_trunc_sat_f64_u(ba)
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(Y+(aZ-o)+-4)))
	if p < aY {
		d = t
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < Z {
		C = Z
		goto m
	}
	aD = *(*int64)(unsafe.Add(a, uint32(X)+8))
	g = base.I32_wrap_i64(aD)
	if 83 <= g {
		goto G
	}
	h = 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if -1 < A {
		goto H
	}
	if p < o {
		d = t
		goto c
	}
	u = base.F64_floor(base.F64_div(base.F64_convert_i32_s(p-o), base.F64_convert_i32_u(h)))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto n
	}
	B = base.I32_trunc_sat_f64_s(u)
I:
	if B < 0 {
		d = t
		goto c
	}
	C = B
m:
	d = base.F64_convert_i32_u(C)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto o
	}
	ac = base.I32_trunc_sat_f64_s(d)
J:
	ad = ac
F:
	if ad != 0 {
		goto K
	}
	q = b + 304
	goto l
G:
	if !(85 <= uint32(g)) {
		h = 2
		goto f
	}
	if !(87 <= uint32(g)) {
		h = 4
		goto f
	}
	if g == 90 {
		goto L
	}
	aa = 8
M:
	if g == 89 {
		goto N
	}
	ab = aa
O:
	h = ab
	goto f
L:
	aa = 4
	goto M
N:
	ab = 2
	goto O
n:
	a0 = Fn1972(m, u)
	a = m.M
	B = a0
	goto I
H:
	if A*h+o <= p {
		C = A
		goto m
	}
	d = t
	goto c
o:
	a1 = Fn1972(m, d)
	a = m.M
	ac = a1
	goto J
K:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4674789189768708096
	if J&4294967167 == 67 {
		goto P
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn566(m, b+320, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
P:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn887(m, b+208, b+48, b+32)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	ae = b + 256
	Fn2085(m, ae, b+16, b)
	a = m.M
	q = ae
	goto l
}
func Fn793(m *base.Module, l0 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[1]))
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
	U = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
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
	Fn1983(m, 42, 2800)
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
	aJ = Fn1972(m, x)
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
	aK = Fn1972(m, e)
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
	Fn567(m, b+176, b+96, b+80)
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
	Fn773(m, b+176, b+64)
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
	Fn740(m, b+176, b+48)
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
	Fn773(m, b+176, b)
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
	Fn567(m, b+144, b+32, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto o
W:
	Fn1983(m, 42, 2800)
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
func Fn796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, h, k, G, d, l, H, I, e, n, J, K, L, N, O int32
	var o, P, p, Q, q, R, S, r, s, t, u, v, T, U, V, w int32
	var c int32
	var W, X, x, y, i, j float64
	var z, A, Y, Z, aa, ab, B, C, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, g, f, aE, aF, aG, D, E int64
	_, _ = R, S
	F = m.G0
	b = F - 256
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&-129 == 67 {
		goto d
	}
	if h < 6 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != k) == k {
		goto d
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	A = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	Fn651(m, b+224, b+208, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		e = d
		goto e
	}
	if d < 6 {
		e = d
		goto e
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = 0
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(X) != l) == l {
		e = d
		goto e
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	C = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	Fn651(m, b+224, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = I
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&-129 != 67 {
		goto f
	}
	if e&-129 != 67 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	J = Fn2086(m, b+16, b)
	a = m.M
	c = J
a:
	m.G0 = b + 256
	return c
c:
	return 0
f:
	if n == 4 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 1 {
		goto k
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
l:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
j:
	if e == 4 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 1 {
		goto n
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
o:
	au = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l1))) = av
m:
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	o = -1
	P = Fn2086(m, b+112, b+96)
	a = m.M
	if P == o {
		c = o
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	p = 1
	Q = Fn2086(m, b+80, b+64)
	a = m.M
	if Q == p {
		c = p
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	q = Fn2088(m, b+48, b+32)
	a = m.M
	if q != 2 {
		w = q
		goto g
	}
	R = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto p
	}
	i = y
q:
	S = base.B2i32(base.I32_wrap_i64(f) == 2)
	if base.I32_wrap_i64(f) == 2 {
		goto r
	}
	j = x
s:
	if base.I32_wrap_i64(g) == 2 {
		goto t
	}
	D = g
u:
	r = base.I32_wrap_i64(D)
	if base.I32_wrap_i64(f) == 2 {
		goto v
	}
	E = f
w:
	s = base.I32_wrap_i64(E)
	if s&-129 != 67 {
		goto h
	}
	if r != 1 {
		goto h
	}
	if base.F64_ne(i, float64(0)) != 0 {
		goto b
	}
	t = base.I32_trunc_sat_f64_u(j)
	if t != 0 {
		v = t
		goto i
	}
	c = 0
	goto a
k:
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	Fn740(m, b+240, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto l
n:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn740(m, b+240, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	goto o
b:
	c = 2
	goto a
g:
	if w == 0 {
		goto b
	}
	c = 0
	goto a
p:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(y))
	goto q
r:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(x))
	goto s
t:
	D = 1
	goto u
i:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(U+v)))
	w = base.B2i32(V == T)
	goto g
h:
	if s != 1 {
		goto b
	}
	if r&-129 != 67 {
		goto b
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto b
	}
	u = base.I32_trunc_sat_f64_u(i)
	if u != 0 {
		v = u
		goto i
	}
	c = 0
	goto a
v:
	E = 1
	goto w
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bg, b, x, bh, bi, bj, bk, y, F, bl, G, bm, z, H, I, J int32
	var K, bn, L, bo, A, N, O, P, bp, bq, i, Q, R, B, k, br int32
	var bs, bt, bu, c, bv, l, S, T, bw, U, bx, V, W, by, n, j int32
	var bz, bA, X, bB, Y, Z, bC, bD, bE, bF, aa, bG, ab, ac, bH, bI int32
	var bJ, ad, ae, bK, af, ag, ah, C, o, bL, bM, bN, bO, d, bP, p int32
	var ai, aj, bQ, ak, bR, al, am, bS, q, bT, an, bU, ao, ap, bV, bW int32
	var bX, bY, aq, bZ, ar, as, b0, b1, b2, at, b3, au, b4, b5, av, b6 int32
	var aw, b7, D, ax, ay, az, aA, b8, aB, b9, E, aC, aD, aE, ca, cb int32
	var cc, cd int32
	var ce, e, f, aF, aG, g, h float64
	var cf, cg, aH, aI, ch, ci, cj, ck, aJ, aK, aL, aM, aN, r, aO, cl int64
	var cm, aP, aQ, aR, aS, aT, s, aU, t, aV, aW, cn, co, cp, cq, cr int64
	var aX, cs, ct, cu, cv, aY, cw, cx, cy, cz, aZ, a0, a1, cA, cB, cC int64
	var cD, a2, a3, a4, a5, a6, u, a7, cE, cF, a8, a9, ba, bb, bc, v int64
	var bd, w, be, bf, cG, cH, cI, cJ int64
	_ = bz
	bg = m.G0
	b = bg - 368
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x&-129 == 67 {
		goto b
	}
	if x < 6 {
		goto b
	}
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ce) == 0) != 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
	Fn807(m, b+352, b+256)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 6 {
		goto s
	}
	aH = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn647(m, b+352, b+240, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bk != 6 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96]))) = 2
	*(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[97]))) = 4505455053242368
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	F = b + 208
	e = *(*float64)(unsafe.Add(a, uint32(F)))
	aJ = *(*int64)(unsafe.Add(a, uint32(F)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto c
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	aL = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aL) {
		goto v
	}
	aM = aL
w:
	r = aM
i:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97]))) = 1
	if r == 0 {
		goto x
	}
	aO = r
y:
	*(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[98]))) = aO
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cm
	K = b + 192
	f = *(*float64)(unsafe.Add(a, uint32(K)))
	aP = *(*int64)(unsafe.Add(a, uint32(K)+8))
	aQ = aP + -1
	if 3 < uint64(aQ) {
		goto d
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	aR = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aR) {
		goto A
	}
	aS = aR
B:
	s = aS
j:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97]))) = 2
	if s == 0 {
		goto C
	}
	aU = s
D:
	*(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[99]))) = aU
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97]))) = 2
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	aV = 4697256198053822464
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	cn = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	Fn1928(m, l0, b+176, b+160, b+144, b+128)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
E:
	m.G0 = b + 368
	return
F:
	Fn1983(m, 42, 33680)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1983(m, 42, 33680)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1983(m, 42, 42464)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[4]))))
	B = Q * 12
	k = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	br = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	if uint32(br) <= uint32(k) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5]))) = k + R
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	bt = 37
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(k)>>4)))) = uint8(bt)
	c = k
H:
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bv+c))) = bq
	l = c + 32
	S = 0
I:
	T = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bw + l
	*(*uint8)(unsafe.Add(a, uint32(U+-16))) = uint8(T)
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(U+-24))) = aX
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bx + l
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(V+-8))) = aX
	W = S + 2
	if 2 != W {
		l = l + 32
		S = W
		goto I
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(by+c)+4)) = 2
	n = i + c
	j = base.I32_wrap_i64(cr)
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aF
	bz = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		goto e
	}
	bA = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if X == bA {
		goto e
	}
	if uint32(c) < uint32(X) {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = int32(uint32(c) >> 5)
	Z = bB + Y&134217472 + Y&224
	cs = *(*int64)(unsafe.Add(a, uint32(Z)))
	ct = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if cs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ct^-1) == 0 {
		goto e
	}
J:
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(c)>>9)))) = uint8(bD)
e:
	bE = 6
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = aG
	bF = 0
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	if aa == bF {
		goto k
	}
	if uint32(c) < uint32(aa) {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = int32(uint32(c) >> 5)
	ac = bG + ab&134217472 + ab&224
	cu = *(*int64)(unsafe.Add(a, uint32(ac)))
	cv = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if cu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cv^-1) == 0 {
		goto k
	}
K:
	bH = *(*int32)(unsafe.Add(a, _consts[10]))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(c)>>9)))) = uint8(bI)
k:
	bJ = 0
	ad = *(*int32)(unsafe.Add(a, _consts[100]))
	ae = Fn1963(m, bJ, 6)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	af = ae + bK
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(af))) = ad + 5
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[4]))))
	C = ag * 12
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	if uint32(bL) <= uint32(o) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5]))) = o + ah
	bM = *(*int32)(unsafe.Add(a, _consts[7]))
	bN = 37
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(o)>>4)))) = uint8(bN)
	d = o
M:
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bP+d))) = 0
	p = d + 32
	ai = 0
N:
	aj = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = bQ + p
	*(*uint8)(unsafe.Add(a, uint32(ak+-16))) = uint8(aj)
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(ak+-24))) = aY
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bR + p
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(al+-8))) = aY
	am = ai + 2
	if 2 != am {
		p = p + 32
		ai = am
		goto N
	}
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bS+d)+4)) = 2
	q = i + d
	*(*uint8)(unsafe.Add(a, uint32(q)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = aF
	if uint32(j) < 3 {
		goto f
	}
	bT = 0
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	if an == bT {
		goto f
	}
	if uint32(d) < uint32(an) {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = int32(uint32(d) >> 5)
	ap = bU + ao&134217472 + ao&224
	cw = *(*int64)(unsafe.Add(a, uint32(ap)))
	cx = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	if cw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cx^-1) == 0 {
		goto f
	}
O:
	bV = *(*int32)(unsafe.Add(a, _consts[10]))
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(d)>>9)))) = uint8(bW)
f:
	bX = 6
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(bX)
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = aG
	bY = 0
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	if aq == bY {
		goto l
	}
	if uint32(d) < uint32(aq) {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = int32(uint32(d) >> 5)
	as = bZ + ar&134217472 + ar&224
	cy = *(*int64)(unsafe.Add(a, uint32(as)))
	cz = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if cy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cz^-1) == 0 {
		goto l
	}
P:
	b0 = *(*int32)(unsafe.Add(a, _consts[10]))
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(d)>>9)))) = uint8(b1)
l:
	b2 = 0
	at = Fn1963(m, b2, 6)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	au = at + b3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(au))) = ad + 7
	aZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(at)
	a0 = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn647(m, b+352, b+112, b+96)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if b5 != 6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96]))) = 2
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[97]))) = 4505455053242368
	cC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	av = b + 80
	g = *(*float64)(unsafe.Add(a, uint32(av)))
	a2 = *(*int64)(unsafe.Add(a, uint32(av)+8))
	a3 = a2 + -1
	if 3 < uint64(a3) {
		goto g
	}
	switch base.I32_wrap_i64(a3) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	a4 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a4) {
		goto R
	}
	a5 = a4
S:
	u = a5
m:
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[97]))) = 1
	if u == 0 {
		goto T
	}
	a7 = u
U:
	*(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[98]))) = a7
	cE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	aA = b + 64
	h = *(*float64)(unsafe.Add(a, uint32(aA)))
	a8 = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto h
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	ba = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ba) {
		goto W
	}
	bb = ba
X:
	v = bb
n:
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[97]))) = 2
	if v == 0 {
		goto Y
	}
	bd = v
Z:
	*(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[99]))) = bd
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97]))) = 2
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	be = 4697256198053822464
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	cG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	Fn1928(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto E
c:
	r = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
u:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
aa:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
ab:
	r = base.I64_extend_i32_u(I) | -2212217395085312
	goto i
v:
	aM = 9221120237041090560
	goto w
o:
	bl = 0
	G = Fn1963(m, bl, 4)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	z = G + bm
	aN = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(aN) < 4294967296 {
		goto ac
	}
	H = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = H
	I = G
	goto ab
ac:
	H = 1
	goto ad
x:
	aO = -2243003720663040
	goto y
d:
	s = aP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
ae:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
af:
	s = base.I64_extend_i32_u(O) | -2212217395085312
	goto j
A:
	aS = 9221120237041090560
	goto B
p:
	bn = 0
	L = Fn1963(m, bn, 4)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	A = L + bo
	aT = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(f, float64(0))
	if uint64(aT) < 4294967296 {
		goto ag
	}
	N = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = N
	O = L
	goto af
ag:
	N = 1
	goto ah
C:
	aU = -2243003720663040
	goto D
G:
	bu = Fn1985(m, R, 37)
	a = m.M
	c = bu
	goto H
L:
	bO = Fn1985(m, ah, 37)
	a = m.M
	d = bO
	goto M
g:
	u = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto m
Q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aj:
	u = base.I64_extend_i32_u(ay) | -2212217395085312
	goto m
R:
	a5 = 9221120237041090560
	goto S
q:
	b6 = 0
	aw = Fn1963(m, b6, 4)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	D = aw + b7
	a6 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(g, float64(0))
	if uint64(a6) < 4294967296 {
		goto ak
	}
	ax = 2
al:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ax
	ay = aw
	goto aj
ak:
	ax = 1
	goto al
T:
	a7 = -2243003720663040
	goto U
h:
	v = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
V:
	if base.F64_ge(h, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
am:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	aD = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
an:
	v = base.I64_extend_i32_u(aD) | -2212217395085312
	goto n
W:
	bb = 9221120237041090560
	goto X
r:
	b8 = 0
	aB = Fn1963(m, b8, 4)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aB + b9
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(h, float64(0))
	if uint64(bc) < 4294967296 {
		goto ao
	}
	aC = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aC
	aD = aB
	goto an
ao:
	aC = 1
	goto ap
Y:
	bd = -2243003720663040
	goto Z
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn870(m, c, l2)
	a = m.M
	if l2 != 0 {
		goto H
	}
	bH = 33741096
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	b = *(*int32)(unsafe.Add(a, _consts[101]))
	if l2 != 0 {
		goto L
	}
	bK = 33742012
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
	fZ = *(*float64)(unsafe.Add(a, _consts[102]))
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
	eR = *(*int32)(unsafe.Add(a, _consts[101]))
	b2 = (eR + 1) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[103]))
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
	eT = Fn1985(m, e, 0)
	a = m.M
	y = eT
d:
	b5 = 2147483647
	if uint32(y) < uint32(b5) {
		goto ag
	}
	aN = b5
ah:
	d6 = *(*float64)(unsafe.Add(a, _consts[102]))
	if base.F64_eq(d6, float64(0)) != 0 {
		goto k
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[101]))
	b6 = e2 << 3
	if b6 == e1 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, b7+aN, b7+base.I32_trunc_sat_f64_u(d6), b6)
k:
	*(*int64)(unsafe.Add(a, _consts[104])) = 195
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[102])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[103])) = e
aa:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(c))) = et
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[101]))
	d7 = *(*float64)(unsafe.Add(a, _consts[102]))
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
	e7 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = e7 + 1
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
	e8 = *(*int32)(unsafe.Add(a, _consts[101]))
	cg = e8
N:
	ch = 3
	ci = l0 << (uint(ch) % 32)
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[101]))
	cj = (fa + l1) << (uint(ch) % 32)
	aQ = *(*int32)(unsafe.Add(a, _consts[103]))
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
	fc = Fn1985(m, f, 0)
	a = m.M
	z = fc
e:
	cm = 2147483647
	if uint32(z) < uint32(cm) {
		goto au
	}
	aS = cm
av:
	d8 = *(*float64)(unsafe.Add(a, _consts[102]))
	if base.F64_eq(d8, float64(0)) != 0 {
		goto m
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[101]))
	cn = fl << 3
	if cn == fk {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, co+aS, co+base.I32_trunc_sat_f64_u(d8), cn)
m:
	*(*int64)(unsafe.Add(a, _consts[104])) = 195
	fm = 0
	*(*float64)(unsafe.Add(a, _consts[102])) = base.F64_convert_i32_u(aS)
	*(*int32)(unsafe.Add(a, _consts[103])) = f
ao:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(c))) = eu
	cp = l1 << 3
	if cp == 0 {
		goto aw
	}
	fn = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[102]))
	cq = d + base.I32_trunc_sat_f64_u(f1)
	fo = *(*int32)(unsafe.Add(a, _consts[101]))
	base.MemoryCopy(m, cq+fo<<3, cq+ci, cp)
aw:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = fq + l1
	aT = l1 - b + cg
	cr = aT + b
	if aT < 2 {
		goto ax
	}
	fr = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	f2 = *(*float64)(unsafe.Add(a, _consts[102]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	f3 = *(*float64)(unsafe.Add(a, _consts[102]))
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
	*(*int32)(unsafe.Add(a, _consts[101])) = a1
	ad = a1 - b
	cX = *(*int32)(unsafe.Add(a, _consts[101]))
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
	f4 = *(*float64)(unsafe.Add(a, _consts[102]))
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
	fB = *(*int32)(unsafe.Add(a, _consts[101]))
	dg = (fB + 1) << 3
	bc = *(*int32)(unsafe.Add(a, _consts[103]))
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
	fD = Fn1985(m, g, 0)
	a = m.M
	C = fD
g:
	dj = 2147483647
	if uint32(C) < uint32(dj) {
		goto a3
	}
	be = dj
a4:
	ec = *(*float64)(unsafe.Add(a, _consts[102]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto t
	}
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[101]))
	dk = fM << 3
	if dk == fL {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dl+be, dl+base.I32_trunc_sat_f64_u(ec), dk)
t:
	*(*int64)(unsafe.Add(a, _consts[104])) = 195
	fN = 0
	*(*float64)(unsafe.Add(a, _consts[102])) = base.F64_convert_i32_u(be)
	*(*int32)(unsafe.Add(a, _consts[103])) = g
aX:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eK
	*(*int64)(unsafe.Add(a, uint32(c))) = eK
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[101]))
	ed = *(*float64)(unsafe.Add(a, _consts[102]))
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
	fR = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = fR + 1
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
	fS = *(*int32)(unsafe.Add(a, _consts[101]))
	dt = fS
aK:
	du = dt - cX
	ao = du + ad
	dv = ao << 3
	if dv == 0 {
		goto bb
	}
	f6 = *(*float64)(unsafe.Add(a, _consts[102]))
	dw = d + base.I32_trunc_sat_f64_u(f6)
	base.MemoryCopy(m, dw+ci, dw+b<<3, dv)
bb:
	*(*int32)(unsafe.Add(a, _consts[101])) = ad + l0 + du
	dx = ao + l0
	if ao < 2 {
		goto bc
	}
	fT = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	f7 = *(*float64)(unsafe.Add(a, _consts[102]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	f8 = *(*float64)(unsafe.Add(a, _consts[102]))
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
	*(*int32)(unsafe.Add(a, _consts[101])) = bo
	m.G0 = c + 16
	return bo - l0
H:
	bH = 33741112
	goto I
J:
	az = bI
	goto K
L:
	bK = 33742016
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
	f0 = *(*float64)(unsafe.Add(a, _consts[102]))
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
	eS = Fn1972(m, G)
	a = m.M
	b3 = eS
	goto ad
ab:
	G = base.F64_convert_i32_s(aL)
	goto ac
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[86]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[4]))))
	aM = b4 * 12
	k = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	if uint32(eU) <= uint32(k) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5]))) = k + X
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[7]))
	eX = 254
	*(*uint8)(unsafe.Add(a, uint32(eW+int32(uint32(k)>>4)))) = uint8(eX)
	if X == eV {
		y = k
		goto d
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eZ+k, eY, X)
	y = k
	goto d
bL:
	e0 = Fn1985(m, X, 0)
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
	fb = Fn1972(m, H)
	a = m.M
	ck = fb
	goto ar
ap:
	H = base.F64_convert_i32_s(aQ)
	goto aq
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[86]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[4]))))
	aR = cl * 12
	l = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[5])))
	fd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	if uint32(fd) <= uint32(l) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[5]))) = l + Y
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[7]))
	fg = 254
	*(*uint8)(unsafe.Add(a, uint32(ff+int32(uint32(l)>>4)))) = uint8(fg)
	if Y == fe {
		z = l
		goto e
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fi+l, fh, Y)
	z = l
	goto e
bM:
	fj = Fn1985(m, Y, 0)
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
	f5 = *(*float64)(unsafe.Add(a, _consts[102]))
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
	fC = Fn1972(m, K)
	a = m.M
	dh = fC
	goto a0
aY:
	K = base.F64_convert_i32_s(bc)
	goto aZ
a2:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[86]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[4]))))
	bd = di * 12
	q = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5])))
	fE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	if uint32(fE) <= uint32(q) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5]))) = q + an
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[7]))
	fH = 254
	*(*uint8)(unsafe.Add(a, uint32(fG+int32(uint32(q)>>4)))) = uint8(fH)
	if an == fF {
		C = q
		goto g
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fJ+q, fI, an)
	C = q
	goto g
cb:
	fK = Fn1985(m, an, 0)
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
func Fn909(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, ar, b, c, C, e, as, t, D, E, o, F, G, H, I, at int32
	var au, u, J, p, K, d, v, L, j, N, O, P, Q, av, R, aw int32
	var S, k, T, U, V, W, ax, X, ay, w, Y, Z, aa, ab, az, aA int32
	var ac, x, ad, y, ae, af, z, ag, aB, aC, aD, aE, q, aF int32
	var r, aG, f, aH, aI, aJ, aK, aL, ah, ai, aM, A, aN, aO, aP, l float64
	var aj, ak, al, B, aQ, am, g, h float64
	var an, ao, ap, n, s, aR, i int64
	_ = aq
	aq = 0
	ar = m.G0
	b = ar - 32
	m.G0 = b
	r = float64(1)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	C = c + l1*24
	aG = *(*float64)(unsafe.Add(a, _consts[105]))
	e = C + base.I32_trunc_sat_f64_u(aG)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch as + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		h = r
		i = 2
	case 4:
		goto l
	case 5, 8:
		goto m
	case 7:
		goto n
	case 9:
		goto o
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
e:
	g = float64(0)
	goto a
o:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn909(m, b+16, aB)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+16))
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = l
	if 1 < uint64(n+-1) {
		goto p
	}
	aj = float64(0)
	if base.F64_gt(l, aj)|base.F64_lt(l, aj) != 1 {
		goto c
	}
	h = l
	i = n
	goto b
m:
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af == -1 {
		g = r
		goto a
	}
	z = af
q:
	Fn909(m, b+16, z)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(aO, float64(0)) != 0 {
		goto e
	}
	aP = *(*float64)(unsafe.Add(a, _consts[105]))
	ag = *(*int32)(unsafe.Add(a, uint32(c+z*24+base.I32_trunc_sat_f64_u(aP))+16))
	if ag != -1 {
		z = ag
		goto q
	}
	g = r
	goto a
n:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad == -1 {
		goto e
	}
	y = ad
	ai = float64(0)
r:
	Fn909(m, b+16, y)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_ne(aM, float64(0)) != 0 {
		goto s
	}
	A = ai
t:
	aN = *(*float64)(unsafe.Add(a, _consts[105]))
	ae = *(*int32)(unsafe.Add(a, uint32(c+y*24+base.I32_trunc_sat_f64_u(aN))+16))
	if ae != -1 {
		y = ae
		ai = A
		goto r
	}
	g = A
	goto a
l:
	ap = 2
	*(*int64)(unsafe.Add(a, _consts[106])) = ap
	*(*int64)(unsafe.Add(a, _consts[107])) = 4607182418800017408
	h = r
	i = ap
	goto b
k:
	ao = 2
	*(*int64)(unsafe.Add(a, _consts[106])) = ao
	*(*int64)(unsafe.Add(a, _consts[107])) = 4607182418800017408
	h = float64(0)
	i = ao
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u < 1 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = J
u:
	aI = *(*float64)(unsafe.Add(a, _consts[102]))
	K = c + base.I32_trunc_sat_f64_u(aI) + p<<3
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	if d < 256 {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[108])) = 2
	*(*int64)(unsafe.Add(a, _consts[109])) = 4607182418800017408
f:
	if u != 0 {
		goto w
	}
	ah = float64(1)
x:
	g = ah
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t < 65536 {
		goto y
	}
	f = base.F64_convert_i32_u(int32(uint32(t+-65536)>>10) + 55296)
z:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto g
	}
	o = base.I32_trunc_sat_f64_s(f)
A:
	if o < 256 {
		goto B
	}
	an = 2
	*(*int64)(unsafe.Add(a, _consts[108])) = an
	*(*int64)(unsafe.Add(a, _consts[109])) = 4607182418800017408
	h = float64(0)
	i = an
	goto b
y:
	f = base.F64_convert_i32_s(t)
	goto z
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto C
	}
	D = 2147483647
D:
	if base.F64_ne(f, f) != 0 {
		goto E
	}
	E = D
F:
	o = E
	goto A
C:
	D = -2147483648
	goto D
E:
	E = 0
	goto F
B:
	aH = *(*float64)(unsafe.Add(a, _consts[110]))
	F = o>>3 + base.I32_trunc_sat_f64_u(aH)
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto G
	}
	H = G
H:
	I = c + H
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	au = int32(int64(at) | int64(int32(1)<<(uint(o&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(au)
	g = float64(0)
	goto a
G:
	H = F
	goto H
v:
	v = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = 255
	if v < L {
		goto I
	}
	j = L
J:
	if v < 256 {
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[108])) = 2
	*(*int64)(unsafe.Add(a, _consts[109])) = 4607182418800017408
K:
	if j < d {
		goto h
	}
	if (j+d)&1 != 0 {
		S = d
		goto L
	}
	aJ = *(*float64)(unsafe.Add(a, _consts[110]))
	N = d>>3 + base.I32_trunc_sat_f64_u(aJ)
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto M
	}
	P = O
N:
	Q = c + P
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = 1
	aw = int32(int64(av) | int64(R<<(uint(d&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aw)
	S = d + R
L:
	if j == d {
		goto h
	}
	k = S
O:
	aK = *(*float64)(unsafe.Add(a, _consts[110]))
	T = k>>3 + base.I32_trunc_sat_f64_u(aK)
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto P
	}
	V = U
Q:
	W = c + V
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = 1
	ay = int32(int64(ax) | int64(X<<(uint(k&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ay)
	w = k + X
	aL = *(*float64)(unsafe.Add(a, _consts[110]))
	Y = w>>3 + base.I32_trunc_sat_f64_u(aL)
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto R
	}
	aa = Z
S:
	ab = c + aa
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aA = int32(int64(az) | int64(int32(1)<<(uint(w&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aA)
	if w < j {
		k = k + 2
		goto O
	}
h:
	ac = p + 1
	if ac < p {
		goto T
	}
	x = ac
U:
	if x < u+J {
		p = x
		goto u
	}
	goto f
I:
	j = v
	goto J
M:
	P = N
	goto N
P:
	V = T
	goto Q
R:
	aa = Y
	goto S
T:
	x = 2147483647
	goto U
w:
	ah = float64(0)
	goto x
s:
	A = float64(1)
	goto t
c:
	aQ = *(*float64)(unsafe.Add(a, _consts[105]))
	aF = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(aQ))+4))
	if aF != 0 {
		goto V
	}
	am = float64(1)
W:
	g = am
	goto a
p:
	if n == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	aR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	if s != 1 {
		goto X
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)))
	al = float64(0)
	q = base.F64_gt(ak, al) | base.F64_lt(ak, al)
d:
	if q != 0 {
		h = l
		i = n
		goto b
	}
	goto c
X:
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	if s&-129 == 67 {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[1]))
		aE = *(*int32)(unsafe.Add(a, uint32(aD+base.I32_trunc_sat_f64_u(B))))
		q = base.B2i32(aE != aC)
		goto d
	}
	if s == 4 {
		q = base.F64_ne(B, float64(0))
		goto d
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(B) != 0)
	goto d
V:
	am = float64(0)
	goto W
}
func Fn931(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, Q, aI, aJ, aK, c, aL, w, e, R, S, T, aM, f, i int32
	var aN, aO, aP, x, aQ, U, y, k, aR, aS, V, aT, aU, aV, aW, W int32
	var X, z, l, aX, aY, aZ, Y, a0, g, j, a1, a2, a3, A, a4, Z int32
	var B, n, a5, a6, aa, a7, a8, a9, ba, h, ab, ac, C, D, o, p int32
	var q, bb, ad, bc, ae, bd, be, E, F, af, G, H, ag, bf, ah, r int32
	var s, ai, t, I, bg, bh, bi, aj, bj, bk, ak, bl int32
	var bm, bn, bo float64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, al, J, by, bz, am, an, K int64
	var ao, L, ap, aq, u, ar, as, at, bA, bB, bC, au, N, bD, bE, av int64
	var aw, O, ax, P, ay, az, v, aA, aB, aC, bF, bG, bH, d, aD, aE int64
	var aF, bI, aG, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	_, _, _, _, _, _ = aO, aT, aW, a2, a7, ba
	aH = m.G0
	b = aH - 128
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch Q {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto m
	default:
	}
	if Q != 67 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aI
f:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = r + base.I32_trunc_sat_f64_u(bo)
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai < 1 {
		goto n
	}
	t = 0
	I = r
o:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bg) <= uint32(t) {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(bh) <= uint32(t) {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = *(*int64)(unsafe.Add(a, uint32(I+bi)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
d:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	bI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	if aG&4294967167 == 67 {
		goto q
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	Fn566(m, b+96, b+48)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if bL&4294967167 == 67 {
		goto r
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	Fn566(m, b+112, b+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
r:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	Fn887(m, l0, b+16, b)
	a = m.M
	ak = t + 1
	if ai != ak {
		t = ak
		I = I + 8
		goto o
	}
n:
	m.G0 = b + 128
	return
s:
	Fn1983(m, 42, 46328)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp&4294967167 != 67 {
		goto t
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
u:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bv
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL != 195 {
		r = c
		goto f
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bn)
	e = *(*int32)(unsafe.Add(a, uint32(c+w)))
	R = e << 1
	S = R + 6
	if uint32(S) < 8193 {
		goto v
	}
	T = 67
	aM = m.G0
	f = aM - 32
	m.G0 = f
	i = S
g:
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	if aN != 0 {
		goto w
	}
	Fn1987(m)
	a = m.M
	goto g
m:
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto s
	}
	goto b
l:
	Fn1983(m, 42, 46328)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	Fn566(m, b+112, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(c+h))) = e
	if e == 0 {
		goto h
	}
	ab = e & 3
	if uint32(e) < 4 {
		F = 0
		goto x
	}
	ac = 0
	C = h
	D = w
y:
	o = c + C
	p = 4
	q = c + D
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	*(*uint16)(unsafe.Add(a, uint32(o+p))) = uint16(bb)
	ad = 6
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*uint16)(unsafe.Add(a, uint32(o+ad))) = uint16(bc)
	ae = 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(q+ad))))
	*(*uint16)(unsafe.Add(a, uint32(o+ae))) = uint16(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*uint16)(unsafe.Add(a, uint32(o+10))) = uint16(be)
	E = ac + p
	if e&-4 != E {
		ac = E
		C = C + ae
		D = D + p
		goto y
	}
	if ab == 0 {
		goto h
	}
	F = E
x:
	af = 4
	G = F + w + c + af
	H = h + F<<1 + c + af
	ag = ab
z:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bf)
	ah = ag + -1
	if ah != 0 {
		G = G + 1
		H = H + 2
		ag = ah
		goto z
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(h)
	r = c
	goto f
v:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+13)>>3))+uint32(_consts[86]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[4]))))
	z = W * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	if uint32(aX) <= uint32(l) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5]))) = l + X
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	aZ = 67
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(l)>>4)))) = uint8(aZ)
	h = l
	goto e
B:
	h = V
	goto e
C:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bA = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bA) >> 20)
	aV = *(*int32)(unsafe.Add(a, _consts[89]))
	aW = Fn1957(m, aV, 33561946, f)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5]))) = k + U
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(k)>>4)))) = uint8(T)
	V = k
	goto i
w:
	aO = 0
	bw = *(*int64)(unsafe.Add(a, _consts[90]))
	bx = *(*int64)(unsafe.Add(a, _consts[91]))
	al = bw + bx
	J = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	by = *(*int64)(unsafe.Add(a, _consts[93]))
	if by < 51 {
		L = J
		goto E
	}
	bz = *(*int64)(unsafe.Add(a, _consts[94]))
	am = bz << 1
	an = 134217728
	if am < an {
		goto F
	}
	K = an
G:
	if J < K {
		goto H
	}
	ao = J
I:
	L = ao
E:
	ap = 134217728
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(aq) < uint64(ap) {
		goto J
	}
	u = 0
K:
	ar = 1048576
	if uint64(ar) < uint64(u) {
		goto L
	}
	as = ar
M:
	if uint64(u) < uint64(L) {
		goto N
	}
	at = L
O:
	if al < at {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, al)
	a = m.M
P:
	if uint32(i) < 8193 {
		goto Q
	}
	aP = Fn2007(m, i, T)
	a = m.M
	V = aP
	goto i
F:
	K = am
	goto G
H:
	ao = K
	goto I
J:
	u = int64(uint64(ap-aq) >> 2)
	goto K
L:
	as = u
	goto M
N:
	at = as
	goto O
Q:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[86]))))
	aQ = Fn2005(m, x)
	a = m.M
	if aQ == 0 {
		goto C
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[4]))))
	y = x * 12
	k = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if uint32(aR) <= uint32(k) {
		i = U
		goto g
	}
	goto D
A:
	Y = 67
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	j = X
j:
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a1 != 0 {
		goto R
	}
	Fn1987(m)
	a = m.M
	goto j
S:
	h = aa
	goto e
T:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	bF = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bF) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[89]))
	ba = Fn1957(m, a9, 33561946, g)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = g + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5]))) = n + Z
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(n)>>4)))) = uint8(Y)
	aa = n
	goto k
R:
	a2 = 0
	bB = *(*int64)(unsafe.Add(a, _consts[90]))
	bC = *(*int64)(unsafe.Add(a, _consts[91]))
	au = bB + bC
	N = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bD = *(*int64)(unsafe.Add(a, _consts[93]))
	if bD < 51 {
		P = N
		goto V
	}
	bE = *(*int64)(unsafe.Add(a, _consts[94]))
	av = bE << 1
	aw = 134217728
	if av < aw {
		goto W
	}
	O = aw
X:
	if N < O {
		goto Y
	}
	ax = N
Z:
	P = ax
V:
	ay = 134217728
	az = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(az) < uint64(ay) {
		goto aa
	}
	v = 0
ab:
	aA = 1048576
	if uint64(aA) < uint64(v) {
		goto ac
	}
	aB = aA
ad:
	if uint64(v) < uint64(P) {
		goto ae
	}
	aC = P
af:
	if au < aC {
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, au)
	a = m.M
ag:
	if uint32(j) < 8193 {
		goto ah
	}
	a3 = Fn2007(m, j, Y)
	a = m.M
	aa = a3
	goto k
W:
	O = av
	goto X
Y:
	ax = O
	goto Z
aa:
	v = int64(uint64(ay-az) >> 2)
	goto ab
ac:
	aB = v
	goto ad
ae:
	aC = aB
	goto af
ah:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[86]))))
	a4 = Fn2005(m, A)
	a = m.M
	if a4 == 0 {
		goto T
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[4]))))
	B = A * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	if uint32(a5) <= uint32(n) {
		j = Z
		goto j
	}
	goto U
c:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	goto d
p:
	if d&4398046511104 != 0 {
		aj = b + 112
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
}
func Fn968(m *base.Module) int32 {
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
	g = *(*int32)(unsafe.Add(b, _consts[111]))
	if g != 0 {
		o = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[112])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[4]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	R = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	if uint32(R) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5]))) = d + j
	S = *(*int32)(unsafe.Add(b, _consts[7]))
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
	*(*int32)(unsafe.Add(b, _consts[111])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(c)
	p = 4674338390001319936
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = p
	q = 4679385148372811776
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
	Fn946(m, a+512, a+320, a+304, a+288, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 4676572597628960768
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	w = 4679384048861184000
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
	Fn946(m, a+512, a+272, a+256, a+240, 10)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 4676574796652216320
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = z
	A = 4679384598616997888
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
	Fn946(m, a+512, a+224, a+208, a+192, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = D
	E = 4679386247884439552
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
	Fn946(m, a+512, a+176, a+160, a+144, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	G = 4676448352815022080
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = H
	I = 4679385698128625664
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
	Fn946(m, a+512, a+128, a+112, a+96, 10)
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
	aa = Fn967(m)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	L = 4678805705744973824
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
	Fn946(m, a+512, a+80, a+64, a+48, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	N = 4674650651303608320
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	as = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = at
	au = *(*int64)(unsafe.Add(b, _consts[114]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = au
	av = *(*int64)(unsafe.Add(b, _consts[115]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = av
	Fn946(m, a+512, a+32, a+16, a, 2)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[111]))
	o = ae
b:
	m.G0 = a + 576
	return o
c:
	T = Fn1985(m, j, i)
	b = m.M
	c = T
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, E, F, ai, aj, G, H, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, i, I, J, j, K, L, N, v, h int64
	var O, P, aA, aB, aC, aD, Q, R, aE, aF, aG, e int64
	var aH, b, aI, aJ, aK, aL, aM, aN, S, T, U, V, w, p, aO, aP int32
	var aQ, x, k, W, aR, aS, q, f, aT, y, X, Y, z, Z, l, aU int32
	var c, aV, r, aW, aa, ab, A, aX, aY, aZ, ac, n, ad, a0, s, t int32
	var B, ae, af, ag, ah, C, a1, a2, a3, a4, a5 int32
	var a6, a7, D, a8, a9, u, d, ba, g float64
	o = 0
	aH = m.G0
	b = aH - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI != 32 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 6 {
		goto n
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l2))) = E
n:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK == 6 {
		goto o
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l3))) = F
o:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	Fn807(m, b+240, b+160)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aM != 6 {
		goto d
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(a6) != 62376 {
		goto d
	}
	aN = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	U = 32
	V = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[4]))))
	w = T * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	if uint32(aO) <= uint32(p) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5]))) = p + V
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(p)>>4)))) = uint8(U)
	x = p
q:
	k = S + x
	G = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = G
	H = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(k))) = H
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = G
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+34)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 32
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(x)
	q = aN
	f = S
r:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aT = 0
	y = Fn1032(m, b+128, b+112, aT)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	X = 96
	Y = 1
	z = Fn1032(m, b+X, b+80, Y)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f+y)+33)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(f+z)+33)) = uint8(q)
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Z = b + 208
	l = b + 64
	aU = m.G0
	c = aU - X
	m.G0 = c
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l)))
	r = aV + base.I32_trunc_sat_f64_u(a7)
	*(*uint8)(unsafe.Add(a, uint32(r)+34)) = uint8(Y)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	switch aW {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	j = *(*int64)(unsafe.Add(a, uint32(r)))
	if 18444492273895866367 < uint64(j) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = j
e:
	K = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	Fn1091(m, c+64, z, c)
	a = m.M
f:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(Z))) = N
	m.G0 = c + 96
	if q == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+232))
	switch ab + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto w
	case 5:
		goto x
	case 14:
		goto y
	default:
	}
	if ab == 195 {
		goto g
	}
w:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn647(m, b+208, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
h:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+208))
	g = ba
	e = aG
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
z:
	m.G0 = b + 256
	return
g:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	Fn688(m, b+208, b+48, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto h
m:
	Fn1983(m, 42, 31576)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	Fn940(m, b+224, b+144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	q = 1
	f = aS
	goto r
p:
	aQ = Fn1985(m, V, U)
	a = m.M
	x = aQ
	goto q
t:
	i = *(*int64)(unsafe.Add(a, uint32(r)))
	if 18444492273895866367 < uint64(i) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
i:
	I = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = I
	Fn1091(m, c+64, y, c+48)
	a = m.M
	goto f
s:
	aw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
	aa = c + 80
	Fn1181(m, aa, c+32, y)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az
	Fn1090(m, aa, c+16, z)
	a = m.M
	goto f
A:
	if i&4398046511104 != 0 {
		Fn1964(m, c+64, i)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
u:
	if j&4398046511104 != 0 {
		Fn1964(m, c+64, j)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
v:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto z
y:
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	n = f + base.I32_trunc_sat_f64_u(a9)
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if ad != -1 {
		C = ad
		goto j
	}
	u = float64(0)
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s = *(*int32)(unsafe.Add(a, uint32(n)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f+(a0-s)+-4)))
	if t < 0 {
		d = u
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if -1 < B {
		goto B
	}
	if t < s {
		d = u
		goto c
	}
	ae = t - s
	if 0 <= ae {
		af = ae
		goto k
	}
	d = u
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	C = base.I32_trunc_sat_f64_s(d)
j:
	if C != 0 {
		goto C
	}
	g = float64(0)
	e = 0
	goto a
x:
	D = float64(0)
	v = 0
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	A = f + base.I32_trunc_sat_f64_u(a8)
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if aX == 0 {
		g = D
		e = v
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aY == 0 {
		g = D
		e = v
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aZ)))
	if h == 0 {
		g = D
		e = v
		goto a
	}
	if !(18444492273895866367 < uint64(h)) {
		g = base.F64_reinterpret_i64(h)
		e = 1
		goto a
	}
	if h&4398046511104 != 0 {
		ac = b + 208
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	e = int64(uint64(h)>>43) & 255
	goto a
k:
	d = base.F64_convert_i32_u(af)
	goto c
B:
	if t < B+s {
		d = u
		goto c
	}
	af = B
	goto k
l:
	if base.F64_lt(d, float64(0)) != 0 {
		goto D
	}
	ag = 2147483647
E:
	if base.F64_ne(d, d) != 0 {
		goto F
	}
	ah = ag
G:
	C = ah
	goto j
D:
	ag = -2147483648
	goto E
F:
	ah = 0
	goto G
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1)+4)))
	g = base.F64_convert_i32_u(a2)
	e = 1
	goto a
}
func Fn1056(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var b, N, c, p, q, O, P, j, k, Q, r, R, S, T, s, aE int64
	var t, U int64
	var V, W, u, v, X, l, w, Y, h, Z, aa, x, f, y, aF, n int32
	var ab, aG, ac int32
	var z, ad, A, ae, B, af, ag, aH, aI, ah, ai, aj, C, ak, al, am float64
	var an, aJ, aK, ao, ap, d, D, E, aq, aL, aM, F, aN, aO, aP, aQ float64
	var aR, aS, ar, G, H, I, as, aT, aU, aV, at, au, av, aW, aX, i float64
	var J, aY, aZ, a0, a1, a2, K, aw, L, ax, g, o, ay, az, aA, aB float64
	var aC, aD, e float64
	_, _ = aF, aG
	b = base.I64_reinterpret_f64(l1)
	N = 52
	V = base.I32_wrap_i64(int64(uint64(b)>>(uint(N)%64))) & 2047
	W = V + -1086
	c = base.I64_reinterpret_f64(l0)
	u = base.I32_wrap_i64(int64(uint64(c) >> (uint(N) % 64)))
	if uint32(u+-2047) < 4294965250 {
		goto g
	}
	if 4294967167 < uint32(W) {
		k = c
		f = 0
		goto b
	}
g:
	p = b << 1
	if uint64(p+-1) < 18437736874454810623 {
		goto h
	}
	z = float64(1)
	if c == 4607182418800017408 {
		e = z
		goto a
	}
	if p == 0 {
		e = z
		goto a
	}
	q = c << 1
	if 18437736874454810624 < uint64(q) {
		goto i
	}
	if uint64(p) < 18437736874454810625 {
		goto j
	}
i:
	return base.F64_add(l0, l1)
a:
	return e
b:
	Q = -134217728
	ah = base.F64_reinterpret_i64(b & Q)
	r = k + -4604531861337669632
	R = k - r&-4503599627370496
	ai = base.F64_reinterpret_i64((R + 2147483648) & -4294967296)
	y = base.I32_wrap_i64(int64(uint64(r)>>45)) & 127 << 5
	aj = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	C = base.F64_add(base.F64_mul(ai, aj), float64(-1))
	aF = 0
	ak = *(*float64)(unsafe.Add(a, _consts[117]))
	al = base.F64_mul(C, ak)
	am = base.F64_mul(C, al)
	S = 52
	an = base.F64_convert_i64_s(r >> (uint(S) % 64))
	aJ = *(*float64)(unsafe.Add(a, _consts[118]))
	aK = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	ao = base.F64_add(base.F64_mul(an, aJ), aK)
	ap = base.F64_mul(aj, base.F64_sub(base.F64_reinterpret_i64(R), ai))
	d = base.F64_add(C, ap)
	D = base.F64_add(ao, d)
	E = base.F64_add(am, D)
	aq = base.F64_mul(ak, d)
	aL = *(*float64)(unsafe.Add(a, _consts[120]))
	aM = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[121])))
	F = base.F64_mul(d, aq)
	aN = *(*float64)(unsafe.Add(a, _consts[122]))
	aO = *(*float64)(unsafe.Add(a, _consts[123]))
	aP = *(*float64)(unsafe.Add(a, _consts[124]))
	aQ = *(*float64)(unsafe.Add(a, _consts[125]))
	aR = *(*float64)(unsafe.Add(a, _consts[126]))
	aS = *(*float64)(unsafe.Add(a, _consts[127]))
	ar = base.F64_add(base.F64_add(base.F64_add(am, base.F64_sub(D, E)), base.F64_add(base.F64_mul(ap, base.F64_add(al, aq)), base.F64_add(base.F64_add(base.F64_mul(an, aL), aM), base.F64_add(d, base.F64_sub(ao, D))))), base.F64_mul(base.F64_mul(d, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(d, aN), aO)), base.F64_add(base.F64_mul(d, aP), aQ))), base.F64_add(base.F64_mul(d, aR), aS))))
	G = base.F64_add(E, ar)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & Q)
	I = base.F64_mul(ah, H)
	T = base.I64_reinterpret_f64(I)
	n = base.I32_wrap_i64(int64(uint64(T)>>(uint(S)%64))) & 2047
	if uint32(n+-969) < 63 {
		ab = n
		goto e
	}
	if 968 < uint32(n) {
		goto k
	}
	if f != 0 {
		goto l
	}
	as = float64(1)
m:
	return as
h:
	if uint64(c<<1+-1) < 18437736874454810623 {
		goto n
	}
	A = base.F64_mul(l0, l0)
	if -1 < c {
		B = A
		goto o
	}
	v = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(v) < 1023 {
		l = 0
		goto c
	}
	if 1075 < uint32(v) {
		l = 2
		goto c
	}
	O = int64(1) << (uint(base.I64_extend_i32_u(1075-v)) % 64)
	if (O+-1)&b != 0 {
		l = 0
		goto c
	}
	if O&b == 0 {
		goto p
	}
	X = 1
q:
	l = X
c:
	if l == 1 {
		goto r
	}
	ae = A
s:
	B = ae
o:
	if -1 < b {
		e = B
		goto a
	}
	return base.F64_div(float64(1), B)
j:
	if q == 9214364837600034816 {
		e = z
		goto a
	}
	if base.B2i32(uint64(q) < 9214364837600034816)^base.B2i32(b < 0) != 0 {
		goto t
	}
	ad = base.F64_mul(l1, l1)
u:
	return ad
t:
	ad = float64(0)
	goto u
n:
	if -1 < c {
		j = c
		aa = u
		x = 0
		goto f
	}
	w = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if uint32(w) < 1023 {
		h = 0
		goto d
	}
	if 1075 < uint32(w) {
		h = 2
		goto d
	}
	P = int64(1) << (uint(base.I64_extend_i32_u(1075-w)) % 64)
	if (P+-1)&b != 0 {
		h = 0
		goto d
	}
	if P&b == 0 {
		goto v
	}
	Y = 1
w:
	h = Y
d:
	if h != 0 {
		goto x
	}
	af = base.F64_sub(l0, l0)
	return base.F64_div(af, af)
p:
	X = 2
	goto q
r:
	ae = base.F64_neg(A)
	goto s
f:
	if 4294967167 < uint32(W) {
		goto y
	}
	ag = float64(1)
	if j == 4607182418800017408 {
		e = ag
		goto a
	}
	if uint32(V) < 958 {
		e = ag
		goto a
	}
	if base.B2i32(b < 0) == base.B2i32(4607182418800017408 < uint64(j)) {
		goto z
	}
	aH = Fn1053(m, 0, float64(3.105036184601418e+231))
	a = m.M
	return aH
x:
	if h == 1 {
		goto A
	}
	Z = 0
B:
	j = base.I64_reinterpret_f64(l0) & 9223372036854775807
	aa = u & 2047
	x = Z
	goto f
v:
	Y = 2
	goto w
A:
	Z = 262144
	goto B
y:
	if aa != 0 {
		k = j
		f = x
		goto b
	}
	k = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 + -234187180623265792
	f = x
	goto b
z:
	aI = Fn1053(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return aI
e:
	aG = 0
	aV = *(*float64)(unsafe.Add(a, _consts[128]))
	at = *(*float64)(unsafe.Add(a, _consts[129]))
	au = base.F64_add(base.F64_mul(I, aV), at)
	av = base.F64_sub(au, at)
	aW = *(*float64)(unsafe.Add(a, _consts[130]))
	aX = *(*float64)(unsafe.Add(a, _consts[131]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ah), H), base.F64_mul(l1, base.F64_add(base.F64_add(ar, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(av, aW), base.F64_add(base.F64_mul(av, aX), I)))
	J = base.F64_mul(i, i)
	aY = *(*float64)(unsafe.Add(a, _consts[132]))
	aZ = *(*float64)(unsafe.Add(a, _consts[133]))
	a0 = *(*float64)(unsafe.Add(a, _consts[134]))
	a1 = *(*float64)(unsafe.Add(a, _consts[135]))
	s = base.I64_reinterpret_f64(au)
	ac = base.I32_wrap_i64(s) << 4 & 2032
	a2 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[136])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, aY), aZ)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a0), a1)), base.F64_add(a2, i)))
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[137])))
	t = aE + (s+base.I64_extend_i32_u(f))<<45
	if ab != 0 {
		goto C
	}
	if s&2147483648 != 0 {
		goto D
	}
	aw = base.F64_reinterpret_i64(t + -4544132024016830464)
	aC = base.F64_mul(base.F64_add(base.F64_mul(aw, K), aw), float64(5.486124068793689e+303))
E:
	return aC
k:
	if uint32(n) < 1033 {
		ab = 0
		goto e
	}
	if -1 < T {
		goto F
	}
	aT = Fn1053(m, f, float64(1.2882297539194267e-231))
	a = m.M
	return aT
l:
	as = float64(-1)
	goto m
F:
	aU = Fn1053(m, f, float64(3.105036184601418e+231))
	a = m.M
	return aU
C:
	aD = base.F64_reinterpret_i64(t)
	e = base.F64_add(base.F64_mul(aD, K), aD)
	goto a
D:
	U = t + 4602678819172646912
	L = base.F64_reinterpret_i64(U)
	ax = base.F64_mul(L, K)
	g = base.F64_add(ax, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) == 0 {
		aB = g
		goto G
	}
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	o = float64(1)
I:
	ay = base.F64_add(g, o)
	az = base.F64_sub(base.F64_add(ay, base.F64_add(base.F64_add(ax, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(o, ay)))), o)
	if base.F64_eq(az, float64(0)) != 0 {
		goto J
	}
	aA = az
K:
	aB = aA
G:
	aC = base.F64_mul(aB, float64(2.2250738585072014e-308))
	goto E
H:
	o = float64(-1)
	goto I
J:
	aA = base.F64_reinterpret_i64(U & int64(-9223372036854775807-1))
	goto K
}
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, F, d, ah, ai, aj, bi, e, l, bj, bk, bl, G, bm, ak, H int32
	var r, bn, bo, al, bp, bq, br, bs, am, an, I, s, bt, bu, bv, ao int32
	var bw, f, n, bx, by, bz, J, bA, ap, K, t, bB, bC, aq, bD, bE int32
	var bF, bG, g, ar, as, L, N, u, v, w, bH, at, bI, au, bJ, bK int32
	var O, P, av, Q, R, aw, bL, ax, S, T, x, ay, bM, y, z, o int32
	var az, aA, p, U, aB, aC, V, aD, aE, aF, W, q, aG, aH, A, bN int32
	var aI, aJ, X, aK, Y, aL, aM, aN, Z, aa, B, bO, bP, aO, aP, aQ int32
	var aR, aS, aT int32
	var aU, aV, bQ, C, h, c, aW, i, aX, j, k float64
	var aY, bR, bS, aZ, ab, bT, bU, a0, a1, ac, a2, ad, a3, a4, D, a5 int64
	var a6, a7, bV, bW, bX, a8, ae, bY, bZ, a9, ba, af, bb, ag, bc, bd int64
	var E, be, bf, bg, b0, bh int64
	_, _, _, _, _, _ = bk, bp, bs, by, bD, bG
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if aY != 195 {
		aV = aU
		bh = aY
		goto d
	}
	F = base.I32_trunc_sat_f64_u(aU)
	d = *(*int32)(unsafe.Add(a, uint32(b+F)))
	ah = d << 1
	ai = ah + 6
	if uint32(ai) < 8193 {
		goto q
	}
	aj = 67
	bi = m.G0
	e = bi - 32
	m.G0 = e
	l = ai
e:
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	if bj != 0 {
		goto r
	}
	Fn1987(m)
	a = m.M
	goto e
d:
	bQ = *(*float64)(unsafe.Add(a, uint32(l0)))
	S = base.I32_trunc_sat_f64_u(bQ)
	T = base.I32_trunc_sat_f64_u(aV)
	x = b + T
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay != -1 {
		W = ay
		goto f
	}
	C = float64(0)
	bM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = *(*int32)(unsafe.Add(a, uint32(b+(bM-y)+-4)))
	if z < 0 {
		c = C
		goto a
	}
	o = base.I32_wrap_i64(bh)
	if 83 <= o {
		goto s
	}
	p = 1
b:
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if -1 < U {
		goto t
	}
	if z < y {
		c = C
		goto a
	}
	h = base.F64_floor(base.F64_div(base.F64_convert_i32_s(z-y), base.F64_convert_i32_u(p)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto g
	}
	V = base.I32_trunc_sat_f64_s(h)
u:
	if V < 0 {
		c = C
		goto a
	}
	aD = V
v:
	c = base.F64_convert_i32_u(aD)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	W = base.I32_trunc_sat_f64_s(c)
f:
	if uint32(S) < 2147483647 {
		goto w
	}
	q = 2147483647
x:
	aW = base.F64_convert_i32_s(W)
	i = base.F64_add(aW, aW)
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	A = base.I32_trunc_sat_f64_s(i)
y:
	bN = *(*int32)(unsafe.Add(a, uint32(b+S)))
	aX = base.F64_convert_i32_s(bN)
	j = base.F64_sub(base.F64_add(base.F64_add(aX, aX), base.F64_convert_i32_u(q)), base.F64_convert_i32_s(A))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto j
	}
	X = base.I32_trunc_sat_f64_s(j)
z:
	aK = l2 << 1
	Y = q + aK
	if X < Y {
		goto k
	}
	aL = 2147483647
	if uint32(T) < uint32(aL) {
		goto A
	}
	aM = aL
B:
	aN = 4
	Z = Y
	aa = q + aK + b + aN
C:
	if A < 1 {
		aP = Y
		goto D
	}
	B = 0
E:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aa+B))))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aM+b+aN+B))))
	if bO != bP {
		goto F
	}
	aO = B + 2
	if aO < A {
		B = aO
		goto E
	}
	aP = Z
D:
	k = base.F64_mul(base.F64_convert_i32_s(aP-q), float64(0.5))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto l
	}
	return base.I32_trunc_sat_f64_s(k)
c:
	*(*int32)(unsafe.Add(a, uint32(b+g))) = d
	if d == 0 {
		goto m
	}
	ar = d & 3
	if uint32(d) < 4 {
		P = 0
		goto G
	}
	as = 0
	L = g
	N = F
H:
	u = b + L
	v = 4
	w = b + N
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	*(*uint16)(unsafe.Add(a, uint32(u+v))) = uint16(bH)
	at = 6
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	*(*uint16)(unsafe.Add(a, uint32(u+at))) = uint16(bI)
	au = 8
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(w+at))))
	*(*uint16)(unsafe.Add(a, uint32(u+au))) = uint16(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	*(*uint16)(unsafe.Add(a, uint32(u+10))) = uint16(bK)
	O = as + v
	if d&-4 != O {
		as = O
		L = L + au
		N = N + v
		goto H
	}
	if ar == 0 {
		goto m
	}
	P = O
G:
	av = 4
	Q = P + F + b + av
	R = g + P<<1 + b + av
	aw = ar
I:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bL)
	ax = aw + -1
	if ax != 0 {
		Q = Q + 1
		R = R + 2
		aw = ax
		goto I
	}
m:
	aV = base.F64_convert_i32_u(g)
	bh = 67
	goto d
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+13)>>3))+uint32(_consts[86]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[4]))))
	I = am * 12
	s = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	if uint32(bt) <= uint32(s) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5]))) = s + an
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	bv = 67
	*(*uint8)(unsafe.Add(a, uint32(bu+int32(uint32(s)>>4)))) = uint8(bv)
	g = s
	goto c
K:
	g = al
	goto c
L:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bq
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	bV = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bV) >> 20)
	br = *(*int32)(unsafe.Add(a, _consts[89]))
	bs = Fn1957(m, br, 33561946, e)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = e + 32
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))) = r + ak
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(r)>>4)))) = uint8(aj)
	al = r
	goto n
r:
	bk = 0
	bR = *(*int64)(unsafe.Add(a, _consts[90]))
	bS = *(*int64)(unsafe.Add(a, _consts[91]))
	aZ = bR + bS
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bT = *(*int64)(unsafe.Add(a, _consts[93]))
	if bT < 51 {
		ad = ab
		goto N
	}
	bU = *(*int64)(unsafe.Add(a, _consts[94]))
	a0 = bU << 1
	a1 = 134217728
	if a0 < a1 {
		goto O
	}
	ac = a1
P:
	if ab < ac {
		goto Q
	}
	a2 = ab
R:
	ad = a2
N:
	a3 = 134217728
	a4 = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(a4) < uint64(a3) {
		goto S
	}
	D = 0
T:
	a5 = 1048576
	if uint64(a5) < uint64(D) {
		goto U
	}
	a6 = a5
V:
	if uint64(D) < uint64(ad) {
		goto W
	}
	a7 = ad
X:
	if aZ < a7 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, aZ)
	a = m.M
Y:
	if uint32(l) < 8193 {
		goto Z
	}
	bl = Fn2007(m, l, aj)
	a = m.M
	al = bl
	goto n
O:
	ac = a0
	goto P
Q:
	a2 = ac
	goto R
S:
	D = int64(uint64(a3-a4) >> 2)
	goto T
U:
	a6 = D
	goto V
W:
	a7 = a6
	goto X
Z:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[86]))))
	bm = Fn2005(m, G)
	a = m.M
	if bm == 0 {
		goto L
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[4]))))
	H = G * 12
	r = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	if uint32(bn) <= uint32(r) {
		l = ak
		goto e
	}
	goto M
J:
	ao = 67
	bw = m.G0
	f = bw - 32
	m.G0 = f
	n = an
o:
	bx = *(*int32)(unsafe.Add(a, _consts[8]))
	if bx != 0 {
		goto aa
	}
	Fn1987(m)
	a = m.M
	goto o
ab:
	g = aq
	goto c
ac:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bE
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	b0 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(b0) >> 20)
	bF = *(*int32)(unsafe.Add(a, _consts[89]))
	bG = Fn1957(m, bF, 33561946, f)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = f + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5]))) = t + ap
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(t)>>4)))) = uint8(ao)
	aq = t
	goto p
aa:
	by = 0
	bW = *(*int64)(unsafe.Add(a, _consts[90]))
	bX = *(*int64)(unsafe.Add(a, _consts[91]))
	a8 = bW + bX
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bY = *(*int64)(unsafe.Add(a, _consts[93]))
	if bY < 51 {
		ag = ae
		goto ae
	}
	bZ = *(*int64)(unsafe.Add(a, _consts[94]))
	a9 = bZ << 1
	ba = 134217728
	if a9 < ba {
		goto af
	}
	af = ba
ag:
	if ae < af {
		goto ah
	}
	bb = ae
ai:
	ag = bb
ae:
	bc = 134217728
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(bd) < uint64(bc) {
		goto aj
	}
	E = 0
ak:
	be = 1048576
	if uint64(be) < uint64(E) {
		goto al
	}
	bf = be
am:
	if uint64(E) < uint64(ag) {
		goto an
	}
	bg = ag
ao:
	if a8 < bg {
		goto ap
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, a8)
	a = m.M
ap:
	if uint32(n) < 8193 {
		goto aq
	}
	bz = Fn2007(m, n, ao)
	a = m.M
	aq = bz
	goto p
af:
	af = a9
	goto ag
ah:
	bb = af
	goto ai
aj:
	E = int64(uint64(bc-bd) >> 2)
	goto ak
al:
	bf = E
	goto am
an:
	bg = bf
	goto ao
aq:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[86]))))
	bA = Fn2005(m, J)
	a = m.M
	if bA == 0 {
		goto ac
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[4]))))
	K = J * 12
	t = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	if uint32(bB) <= uint32(t) {
		n = ap
		goto o
	}
	goto ad
s:
	if !(85 <= uint32(o)) {
		p = 2
		goto b
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto b
	}
	if o == 90 {
		goto ar
	}
	az = 8
as:
	if o == 89 {
		goto at
	}
	aA = az
au:
	p = aA
	goto b
ar:
	az = 4
	goto as
at:
	aA = 2
	goto au
g:
	if base.F64_lt(h, float64(0)) != 0 {
		goto av
	}
	aB = 2147483647
aw:
	if base.F64_ne(h, h) != 0 {
		goto ax
	}
	aC = aB
ay:
	V = aC
	goto u
t:
	if U*p+y <= z {
		aD = U
		goto v
	}
	c = C
	goto a
av:
	aB = -2147483648
	goto aw
ax:
	aC = 0
	goto ay
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto az
	}
	aE = 2147483647
aA:
	if base.F64_ne(c, c) != 0 {
		goto aB
	}
	aF = aE
aC:
	W = aF
	goto f
az:
	aE = -2147483648
	goto aA
aB:
	aF = 0
	goto aC
w:
	q = S
	goto x
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aD
	}
	aG = 2147483647
aE:
	if base.F64_ne(i, i) != 0 {
		goto aF
	}
	aH = aG
aG:
	A = aH
	goto y
aD:
	aG = -2147483648
	goto aE
aF:
	aH = 0
	goto aG
j:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aH
	}
	aI = 2147483647
aI:
	if base.F64_ne(j, j) != 0 {
		goto aJ
	}
	aJ = aI
aK:
	X = aJ
	goto z
aH:
	aI = -2147483648
	goto aI
aJ:
	aJ = 0
	goto aK
k:
	return -1
A:
	aM = T
	goto B
F:
	aS = 2
	aT = Z + aS
	if aT <= X {
		Z = aT
		aa = aa + aS
		goto C
	}
	goto k
l:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aL
	}
	aQ = 2147483647
aM:
	if base.F64_ne(k, k) != 0 {
		goto aN
	}
	aR = aQ
aO:
	return aR
aL:
	aQ = -2147483648
	goto aM
aN:
	aR = 0
	goto aO
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, y, v, i, af, ag, z, A, B, C, j, ah, ai, aj int32
	var D, E, F, G, n, H, I, o, J, K, p, L, N, ak, O, al int32
	var am, an, ao int32
	var P, ap, aq, ar, as, q, Q, R, S, at int64
	var au, av, aw, k, w, T, U, r, s, V, c, W, X, d, ax, ay float64
	var l, x, Y, Z, t, u, aa, e, ab, ac, f, g, h float64
	ad = m.G0
	b = ad - 144
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != 13 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = y + base.I32_trunc_sat_f64_u(au)
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if i <= -1 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af != 1 {
		goto n
	}
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = av
o:
	w = float64(0)
	if base.F64_gt(k, w)|base.F64_lt(k, w) != 1 {
		s = w
		goto d
	}
	if base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		r = k
		goto p
	}
	T = float64(0)
	U = base.F64_trunc(k)
	if base.F64_eq(U, T) != 0 {
		s = T
		goto d
	}
	r = U
p:
	if base.F64_lt(r, float64(0)) != 0 {
		goto q
	}
	s = r
d:
	V = base.F64_convert_i32_u(i)
	if base.F64_gt(s, V) != 0 {
		goto r
	}
	c = s
s:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_s(c)
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah != 0 {
		goto t
	}
	g = base.F64_convert_i32_u(i)
u:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto f
	}
	o = base.I32_trunc_sat_f64_s(g)
v:
	if j < o {
		goto w
	}
	h = float64(0)
x:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto g
	}
	p = base.I32_trunc_sat_f64_s(h)
y:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L <= -1 {
		goto z
	}
	if L < o {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(p)
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Q = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	at = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	N = Fn1135(m, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 13
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	if p == 0 {
		goto B
	}
	O = 8
	base.MemoryCopy(m, y+N+O, v+j+O, p)
B:
	m.G0 = b + 144
	return
A:
	Fn1983(m, 45, 46896)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1983(m, 42, 46816)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1983(m, 42, 46816)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1983(m, 42, 46736)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn740(m, b+128, b+64)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		aw = *(*float64)(unsafe.Add(a, uint32(b)+128))
		k = aw
		goto o
	}
a:
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto C
	}
	B = 2147483647
D:
	if base.F64_ne(c, c) != 0 {
		goto E
	}
	C = B
F:
	j = C
	goto b
q:
	W = float64(0)
	X = base.F64_add(r, base.F64_convert_i32_u(i))
	if base.F64_lt(X, W) != 0 {
		goto G
	}
	d = X
H:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	j = base.I32_trunc_sat_f64_s(d)
	goto b
r:
	c = V
	goto s
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto I
	}
	z = 2147483647
J:
	if base.F64_ne(d, d) != 0 {
		goto K
	}
	A = z
L:
	j = A
	goto b
G:
	d = W
	goto H
I:
	z = -2147483648
	goto J
K:
	A = 0
	goto L
C:
	B = -2147483648
	goto D
E:
	C = 0
	goto F
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai != 1 {
		goto M
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = ax
N:
	x = float64(0)
	if base.F64_gt(l, x)|base.F64_lt(l, x) != 1 {
		u = x
		goto i
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		t = l
		goto O
	}
	Y = float64(0)
	Z = base.F64_trunc(l)
	if base.F64_eq(Z, Y) != 0 {
		u = Y
		goto i
	}
	t = Z
O:
	if base.F64_lt(t, float64(0)) != 0 {
		goto P
	}
	u = t
i:
	aa = base.F64_convert_i32_u(i)
	if base.F64_gt(u, aa) != 0 {
		goto Q
	}
	e = u
R:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto j
	}
	n = base.I32_trunc_sat_f64_s(e)
c:
	g = base.F64_convert_i32_s(n)
	goto u
M:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	Fn740(m, b+128, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+128))
	l = ay
	goto N
j:
	if base.F64_lt(e, float64(0)) != 0 {
		goto S
	}
	F = 2147483647
T:
	if base.F64_ne(e, e) != 0 {
		goto U
	}
	G = F
V:
	n = G
	goto c
P:
	ab = float64(0)
	ac = base.F64_add(t, base.F64_convert_i32_u(i))
	if base.F64_lt(ac, ab) != 0 {
		goto W
	}
	f = ac
X:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto k
	}
	n = base.I32_trunc_sat_f64_s(f)
	goto c
Q:
	e = aa
	goto R
k:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Y
	}
	D = 2147483647
Z:
	if base.F64_ne(f, f) != 0 {
		goto aa
	}
	E = D
ab:
	n = E
	goto c
W:
	f = ab
	goto X
Y:
	D = -2147483648
	goto Z
aa:
	E = 0
	goto ab
S:
	F = -2147483648
	goto T
U:
	G = 0
	goto V
f:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ac
	}
	H = 2147483647
ad:
	if base.F64_ne(g, g) != 0 {
		goto ae
	}
	I = H
af:
	o = I
	goto v
ac:
	H = -2147483648
	goto ad
ae:
	I = 0
	goto af
g:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ag
	}
	J = 2147483647
ah:
	if base.F64_ne(h, h) != 0 {
		goto ai
	}
	K = J
aj:
	p = K
	goto y
w:
	h = base.F64_convert_i32_s(o - j)
	goto x
ag:
	J = -2147483648
	goto ah
ai:
	K = 0
	goto aj
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1921(m, b+256, b+96, b+80, b+64, b+48, b+32)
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
	aJ = Fn1127(m, b+16, b, c+1)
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
	Fn1983(m, 42, 38304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1983(m, 42, 38360)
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
	Fn647(m, b+240, b+160, b+144)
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
	Fn647(m, b+224, b+128, b+112)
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
func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, Z, aW, aX, aY, c, aZ, B, d, aa, ab, ac, a0, e, n int32
	var a1, a2, a3, C, a4, ad, D, p, a5, a6, ae, a7, a8, a9, ba, af int32
	var ag, E, q, bb, bc, bd, ah, be, f, o, bf, bg, bh, F, bi, ai int32
	var G, r, bj, bk, aj, bl, bm, bn, bo, g, ak, al, H, I, s, t int32
	var u, bp, am, bq, an, br, bs, J, K, ao, L, N, ap, bt, aq, O int32
	var ar, bu, bv, bw, bx, by, bz int32
	var v, bA, bB, bC, bD, bE, bF, bG, bH, bI, as, P, bJ, bK, at, au int64
	var Q, av, R, aw, ax, w, ay, az, aA, bL, bM, bN, aB, S, bO, bP int64
	var aC, aD, T, aE, U, aF, aG, x, aH, aI, aJ, bQ, bR, bS, bT, bU int64
	var aK, bV, bW, bX, aL, bY int64
	var bZ, b0, aM, aN, V, b1, b2, h, W, aO, aP, i, b3, b4, j, X float64
	var aQ, aR, k, l, aS, y, aT, z, A, Y, aU float64
	_, _, _, _, _, _ = a2, a7, ba, bg, bl, bo
	aV = m.G0
	b = aV - 144
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch Z {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto o
	default:
	}
	if Z != 67 {
		goto b
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bZ
	O = aW
f:
	ar = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(V))))
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(ar)
p:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bv != 1 {
		goto q
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = b1
r:
	W = float64(0)
	if base.F64_gt(h, W)|base.F64_lt(h, W) != 1 {
		i = W
		goto c
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	i = h
c:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx != 1 {
		goto t
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = b3
u:
	X = float64(0)
	if base.F64_gt(j, X)|base.F64_lt(j, X) != 1 {
		k = X
		goto d
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	k = j
d:
	l = base.F64_convert_i32_s(ar)
	if base.F64_lt(i, float64(0)) == 0 {
		y = i
		goto g
	}
	aS = base.F64_add(i, l)
	if base.F64_lt(aS, float64(0)) == 0 {
		y = aS
		goto g
	}
	y = float64(0)
g:
	if base.F64_lt(k, float64(0)) == 0 {
		z = k
		goto h
	}
	aT = base.F64_add(k, l)
	if base.F64_lt(aT, float64(0)) == 0 {
		z = aT
		goto h
	}
	z = float64(0)
h:
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	if base.F64_gt(y, l) != 0 {
		goto w
	}
	A = y
x:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
	if base.F64_gt(z, l) != 0 {
		goto y
	}
	Y = z
z:
	if base.F64_gt(A, Y) != 0 {
		goto A
	}
	aU = Y
B:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	bY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1187(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
C:
	Fn1983(m, 42, 34008)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA&4294967167 != 67 {
		goto D
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
E:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bG
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 195 {
		V = aM
		O = c
		goto f
	}
	B = base.I32_trunc_sat_f64_u(aM)
	d = *(*int32)(unsafe.Add(a, uint32(c+B)))
	aa = d << 1
	ab = aa + 6
	if uint32(ab) < 8193 {
		goto F
	}
	ac = 67
	a0 = m.G0
	e = a0 - 32
	m.G0 = e
	n = ab
i:
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a1 != 0 {
		goto G
	}
	Fn1987(m)
	a = m.M
	goto i
o:
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto C
	}
	goto b
n:
	Fn1983(m, 42, 34008)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	Fn566(m, b+128, b+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto E
e:
	*(*int32)(unsafe.Add(a, uint32(c+g))) = d
	if d == 0 {
		goto j
	}
	ak = d & 3
	if uint32(d) < 4 {
		K = 0
		goto H
	}
	al = 0
	H = g
	I = B
I:
	s = c + H
	t = 4
	u = c + I
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(u+t))))
	*(*uint16)(unsafe.Add(a, uint32(s+t))) = uint16(bp)
	am = 6
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	*(*uint16)(unsafe.Add(a, uint32(s+am))) = uint16(bq)
	an = 8
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u+am))))
	*(*uint16)(unsafe.Add(a, uint32(s+an))) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	*(*uint16)(unsafe.Add(a, uint32(s+10))) = uint16(bs)
	J = al + t
	if d&-4 != J {
		al = J
		H = H + an
		I = I + t
		goto I
	}
	if ak == 0 {
		goto j
	}
	K = J
H:
	ao = 4
	L = K + B + c + ao
	N = g + K<<1 + c + ao
	ap = ak
J:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bt)
	aq = ap + -1
	if aq != 0 {
		L = L + 1
		N = N + 2
		ap = aq
		goto J
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	aN = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aN
	V = aN
	O = c
	goto f
F:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+13)>>3))+uint32(_consts[86]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[4]))))
	E = af * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	if uint32(bb) <= uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5]))) = q + ag
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	bd = 67
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(q)>>4)))) = uint8(bd)
	g = q
	goto e
L:
	g = ae
	goto e
M:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	bL = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bL) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[89]))
	ba = Fn1957(m, a9, 33561946, e)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = e + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5]))) = p + ad
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(p)>>4)))) = uint8(ac)
	ae = p
	goto k
G:
	a2 = 0
	bH = *(*int64)(unsafe.Add(a, _consts[90]))
	bI = *(*int64)(unsafe.Add(a, _consts[91]))
	as = bH + bI
	P = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bJ = *(*int64)(unsafe.Add(a, _consts[93]))
	if bJ < 51 {
		R = P
		goto O
	}
	bK = *(*int64)(unsafe.Add(a, _consts[94]))
	at = bK << 1
	au = 134217728
	if at < au {
		goto P
	}
	Q = au
Q:
	if P < Q {
		goto R
	}
	av = P
S:
	R = av
O:
	aw = 134217728
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ax) < uint64(aw) {
		goto T
	}
	w = 0
U:
	ay = 1048576
	if uint64(ay) < uint64(w) {
		goto V
	}
	az = ay
W:
	if uint64(w) < uint64(R) {
		goto X
	}
	aA = R
Y:
	if as < aA {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, as)
	a = m.M
Z:
	if uint32(n) < 8193 {
		goto aa
	}
	a3 = Fn2007(m, n, ac)
	a = m.M
	ae = a3
	goto k
P:
	Q = at
	goto Q
R:
	av = Q
	goto S
T:
	w = int64(uint64(aw-ax) >> 2)
	goto U
V:
	az = w
	goto W
X:
	aA = az
	goto Y
aa:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[86]))))
	a4 = Fn2005(m, C)
	a = m.M
	if a4 == 0 {
		goto M
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[4]))))
	D = C * 12
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	if uint32(a5) <= uint32(p) {
		n = ad
		goto i
	}
	goto N
K:
	ah = 67
	be = m.G0
	f = be - 32
	m.G0 = f
	o = ag
l:
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	if bf != 0 {
		goto ab
	}
	Fn1987(m)
	a = m.M
	goto l
ac:
	g = aj
	goto e
ad:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	bQ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bQ) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[89]))
	bo = Fn1957(m, bn, 33561946, f)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = f + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5]))) = r + ai
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(r)>>4)))) = uint8(ah)
	aj = r
	goto m
ab:
	bg = 0
	bM = *(*int64)(unsafe.Add(a, _consts[90]))
	bN = *(*int64)(unsafe.Add(a, _consts[91]))
	aB = bM + bN
	S = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bO = *(*int64)(unsafe.Add(a, _consts[93]))
	if bO < 51 {
		U = S
		goto af
	}
	bP = *(*int64)(unsafe.Add(a, _consts[94]))
	aC = bP << 1
	aD = 134217728
	if aC < aD {
		goto ag
	}
	T = aD
ah:
	if S < T {
		goto ai
	}
	aE = S
aj:
	U = aE
af:
	aF = 134217728
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(aG) < uint64(aF) {
		goto ak
	}
	x = 0
al:
	aH = 1048576
	if uint64(aH) < uint64(x) {
		goto am
	}
	aI = aH
an:
	if uint64(x) < uint64(U) {
		goto ao
	}
	aJ = U
ap:
	if aB < aJ {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, aB)
	a = m.M
aq:
	if uint32(o) < 8193 {
		goto ar
	}
	bh = Fn2007(m, o, ah)
	a = m.M
	aj = bh
	goto m
ag:
	T = aC
	goto ah
ai:
	aE = T
	goto aj
ak:
	x = int64(uint64(aF-aG) >> 2)
	goto al
am:
	aI = x
	goto an
ao:
	aJ = aI
	goto ap
ar:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[86]))))
	bi = Fn2005(m, F)
	a = m.M
	if bi == 0 {
		goto ad
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[4]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	if uint32(bj) <= uint32(r) {
		o = ai
		goto l
	}
	goto ae
q:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	Fn740(m, b+128, b+64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = b2
	goto r
s:
	aO = float64(0)
	aP = base.F64_trunc(h)
	if base.F64_eq(aP, aO) != 0 {
		i = aO
		goto c
	}
	i = aP
	goto c
t:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn740(m, b+128, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	j = b4
	goto u
v:
	aQ = float64(0)
	aR = base.F64_trunc(j)
	if base.F64_eq(aR, aQ) != 0 {
		k = aQ
		goto d
	}
	k = aR
	goto d
w:
	A = l
	goto x
y:
	Y = l
	goto z
A:
	aU = A
	goto B
}
func Fn1227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bI, b, ax, bJ, bK, bL, f, bM, N, h, ay, az, aA, bN, i, r int32
	var bO, bP, bQ, O, bR, aB, P, v, bS, bT, aC, bU, bV, bW, bX, aD int32
	var aE, Q, w, bY, bZ, b0, aF, b1, j, s, b2, b3, b4, R, b5, aG int32
	var S, x, b6, b7, aH, b8, b9, ca, cb, k, aI, aJ, T, U, y, z int32
	var A, cc, aK, cd, aL, ce, cf, V, W, aM, X, Y, aN, cg, aO, l int32
	var B, aP, c, aQ, Z, aa, g, d, aR, ch, ab, ac, e, aS, n, o int32
	var C, ad, ae, D, aT, aU, ci, p, t, cj, ck, cl, af, cm, aV, ag int32
	var E, cn, co, aW, cp, cq, cr, cs, aX, aY, ah, F, ct, cu, cv, aZ int32
	var cw, q, u, cx, cy, cz, ai, cA, a0, aj, G, cB, cC, a1, cD, cE int32
	var cF, cG, H, a2, a3, a4, a5, a6 int32
	var cH, cI, a7, ak float64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, a8, al, cS, cT, a9, ba, am int64
	var bb, an, bc, bd, I, be, bf, bg, cU, cV, cW, bh, ao, cX, cY, bi int64
	var bj, ap, bk, aq, bl, bm, J, bn, bo, bp, cZ, c0, c1, bq, ar, c2 int64
	var c3, br, bs, as, bt, at, bu, bv, K, bw, bx, by, c4, c5, c6, bz int64
	var au, c7, c8, bA, bB, av, bC, aw, bD, bE, L, bF, bG, bH, c9 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bP, bU, bX, b3, b8, cb, ck, cp, cs, cy, cD, cG
	bI = m.G0
	b = bI - 32
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ax {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto u
	default:
	}
	if ax != 67 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = bJ
	ak = cH
h:
	B = base.I32_trunc_sat_f64_u(ak)
	aP = l + B
	c = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1 <= c {
		goto v
	}
	n = 0
	o = c
d:
	if n != 0 {
		C = n
		ad = o
		goto i
	}
	if o == c {
		a6 = B
		goto j
	}
	C = n
	ad = o
i:
	ae = ad - C
	D = ae << 1
	aT = D + 6
	if uint32(aT) < 8193 {
		goto w
	}
	aU = 67
	ci = m.G0
	p = ci - 32
	m.G0 = p
	t = aT
k:
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	if cj != 0 {
		goto x
	}
	Fn1987(m)
	a = m.M
	goto k
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a6)
	m.G0 = b + 32
	return
y:
	if g < c {
		goto z
	}
	n = g
	o = c
	goto d
A:
	Fn1983(m, 42, 34072)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cJ&4294967167 != 67 {
		goto B
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
C:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cP
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bM != 195 {
		l = f
		ak = a7
		goto h
	}
	N = base.I32_trunc_sat_f64_u(a7)
	h = *(*int32)(unsafe.Add(a, uint32(f+N)))
	ay = h << 1
	az = ay + 6
	if uint32(az) < 8193 {
		goto D
	}
	aA = 67
	bN = m.G0
	i = bN - 32
	m.G0 = i
	r = az
l:
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	if bO != 0 {
		goto E
	}
	Fn1987(m)
	a = m.M
	goto l
u:
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cI) == 0 {
		goto A
	}
	goto c
t:
	Fn1983(m, 42, 34072)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
B:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	Fn566(m, b+16, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto e
	}
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(f+k))) = h
	if h == 0 {
		goto m
	}
	aI = h & 3
	if uint32(h) < 4 {
		W = 0
		goto F
	}
	aJ = 0
	T = k
	U = N
G:
	y = f + T
	z = 4
	A = f + U
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(cc)
	aK = 6
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	*(*uint16)(unsafe.Add(a, uint32(y+aK))) = uint16(cd)
	aL = 8
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(A+aK))))
	*(*uint16)(unsafe.Add(a, uint32(y+aL))) = uint16(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(A+7))))
	*(*uint16)(unsafe.Add(a, uint32(y+10))) = uint16(cf)
	V = aJ + z
	if h&-4 != V {
		aJ = V
		T = T + aL
		U = U + z
		goto G
	}
	if aI == 0 {
		goto m
	}
	W = V
F:
	aM = 4
	X = W + N + f + aM
	Y = k + W<<1 + f + aM
	aN = aI
H:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(cg)
	aO = aN + -1
	if aO != 0 {
		X = X + 1
		Y = Y + 2
		aN = aO
		goto H
	}
m:
	l = f
	ak = base.F64_convert_i32_u(k)
	goto h
D:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+13)>>3))+uint32(_consts[86]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[4]))))
	Q = aD * 12
	w = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	if uint32(bY) <= uint32(w) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5]))) = w + aE
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	b0 = 67
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(w)>>4)))) = uint8(b0)
	k = w
	goto f
J:
	k = aC
	goto f
K:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bV
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	cU = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cU) >> 20)
	bW = *(*int32)(unsafe.Add(a, _consts[89]))
	bX = Fn1957(m, bW, 33561946, i)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))) = v + aB
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(v)>>4)))) = uint8(aA)
	aC = v
	goto n
E:
	bP = 0
	cQ = *(*int64)(unsafe.Add(a, _consts[90]))
	cR = *(*int64)(unsafe.Add(a, _consts[91]))
	a8 = cQ + cR
	al = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	cS = *(*int64)(unsafe.Add(a, _consts[93]))
	if cS < 51 {
		an = al
		goto M
	}
	cT = *(*int64)(unsafe.Add(a, _consts[94]))
	a9 = cT << 1
	ba = 134217728
	if a9 < ba {
		goto N
	}
	am = ba
O:
	if al < am {
		goto P
	}
	bb = al
Q:
	an = bb
M:
	bc = 134217728
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(bd) < uint64(bc) {
		goto R
	}
	I = 0
S:
	be = 1048576
	if uint64(be) < uint64(I) {
		goto T
	}
	bf = be
U:
	if uint64(I) < uint64(an) {
		goto V
	}
	bg = an
W:
	if a8 < bg {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, a8)
	a = m.M
X:
	if uint32(r) < 8193 {
		goto Y
	}
	bQ = Fn2007(m, r, aA)
	a = m.M
	aC = bQ
	goto n
N:
	am = a9
	goto O
P:
	bb = am
	goto Q
R:
	I = int64(uint64(bc-bd) >> 2)
	goto S
T:
	bf = I
	goto U
V:
	bg = bf
	goto W
Y:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[86]))))
	bR = Fn2005(m, O)
	a = m.M
	if bR == 0 {
		goto K
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[4]))))
	P = O * 12
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	bS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	if uint32(bS) <= uint32(v) {
		r = aB
		goto l
	}
	goto L
I:
	aF = 67
	b1 = m.G0
	j = b1 - 32
	m.G0 = j
	s = aE
o:
	b2 = *(*int32)(unsafe.Add(a, _consts[8]))
	if b2 != 0 {
		goto Z
	}
	Fn1987(m)
	a = m.M
	goto o
aa:
	k = aH
	goto f
ab:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b9
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	cZ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cZ) >> 20)
	ca = *(*int32)(unsafe.Add(a, _consts[89]))
	cb = Fn1957(m, ca, 33561946, j)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = j + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5]))) = x + aG
	b7 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(x)>>4)))) = uint8(aF)
	aH = x
	goto p
Z:
	b3 = 0
	cV = *(*int64)(unsafe.Add(a, _consts[90]))
	cW = *(*int64)(unsafe.Add(a, _consts[91]))
	bh = cV + cW
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	cX = *(*int64)(unsafe.Add(a, _consts[93]))
	if cX < 51 {
		aq = ao
		goto ad
	}
	cY = *(*int64)(unsafe.Add(a, _consts[94]))
	bi = cY << 1
	bj = 134217728
	if bi < bj {
		goto ae
	}
	ap = bj
af:
	if ao < ap {
		goto ag
	}
	bk = ao
ah:
	aq = bk
ad:
	bl = 134217728
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(bm) < uint64(bl) {
		goto ai
	}
	J = 0
aj:
	bn = 1048576
	if uint64(bn) < uint64(J) {
		goto ak
	}
	bo = bn
al:
	if uint64(J) < uint64(aq) {
		goto am
	}
	bp = aq
an:
	if bh < bp {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, bh)
	a = m.M
ao:
	if uint32(s) < 8193 {
		goto ap
	}
	b4 = Fn2007(m, s, aF)
	a = m.M
	aH = b4
	goto p
ae:
	ap = bi
	goto af
ag:
	bk = ap
	goto ah
ai:
	J = int64(uint64(bl-bm) >> 2)
	goto aj
ak:
	bo = J
	goto al
am:
	bp = bo
	goto an
ap:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[86]))))
	b5 = Fn2005(m, R)
	a = m.M
	if b5 == 0 {
		goto ab
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[4]))))
	S = R * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	if uint32(b6) <= uint32(x) {
		s = aG
		goto o
	}
	goto ac
v:
	aQ = 2147483647
	if uint32(B) < uint32(aQ) {
		goto aq
	}
	Z = aQ
ar:
	aa = Z + l + 4
	g = 0
as:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if d == 65279 {
		goto a
	}
	if d == 12288 {
		goto a
	}
	if d == 8287 {
		goto a
	}
	if d == 8239 {
		goto a
	}
	if d&65534 == 8232 {
		goto a
	}
	if uint32((d+-8192)&65535) < 11 {
		goto a
	}
	if d == 5760 {
		goto a
	}
	if uint32((d+-9)&65535) < 5 {
		goto a
	}
	if d&65407 != 32 {
		goto y
	}
a:
	aR = g + 1
	if c != aR {
		aa = aa + 2
		g = aR
		goto as
	}
	C = c
	ad = c
	goto i
aq:
	Z = B
	goto ar
z:
	ab = Z + c<<1 + l + 2
	ac = c
at:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if e == 65279 {
		goto b
	}
	if e == 12288 {
		goto b
	}
	if e == 8287 {
		goto b
	}
	if e == 8239 {
		goto b
	}
	if e&65534 == 8232 {
		goto b
	}
	if uint32((e+-8192)&65535) < 11 {
		goto b
	}
	if e == 5760 {
		goto b
	}
	if uint32((e+-9)&65535) < 5 {
		goto b
	}
	if e&65407 != 32 {
		n = g
		o = ac
		goto d
	}
b:
	aS = ac + -1
	if g < aS {
		ab = ab + -2
		ac = aS
		goto at
	}
	n = g
	o = g
	goto d
g:
	a2 = l + H
	if D == 0 {
		goto au
	}
	a3 = 4
	base.MemoryCopy(m, a2+a3, aP+C<<1+a3, D)
au:
	a4 = 0
	if a4 < ae {
		goto av
	}
	a5 = a4
aw:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a5
	a6 = H
	goto j
w:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+13)>>3))+uint32(_consts[86]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[4]))))
	ah = aX * 12
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	if uint32(ct) <= uint32(F) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5]))) = F + aY
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	cv = 67
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(F)>>4)))) = uint8(cv)
	H = F
	goto g
ay:
	H = aW
	goto g
az:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = cq
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	c4 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(c4) >> 20)
	cr = *(*int32)(unsafe.Add(a, _consts[89]))
	cs = Fn1957(m, cr, 33561946, p)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = p + 32
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5]))) = E + aV
	co = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(E)>>4)))) = uint8(aU)
	aW = E
	goto q
x:
	ck = 0
	c0 = *(*int64)(unsafe.Add(a, _consts[90]))
	c1 = *(*int64)(unsafe.Add(a, _consts[91]))
	bq = c0 + c1
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	c2 = *(*int64)(unsafe.Add(a, _consts[93]))
	if c2 < 51 {
		at = ar
		goto aB
	}
	c3 = *(*int64)(unsafe.Add(a, _consts[94]))
	br = c3 << 1
	bs = 134217728
	if br < bs {
		goto aC
	}
	as = bs
aD:
	if ar < as {
		goto aE
	}
	bt = ar
aF:
	at = bt
aB:
	bu = 134217728
	bv = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(bv) < uint64(bu) {
		goto aG
	}
	K = 0
aH:
	bw = 1048576
	if uint64(bw) < uint64(K) {
		goto aI
	}
	bx = bw
aJ:
	if uint64(K) < uint64(at) {
		goto aK
	}
	by = at
aL:
	if bq < by {
		goto aM
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, bq)
	a = m.M
aM:
	if uint32(t) < 8193 {
		goto aN
	}
	cl = Fn2007(m, t, aU)
	a = m.M
	aW = cl
	goto q
aC:
	as = br
	goto aD
aE:
	bt = as
	goto aF
aG:
	K = int64(uint64(bu-bv) >> 2)
	goto aH
aI:
	bx = K
	goto aJ
aK:
	by = bx
	goto aL
aN:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[86]))))
	cm = Fn2005(m, af)
	a = m.M
	if cm == 0 {
		goto az
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[4]))))
	ag = af * 12
	E = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	if uint32(cn) <= uint32(E) {
		t = aV
		goto k
	}
	goto aA
ax:
	aZ = 67
	cw = m.G0
	q = cw - 32
	m.G0 = q
	u = aY
r:
	cx = *(*int32)(unsafe.Add(a, _consts[8]))
	if cx != 0 {
		goto aO
	}
	Fn1987(m)
	a = m.M
	goto r
aP:
	H = a1
	goto g
aQ:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = cE
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	c9 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(c9) >> 20)
	cF = *(*int32)(unsafe.Add(a, _consts[89]))
	cG = Fn1957(m, cF, 33561946, q)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = q + 32
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5]))) = G + a0
	cC = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(G)>>4)))) = uint8(aZ)
	a1 = G
	goto s
aO:
	cy = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[90]))
	c6 = *(*int64)(unsafe.Add(a, _consts[91]))
	bz = c5 + c6
	au = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	c7 = *(*int64)(unsafe.Add(a, _consts[93]))
	if c7 < 51 {
		aw = au
		goto aS
	}
	c8 = *(*int64)(unsafe.Add(a, _consts[94]))
	bA = c8 << 1
	bB = 134217728
	if bA < bB {
		goto aT
	}
	av = bB
aU:
	if au < av {
		goto aV
	}
	bC = au
aW:
	aw = bC
aS:
	bD = 134217728
	bE = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(bE) < uint64(bD) {
		goto aX
	}
	L = 0
aY:
	bF = 1048576
	if uint64(bF) < uint64(L) {
		goto aZ
	}
	bG = bF
a0:
	if uint64(L) < uint64(aw) {
		goto a1
	}
	bH = aw
a2:
	if bz < bH {
		goto a3
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, bz)
	a = m.M
a3:
	if uint32(u) < 8193 {
		goto a4
	}
	cz = Fn2007(m, u, aZ)
	a = m.M
	a1 = cz
	goto s
aT:
	av = bA
	goto aU
aV:
	bC = av
	goto aW
aX:
	L = int64(uint64(bD-bE) >> 2)
	goto aY
aZ:
	bG = L
	goto a0
a1:
	bH = bG
	goto a2
a4:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[86]))))
	cA = Fn2005(m, ai)
	a = m.M
	if cA == 0 {
		goto aQ
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[4]))))
	aj = ai * 12
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[5])))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	if uint32(cB) <= uint32(G) {
		u = a0
		goto r
	}
	goto aR
av:
	a5 = ae
	goto aw
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, s, t, u, g, h int32
	var v, w, x, d, y, z, A int32
	var e, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, ao, ap, c, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD int64
	var aE float64
	_ = z
	i = m.G0
	b = i - 2560
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+480)) < 131073 {
		goto c
	}
	Fn465(m, b+480)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch f + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	case 5:
		goto g
	case 14:
		goto h
	default:
	}
	switch f + -13 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if f == 195 {
		goto k
	}
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	Fn2092(m, b+464, b+144, 46720, 1272168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if s == 6 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn1297(m, b+448, b+128, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
b:
	m.G0 = b + 2560
	return
a:
	return
k:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	Fn1144(m, l0, b+384, b+368, b+352)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	Fn733(m, l0, b+432, b+416, b+400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	Fn580(m, l0, b+336, b+320, b+304)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	Fn1226(m, l0, b+288, b+272, b+256)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
j:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	Fn1222(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
i:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn691(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
m:
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	z = Fn1957(m, y, 33561788, d)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+464))
	g = base.I32_trunc_sat_f64_u(aE)
	h = *(*int32)(unsafe.Add(a, uint32(u+g)))
	if 1422 <= uint32(h) {
		goto m
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	v = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[138])))
	m.T0[v].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+448, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, l, s, t, u, v, w, x, y, z, A, n, o int32
	var B, C, D, d, E, F, G int32
	var e, f, H, I, J, K, g, L, N, O, P, h, Q, R, S, T int64
	var i, U, V, W, X, j, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, c, ak, al, am, an, ao, ap, k, aq, ar, as, at int64
	var au float64
	_ = F
	p = m.G0
	b = p - 2656
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+560)) < 131073 {
		goto c
	}
	Fn465(m, b+560)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch l + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	case 5:
		goto g
	case 14:
		goto h
	default:
	}
	switch l + -13 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if l == 195 {
		goto k
	}
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn2092(m, b+544, b+128, 46720, 1273032)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if y == 6 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn1290(m, b+432, b+112, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
b:
	m.G0 = b + 2656
	return
a:
	return
k:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	Fn1144(m, l0, b+368, b+352, b+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	Fn733(m, l0, b+416, b+400, b+384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	Fn580(m, l0, b+320, b+304, b+288)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn1226(m, l0, b+272, b+256, b+240)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
j:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1222(m, l0, b+224, b+208, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn691(m, l0, b+176, b+160, b+144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
m:
	D = m.G0
	d = D - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	F = Fn1957(m, E, 33561788, d)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(b)+544))
	n = base.I32_trunc_sat_f64_u(au)
	o = *(*int32)(unsafe.Add(a, uint32(A+n)))
	if 1422 <= uint32(o) {
		goto m
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	B = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[138])))
	m.T0[B].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+432, base.I64_extend_i32_u(n)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1982(m *base.Module) {
	a := m.M
	var p, ab, b, B, C, D, E, F, ac, ad, G, f, s, H, q, h int32
	var ae, af, r, t, ag, ah, ai, I, e, aj, u, ak, al, am, J, an int32
	var K, ao, ap, v, k, aq, ar, l, L, N, O, P, as, Q, R, w int32
	var S, T, at, x, au, av, aw, ax, ay, az, aA, aB int32
	var U, V, W, d, i, aC, aD, g, X, aE, aF, aG, aH, aI, aJ, aK int64
	var n, y int64
	var Y, Z, aa, c, z, aL, aM, j, aN, aO, aP, o, A float64
	_, _, _, _, _ = ae, aj, an, ay, aB
	p = 0
	ab = m.G0
	b = ab - 128
	m.G0 = b
	B = -1
	U = 0
	Y = float64(0)
	C = p
	D = p
	E = p
	F = p
i:
	if B == 1 {
		goto j
	}
	ac = 0
	V = *(*int64)(unsafe.Add(a, _consts[63]))
	Z = *(*float64)(unsafe.Add(a, _consts[62]))
	ad = *(*int32)(unsafe.Add(a, _consts[139]))
	if ad == ac {
		y = V
		A = Z
		goto b
	}
	G = 0
	W = V
	aa = Z
	f = b + 56
k:
	s = G
	d = W
	c = aa
	H = D
	q = E
	h = F
e:
	switch s {
	case 0:
		goto l
	default:
	}
	if H != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	aG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn841(m, b+32, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto n
	}
	n = d
	o = c
c:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = q
	aA = *(*int32)(unsafe.Add(a, _consts[139]))
	if aA == az {
		y = n
		A = o
		goto b
	}
	s = 0
	d = n
	c = o
	goto e
b:
	aB = 0
	*(*int64)(unsafe.Add(a, _consts[63])) = y
	*(*float64)(unsafe.Add(a, _consts[62])) = A
	m.G0 = b + 128
	return
j:
	G = 1
	W = U
	aa = Y
	f = C
	goto k
m:
	if d != 38 {
		n = d
		o = c
		goto c
	}
	if base.I32_trunc_sat_f64_u(c) != 0 {
		n = 38
		o = c
		goto c
	}
	ay = 0
	aK = *(*int64)(unsafe.Add(a, _consts[63]))
	aP = *(*float64)(unsafe.Add(a, _consts[62]))
	n = aK
	o = aP
	goto c
n:
	as = int32(m.ExcTag)
	aI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if as == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = L + e*164
	P = b + 28
	if P == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	s = 1
	H = 0
	q = e
	h = N
	goto e
s:
	v = K
t:
	if v != 0 {
		goto u
	}
	k = 8
v:
	if k <= e {
		v = k
		goto t
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	ar = *(*int32)(unsafe.Add(a, _consts[58]))
	l = Fn461(m, ar, k*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = l
	if l == aq {
		goto q
	}
	L = l
	N = l
	goto f
l:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[140]))
	z = float64(0)
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*float64)(unsafe.Add(a, _consts[141]))
	t = r + base.I32_trunc_sat_f64_u(aL)
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ag) < 6 {
		j = z
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ah) < 6 {
		j = z
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(r+ai)+40))
	if i == 0 {
		j = z
		goto a
	}
	if 18444492273895866367 < uint64(i) {
		goto w
	}
	j = base.F64_reinterpret_i64(i)
a:
	e = *(*int32)(unsafe.Add(a, _consts[56]))
	if af+base.I32_trunc_sat_f64_s(j) < e {
		y = d
		A = c
		goto b
	}
	aj = 0
	aC = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aN = *(*float64)(unsafe.Add(a, uint32(b)+64))
	u = r + base.I32_trunc_sat_f64_u(aN)
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ak) < 5 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(al) <= 4 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(r+am)+32))
	if g != 0 {
		goto x
	}
g:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
d:
	an = 0
	aE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[139])) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[141])) = aF
	*(*int32)(unsafe.Add(a, _consts[56])) = e + 1
	K = *(*int32)(unsafe.Add(a, _consts[57]))
	if K <= e {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, _consts[58]))
	L = ao
	N = h
	goto f
w:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
		I = b + 80
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		aM = *(*float64)(unsafe.Add(a, uint32(b)+80))
		j = aM
		goto a
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto a
x:
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(f))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
		J = b + 48
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
u:
	k = v << 1
	goto v
r:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Q = int32(aI)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 28
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if T == 0 {
		goto h
	}
	if S == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at == S {
		goto y
	}
	x = 0
z:
	if x != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+124))
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
		aO = *(*float64)(unsafe.Add(a, uint32(b)+104))
		av = *(*int32)(unsafe.Add(a, uint32(b)+100))
		aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
		B = x
		U = aJ
		Y = aO
		C = au
		D = R
		E = av
		F = aw
		goto i
	}
	Fn23(m, w, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	x = T
	goto z
}
func Fn2022(m *base.Module, l0 int32) {
	a := m.M
	var d, J, at, au, c, b, aS, av, aT, K, aU, aV, aW, aX, aY, L int32
	var aw, ax, N, aZ, O, ay, az, e, s, P, a0, Q, a1, a2, R, S int32
	var h, a3, a4, a5, T, a6, t, aA, a7, U, V, i, a8, a9, ba, W int32
	var aB, bb, aC, aD, aE, bc, j, aF, bd, be, bf, bg, bh, X, aG, aH int32
	var u, bi, bj, Y, v, bk, bl, bm, Z, bn, bo, aI, bp, bq, br, bs int32
	var bt, bu, bv, k, l, aJ, aa, aK, f, w, ab, bw, ac, bx, by, ad int32
	var ae, n, bz, bA, bB, af, bC, x, aL, bD, ag, ah, o, bE, bF, bG int32
	var ai, aM, aj, ak, aN, aO, g, y, al, bH, am, bI, bJ, an, ao, p int32
	var bK, bL, bM, ap, bN, z, aP, bO, aq, ar, q, bP, bQ, bR, as, aQ int32
	var bS, bT, A, bU, r, bV, bW, aR, B, C int64
	var D, bX, E, bY, F, bZ, G, b0, H, b1, I, b2 float64
	_, _, _, _, _, _, _ = a2, a7, br, by, bD, bJ, bO
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	J = d + l0
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(at) < uint32(au) {
		goto q
	}
	c = au
r:
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if b != l0+16 {
		goto s
	}
	if l0 < 1 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	av = int32(uint32(l0) >> 5)
	bS = *(*int64)(unsafe.Add(a, uint32(aS+av&67108608+av&224)))
	if int64(uint64(bS)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, _consts[144]))
	K = int32(uint32(l0) >> 13)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+K))))
	switch aU + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
a:
	return
q:
	c = at
	goto r
s:
	if b < 1 {
		goto a
	}
	bb = 0
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = int32(uint32(b) >> 5)
	bU = *(*int64)(unsafe.Add(a, uint32(aC+aD&67108608+aD&224)))
	aE = int32(uint32(b) >> 4)
	r = int64(1) << (uint(base.I64_extend_i32_u(aE)) % 64)
	if bU&r == 0 {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, _consts[144]))
	j = int32(uint32(b) >> 13)
	aF = bc + j
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	switch bd + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		X = bb
	}
j:
	aG = 3
	aH = int32(uint32(X) >> (uint(aG) % 32))
	u = aC + int32(uint32(b)>>8)&8388604<<(uint(aG)%32)
	bV = *(*int64)(unsafe.Add(a, uint32(u)))
	if bV&r == 0 {
		goto f
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[74]))
	if bj == bi {
		goto z
	}
	bW = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if bW&r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
z:
	aR = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aR&r != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aR | r
f:
	if uint32(c) < uint32(aH) {
		goto A
	}
	Y = aH
B:
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	if v != 0 {
		goto C
	}
	k = d
	l = 0
e:
	if Y == 0 {
		goto a
	}
	aJ = Y
	aa = k + b
D:
	B = *(*int64)(unsafe.Add(a, uint32(aa)))
	if uint64(B) < 18444492273895866368 {
		goto b
	}
	aK = base.I32_wrap_i64(int64(uint64(B) >> 43))
	f = aK & 255
	if uint32(f) < 3 {
		goto b
	}
	w = base.I32_wrap_i64(B)
	if f != 4 {
		goto E
	}
	if B&4398046511104 == 0 {
		goto b
	}
	F = base.F64_add(base.F64_convert_i32_u(w), float64(2.251799813685248e+15))
	ab = 4
	bw = *(*int32)(unsafe.Add(a, _consts[142]))
	if bw != 0 {
		goto F
	}
	Fn1998(m, F, ab)
	a = m.M
b:
	aM = aJ + -1
	if aM != 0 {
		aJ = aM
		aa = aa + 8
		goto D
	}
	goto a
k:
	if N == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	O = d + b
	ay = N
G:
	A = *(*int64)(unsafe.Add(a, uint32(O)))
	if uint64(A) < 18444492273895866368 {
		goto c
	}
	az = base.I32_wrap_i64(int64(uint64(A) >> 43))
	e = az & 255
	if uint32(e) < 3 {
		goto c
	}
	s = base.I32_wrap_i64(A)
	if e != 4 {
		goto H
	}
	if A&4398046511104 == 0 {
		goto c
	}
	D = base.F64_add(base.F64_convert_i32_u(s), float64(2.251799813685248e+15))
	P = 4
	a0 = *(*int32)(unsafe.Add(a, _consts[142]))
	if a0 != 0 {
		goto I
	}
	Fn1998(m, D, P)
	a = m.M
c:
	aB = ay + -1
	if aB != 0 {
		O = O + 8
		ay = aB
		goto G
	}
	goto a
t:
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[8])))
	if uint64(bT) < uint64(base.I64_extend_i32_u(c)<<3+base.I64_extend_i32_u(b)) {
		goto a
	}
	N = c
	goto k
l:
	if uint32(L) <= 15 {
		goto a
	}
	aw = int32(uint32(L+-16) >> 3)
	if uint32(c) < uint32(aw) {
		goto J
	}
	ax = aw
K:
	N = ax
	goto k
v:
	aX = *(*int32)(unsafe.Add(a, _consts[145]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+K*12)+8))
	L = aY << 13
	goto l
u:
	aV = *(*int32)(unsafe.Add(a, _consts[145]))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV+K*12))))
	L = aW
	goto l
J:
	ax = c
	goto K
H:
	if s == 0 {
		goto c
	}
	if uint32(aZ) <= uint32(s) {
		goto L
	}
	if az&127 == 67 {
		goto c
	}
L:
	E = base.F64_convert_i32_u(s)
	a6 = *(*int32)(unsafe.Add(a, _consts[142]))
	if a6 != 0 {
		goto M
	}
	Fn1998(m, E, e)
	a = m.M
m:
	goto c
I:
	Q = base.I32_trunc_sat_f64_s(D)
	if Q == 0 {
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	if Q < 1 {
		goto N
	}
	if !(uint32(Q) < uint32(a1)) {
	}
N:
	a2 = 0
	R = *(*int32)(unsafe.Add(a, _consts[83]))
	S = *(*int32)(unsafe.Add(a, _consts[82]))
	if S == 16 {
		h = R << 4
		a3 = 0
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = a3
		a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = P
		bX = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
		*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[84]))) = D
		*(*int32)(unsafe.Add(a, _consts[83])) = (R + 1) & 15
		Fn1998(m, bX, a4)
		a = m.M
		goto c
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = S + 1
	T = (R + S) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[143]))) = a5
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[85]))) = P
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[84]))) = D
	goto c
M:
	t = base.I32_trunc_sat_f64_s(E)
	if t != 0 {
		goto O
	}
	if e != 4 {
		goto g
	}
O:
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	if e&-129 != 67 {
		goto P
	}
	if uint32(t) < uint32(aA) {
		goto g
	}
P:
	if t < 1 {
		goto Q
	}
	if !(uint32(t) < uint32(aA)) {
	}
Q:
	a7 = 0
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	V = *(*int32)(unsafe.Add(a, _consts[82]))
	if V != 16 {
		goto R
	}
	i = U << 4
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143]))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))) = e
	bY = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[84]))) = E
	*(*int32)(unsafe.Add(a, _consts[83])) = (U + 1) & 15
	Fn1998(m, bY, a9)
	a = m.M
	goto m
g:
	goto m
R:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = V + 1
	W = (U + V) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[143]))) = ba
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[85]))) = e
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[84]))) = E
	goto g
w:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(aj) <= uint32(b) {
		goto a
	}
	if uint64(base.I64_extend_i32_u(aj)) < uint64(base.I64_extend_i32_u(c)<<3+base.I64_extend_i32_u(b)) {
		goto a
	}
	if c == 0 {
		goto a
	}
	ak = d + b
	aN = c
S:
	C = *(*int64)(unsafe.Add(a, uint32(ak)))
	if uint64(C) < 18444492273895866368 {
		goto d
	}
	aO = base.I32_wrap_i64(int64(uint64(C) >> 43))
	g = aO & 255
	if uint32(g) < 3 {
		goto d
	}
	y = base.I32_wrap_i64(C)
	if g != 4 {
		goto T
	}
	if C&4398046511104 == 0 {
		goto d
	}
	H = base.F64_add(base.F64_convert_i32_u(y), float64(2.251799813685248e+15))
	al = 4
	bH = *(*int32)(unsafe.Add(a, _consts[142]))
	if bH != 0 {
		goto U
	}
	Fn1998(m, H, al)
	a = m.M
d:
	aQ = aN + -1
	if aQ != 0 {
		ak = ak + 8
		aN = aQ
		goto S
	}
	goto a
y:
	bg = *(*int32)(unsafe.Add(a, _consts[145]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+j*12)+8))
	X = bh << 13
	goto j
x:
	be = *(*int32)(unsafe.Add(a, _consts[145]))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+j*12))))
	X = bf
	goto j
A:
	Y = c
	goto B
C:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	switch bk + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		k = d
		l = v
		goto e
	}
n:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	bt = 250
	*(*uint8)(unsafe.Add(a, uint32(bs+aE))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	k = bv
	l = bu
	goto e
W:
	if b&8191 != 0 {
		k = d
		l = v
		goto e
	}
	goto n
V:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[145]))
	Z = bm + j*12
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if bn&8 == bl {
		aI = j
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aI = bo
X:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bq = base.I32_rem_u_s(b-aI<<13, bp)
	if bq == 0 {
		goto n
	}
	k = d
	l = v
	goto e
E:
	if w == 0 {
		goto b
	}
	if uint32(l) <= uint32(w) {
		goto Y
	}
	if aK&127 == 67 {
		goto b
	}
Y:
	G = base.F64_convert_i32_u(w)
	bC = *(*int32)(unsafe.Add(a, _consts[142]))
	if bC != 0 {
		goto Z
	}
	Fn1998(m, G, f)
	a = m.M
o:
	goto b
F:
	ac = base.I32_trunc_sat_f64_s(F)
	if ac == 0 {
	}
	bx = *(*int32)(unsafe.Add(a, _consts[8]))
	if ac < 1 {
		goto aa
	}
	if !(uint32(ac) < uint32(bx)) {
	}
aa:
	by = 0
	ad = *(*int32)(unsafe.Add(a, _consts[83]))
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	if ae == 16 {
		n = ad << 4
		bz = 0
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143]))) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85]))) = ab
		bZ = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
		*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))) = F
		*(*int32)(unsafe.Add(a, _consts[83])) = (ad + 1) & 15
		Fn1998(m, bZ, bA)
		a = m.M
		goto b
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ae + 1
	af = (ad + ae) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[143]))) = bB
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[85]))) = ab
	*(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[84]))) = F
	goto b
Z:
	x = base.I32_trunc_sat_f64_s(G)
	if x != 0 {
		goto ab
	}
	if f != 4 {
		goto h
	}
ab:
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	if f&-129 != 67 {
		goto ac
	}
	if uint32(x) < uint32(aL) {
		goto h
	}
ac:
	if x < 1 {
		goto ad
	}
	if !(uint32(x) < uint32(aL)) {
	}
ad:
	bD = 0
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	ah = *(*int32)(unsafe.Add(a, _consts[82]))
	if ah != 16 {
		goto ae
	}
	o = ag << 4
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143]))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85]))) = f
	b0 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[84]))) = G
	*(*int32)(unsafe.Add(a, _consts[83])) = (ag + 1) & 15
	Fn1998(m, b0, bF)
	a = m.M
	goto o
h:
	goto o
ae:
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ah + 1
	ai = (ag + ah) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[143]))) = bG
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[85]))) = f
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[84]))) = G
	goto h
T:
	if y == 0 {
		goto d
	}
	if uint32(aj) <= uint32(y) {
		goto af
	}
	if aO&127 == 67 {
		goto d
	}
af:
	I = base.F64_convert_i32_u(y)
	bN = *(*int32)(unsafe.Add(a, _consts[142]))
	if bN != 0 {
		goto ag
	}
	Fn1998(m, I, g)
	a = m.M
p:
	goto d
U:
	am = base.I32_trunc_sat_f64_s(H)
	if am == 0 {
	}
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
	if am < 1 {
		goto ah
	}
	if !(uint32(am) < uint32(bI)) {
	}
ah:
	bJ = 0
	an = *(*int32)(unsafe.Add(a, _consts[83]))
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	if ao == 16 {
		p = an << 4
		bK = 0
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143]))) = bK
		bL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85]))) = al
		b1 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
		*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[84]))) = H
		*(*int32)(unsafe.Add(a, _consts[83])) = (an + 1) & 15
		Fn1998(m, b1, bL)
		a = m.M
		goto d
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ao + 1
	ap = (an + ao) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[143]))) = bM
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[85]))) = al
	*(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[84]))) = H
	goto d
ag:
	z = base.I32_trunc_sat_f64_s(I)
	if z != 0 {
		goto ai
	}
	if g != 4 {
		goto i
	}
ai:
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	if g&-129 != 67 {
		goto aj
	}
	if uint32(z) < uint32(aP) {
		goto i
	}
aj:
	if z < 1 {
		goto ak
	}
	if !(uint32(z) < uint32(aP)) {
	}
ak:
	bO = 0
	aq = *(*int32)(unsafe.Add(a, _consts[83]))
	ar = *(*int32)(unsafe.Add(a, _consts[82]))
	if ar != 16 {
		goto al
	}
	q = aq << 4
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85]))) = g
	b2 = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[84]))) = I
	*(*int32)(unsafe.Add(a, _consts[83])) = (aq + 1) & 15
	Fn1998(m, b2, bQ)
	a = m.M
	goto p
i:
	goto p
al:
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = ar + 1
	as = (aq + ar) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[143]))) = bR
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[85]))) = g
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[84]))) = I
	goto i
}
func Fn2035(m *base.Module, l0 int32) int32 {
	a := m.M
	var bu, b, bv, ad, ae, af, u, bw, bx, ag, by, bz, D, bA, bB, bC int32
	var E, bD, bE, ah, bF, bG, bH, bI, bJ, ai, k, bK, bL, aj, l, F int32
	var bM, G, n, H, ak, v, w, al, bN, bO, I, am, o, x, J, bP int32
	var an, K, ao, p, y, ap, bQ, L, q, N, f, bR, aq, ar, as, at int32
	var au, av, aw, ax, bS, O, ay, bT, bU, c, P, Q, g, bV, az, aA int32
	var aB, aC, aD, aE, aF, aG, bW, R, aH, bX, bY, h, S, aI, aJ, bZ int32
	var T, b0, z, b1, aK, b2, b3, b4, A, b5, b6, b7, b8, b9, aL, aM int32
	var i, ca, aN, aO, aP, aQ, aR, aS, aT, aU, cb, U, aV, cc, cd, j int32
	var V, aW, r, B, aX, aY, ce, aZ, cf, a0, cg, ch, a1, ci, a2, a3 int32
	var cj, W int32
	var ck, s, cl, cm, a4, cn, d, co, a5, a6, X, a7, a8, a9, ba, bb int64
	var cp, bc, cq, cr, Y, bd, be, bf, bg, bh, cs, bi, ct, cu, bj, cv int64
	var cw, cx, Z, bk, bl, bm, bn, bo, cy, bp, cz, cA int64
	var bq, cB, br, e, C, aa, t, bs, ab, ac, bt, cC, cD float64
	_, _ = ce, ci
	bu = m.G0
	b = bu - 64
	m.G0 = b
	if l0 < 1 {
		goto i
	}
	bv = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = int32(uint32(l0) >> 5)
	ck = *(*int64)(unsafe.Add(a, uint32(ad+ae&67108608+ae&224)))
	af = int32(uint32(l0) >> 4)
	s = int64(1) << (uint(base.I64_extend_i32_u(af)) % 64)
	if ck&s == 0 {
		W = bv
		goto e
	}
	u = ad + int32(uint32(l0)>>8)&8388604<<3
	cl = *(*int64)(unsafe.Add(a, uint32(u)))
	if cl&s == 0 {
		goto f
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[74]))
	if bx == bw {
		goto y
	}
	cm = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if cm&s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if a4&s != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = a4 | s
f:
	ag = 0
	by = *(*int32)(unsafe.Add(a, _consts[8]))
	if by == ag {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, _consts[144]))
	D = int32(uint32(l0) >> 13)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+D))))
	switch bA + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
d:
	bJ = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(ai+l0)))
	bK = *(*int32)(unsafe.Add(a, _consts[74]))
	if bK == bJ {
		w = ag
		goto B
	}
	bL = 0
	aj = *(*int32)(unsafe.Add(a, _consts[146]))
	if uint32(k) < uint32(aj) {
		goto C
	}
	l = aj
D:
	if uint32(k) < uint32(l) {
		goto E
	}
	F = k
F:
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	G = l0 + l<<4 + ai + 16
	n = l
G:
	if F != n {
		goto H
	}
	v = F
j:
	*(*int32)(unsafe.Add(a, _consts[146])) = v
	w = v
B:
	if uint32(k) <= uint32(w) {
		goto i
	}
	al = 0
I:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	I = l0 + w<<4 + 16
	am = k - w
	o = bN
	x = bO
J:
	J = x + I
	d = *(*int64)(unsafe.Add(a, uint32(J+-8)))
	if 18444492273895866367 < uint64(d) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	bq = base.F64_reinterpret_i64(d)
	p = bP
	y = 1
	C = bq
	aa = bq
k:
	ap = base.I32_trunc_sat_f64_s(aa)
	if ap < 1 {
		L = p
		q = y
		t = C
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ap) < uint32(bQ) {
		Q = p
		goto L
	}
	L = p
	q = y
	t = C
l:
	N = 1
	if uint32(q) < 3 {
		c = N
		goto a
	}
	if q != 4 {
		bs = t
		goto M
	}
	if base.F64_lt(t, float64(2.251799813685248e+15)) != 0 {
		c = N
		goto a
	}
	bs = base.F64_add(t, float64(-2.251799813685248e+15))
M:
	f = base.I32_trunc_sat_f64_s(bs)
	if f == 0 {
		c = N
		goto a
	}
	if f < 1 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(bR) <= uint32(f) {
		goto m
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[147]))
	if ar == aq {
		c = aq
		goto a
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[148]))
	au = ar + -1
	X = base.I64_extend_i32_u(f)<<8 | base.I64_extend_i32_u(q&255) | int64(-9223372036854775807-1)
	a7 = 33
	a8 = (int64(uint64(X)>>(uint(a7)%64)) ^ X) * -49064778989728563
	av = au & base.I32_wrap_i64(int64(uint64(a8)>>(uint(a7)%64))^a8)
	a9 = *(*int64)(unsafe.Add(a, uint32(at+av<<3)))
	if a9 == 0 {
		c = as
		goto a
	}
	aw = av
	ba = a9
N:
	if ba != X {
		goto O
	}
	P = 1
n:
	if P == 0 {
		r = o
		B = x
		goto g
	}
	Q = L
L:
	if Q == 0 {
		r = o
		B = x
		goto g
	}
	ab = base.F64_convert_i32_u(Q)
	g = base.I32_trunc_sat_f64_s(ab)
	if g == 0 {
		h = 1
		goto b
	}
	if g < 1 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(bV) <= uint32(g) {
		goto o
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[147]))
	if aA == az {
		h = az
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[148]))
	aD = aA + -1
	Y = base.I64_extend_i32_u(g)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bd = 33
	be = (int64(uint64(Y)>>(uint(bd)%64)) ^ Y) * -49064778989728563
	aE = aD & base.I32_wrap_i64(int64(uint64(be)>>(uint(bd)%64))^be)
	bf = *(*int64)(unsafe.Add(a, uint32(aC+aE<<3)))
	if bf == 0 {
		h = aB
		goto b
	}
	aF = aE
	bg = bf
P:
	if bg != Y {
		goto Q
	}
	S = 1
p:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = ab
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	cv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	aI = b + 16
	aJ = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[79]))
	T = *(*int32)(unsafe.Add(a, _consts[78]))
	if T == aJ {
		goto h
	}
	ac = *(*float64)(unsafe.Add(a, uint32(aI)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if b0 != 4 {
		bt = ac
		goto R
	}
	if base.F64_lt(ac, float64(2.251799813685248e+15)) != 0 {
		z = 0
		goto S
	}
	bt = base.F64_add(ac, float64(-2.251799813685248e+15))
R:
	z = base.I32_trunc_sat_f64_s(bt)
S:
	b1 = 0
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(z) < uint32(aK) {
		A = b1
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(b3) <= uint32(z) {
		A = b2
		goto q
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(T+int32(uint32(z)>>3)&536870910))))
	A = b4
q:
	*(*int32)(unsafe.Add(a, _consts[79])) = A
	if uint32(aJ) < uint32(aK) {
		goto h
	}
	if A != 0 {
		goto h
	}
	b5 = 0
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(T+b5))))
	*(*int32)(unsafe.Add(a, _consts[79])) = b6
h:
	cC = *(*float64)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1998(m, cC, b7)
	a = m.M
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[78]))
	if b9 == b8 {
		goto T
	}
	Fn2033(m)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, _consts[79])) = bZ
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if S != 0 {
		r = o
		B = aL
		goto g
	}
	aM = 1
	i = base.I32_trunc_sat_f64_s(ab)
	if i == 0 {
		j = aM
		goto c
	}
	if i < 1 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ca) <= uint32(i) {
		goto r
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[147]))
	if aO == aN {
		j = aN
		goto c
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[148]))
	aR = aO + -1
	Z = base.I64_extend_i32_u(i)<<8 | base.I64_extend_i32_u(int32(7)) | int64(-9223372036854775807-1)
	bk = 33
	bl = (int64(uint64(Z)>>(uint(bk)%64)) ^ Z) * -49064778989728563
	aS = aR & base.I32_wrap_i64(int64(uint64(bl)>>(uint(bk)%64))^bl)
	bm = *(*int64)(unsafe.Add(a, uint32(aQ+aS<<3)))
	if bm == 0 {
		j = aP
		goto c
	}
	aT = aS
	bn = bm
U:
	if bn != Z {
		goto V
	}
	V = 1
s:
	if V != 0 {
		goto W
	}
	aW = o
X:
	r = aW
	B = aL
g:
	aX = am + -1
	if aX != 0 {
		I = I + 16
		am = aX
		o = r
		x = B
		goto J
	}
	if r == 0 {
		W = al
		goto e
	}
t:
	aY = *(*int32)(unsafe.Add(a, _consts[80]))
	if aY < 1 {
		goto Y
	}
	ce = 0
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = aZ
	cf = *(*int32)(unsafe.Add(a, _consts[81]))
	a0 = cf + aZ<<3
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Fn1997(m, cg, ch)
	a = m.M
	goto t
e:
	m.G0 = b + 64
	return W
i:
	W = 0
	goto e
u:
	bH = *(*int32)(unsafe.Add(a, _consts[7]))
	bI = 252
	*(*uint8)(unsafe.Add(a, uint32(bH+af))) = uint8(bI)
	goto d
A:
	if l0&8191 != 0 {
		goto d
	}
	goto u
z:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[145]))
	E = bC + D*12
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bD&8 == bB {
		ah = D
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ah = bE
Z:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	bG = base.I32_rem_u_s(l0-ah<<13, bF)
	if bG == 0 {
		goto u
	}
	goto d
C:
	l = bL
	goto D
E:
	F = l
	goto F
aa:
	v = n
	goto j
H:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < 1 {
		v = n
		goto j
	}
	ak = int32(uint32(H) >> 5)
	cn = *(*int64)(unsafe.Add(a, uint32(bM+ak&67108608+ak&224)+16))
	if int64(uint64(cn)>>(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&1 == 0 {
		G = G + 16
		n = n + 1
		goto G
	}
	goto aa
K:
	if d&4398046511104 == 0 {
		goto ab
	}
	an = b + 48
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+48))
	a6 = co
	e = cB
ac:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = base.I32_wrap_i64(a6)
	if ao == 4 {
		goto ad
	}
	p = K
	y = ao
	C = e
	aa = e
	goto k
ab:
	a5 = int64(uint64(d)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	br = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = br
	a6 = a5
	e = br
	goto ac
ad:
	if base.F64_lt(e, float64(2.251799813685248e+15)) != 0 {
		L = K
		q = 4
		t = e
		goto l
	}
	p = K
	y = 4
	C = e
	aa = base.F64_add(e, float64(-2.251799813685248e+15))
	goto k
a:
	P = c
	goto n
m:
	bS = *(*int32)(unsafe.Add(a, _consts[9]))
	O = bS + int32(uint32(f)>>5)&134217696
	cp = *(*int64)(unsafe.Add(a, uint32(O)))
	ay = int32(uint32(f) >> 4)
	bc = int64(1) << (uint(base.I64_extend_i32_u(ay)) % 64)
	if cp&bc == 0 {
		c = 0
		goto a
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[74]))
	if bU == bT {
		goto v
	}
	cq = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if base.B2i32(cq&bc == 0) == 0 {
		goto v
	}
	P = 1
	goto n
O:
	ax = (aw + 1) & au
	bb = *(*int64)(unsafe.Add(a, uint32(at+ax<<3)))
	if base.B2i32(bb == 0) == 0 {
		aw = ax
		ba = bb
		goto N
	}
	c = as
	goto a
v:
	cr = *(*int64)(unsafe.Add(a, uint32(O)+8))
	c = base.I32_wrap_i64(int64(uint64(cr)>>(uint(base.I64_extend_i32_u(ay&63))%64))) & 1
	goto a
b:
	S = h
	goto p
o:
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	R = bW + int32(uint32(g)>>5)&134217696
	cs = *(*int64)(unsafe.Add(a, uint32(R)))
	aH = int32(uint32(g) >> 4)
	bi = int64(1) << (uint(base.I64_extend_i32_u(aH)) % 64)
	if cs&bi == 0 {
		h = 0
		goto b
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[74]))
	if bY == bX {
		goto w
	}
	ct = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if base.B2i32(ct&bi == 0) == 0 {
		goto w
	}
	S = 1
	goto p
Q:
	aG = (aF + 1) & aD
	bh = *(*int64)(unsafe.Add(a, uint32(aC+aG<<3)))
	if base.B2i32(bh == 0) == 0 {
		aF = aG
		bg = bh
		goto P
	}
	h = aB
	goto b
w:
	cu = *(*int64)(unsafe.Add(a, uint32(R)+8))
	h = base.I32_wrap_i64(int64(uint64(cu)>>(uint(base.I64_extend_i32_u(aH&63))%64))) & 1
	goto b
c:
	V = j
	goto s
r:
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	U = cb + int32(uint32(i)>>5)&134217696
	cy = *(*int64)(unsafe.Add(a, uint32(U)))
	aV = int32(uint32(i) >> 4)
	bp = int64(1) << (uint(base.I64_extend_i32_u(aV)) % 64)
	if cy&bp == 0 {
		j = 0
		goto c
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[74]))
	if cd == cc {
		goto x
	}
	cz = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if base.B2i32(cz&bp == 0) == 0 {
		goto x
	}
	V = 1
	goto s
V:
	aU = (aT + 1) & aR
	bo = *(*int64)(unsafe.Add(a, uint32(aQ+aU<<3)))
	if base.B2i32(bo == 0) == 0 {
		aT = aU
		bn = bo
		goto U
	}
	j = aP
	goto c
x:
	cA = *(*int64)(unsafe.Add(a, uint32(U)+8))
	j = base.I32_wrap_i64(int64(uint64(cA)>>(uint(base.I64_extend_i32_u(aV&63))%64))) & 1
	goto c
W:
	aW = aM
	goto X
Y:
	a1 = *(*int32)(unsafe.Add(a, _consts[82]))
	if a1 == 0 {
		al = 1
		goto I
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = a1 + -1
	a2 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = (a2 + 1) & 15
	a3 = a2 << 4
	cD = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[84])))
	cj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[85])))
	Fn1998(m, cD, cj)
	a = m.M
	goto t
}
func Fn2070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a8, d, ar, o, v, g, p, as, e, J, q, K, r, a9, ba, at int32
	var L, au, av, bb, h, s, bc, bd, be, N, bf, w, O, i, bg, bh int32
	var bi, bj, bk, P, bl, bm, bn, bo, aw, x, Q, j, bp, bq, br, bs int32
	var bt, bu, bv, k, t, bw, bx, by, R, bz, y, S, l, bA, bB, bC int32
	var bD, bE, T, bF, bG, bH, bI, f, b, z, A, ax, ay, bJ, az, U int32
	var aA, V, B, aB, C, bK, aC, bL, bM, bN, aD, W, X, aE, aF, Y int32
	var Z, aG, bO, aH, u, c, n, aa, D, bP, aI, bQ, aJ, ab, aK, ac int32
	var E, F, ad, bR, bS, bT, bU, ae, af, aL, ag, ah, aM, bV, aN, ai int32
	var bW, bX, aO, aP, G, bY, bZ, b0, aj, b1, b2, ak, b3 int32
	var b4, b5 float64
	var b6, b7, b8, b9, ca, aQ, al, cb, cc, aR, aS, am, aT, an, aU, aV int64
	var H, aW, aX, aY, cd, ce, cf, aZ, ao, cg, ch, a0, a1, ap, a2, aq int64
	var a3, a4, I, a5, a6, a7, ci int64
	_, _, _, _, _, _, _ = bd, bl, bo, bx, bF, bI, bX
	a8 = m.G0
	d = a8 - 16
	m.G0 = d
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = base.I32_trunc_sat_f64_u(b4)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = base.I32_trunc_sat_f64_u(b5)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(v+o)))
	if g != 0 {
		goto i
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
j:
	m.G0 = d + 16
	return
i:
	p = base.B2i32(b6 == 67)
	as = v + ar
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	J = g + e
	q = *(*int32)(unsafe.Add(a, uint32(as)+4))
	K = v + q
	r = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if e != a9 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(ba) < uint32(J) {
		goto b
	}
	if uint32(r) < uint32(p) {
		goto b
	}
	c = v
	n = q
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	aa = c + n
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bP != p {
		goto l
	}
	aI = g << (uint(p) % 32)
	if aI == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(aa+12)+int64(D<<(uint(p)%32))), c+o+4, aI)
m:
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = bQ
f:
	*(*int32)(unsafe.Add(a, uint32(ai+n))) = D + g
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bW
	bX = 0
	aO = 58
	aP = int32(*(*uint16)(unsafe.Add(a, _consts[4])))
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(bY) <= uint32(G) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = G + aP
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(G)>>4)))) = uint8(aO)
	aj = G
o:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = aj + b2
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 58
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aj)
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = b1
	goto j
b:
	at = J << 1
	L = r | p
	au = at << (uint(L) % 32)
	av = int32(int64(au) + int64(int32(12)))
	if uint32(av) < 8193 {
		goto p
	}
	bb = m.G0
	h = bb - 32
	m.G0 = h
	s = av
g:
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	if bc != 0 {
		goto q
	}
	Fn1987(m)
	a = m.M
	goto g
a:
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	z = b + f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = at
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if L != r {
		goto r
	}
	ax = e << (uint(r) % 32)
	if ax == 0 {
		goto s
	}
	ay = 12
	base.MemoryCopy(m, int32(int64(z+ay)+int64(A<<(uint(r)%32))), b+q+ay, ax)
s:
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	u = bJ
c:
	*(*int32)(unsafe.Add(a, uint32(u+f))) = A + e
	c = u
	n = f
	goto k
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(au)+int64(int32(19))))>>3))+uint32(_consts[86]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[4]))))
	Q = aw * 12
	j = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	bp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	if uint32(bp) <= uint32(j) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5]))) = j + x
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	bs = 254
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(j)>>4)))) = uint8(bs)
	if x == bq {
		f = j
		goto a
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bu+j, bt, x)
	f = j
	goto a
u:
	f = P
	goto a
v:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	cd = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(cd) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[89]))
	bo = Fn1957(m, bn, 33561946, h)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5]))) = i + w
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	bi = -2
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(i)>>4)))) = uint8(bi)
	if w == 0 {
		P = i
		goto d
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bk+i, bj, w)
	P = i
	goto d
q:
	bd = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[90]))
	ca = *(*int64)(unsafe.Add(a, _consts[91]))
	aQ = b9 + ca
	al = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	cb = *(*int64)(unsafe.Add(a, _consts[93]))
	if cb < 51 {
		an = al
		goto x
	}
	cc = *(*int64)(unsafe.Add(a, _consts[94]))
	aR = cc << 1
	aS = 134217728
	if aR < aS {
		goto y
	}
	am = aS
z:
	if al < am {
		goto A
	}
	aT = al
B:
	an = aT
x:
	aU = 134217728
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(aV) < uint64(aU) {
		goto C
	}
	H = 0
D:
	aW = 1048576
	if uint64(aW) < uint64(H) {
		goto E
	}
	aX = aW
F:
	if uint64(H) < uint64(an) {
		goto G
	}
	aY = an
H:
	if aQ < aY {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, aQ)
	a = m.M
I:
	if uint32(s) < 8193 {
		goto J
	}
	be = Fn2007(m, s, 0)
	a = m.M
	P = be
	goto d
y:
	am = aR
	goto z
A:
	aT = am
	goto B
C:
	H = int64(uint64(aU-aV) >> 2)
	goto D
E:
	aX = H
	goto F
G:
	aY = aX
	goto H
J:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[86]))))
	bf = Fn2005(m, N)
	a = m.M
	if bf == 0 {
		goto v
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[4]))))
	O = N * 12
	i = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	if uint32(bg) <= uint32(i) {
		s = w
		goto g
	}
	goto w
t:
	bv = m.G0
	k = bv - 32
	m.G0 = k
	t = x
h:
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	if bw != 0 {
		goto K
	}
	Fn1987(m)
	a = m.M
	goto h
L:
	f = T
	goto a
M:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = bG
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	ci = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(ci) >> 20)
	bH = *(*int32)(unsafe.Add(a, _consts[89]))
	bI = Fn1957(m, bH, 33561946, k)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = k + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5]))) = l + y
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	bC = -2
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(l)>>4)))) = uint8(bC)
	if y == 0 {
		T = l
		goto e
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bE+l, bD, y)
	T = l
	goto e
K:
	bx = 0
	ce = *(*int64)(unsafe.Add(a, _consts[90]))
	cf = *(*int64)(unsafe.Add(a, _consts[91]))
	aZ = ce + cf
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	cg = *(*int64)(unsafe.Add(a, _consts[93]))
	if cg < 51 {
		aq = ao
		goto O
	}
	ch = *(*int64)(unsafe.Add(a, _consts[94]))
	a0 = ch << 1
	a1 = 134217728
	if a0 < a1 {
		goto P
	}
	ap = a1
Q:
	if ao < ap {
		goto R
	}
	a2 = ao
S:
	aq = a2
O:
	a3 = 134217728
	a4 = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(a4) < uint64(a3) {
		goto T
	}
	I = 0
U:
	a5 = 1048576
	if uint64(a5) < uint64(I) {
		goto V
	}
	a6 = a5
W:
	if uint64(I) < uint64(aq) {
		goto X
	}
	a7 = aq
Y:
	if aZ < a7 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2006(m, aZ)
	a = m.M
Z:
	if uint32(t) < 8193 {
		goto aa
	}
	by = Fn2007(m, t, 0)
	a = m.M
	T = by
	goto e
P:
	ap = a0
	goto Q
R:
	a2 = ap
	goto S
T:
	I = int64(uint64(a3-a4) >> 2)
	goto U
V:
	a6 = I
	goto W
X:
	a7 = a6
	goto Y
aa:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[86]))))
	bz = Fn2005(m, R)
	a = m.M
	if bz == 0 {
		goto M
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[4]))))
	S = R * 12
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	bA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	if uint32(bA) <= uint32(l) {
		t = y
		goto h
	}
	goto N
r:
	if e == 0 {
		u = b
		goto c
	}
	az = e & 3
	if uint32(e) < 4 {
		X = 0
		goto ab
	}
	U = f + A<<1
	aA = 0
	V = q
ac:
	B = b + U
	aB = 12
	C = b + V
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(C+aB))))
	*(*uint16)(unsafe.Add(a, uint32(B+aB))) = uint16(bK)
	aC = 14
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(C+13))))
	*(*uint16)(unsafe.Add(a, uint32(B+aC))) = uint16(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(C+aC))))
	*(*uint16)(unsafe.Add(a, uint32(B+16))) = uint16(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(C+15))))
	*(*uint16)(unsafe.Add(a, uint32(B+18))) = uint16(bN)
	aD = 4
	W = aA + aD
	if e&-4 != W {
		U = U + 8
		aA = W
		V = V + aD
		goto ac
	}
	if az == 0 {
		u = b
		goto c
	}
	X = W
ab:
	aE = 1
	aF = 12
	Y = X + q + b + aF
	Z = f + X<<(uint(aE)%32) + A<<(uint(aE)%32) + b + aF
	aG = az
ad:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(bO)
	aH = aG + -1
	if aH != 0 {
		Y = Y + 1
		Z = Z + 2
		aG = aH
		goto ad
	}
	u = b
	goto c
l:
	aJ = g & 3
	if uint32(g) < 4 {
		af = 0
		goto ae
	}
	ab = n + D<<1
	aK = 0
	ac = o
af:
	E = c + ab
	F = c + ac
	ad = 4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(F+ad))))
	*(*uint16)(unsafe.Add(a, uint32(E+12))) = uint16(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(E+14))) = uint16(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F+6))))
	*(*uint16)(unsafe.Add(a, uint32(E+16))) = uint16(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(E+18))) = uint16(bU)
	ae = aK + ad
	if g&-4 != ae {
		ab = ab + 8
		aK = ae
		ac = ac + ad
		goto af
	}
	if aJ == 0 {
		ai = c
		goto f
	}
	af = ae
ae:
	aL = 1
	ag = af + o + c + 4
	ah = n + af<<(uint(aL)%32) + D<<(uint(aL)%32) + c + 12
	aM = aJ
ag:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bV)
	aN = aM + -1
	if aN != 0 {
		ag = ag + 1
		ah = ah + 2
		aM = aN
		goto ag
	}
	ai = c
	goto f
n:
	b0 = Fn1985(m, aP, aO)
	a = m.M
	aj = b0
	goto o
}
func Fn2078(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var bg, b, bh, w, bi, c, ae, af, ag, h, x, y, bj, bk, bl, p int32
	var bm, z, A, ah, B, bn, ai, aj, bo, ak, k, bp, al, l, am, d int32
	var C, D, q, an, bq, ao, E, br, ap, aq, bs, e, ar, as, r, s int32
	var at, au, av, F, aw, ax, ay, bt, az, G, bu, bv, aA, H, aB, I int32
	var bw, J, aC, bx, aD, K, aE, L, aF, by, N, bz, aG, bA, f, aH int32
	var aI, t, aJ, bB, aK, O, bC, n, aL, aM, P, aN, Q, bD, R, aO int32
	var bE, aP, S, g, T, bF, aQ, aR, aS, U, aT, V, aU, W, bG, aV int32
	var aW, bH, aX, aY, aZ, a0, a1, X, a2, Y, a3, Z, bI, a4, i, aa int32
	var bJ, a5, o, bK, j int32
	var bL, u, a6, a7, bM, bN, bO, ab, a8, v, bP, bQ, bR, bS, ac, a9 int64
	var ba, bT, bb, ad, bc, bU, bV, bW, bX, bY, bZ, bd, be int64
	var bf, b0 float64
	_, _, _ = br, bz, bC
	bg = m.G0
	b = bg - 176
	m.G0 = b
	bh = Fn2077(m, l0, b+168, b+164)
	a = m.M
	if bh == 0 {
		goto j
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	w = 0
	u = bL
k:
	a6 = 10
	a7 = base.I64_div_u_s(u, a6)
	bi = base.I32_wrap_i64(u-a7*a6) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+128+w))) = uint8(bi)
	c = w + 1
	if 9 < uint64(u) {
		w = c
		u = a7
		goto k
	}
	ae = c & 3
	if uint32(c) < 4 {
		z = 0
		goto l
	}
	af = 0
	ag = b + 128 + c
	h = l1
	x = af
m:
	y = ag + x
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y+-2))))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(y+-3))))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(bl)
	p = x + -4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p+ag))))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(bm)
	if af-c&-4 != p {
		h = h + 4
		x = p
		goto m
	}
	if ae == 0 {
		goto n
	}
	z = 0 - p
l:
	A = l1 + z
	ah = ae
	B = b + 128 - z + c + -1
o:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bn)
	ai = -1
	aj = ah + ai
	if aj != 0 {
		A = A + 1
		ah = aj
		B = B + ai
		goto o
	}
n:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo + c + -1
	ak = 1
	if c == ak {
		j = ak
		goto b
	}
	k = c
p:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+k))))
	if bp == 48 {
		goto q
	}
	j = k
b:
	m.G0 = b + 176
	return j
j:
	if uint64(base.I64_reinterpret_f64(l0)&9223372036854775807+-4503599627370496) < 9214364837600034816 {
		goto r
	}
	l = 1
s:
	am = l + -1
	d = l
	C = am
	D = l + 3
	q = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + -1
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = l0
	an = b + 48
	bq = m.G0
	ao = 16
	E = bq - ao
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = an
	br = Fn1946(m, b+128, 32, 33561683, an)
	a = m.M
	m.G0 = E + ao
	ap = 128
	aq = b + ap
	bs = m.G0
	e = bs - ap
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -1
	ar = e + 16
	Fn1267(m, ar, 0)
	a = m.M
	as = 1
	Fn1270(m, e, ar, as, as)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(e)))
	bf = Fn2144(m, bN, bM)
	a = m.M
	m.G0 = e + 128
	if base.F64_eq(bf, l0) != 0 {
		n = d
		goto c
	}
	bO = int64(*(*int8)(unsafe.Add(a, uint32(b)+128)))
	ab = bO + -48
	if uint32(d) < 2 {
		ad = ab
		goto d
	}
	if uint32(l+-2+q) < 3 {
		av = 2
		a9 = ab
		goto u
	}
	a8 = ab
	r = 0
v:
	v = 10
	s = b + 128 + r
	bP = int64(*(*int8)(unsafe.Add(a, uint32(s+2))))
	bQ = int64(*(*int8)(unsafe.Add(a, uint32(s+3))))
	at = 4
	bR = int64(*(*int8)(unsafe.Add(a, uint32(s+at))))
	bS = int64(*(*int8)(unsafe.Add(a, uint32(s+5))))
	ac = (((a8*v+bP)*v+bQ)*v+bR)*v + bS + -53328
	au = r + at
	if C&-4 != au {
		a8 = ac
		r = au
		goto v
	}
	if (am+q)&3 == 0 {
		ad = ac
		goto d
	}
	av = r + 6
	a9 = ac
u:
	F = b + 128 + av
	ba = a9
	aw = D & 3
w:
	bT = int64(*(*int8)(unsafe.Add(a, uint32(F))))
	bb = ba*10 + bT + -48
	ax = aw + -1
	if ax != 0 {
		F = F + 1
		ba = bb
		aw = ax
		goto w
	}
	ad = bb
d:
	if base.F64_lt(bf, l0) != 0 {
		goto x
	}
	bc = -1
y:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad + bc
	ay = b + 32
	bt = m.G0
	az = 16
	G = bt - az
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	bu = Fn1946(m, b+96, 24, 33561456, ay)
	a = m.M
	m.G0 = G + az
	if bu != d {
		goto z
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(b)+96)))
	aA = b + 128
	H = -1
A:
	aB = 1
	I = H + aB
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aA+H+aB))))
	if bw != 0 {
		H = I
		goto A
	}
	if I != 0 {
		goto B
	}
	K = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 96 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	if 1 < uint32(d) {
		goto C
	}
	aE = 33562119
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	L = 16
	aF = b + L
	by = m.G0
	N = by - L
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aF
	bz = Fn1946(m, b+64, 32, 33561484, aF)
	a = m.M
	m.G0 = N + L
	aG = b + 64
	bA = m.G0
	f = bA - 128
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	aH = f + 16
	Fn1267(m, aH, 0)
	a = m.M
	aI = 1
	Fn1270(m, f, aH, aI, aI)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(f)))
	b0 = Fn2144(m, bV, bU)
	a = m.M
	m.G0 = f + 128
	if base.F64_eq(b0, l0) != 0 {
		goto E
	}
z:
	t = 1
	aJ = d + t
	if aJ != 17 {
		d = aJ
		C = C + t
		D = D + t
		q = q + t
		goto t
	}
F:
	*(*float64)(unsafe.Add(a, uint32(b))) = l0
	bB = m.G0
	aK = 16
	O = bB - aK
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	bC = Fn1946(m, b+128, 32, 33561677, b)
	a = m.M
	m.G0 = O + aK
	n = 17
c:
	aL = 1
	aM = b + 128
	P = -1
G:
	aN = 1
	Q = P + aN
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aM+P+aN))))
	if bD != 0 {
		P = Q
		goto G
	}
	if Q != 0 {
		goto H
	}
	S = 0
f:
	g = S + 1
I:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(T+-9) < 5 {
		goto g
	}
	switch T + -32 {
	case 0:
		goto g
	default:
		aX = g
		aY = T
	case 11:
		goto J
	case 13:
		goto K
	}
L:
	aZ = aY + -48
	if uint32(aZ&255) <= 9 {
		goto M
	}
	aa = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bJ)
	a5 = n + -1
	if a5 == 0 {
		goto N
	}
	base.MemoryCopy(m, l1+1, b+128|2, a5)
N:
	if n < 2 {
		j = aL
		goto b
	}
	o = n
O:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+o))))
	if bK == 48 {
		goto P
	}
	j = o
	goto b
q:
	al = k + -1
	if 2 < k {
		k = al
		goto p
	}
	j = al
	goto b
r:
	l = 15
	goto s
E:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	if d != 17 {
		n = d
		goto c
	}
	goto F
x:
	bc = 1
	goto y
Q:
	K = aC
	goto e
B:
	J = 0
R:
	aC = aA + J
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bx == 101 {
		goto Q
	}
	aD = J + 1
	if I != aD {
		J = aD
		goto R
	}
	K = 0
	goto e
C:
	aE = 33561751
	goto D
S:
	S = aO
	goto f
H:
	R = 0
T:
	aO = aM + R
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bE == 101 {
		goto S
	}
	aP = R + 1
	if Q != aP {
		R = aP
		goto T
	}
	S = 0
	goto f
a:
	aa = i
	goto h
J:
	aW = g + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = aW
	aY = bH
	goto L
K:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aQ = bF + -48
	if uint32(aQ&255) <= 9 {
		goto U
	}
	aa = 0
	goto h
g:
	g = g + 1
	goto I
U:
	aR = 0
	aS = aQ
	U = g + 2
V:
	aT = -2147483648
	bd = base.I64_extend_i32_s(aR) * 10
	V = base.I32_wrap_i64(bd)
	if base.I32_wrap_i64(int64(uint64(bd)>>32)) != V>>31 {
		i = aT
		goto a
	}
	aU = aS & 255
	W = V - aU
	if base.B2i32(0 < aU)^base.B2i32(W < V) != 0 {
		i = aT
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aV = bG + -48
	if uint32(aV&255) < 10 {
		aR = W
		aS = aV
		U = U + 1
		goto V
	}
	i = W
	goto a
M:
	a0 = 0
	a1 = aZ
	X = aX + 1
W:
	a2 = 2147483647
	be = base.I64_extend_i32_s(a0) * 10
	Y = base.I32_wrap_i64(be)
	if base.I32_wrap_i64(int64(uint64(be)>>32)) != Y>>31 {
		i = a2
		goto a
	}
	a3 = a1 & 255
	Z = Y + a3
	if base.B2i32(a3 < 0)^base.B2i32(Z < Y) != 0 {
		i = a2
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	a4 = bI + -48
	if uint32(a4&255) < 10 {
		a0 = Z
		a1 = a4
		X = X + 1
		goto W
	}
	i = Z
	goto a
i:
	j = aL
	goto b
P:
	if 2 < o {
		o = o + -1
		goto O
	}
	goto i
	goto i
}
func Fn2135(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
