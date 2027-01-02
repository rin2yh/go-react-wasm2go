package p285

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p284"
	"math"
	"unsafe"
)

func Fn123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, S, T, t, i, j, U, k, p, V, u, v, w int32
	var W, X, Y, q, Z, x, l, n, aa, o, r, ab, y, z, A, ac int32
	var ad, ae, s int32
	var B, af, ag, f, ah, ai, aj, ak, al, am, an, C, ao, g, ap, aq int64
	var D, c, ar, as, at, au, av, aw, E, F, ax, ay, G, az, aA int64
	var d, H, aB, aC, h, I, J, e, K, L, aD, aE, N, O float64
	P = m.G0
	b = P - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+192)) < 131073 {
		goto e
	}
	Fn8678(m, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn118(m, b+2240, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = d
	if 1 < uint64(f+-1) {
		goto l
	}
	H = float64(0)
	if base.F64_gt(d, H)|base.F64_lt(d, H) == 1 {
		goto f
	}
	e = d
	c = f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	if 1 < uint64(c+-1) {
		goto m
	}
	K = *(*float64)(unsafe.Add(a, uint32(l0)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
c:
	m.G0 = b + 2256
	return
a:
	return
f:
	t = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj == 7 {
		goto n
	}
	j = t
o:
	if j == 0 {
		k = t
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i+j)+6)))
	k = U
p:
	if k == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+k<<2&28)+uint32(_consts[2])))
	if int32(uint32(p)>>16) != k {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(i+j)+12))
	u = i + V
	v = p & 65535
	w = v << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ak
	aC = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = aC
q:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	C = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn10157(m, b+176, b+96, 267672, 3288048)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	if 1 < uint64(g+-1) {
		goto r
	}
	I = float64(0)
	if base.F64_gt(h, I)|base.F64_lt(h, I) != 1 {
		goto d
	}
	e = h
	c = g
	goto b
l:
	if f == 0 {
		e = d
		c = 0
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	T = Fn10003(m, b+128)
	a = m.M
	if T == 0 {
		e = d
		c = f
		goto b
	}
	goto f
n:
	j = base.I32_trunc_sat_f64_u(aB)
	goto o
h:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	Fn9162(m, b+2240, b+112, 268136, 3287976)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
d:
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if D != 1 {
		goto s
	}
	q = base.F64_eq(J, float64(58))
i:
	e = base.F64_convert_i32_u(q ^ 1)
	c = 2
	goto b
r:
	if g == 0 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	Y = Fn10003(m, b+80)
	a = m.M
	if Y != 0 {
		e = h
		c = g
		goto b
	}
	goto d
s:
	if base.I32_wrap_i64(D) != 1 {
		q = 0
		goto i
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(J) == 58)
	goto i
g:
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto t
	}
	n = x
u:
	if n == 0 {
		o = x
		goto v
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l+n)+6)))
	o = aa
v:
	if o == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l+o<<2&28)+uint32(_consts[3])))
	if int32(uint32(r)>>16) != o {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l+n)+12))
	y = l + ab
	z = r & 65535
	A = z << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = au
	aE = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = aE
w:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	Fn9881(m, b+160, b+32, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(G+-1) {
		goto x
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+160))
	O = float64(0)
	s = base.F64_gt(N, O) | base.F64_lt(N, O) ^ 1
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	goto c
m:
	if c == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	Z = Fn10003(m, b+64)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto g
t:
	n = base.I32_trunc_sat_f64_u(aD)
	goto u
j:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn9162(m, b+2240, b+48, 290080, 3288120)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto w
x:
	if base.B2i32(G == 0) != 0 {
		s = 1
		goto k
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	ae = Fn10003(m, b)
	a = m.M
	s = base.B2i32(ae == 0)
	goto k
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, k, c, e, E, f, i, F, l, n, o, G, H int32
	var I, J, K, L, N, O, p, g, P, h, j, Q, q, r, s, R int32
	var S, T int32
	var d, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, t, am, an, u, v, w, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, x, y, z, A, aC, aD, aE, aF int64
	var aG, aH, aI, aJ float64
	B = m.G0
	b = B - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = E
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + F
	n = i & 65535
	o = n << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	aH = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aH
i:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn10157(m, b+352, b+240, 128032, 3165144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	Fn10157(m, b+336, b+224, 128016, 3165216)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	Fn9870(m, b+400, b+208, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if K == 0 {
		goto j
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	Fn9166(m, b+384, b+160, 368, b+144, 3165288, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	Fn9166(m, b+320, b+128, 128088, b+112, 3165360, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn9166(m, b+320, b+96, 127912, b+80, 3165432, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	p = 0
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto k
	}
	g = p
l:
	if g == 0 {
		h = p
		goto m
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = P
m:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[5])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + Q
	r = j & 65535
	s = r << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aJ = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aJ
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	A = 4681799675907407872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 2464
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aG)
	goto g
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	Fn9162(m, b+320, b+256, 269176, 3165072)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 96824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = base.I32_trunc_sat_f64_u(aI)
	goto l
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn9162(m, b+320, b+64, 245008, 3165504)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, c, p, J, K, L, N, d, O, e, i, P int32
	var q, r, s, Q, R, S, t, f, T, g, j, U, u, v, w, V int32
	var W int32
	var X, Y, Z, x, y, aa, ab float64
	var z, ac, ad, ae, A, B, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, k, l, C, h, D, ar, as, E, at, au, av, aw, ax, ay int64
	var az, aA, n, o, aB, aC, aD, aE int64
	F = m.G0
	b = F - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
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
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	p = c + l1
	X = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = X
	z = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	Fn10157(m, b+384, b+256, 376, 2964336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn8763(m, b+352, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	B = 4687649077767176192
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	Fn9218(m, b+368, b+224, b+208, b+192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn9881(m, b+416, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if an == 7 {
		goto g
	}
	d = 0
h:
	if d == 0 {
		e = I
		goto i
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = O
i:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[6])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + P
	r = i & 65535
	s = r << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	Z = *(*float64)(unsafe.Add(a, uint32(q+s+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Z
j:
	k = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	C = 4687650727034617856
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	D = 4687651276790431744
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn9876(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(E+-1) {
		goto k
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+304))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
l:
	t = 0
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto m
	}
	f = t
n:
	if f == 0 {
		g = t
		goto o
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = T
o:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[7])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + U
	v = j & 65535
	w = v << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	ab = *(*float64)(unsafe.Add(a, uint32(u+w+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ab
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
p:
	m.G0 = b + 2480
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(Y)
	goto h
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	Fn9162(m, b+320, b+144, 244760, 2964408)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
b:
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto p
k:
	if E == 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	S = Fn10003(m, b+64)
	a = m.M
	if S != 0 {
		goto l
	}
	goto b
m:
	f = base.I32_trunc_sat_f64_u(aa)
	goto n
e:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9162(m, b+320, b+48, 244824, 2964480)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var A, a, B, C, D, E, F, G, H, I, J, K, L, f, N, O int32
	var P, Q, R, S, T int32
	var e, U, V, W, X, Y, Z, g, h, aa, ab, ac, ad, i, ae, j int64
	var af, ag, ah, ai, aj, ak, al, k, l, n, c, o, p, q, r, am int64
	var an, s, d, t, u, v, w, ao, ap int64
	var aq, x, y, ar, as, z float64
	A = m.G0
	a = A - 2624
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(B-(a+544)) < 131073 {
		goto c
	}
	Fn8678(m, a+544)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = V
	Fn10157(m, a+528, a+304, 134064, 2951448)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = X
	Fn10157(m, a+512, a+288, 127048, 2951520)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(a)+520))
	if F != 72 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, _consts[1]))
	aq = *(*float64)(unsafe.Add(b, uint32(a)+512))
	H = *(*int32)(unsafe.Add(b, uint32(G+base.I32_trunc_sat_f64_u(aq))))
	y = base.F64_convert_i32_u(H)
f:
	if base.F64_gt(y, float64(1)) == 0 {
		goto d
	}
g:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = s
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	u = 4686834889406808064
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d
	w = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn9118(m, a+464, a+64, a+48, a+32, a+16)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a))) = ap
	Fn10015(m, a)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(l1)
	L = *(*int32)(unsafe.Add(b, _consts[1]))
	f = L + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	ar = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	ae = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ae
	Fn10157(m, a+2608, a+224, 220952, 2951592)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = as
	j = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	af = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aj
	Fn9870(m, a+480, a+208, a+192, a+176)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = al
	Fn10157(m, a+2608, a+160, 128016, 2951664)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	k = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if k != 1 {
		goto h
	}
	if base.F64_ne(z, float64(0)) != 0 {
		goto b
	}
i:
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = n
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = o
	p = 4686837088430063616
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	r = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	Fn9118(m, a+384, a+144, a+128, a+112, a+96)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = an
	Fn10015(m, a+80)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ad
	J = Fn10149(m, a+256, a+240)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		goto g
	}
	goto d
e:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Z
	Fn9872(m, a+2608, a+272)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	g = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4607182418800017408
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = h
	if g != h {
		goto j
	}
	y = x
	goto f
b:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
	m.G0 = a + 2624
	return
h:
	if base.I32_wrap_i64(k) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn1672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, y, g, c, z, h, A, B, C, D, E int32
	var F, d, e, j, k, G, H, I, J int32
	var f, K, L, N, O, P, Q, R, l, S, T, U, n, o, V, W int64
	var X, Y, Z, aa, ab, ac, p, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, q, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, i, r, s float64
	t = m.G0
	b = t - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	Fn10157(m, b+432, b+320, 317072, 4037856)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	Fn9881(m, b+2496, b+304, b+288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = R
	l = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(l2))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn10157(m, b+2496, b+272, 453696, 4037928)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aA
	n = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = g + l1
	aB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aB
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	Fn9870(m, b+416, b+256, b+240, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto e
	}
	r = float64(0)
	if base.F64_gt(i, r)|base.F64_lt(i, r) == 1 {
		goto d
	}
b:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	J = Fn10129(m, b, 453736, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(J)
	m.G0 = b + 2512
	return
a:
	return
d:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	B = Fn10129(m, b+192, 306976, 7)
	a = m.M
	if B == 0 {
		goto b
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = s
	if p != 72 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(s))+12))
	if C == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn10157(m, b+368, b+112, 111680, 4038000)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	Fn9870(m, b+384, b+96, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
e:
	if h&255 == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	A = Fn10003(m, b+208)
	a = m.M
	if A == 0 {
		goto b
	}
	goto d
f:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn10157(m, b+352, b+176, 111680, 6227808)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	Fn9870(m, b+2496, b+160, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	d = Fn10049(m, F, 72)
	a = m.M
	e = g + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	j = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + j
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn10109(m, d, k, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(d)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn9301(m, b+384, b+32, b+j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, A, k, h, c, B, l, C, D, d, E, F, G int32
	var H, I, J int32
	var e, K, L, N, O, n, P, Q, R, S, T, o, U, i, j, V int64
	var p, q, f, r, s, W, X, Y, Z, aa, ab, ac, ad, ae, t, u int64
	var g, v, w, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw float64
	x = m.G0
	b = x - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	A = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if A != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
c:
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	ar = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	k = 3
	Fn9120(m, b+416, k)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = h + base.I32_trunc_sat_f64_u(as)
	B = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(N)
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682104790384115712
	at = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = at
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if l != 0 {
		goto d
	}
	C = Fn10115(m, 189088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(C)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	Fn9394(m, b+368, b+288, 2175792, b+272)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	d = h + l1
	au = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	Fn10157(m, b+368, b+256, 107224, 2807232)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	av = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	Fn10157(m, b+368, b+240, 3152, 2807304)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	Fn9924(m, b+368, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	aw = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aw
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn10157(m, b+368, b+128, 151160, 2807376)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	w = 4684433830889652224
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	af = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn9924(m, b+368, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2512
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto e
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto g
}
func Fn1700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, p, c, e, R, f, l, S, q, r, s, T, t int32
	var g, U, h, n, V, u, v, w, W, X, Y, x, i, Z, j, o int32
	var aa, y, z, A, ab, ac, ad, ae int32
	var d, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, B, C, D int64
	var ar, as, at, au, av, aw, E, F, G, ax, ay, H, az, aA, aB, aC int64
	var aD int64
	var aE, aF, aG, aH, I, J, K, aI, aJ, L, N, k float64
	O = m.G0
	b = O - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto j
	}
	e = p
k:
	if e == 0 {
		f = p
		goto l
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = R
l:
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[10])))
	if int32(uint32(l)>>16) != f {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + S
	r = l & 65535
	s = r << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aF = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aF
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	t = 0
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto n
	}
	g = t
o:
	if g == 0 {
		h = t
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = U
p:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[11])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + V
	v = n & 65535
	w = v << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	aH = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aH
q:
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	Fn10157(m, b+208, b+112, 292424, 3383520)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(D+-1) {
		goto r
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+208))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto g
	}
h:
	k = float64(6)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = k
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aD = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(aE)
	goto k
e:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	Fn9162(m, b+160, b+144, 279584, 3383376)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(aG)
	goto o
f:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	Fn9162(m, b+160, b+128, 149184, 3383448)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
g:
	x = 0
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto s
	}
	i = x
t:
	if i == 0 {
		j = x
		goto u
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Z
u:
	if j == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[12])))
	if int32(uint32(o)>>16) != j {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + aa
	z = o & 65535
	A = z << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	aJ = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aJ
v:
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn10157(m, b+176, b+64, 124552, 3383664)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(G+-1) {
		goto w
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+176))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto h
	}
c:
	k = float64(14)
	goto b
r:
	K = float64(6)
	if D == 0 {
		k = K
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	Y = Fn10003(m, b+96)
	a = m.M
	if Y == 0 {
		k = K
		goto b
	}
	goto g
s:
	i = base.I32_trunc_sat_f64_u(aI)
	goto t
i:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	Fn9162(m, b+160, b+80, 245536, 3383592)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto v
w:
	if G == 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	ad = Fn10003(m, b+48)
	a = m.M
	if ad != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn1709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var P, r, f, Q, g, k, R, s, t, u, S, T, v, h, U, i int32
	var l, V, w, x, y, W, X, Y, Z int32
	var z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, A, B, C, D, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, E, F, aC, aD, aE, aF, aG, aH, G int64
	var aI, aJ, aK, aL, aM, aN float64
	H = m.G0
	b = H - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	aJ = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aJ
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10157(m, b+256, b+192, 111656, 3974856)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Q
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + R
	t = k & 65535
	u = t << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aL = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aL
m:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn9870(m, b+240, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[15])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + V
	x = l & 65535
	y = x << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aN = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aN
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn10157(m, b+240, b+48, 111688, 3975072)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto r
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aI)
	goto g
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn9162(m, b+240, b+208, 443768, 3974784)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aK)
	goto k
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9162(m, b+240, b+128, 444056, 3974928)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aM)
	goto o
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn9162(m, b+240, b+64, 443768, 3975000)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto s
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, h, j, k, I, n, o, e, J, K, p, L, N int32
	var O, P, Q, f, i, R, c, q, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var d, r, ab, ac, s, ad, ae, af, t, u, v, ag, ah, ai, aj, ak int64
	var al, am, an, ao, w, ap, aq, ar, as, at, au, av, aw, x, y, z int64
	var A, ax, l, B, C, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, g, aJ, D, E float64
	F = m.G0
	b = F - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	j = Fn10114(m, l1, 1)
	a = m.M
	k = h + j
	aG = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = aG
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto h
	}
	Fn10056(m, j)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	n = h + I
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	aH = *(*float64)(unsafe.Add(a, uint32(n)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*float64)(unsafe.Add(a, uint32(l4)))
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+384, 3)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+384))
	o = base.I32_trunc_sat_f64_u(g)
	e = h + o
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694481374302699520
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(K)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if p != 0 {
		goto i
	}
	L = Fn10115(m, 725768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(L)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn9394(m, b+304, b+232, 2482512, b+216)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	O = *(*int32)(unsafe.Add(a, _consts[17]))
	P = Fn10113(m, O+7150, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(P)
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	u = 4694443097554157568
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	Fn9217(m, b+304, b+200, b+184, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	f = b + 256
	i = b + 152
	R = m.G0
	c = R - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto k
	}
	if q != 33 {
		goto l
	}
	al = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	Fn8721(m, c+32, c+16)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(w+-1) {
		goto m
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+256))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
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
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*float64)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(aJ))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+368, 4)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn10157(m, b+352, b+120, 376, 5494704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9306(m, b+304, b+104, b+88)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+392))
	y = x + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto n
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto o
	}
	A = z
p:
	l = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+336, b+72, b+56, b+40, 1, b+248)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto q
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn10004(m, l0, b+24, b+8)
	a = m.M
r:
	m.G0 = b + 2464
	return
m:
	if w == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	V = Fn10003(m, b+136)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
b:
	l = x<<43 | base.I64_extend_i32_u(o) | -2251799813685248
	goto g
n:
	if base.F64_ge(g, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	ax = Fn9997(m, g)
	a = m.M
	l = ax
	goto g
o:
	A = 9221120237041090560
	goto p
q:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto r
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, n, c, d, P, e, j, Q, o, p, q, R, S int32
	var T, r, f, U, g, k, V, s, t, u, W, X, v, h, Y, i int32
	var l, Z, w, x, y, aa, ab, ac int32
	var z, ad, ae, af, ag, ah, ai, aj, ak, A, B, al, am, an, ao, ap int64
	var aq, ar, as, at, au, C, D, E, F, av, aw, ax, ay, az, aA, G int64
	var H, I, J, aB, aC, aD, aE, K int64
	var aF, aG, aH, aI, aJ, aK float64
	L = m.G0
	b = L - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = P
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[19])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + Q
	p = j & 65535
	q = p << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	aG = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aG
i:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn10157(m, b+288, b+192, 133880, 3869664)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn9876(m, b+272, b+176, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = U
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + V
	t = k & 65535
	u = t << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	aI = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aI
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	E = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn9870(m, b+272, b+96, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Y
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[21])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + Z
	x = l & 65535
	y = x << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	aK = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aK
q:
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		goto r
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
s:
	m.G0 = b + 2368
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aF)
	goto g
c:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	Fn9162(m, b+272, b+208, 443768, 3869592)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aH)
	goto k
d:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn9162(m, b+272, b+112, 444056, 3869736)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aJ)
	goto o
e:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9162(m, b+272, b+48, 444080, 3869808)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto q
r:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto s
}
func Fn2077(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P int32
	var d, Q, R, S, T, e, U, V, W, X, Y, Z, f, aa, ab, ac int64
	var ad, g, h, ae, af, i, j, ag, ah, k, ai, aj, ak, l, n, al int64
	var am, an, ao, ap, aq, ar, as, c, at, au, av, aw int64
	var ax, o, p, ay, q, r float64
	_ = O
	s = m.G0
	b = s - 2432
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	Fn10157(m, b+336, b+272, 97528, 3573240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	w = Fn10129(m, b+256, 101888, 16)
	a = m.M
	if w != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2432
	return
a:
	return
h:
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto i
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto e
	}
i:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	Fn10157(m, b+2416, b+240, 130528, 3573312)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	Fn10157(m, b+320, b+224, 111688, 3573384)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(f+-1) {
		goto j
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+336))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto f
	}
b:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn10157(m, b+2416, b+64, 111656, 3573960)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	O = Fn10113(m, N+2463, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	at = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn2082(m, l0, b+48, l1, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
e:
	Fn10017(m, 42, 96968)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	Fn10157(m, b+2416, b+192, 97528, 3573456)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	B = Fn10129(m, b+176, 102240, 13)
	a = m.M
	if B != 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn10157(m, b+2416, b+160, 97528, 3573528)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	D = Fn10129(m, b+144, 101768, 15)
	a = m.M
	if D == 0 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn10157(m, b+2416, b+128, 127112, 3573600)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	if base.I32_wrap_i64(k) != 72 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+320))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(ay))))
	r = base.F64_convert_i32_u(G)
l:
	if base.F64_gt(r, float64(0)) == 0 {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
j:
	if f == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	z = Fn10003(m, b+208)
	a = m.M
	if z == 0 {
		goto b
	}
	goto f
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	I = Fn10149(m, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 1 {
		goto b
	}
	goto g
k:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn9872(m, b+2416, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = n
	if l != n {
		goto m
	}
	r = q
	goto l
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var u, a, v, w, x, c, y, z, A, B, C, D, E, F, G, H int32
	var h, I, J, K, f int32
	var d, L, N, O, P, Q, R, S, i, T, U, j, V, W, X, Y int64
	var Z, aa, ab, ac, ad, k, ae, l, n, af, ag, ah, ai, aj, o, p int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, q int64
	var ay, g, r, s, az, aA, aB, aC, t, e float64
	u = m.G0
	a = u - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+400)) < 131073 {
		goto c
	}
	Fn8678(m, a+400)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	x = *(*int32)(unsafe.Add(b, _consts[1]))
	c = x + l1
	L = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = L
	ay = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = ay
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = O
	Fn10157(m, a+368, a+272, 3152, 3883776)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = S
	Fn9886(m, a+304, a+256, a+240)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if 1 < uint64(i+-1) {
		goto g
	}
	g = float64(0)
	r = *(*float64)(unsafe.Add(b, uint32(a)+304))
	if base.F64_gt(r, g)|base.F64_lt(r, g) == 1 {
		goto d
	}
	e = g
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 2448
	return
a:
	return
d:
	az = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = az
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = V
	Fn10157(m, a+336, a+208, 241168, 3883848)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	Fn10157(m, a+320, a+192, 3152, 3883920)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ad
	Fn9870(m, a+288, a+176, a+160, a+144)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = aA
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	ae = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ae
	Fn10157(m, a+288, a+128, 444040, 3883992)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	af = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ag
	Fn9881(m, a+288, a+112, a+96)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ah = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ah
	aB = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = aB
	ai = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	Fn10157(m, a+288, a+80, 3152, 3884064)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	ak = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	Fn9905(m, a+288, a+64, a+48)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = aC
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = base.I64_extend_i32_u(h)
	switch h + -11 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a))) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = av
	Fn10157(m, a+288, a, 293344, 3884136)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ax
e:
	t = *(*float64)(unsafe.Add(b, uint32(a)+336))
	q = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if q != 1 {
		goto j
	}
	f = base.F64_eq(t, float64(0))
f:
	e = base.F64_convert_i32_u(f)
	goto b
g:
	s = float64(0)
	if i == 0 {
		e = s
		goto b
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = U
	A = Fn10003(m, a+224)
	b = m.M
	if A == 0 {
		e = s
		goto b
	}
	goto d
h:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ar
	Fn8796(m, a+288, a+32)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = at
	goto e
i:
	am = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = an
	Fn8760(m, a+288, a+16)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	goto e
j:
	if base.I32_wrap_i64(q) != 1 {
		f = 0
		goto f
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(t) == 0)
	goto f
}
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, n, c, d, P, e, j, Q, o, p, q, R, S int32
	var T, r, f, U, g, k, V, s, t, u, W, X, v, h, Y, i int32
	var l, Z, w, x, y, aa, ab, ac int32
	var z, ad, ae, af, ag, ah, ai, aj, ak, A, B, al, am, an, ao, ap int64
	var aq, ar, as, at, au, C, D, E, F, av, aw, ax, ay, az, aA, G int64
	var H, I, J, aB, aC, aD, aE, K int64
	var aF, aG, aH, aI, aJ, aK float64
	L = m.G0
	b = L - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = P
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[22])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + Q
	p = j & 65535
	q = p << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	aG = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aG
i:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn10157(m, b+288, b+192, 156064, 3918192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn9876(m, b+272, b+176, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = U
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[23])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + V
	t = k & 65535
	u = t << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	aI = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aI
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	E = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn9870(m, b+272, b+96, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Y
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[24])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + Z
	x = l & 65535
	y = x << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	aK = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aK
q:
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		goto r
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
s:
	m.G0 = b + 2368
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aF)
	goto g
c:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	Fn9162(m, b+272, b+208, 443768, 3918120)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aH)
	goto k
d:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn9162(m, b+272, b+112, 444056, 3918264)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aJ)
	goto o
e:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9162(m, b+272, b+48, 444056, 3918336)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto q
r:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto s
}
func Fn2648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, u, v, w, e, d, i, x, y, z, j, A, B, C int32
	var D, E, F int32
	var f, G, H, k, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, l int64
	var n, g, ak, al, c, o, p, q, am, an, ao, ap, aq, ar, r int64
	var h, as, at, au, av float64
	s = m.G0
	b = s - 2528
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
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
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn2646(m, b+2496, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	e = w + l1
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = h
	k = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if k != 1 {
		goto e
	}
	if d != 1 {
		goto b
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.F64_eq(as, h) != 0 {
		goto c
	}
b:
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if R&4294967167 != 67 {
		goto f
	}
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = T
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	au = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	av = *(*float64)(unsafe.Add(a, uint32(e)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = av
	if j&127 != 67 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
i:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	Fn2646(m, b+432, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if af&4294967167 != 67 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
k:
	l = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = n
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4683581434500218880
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4683580334988591104
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 4683583083767660544
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	Fn10143(m, b+416, 7, b+288)
	a = m.M
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	q = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn9125(m, b+272, b+64, b+48, b+32, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn10015(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto l
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
m:
	m.G0 = b + 2528
	return
e:
	i = base.I32_wrap_i64(k)
	if i&-129 != 67 {
		goto n
	}
	if d&127 == 67 {
		goto o
	}
n:
	if i != d {
		goto b
	}
	if d != 4 {
		goto p
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	x = Fn10146(m, b+192, b+176)
	a = m.M
	if x == 0 {
		goto c
	}
	goto b
p:
	at = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.I32_trunc_sat_f64_u(at) == base.I32_trunc_sat_f64_u(h) {
		goto c
	}
	goto b
o:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	y = Fn10130(m, b+160, b+144)
	a = m.M
	if y == 0 {
		goto b
	}
	goto c
f:
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn9072(m, b+2512, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	Fn9072(m, b+400, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn9072(m, b+400, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
l:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto m
}
func Fn3035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, I, g, h, J, K, L, N, O int32
	var P, Q, R, i, j, S, T, U, V int32
	var c, W, X, Y, Z, k, aa, ab, l, n, ac, ad, ae, af, ag, ah int64
	var ai, aj, o, ak, al, am, f, an, ao, ap, p, q, aq, ar, as, at int64
	var au, av int64
	var aw, r, s, t, u, d, v, ax, w, x, y, z, A, e float64
	B = m.G0
	b = B - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Fn10157(m, b+352, b+208, 146936, 4257816)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if F != 72 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(aw))))
	s = base.F64_convert_i32_u(H)
h:
	g = base.F64_eq(s, float64(1))
	if g != 0 {
		goto e
	}
	if g != 0 {
		goto i
	}
	t = float64(0)
j:
	d = t
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	v = float64(0)
	if base.F64_gt(d, v)|base.F64_lt(d, v) != 0 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn10157(m, b+256, b+96, 146936, 4258032)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	if base.I32_wrap_i64(o) != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(ax))))
	w = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = w
	y = w
m:
	i = base.F64_eq(y, float64(2))
	if i != 0 {
		goto f
	}
	if i != 0 {
		goto n
	}
	z = float64(0)
o:
	e = z
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
k:
	m.G0 = b + 2416
	return
a:
	return
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	Fn10157(m, l0, b+176, 146936, 4257888)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn9878(m, b+336, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn10157(m, b+320, b+128, 97528, 4257960)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	N = Fn10129(m, b+112, 104624, 24)
	a = m.M
	d = base.F64_convert_i32_s(N)
	goto b
p:
	if base.I32_wrap_i64(k) != 1 {
		d = float64(0)
		goto b
	}
	h = base.I32_trunc_sat_f64_u(r)
	if h == 1 {
		goto e
	}
	if h == 1 {
		goto q
	}
	u = float64(0)
r:
	d = u
	goto b
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn9872(m, b+256, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if k != 1 {
		goto p
	}
	s = r
	goto h
i:
	t = float64(1)
	goto j
q:
	u = float64(1)
	goto r
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn10157(m, b+304, b+64, 146936, 4258104)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	aq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	Fn9878(m, b+288, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	Fn10157(m, b+272, b+16, 97528, 4258176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	V = Fn10129(m, b, 104624, 24)
	a = m.M
	e = base.F64_convert_i32_s(V)
	goto c
s:
	if base.I32_wrap_i64(f) != 1 {
		e = float64(0)
		goto c
	}
	j = base.I32_trunc_sat_f64_u(x)
	if j == 2 {
		goto f
	}
	if j == 2 {
		goto t
	}
	A = float64(0)
u:
	e = A
	goto c
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn9872(m, b+256, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if f != 1 {
		goto s
	}
	y = x
	goto m
n:
	z = float64(1)
	goto o
t:
	A = float64(1)
	goto u
}
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, f, w, x, y, z, A, e, B, C, D int32
	var E, F, G, H, I int32
	var c, k, J, l, K, g, L, N, O, P, h, Q, R, S, T, U int64
	var V, n, W, o, X, i, Y, Z, aa, ab, d, ac, ad, ae, af, p int64
	var j, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, q int64
	var ar, as, at, au, av, aw float64
	r = m.G0
	b = r - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if u != 0 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto e
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	f = v + l1
	as = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = as
	k = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	Fn10157(m, b+560, b+352, 509640, 4440120)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = at
	l = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	Fn10157(m, b+512, b+336, 483128, 4440192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	L = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn9870(m, b+496, b+320, b+304, b+288)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	Fn9876(m, b+432, b+272, b+256, b+240, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
b:
	m.G0 = b + 2640
	return
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	e = A + l1
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B != 6 {
		goto h
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	au = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn10157(m, b+544, b+128, 509640, 4440264)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	av = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn10157(m, b+496, b+112, 483128, 4440336)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn9870(m, b+480, b+96, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn9876(m, b+576, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
h:
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	aw = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aw
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	Fn9870(m, b+544, b+208, b+192, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != 0 {
		aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
		am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
		Fn10004(m, l0, b+160, b+144)
		a = m.M
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
g:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto b
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var S, b, T, U, V, q, W, X, Y int32
	var Z, c, d, e, f, g, h float64
	var r, aa, i, s, t, u, v, ab, j, w, x, y, z, ac, k, A int64
	var B, C, D, ad, l, E, F, G, H, ae, n, I, J, K, L, af int64
	var o, N, O, P, Q, ag, p, ah, ai, aj, ak, al, am, an, ao, R int64
	S = m.G0
	b = S - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+192)) < 131073 {
		goto h
	}
	Fn8678(m, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	q = V + l1
	Z = *(*float64)(unsafe.Add(a, uint32(q)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Z
	r = int64(*(*uint8)(unsafe.Add(a, uint32(q)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn10157(m, b+160, b+48, 430616, 4201512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	c = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	u = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(u) {
		goto p
	}
	v = u
q:
	j = v
i:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	d = *(*float64)(unsafe.Add(a, uint32(l5)))
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto c
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto s
	}
	z = y
t:
	k = z
j:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	e = *(*float64)(unsafe.Add(a, uint32(l6)))
	A = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	B = A + -1
	if 3 < uint64(B) {
		goto d
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto u
	}
	C = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(C) {
		goto v
	}
	D = C
w:
	l = D
k:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	f = *(*float64)(unsafe.Add(a, uint32(l7)))
	E = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	F = E + -1
	if 3 < uint64(F) {
		goto e
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto x
	}
	G = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(G) {
		goto y
	}
	H = G
z:
	n = H
l:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	g = *(*float64)(unsafe.Add(a, uint32(l8)))
	I = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	J = I + -1
	if 3 < uint64(J) {
		goto f
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto A
	}
	K = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(K) {
		goto B
	}
	L = K
C:
	o = L
m:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	h = *(*float64)(unsafe.Add(a, uint32(l9)))
	N = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto g
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto D
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto E
	}
	Q = P
F:
	p = Q
n:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn9895(m, b+64, b+32, b+16, b, 6, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto G
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
H:
	m.G0 = b + 2240
	return
a:
	return
b:
	j = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto i
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
I:
	ab = Fn9997(m, c)
	a = m.M
	j = ab
	goto i
p:
	v = 9221120237041090560
	goto q
c:
	k = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
r:
	if base.F64_ge(d, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
J:
	ac = Fn9997(m, d)
	a = m.M
	k = ac
	goto j
s:
	z = 9221120237041090560
	goto t
d:
	l = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
u:
	if base.F64_ge(e, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
K:
	ad = Fn9997(m, e)
	a = m.M
	l = ad
	goto k
v:
	D = 9221120237041090560
	goto w
e:
	n = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
x:
	if base.F64_ge(f, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	ae = Fn9997(m, f)
	a = m.M
	n = ae
	goto l
y:
	H = 9221120237041090560
	goto z
f:
	o = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto m
A:
	if base.F64_ge(g, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
M:
	af = Fn9997(m, g)
	a = m.M
	o = af
	goto m
B:
	L = 9221120237041090560
	goto C
g:
	p = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
D:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto g
	}
N:
	ag = Fn9997(m, h)
	a = m.M
	p = ag
	goto n
E:
	Q = 9221120237041090560
	goto F
G:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto H
}
func Fn4321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, h, d, e, G, f, g, H, i int32
	var j, k, I, J, K, L, l, N, O, P, Q int32
	var c, R, S, n, T, U, V, W, o, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, p, q, aj, ak, al, am, an, ao, r, ap, aq int64
	var ar, s, t, as, at, au, av, aw, ax, ay, az, aA, aB, u int64
	var v, w, x, y, aC, aD, aE float64
	z = m.G0
	b = z - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	Fn10157(m, b+416, b+272, 127048, 3559848)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(n+-1) {
		goto g
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+416))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto c
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	l = L + l1
	aE = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aE
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	Fn10157(m, b+368, b+112, 376, 3560136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn8763(m, b+304, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 4688812773386223616
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	Fn9218(m, b+352, b+80, b+64, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn9870(m, b+336, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2480
	return
a:
	return
c:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	Fn10157(m, b+400, b+240, 111736, 3559920)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(o+-1) {
		goto i
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+400))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
j:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto k
	}
	e = h
l:
	if e == 0 {
		f = h
		goto m
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = G
m:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[25])))
	if int32(uint32(g)>>16) != f {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + H
	j = g & 65535
	k = j << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	aD = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aD
f:
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	Fn10157(m, b+352, b+192, 111736, 3560064)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	q = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn9876(m, b+336, b+176, b+160, b+144, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
g:
	if n == 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	D = Fn10003(m, b+256)
	a = m.M
	if D != 0 {
		goto b
	}
	goto c
i:
	if o == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	F = Fn10003(m, b+224)
	a = m.M
	if F == 0 {
		goto b
	}
	goto j
k:
	e = base.I32_trunc_sat_f64_u(aC)
	goto l
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	Fn9162(m, b+336, b+208, 270080, 3559992)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4333(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, N, q, c, e, O, f, k, P, r, s, t, Q, R int32
	var u, g, S, h, l, T, v, w, x, U, V, y, i, W, j, n int32
	var X, z, A, B, Y, Z, aa, ab int32
	var d, ac, ad, ae, af, C, D, o, ag, ah, ai, aj, E, F, ak, al int64
	var p, am, G, an, ao, ap, aq, H, I, ar, as, at, au, av, aw, ax int64
	var ay, az, aA int64
	var aB, aC, J, aD, aE, aF, aG, aH float64
	K = m.G0
	b = K - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto h
	}
	e = q
i:
	if e == 0 {
		f = q
		goto j
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = O
j:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + P
	s = k & 65535
	t = s << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	aC = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aC
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn10157(m, b+224, b+128, 429336, 4192224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if o == 0 {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if o != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto d
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = J
m:
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	if p == 0 {
		goto n
	}
	if p != 7 {
		goto e
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aF) != 0 {
		goto e
	}
n:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto p
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn10004(m, l0, b+16, b)
	a = m.M
q:
	m.G0 = b + 2320
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aB)
	goto i
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	Fn9162(m, b+208, b+144, 455032, 4192152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto k
d:
	u = 0
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ag == 7 {
		goto r
	}
	g = u
s:
	if g == 0 {
		h = u
		goto t
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = S
t:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[27])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + T
	w = l & 65535
	x = w << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	aE = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aE
u:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn10157(m, b+176, b+96, 429384, 4192368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	goto m
r:
	g = base.I32_trunc_sat_f64_u(aD)
	goto s
f:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	Fn9162(m, b+208, b+112, 455032, 4192296)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
e:
	y = 0
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if an == 7 {
		goto v
	}
	i = y
w:
	if i == 0 {
		j = y
		goto x
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = W
x:
	if j == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[28])))
	if int32(uint32(n)>>16) != j {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + X
	A = n & 65535
	B = A << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	aH = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aH
y:
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn10157(m, b+208, b+64, 97528, 4192512)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn9889(m, b+240, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
v:
	i = base.I32_trunc_sat_f64_u(aG)
	goto w
g:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	Fn9162(m, b+160, b+80, 214592, 4192440)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto y
p:
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto q
}
func Fn4475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, S, T, p, c, q, e, U int32
	var f, j, V, r, s, t, W, X, k, u, d, Y, g, l, Z, v int32
	var w, x, y, aa, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, n, z, A, aj, ak, al, am, B, an int64
	var ao, ap, aq, ar, as, i, at, au, av, o, aw, ax, ay, C, az, aA int64
	var aB, aC, D int64
	var E, aD, F, G, aE, H, I, aF float64
	J = m.G0
	b = J - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn10157(m, b+272, b+176, 431216, 3699600)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	Fn9067(m, b+2352, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	E = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = E
	if base.I32_wrap_i64(n) != 4 {
		goto g
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn9085(m, b+224, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn9070(m, b+208, 1, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if S == 0 {
		goto i
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn9166(m, b+2352, b+80, 431216, b+64, 3699672, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(G)
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == 7 {
		goto j
	}
	e = p
k:
	if e == 0 {
		f = p
		goto l
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = U
l:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + V
	s = j & 65535
	t = s << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = at
	aE = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = aE
m:
	o = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	if 1 < uint64(o+-1) {
		goto n
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+272))
	I = float64(0)
	k = base.F64_gt(H, I) | base.F64_lt(H, I)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(k)
	if base.I32_wrap_i64(i) == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = G
	u = 0
	if i == 7 {
		goto p
	}
	d = u
q:
	if d == 0 {
		g = u
		goto r
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = Y
r:
	if g == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[30])))
	if int32(uint32(l)>>16) != g {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+264))
	Z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	v = c + Z
	w = l & 65535
	x = 3
	y = w << (uint(x) % 32)
	aF = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(v+y+l&65528)+8)) = aF
	*(*uint8)(unsafe.Add(a, uint32(v+w+y&524224))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < uint32(x) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2368
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4607182418800017408
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	if n == B {
		F = E
		goto s
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn9067(m, b+2352, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	F = aD
s:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(F, float64(-1))
	goto h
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
j:
	e = q
	goto k
d:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	Fn9162(m, b+2352, b+48, 431216, 3699744)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
n:
	if base.B2i32(o == 0) != 0 {
		k = 0
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	X = Fn10003(m, b+32)
	a = m.M
	k = X
	goto e
p:
	d = q
	goto q
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	Fn9166(m, b+2352, b+16, 431200, b, 3699816, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, J, g, c, K, L, N, O, P, Q, R, S int32
	var n, u, T, U, V, W int32
	var f, v, w, X, Y, x, y, Z, aa, ab, ac, z, o, ad, ae, p int64
	var af, k, ag, ah, q, r, ai, aj, ak, al, am, an, h, ao, ap, i int64
	var A, aq, ar, d int64
	var as, at, s, B, C, j, au, av, l, t, D, E, e float64
	F = m.G0
	b = F - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, I, 7)
	a = m.M
	c = J + g
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = as
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = at
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto g
	}
	Fn10056(m, g)
	a = m.M
g:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn10157(m, b+256, b+176, 443848, 3956064)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(x+-1) {
		goto h
	}
	s = float64(0)
	B = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_gt(B, s)|base.F64_lt(B, s) == 1 {
		goto d
	}
	E = s
i:
	d = 7
	e = E
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2336
	return
b:
	return
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn10157(m, b+240, b+144, 128016, 3956136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = float64(0)
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if z == 0 {
		E = j
		goto i
	}
	o = 7
	if z != o {
		goto j
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(au) == 0 {
		d = o
		e = j
		goto a
	}
j:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn10157(m, b+2320, b+128, 128040, 3956208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	af = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	if p == 0 {
		d = o
		e = j
		goto a
	}
	k = 7
	if p != k {
		goto k
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(av) == 0 {
		d = k
		e = j
		goto a
	}
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn10157(m, b+2320, b+112, 443848, 3956280)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn10157(m, b+224, b+96, 448288, 3956352)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	Fn9870(m, b+2320, b+80, b+64, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = l
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto l
	}
	Fn10056(m, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = l
e:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	S = Fn10003(m, b+32)
	a = m.M
	if S == 0 {
		d = k
		e = j
		goto a
	}
m:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(n)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	T = Fn10113(m, u+3273, g)
	a = m.M
	U = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	D = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = D
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = D
	Fn10056(m, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	aq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	Fn9881(m, b+2320, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = Fn10113(m, u+3274, g)
	a = m.M
	d = A
	e = base.F64_convert_i32_u(W)
	goto a
h:
	y = 7
	C = float64(0)
	if x == 0 {
		d = y
		e = C
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	L = Fn10003(m, b+160)
	a = m.M
	if L == 0 {
		d = y
		e = C
		goto a
	}
	goto d
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h
	if 1 < uint64(h+-1) {
		goto n
	}
	t = float64(0)
	if base.F64_gt(l, t)|base.F64_lt(l, t) == 1 {
		goto m
	}
	d = k
	e = t
	goto a
n:
	if h == 0 {
		d = k
		e = j
		goto a
	}
	goto e
	goto e
}
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, f, w, x, y, z, A, e, B, C, D int32
	var E, F, G, H, I int32
	var c, k, J, l, K, g, L, N, O, P, h, Q, R, S, T, U int64
	var V, n, W, o, X, i, Y, Z, aa, ab, d, ac, ad, ae, af, p int64
	var j, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, q int64
	var ar, as, at, au, av, aw float64
	r = m.G0
	b = r - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if u != 0 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto e
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	f = v + l1
	as = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = as
	k = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	J = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	Fn10157(m, b+560, b+352, 509640, 4440912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = at
	l = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	Fn10157(m, b+512, b+336, 483128, 4440984)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	L = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn9870(m, b+496, b+320, b+304, b+288)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	Fn9876(m, b+432, b+272, b+256, b+240, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
b:
	m.G0 = b + 2640
	return
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	e = A + l1
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B != 6 {
		goto h
	}
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	au = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn10157(m, b+544, b+128, 509640, 4441056)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	av = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn10157(m, b+496, b+112, 483128, 4441128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn9870(m, b+480, b+96, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn9876(m, b+576, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
h:
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	aw = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aw
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	Fn9870(m, b+544, b+208, b+192, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != 0 {
		aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
		am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
		Fn10004(m, l0, b+160, b+144)
		a = m.M
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
g:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto b
}
func Fn4784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, f, d, g, h, r, s, i, t, u, v, w, x int32
	var y, z, A, B, C, D, E int32
	var c, j, e, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, k, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az int64
	var aA, aB, l, n float64
	o = m.G0
	b = o - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 1)
	a = m.M
	g = f + d
	aA = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aA
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e == 0 {
		goto d
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = base.I32_trunc_sat_f64_u(aB)
	if e != 7 {
		goto i
	}
	if h == 0 {
		goto d
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = Fn10113(m, r+3776, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(s)
	i = base.I32_wrap_i64(e)
	if i == 81 {
		goto j
	}
	if i != 72 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	if t == 0 {
		goto l
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn10157(m, b+352, b+176, 435952, 4216920)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn9870(m, b+368, b+160, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
m:
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
e:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2464
	return
a:
	return
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	goto e
b:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn9055(m, b+368, b+208, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 97192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn10157(m, b+336, b+80, 435952, 6238608)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	Fn9870(m, b+384, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
j:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	Fn8778(m, b+320, b+304)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(k+-1) {
		goto p
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto g
	}
	goto b
l:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	Fn8739(m, b+368, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto m
g:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn10157(m, b+352, b+272, 435952, 4216992)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn9870(m, b+368, b+256, b+240, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
p:
	if k == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	x = Fn10003(m, b+288)
	a = m.M
	if x == 0 {
		goto b
	}
	goto g
n:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto o
}
func Fn4881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, f, d, g, h, r, s, i, t, u, v, w, x int32
	var y, z, A, B, C, D, E int32
	var c, j, e, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, k, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az int64
	var aA, aB, l, n float64
	o = m.G0
	b = o - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 1)
	a = m.M
	g = f + d
	aA = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aA
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e == 0 {
		goto d
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = base.I32_trunc_sat_f64_u(aB)
	if e != 7 {
		goto i
	}
	if h == 0 {
		goto d
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = Fn10113(m, r+3778, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(s)
	i = base.I32_wrap_i64(e)
	if i == 81 {
		goto j
	}
	if i != 72 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	if t == 0 {
		goto l
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	Fn10157(m, b+352, b+176, 435952, 4217208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn9870(m, b+368, b+160, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
m:
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
e:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2464
	return
a:
	return
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	goto e
b:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn9055(m, b+368, b+208, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 97192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn10157(m, b+336, b+80, 435952, 6238680)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	Fn9870(m, b+384, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
j:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	Fn8778(m, b+320, b+304)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(k+-1) {
		goto p
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto g
	}
	goto b
l:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	Fn8739(m, b+368, b+112, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto m
g:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn10157(m, b+352, b+272, 435952, 4217280)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn9870(m, b+368, b+256, b+240, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
p:
	if k == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	x = Fn10003(m, b+288)
	a = m.M
	if x == 0 {
		goto b
	}
	goto g
n:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto o
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var P, r, f, Q, g, k, R, s, t, u, S, T, v, h, U, i int32
	var l, V, w, x, y, W, X, Y, Z int32
	var z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, A, B, C, D, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, E, F, aC, aD, aE, aF, aG, aH, G int64
	var aI, aJ, aK, aL, aM, aN float64
	H = m.G0
	b = H - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[31])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	aJ = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aJ
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10157(m, b+256, b+192, 127160, 3872688)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Q
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[32])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + R
	t = k & 65535
	u = t << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aL = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aL
m:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn9870(m, b+240, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[33])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + V
	x = l & 65535
	y = x << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aN = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aN
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn10157(m, b+240, b+48, 131176, 3872904)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto r
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aI)
	goto g
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn9162(m, b+240, b+208, 443768, 3872616)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aK)
	goto k
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9162(m, b+240, b+128, 444056, 3872760)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aM)
	goto o
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn9162(m, b+240, b+64, 443768, 3872832)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto s
}
func Fn4994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, u, v, i, w, x, y, z, A, B, d, j int32
	var C, D, E, e, k, F, G, H, I, J int32
	var c, K, L, N, O, l, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, f, n, ae, af, o, ag, ah, ai, aj, ak, p int64
	var al, am, an, ao, ap, g, h, aq, ar, as, at, au, av int64
	var aw, ax, ay, az float64
	q = m.G0
	b = q - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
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
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	Fn10157(m, b+432, b+304, 743256, 5626680)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	u = Fn10129(m, b+288, 683032, 8)
	a = m.M
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	i = v + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aw = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Fn10157(m, b+384, b+272, 721248, 5626752)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	Fn10157(m, b+368, b+256, 721928, 5626824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	Fn10157(m, b+336, b+240, 455464, 5626896)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	Fn9876(m, l0, b+224, b+208, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	m.G0 = b + 2496
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn10157(m, b+320, b+160, 3152, 5626968)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	if base.I32_wrap_i64(f) == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	e = B
c:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	k = e + l1
	az = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = az
	p = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn10157(m, b+400, b+96, 721248, 5627184)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn10157(m, b+384, b+80, 721928, 5627256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn10157(m, b+320, b+64, 455464, 5627328)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
g:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(ax) != 0 {
		e = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	j = d + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	ay = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	Fn10157(m, b+352, b+144, 721296, 5627040)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if D == 0 {
		goto f
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn9166(m, b+336, b+128, 3152, b+112, 5627112, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = d
	goto c
}
func Fn5085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var P, r, f, Q, g, k, R, s, t, u, S, T, v, h, U, i int32
	var l, V, w, x, y, W, X, Y, Z int32
	var z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, A, B, C, D, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, E, F, aC, aD, aE, aF, aG, aH, G int64
	var aI, aJ, aK, aL, aM, aN float64
	H = m.G0
	b = H - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[34])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	aJ = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aJ
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10157(m, b+256, b+192, 111672, 3806808)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Q
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[35])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + R
	t = k & 65535
	u = t << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aL = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aL
m:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn9870(m, b+240, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[36])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + V
	x = l & 65535
	y = x << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aN = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aN
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn10157(m, b+240, b+48, 111688, 3807024)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto r
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aI)
	goto g
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn9162(m, b+240, b+208, 443768, 3806736)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aK)
	goto k
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9162(m, b+240, b+128, 444056, 3806880)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aM)
	goto o
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn9162(m, b+240, b+64, 443768, 3806952)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto s
}
func Fn5119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, l, f, c, g, G, o, H, I, J, K, L, N int32
	var O, P, e, p, q, Q, R, S, r, s, T, U, V, n, h, W int32
	var X, Y int32
	var d, Z, aa, t, ab, ac, ad, u, v, ae, af, ag, ah, ai, aj, ak int64
	var al, w, i, am, an, ao, x, y, z, ap, j, aq, ar, A, as, at int64
	var au, B int64
	var av, aw, C, k float64
	D = m.G0
	b = D - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	l = 2
	f = Fn10114(m, l1, l)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	Fn9120(m, b+432, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(b)+432))
	g = c + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(G)
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if o != 0 {
		goto c
	}
	H = Fn10115(m, 211208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(H)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	Fn9394(m, b+352, b+240, 2189040, b+224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn9304(m, b+352, b+208, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	L = Fn10113(m, K+1139, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	goto d
e:
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	Fn9166(m, b+448, b+160, 6328, b+144, 2923440, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	e = c + f
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(p)
	q = c + p
	w = int64(*(*uint8)(unsafe.Add(a, uint32(q)+368)))
	aw = *(*float64)(unsafe.Add(a, uint32(q)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aw
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	am = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn9881(m, b+400, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn10115(m, 211272)
	a = m.M
	S = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(S)
	C = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
	Fn10056(m, f)
	a = m.M
	r = 0
	s = Fn10106(m, r, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+s))) = r
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn10157(m, b+352, b+96, 126864, 2923512)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = k
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn9212(m, b+352, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	n = Fn10049(m, V, 72)
	a = m.M
	h = c + n
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -536561674220608
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(n)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn9301(m, b+352, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = k
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	Fn9212(m, b+352, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = k
	Fn10056(m, f)
	a = m.M
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2512
	return
}
func Fn5302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, h, A, f, i, B, C, k, e, l, D, E, F int32
	var G, j, g, H, I, J, K, L, n, d, N, o, O, P, Q int32
	var c, p, q, r, s, R, S, T, U, V, W, t, X, Y, Z, aa int64
	var ab, u, ac, ad, ae, af, ag, ah, v, ai, aj, ak, al, am, an, ao int64
	var ap, aq int64
	var ar, as, at, au, av, w, aw float64
	x = m.G0
	b = x - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	h = Fn10114(m, l1, 2)
	a = m.M
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	r = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	Fn9121(m, l0, b+208, b+192, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + f
	ar = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ar
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto c
	}
	Fn10056(m, h)
	a = m.M
c:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn10157(m, b+368, b+160, 268120, 4555176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	Fn10157(m, b+352, b+144, 317016, 4555248)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	at = *(*float64)(unsafe.Add(a, uint32(b)+352))
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	k = 2
	Fn9120(m, b+336, k)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(b)+336))
	e = f + base.I32_trunc_sat_f64_u(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = as
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = at
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if l != 0 {
		goto d
	}
	D = Fn10115(m, 596768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(D)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	Fn9394(m, b+240, b+128, 2350536, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn5304(m, b+240, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+240))
	u = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = av
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto f
	}
	Fn10056(m, h)
	a = m.M
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn10157(m, b+240, b+80, 217536, 4555320)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	j = 0
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	H = Fn10113(m, g+7532, j)
	a = m.M
	I = Fn10113(m, g+7533, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	w = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = w
	J = Fn10113(m, g+7534, j)
	a = m.M
	K = Fn10113(m, g+7535, j)
	a = m.M
	L = Fn10113(m, g+7536, h)
	a = m.M
	n = 5
	Fn9120(m, b+320, n)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = f + base.I32_trunc_sat_f64_u(aw)
	N = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = 101058054
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = base.F64_convert_i32_u(L)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	if o != 0 {
		goto g
	}
	O = Fn10115(m, 596840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(O)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn9394(m, b+240, b+64, 2350608, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(l)
	goto e
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto h
}
func Fn5375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, j, F, e, c, G, H, I, k, J, K, L int32
	var l, N, O, P, n, Q, R, S, o, T, U, g, V, W, X int32
	var f, Y, h, Z, aa, p, ab, ac, q, r, ad, ae, s, t, af, ag int64
	var u, v, w, ah, ai, x, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay int64
	var y, az, z, A, i, d float64
	B = m.G0
	b = B - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+368)) < 131073 {
		goto e
	}
	Fn8678(m, b+368)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_wrap_i64(h)
h:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	Fn10157(m, b+336, b+224, 97528, 3984432)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if e|128 != 195 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = E + base.I32_trunc_sat_f64_u(az)
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	switch G + -19 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	d = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2416
	return
c:
	return
f:
	d = float64(1)
	goto b
g:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	goto h
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	Fn10157(m, b+320, b+64, 133880, 3984504)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto g
m:
	if base.I32_trunc_sat_f64_u(z) != base.I32_trunc_sat_f64_u(y) {
		d = i
		goto b
	}
	goto d
n:
	g = base.I32_wrap_i64(v)
	if g&-129 != 67 {
		goto o
	}
	if j&-129 == 67 {
		goto p
	}
o:
	i = float64(0)
	if g != j {
		d = i
		goto b
	}
	if g != 4 {
		goto m
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	V = Fn10146(m, b+128, b+112)
	a = m.M
	if V != 0 {
		d = i
		goto b
	}
	goto d
i:
	if e != 195 {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = R
r:
	if o != 84 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	x = 4681788680791130112
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	T = Fn10130(m, b+208, b+192)
	a = m.M
	if T == 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	Fn10157(m, b+240, b+176, 133880, 3984576)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	goto g
l:
	if e != 195 {
		goto s
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = O
t:
	if n != 84 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	u = 4681786481767874560
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	Q = Fn10130(m, b+160, b+144)
	a = m.M
	if Q == 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if v != 1 {
		goto n
	}
	A = float64(0)
	if h != 1 {
		d = A
		goto b
	}
	if base.F64_eq(z, y) != 0 {
		goto d
	}
	d = A
	goto b
k:
	if e != 195 {
		goto u
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = K
v:
	if l != 79 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	s = 4681778235430666240
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	N = Fn10130(m, b+48, b+32)
	a = m.M
	if N != 0 {
		goto f
	}
	goto a
j:
	if e != 195 {
		goto w
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = H
x:
	if k != 79 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	q = 4681781533965549568
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	J = Fn10130(m, b+16, b)
	a = m.M
	if J == 0 {
		goto a
	}
	goto f
w:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = I
	goto x
u:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = L
	goto v
s:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = P
	goto t
q:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = S
	goto r
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	W = Fn10130(m, b+96, b+80)
	a = m.M
	if W != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn5925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, E, c, k, F, l, d, G, n, H, o, I int32
	var J, K, e, p, L, q, f, N, r, O, s, i, P int32
	var g, Q, R, S, T, U, t, V, W, X, Y, j, Z, aa, ab, u int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, v, am, an, ao, ap, w int64
	var x, h, aq, ar int64
	var as, at, au, y, av, aw, ax, ay, az, z float64
	A = m.G0
	b = A - 2416
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D != 0 {
		goto c
	}
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(as) != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	c = E + l1
	at = *(*float64)(unsafe.Add(a, uint32(c)+536))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = at
	if k&127 != 67 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
f:
	au = *(*float64)(unsafe.Add(a, uint32(b)+304))
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+560)))
	t = base.I64_extend_i32_u(l)
	y = *(*float64)(unsafe.Add(a, uint32(c)+552))
	if t&127 != 67 {
		goto g
	}
	d = -32
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if G != base.I32_trunc_sat_f64_u(y) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = 0
i:
	n = d + 4
	if n != 0 {
		d = n
		goto h
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = t & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = y
	if l&127 != 67 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
k:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 0
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	av = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4693143543529603072
	o = b + 336
	Fn10143(m, o, 5, b+224)
	a = m.M
	i = o
l:
	aq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn5927(m, l0, l1, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = b + 2416
		return
	}
a:
	return
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn5926(m, b+2400, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = aw
	if u&4294967167 != 67 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
n:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	e = K + l1
	ay = *(*float64)(unsafe.Add(a, uint32(e)+536))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = ay
	if p&127 != 67 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
p:
	az = *(*float64)(unsafe.Add(a, uint32(b)+304))
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+560)))
	v = base.I64_extend_i32_u(q)
	z = *(*float64)(unsafe.Add(a, uint32(e)+552))
	if v&127 != 67 {
		goto q
	}
	f = -32
r:
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	if N != base.I32_trunc_sat_f64_u(z) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = 0
s:
	r = f + 4
	if r != 0 {
		f = r
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = v & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = z
	if q&127 != 67 {
		goto t
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4693145467674951680
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4693143887126986752
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	s = b + 320
	Fn10143(m, s, 7, b+112)
	a = m.M
	i = s
	goto l
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn9072(m, b+304, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
j:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn9072(m, b+304, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
m:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	Fn9072(m, b+304, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto n
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn9072(m, b+304, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
t:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn9072(m, b+304, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6110(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, P, b, r, i, j, s, Q, R, f, k, t, S, T, u, v int32
	var U, V, w, l, n, e, x, W, X, y, Y, z, Z, A, B, c int32
	var d, C, aa, D, ab, ac, ad, o, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, E, F, p, G, H, ap, q, aq, ar, as int32
	var g, I, J, at, au, av, aw, ax, ay, az, K, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, L, aO, aP, aQ int64
	var aR, N, O, aS float64
	_, _, _, _, _, _ = T, V, W, ae, ag, ai
	h = 0
	P = m.G0
	b = P - 2352
	m.G0 = b
	r = -1
	i = h
	j = h
	s = h
j:
	if r == 1 {
		c = i
		d = j
		C = s
		goto c
	}
	if 33030144 <= uint32(b+288) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+288)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = j
	Fn8678(m, b+288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	I = 37
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(l1)
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	k = f + l1
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(t)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+t)+3968)))
	if S != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
e:
	m.G0 = b + 2352
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto l
a:
	ao = int32(m.ExcTag)
	aQ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ao == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	Fn10015(m, b+88)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
c:
	if C != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	D = c + aa
	J = int64(*(*uint8)(unsafe.Add(a, uint32(D)+3968)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	aR = *(*float64)(unsafe.Add(a, uint32(D)+3960))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	at = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn10157(m, b+224, b+72, 317072, 5454744)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = d
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	Fn9870(m, b+192, b+56, b+40, b+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(K+-1) {
		goto q
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+192))
	O = float64(0)
	o = base.F64_gt(N, O) | base.F64_lt(N, O)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(o)
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = af + -1
	goto e
k:
	T = 0
	u = *(*int32)(unsafe.Add(a, _consts[42]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[42])) = v
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	if u < U {
		z = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = k
	V = 0
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	l = *(*int32)(unsafe.Add(a, _consts[43]))
	if w <= l {
		x = l
		goto r
	}
	n = l
s:
	if n != 0 {
		goto t
	}
	e = 8
u:
	if e < w {
		n = e
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = e
	x = e
r:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[44]))
	y = Fn8674(m, X, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = y
	if y != 0 {
		goto v
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	A = Z + z*164 + -164
	B = b + 188
	if B == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	c = f
	d = k
	C = 0
	goto c
v:
	Y = *(*int32)(unsafe.Add(a, _consts[42]))
	z = Y
	goto g
t:
	e = n << 1
	goto u
w:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = c
	aC = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	ai = 8
	aD = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn10157(m, b+272, b+168, 125304, 5454816)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = d
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	ak = Fn10129(m, b+152, 712408, 16)
	a = m.M
	if ak == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = d
	aI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn10157(m, b+256, b+136, 392, 5454888)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = d
	aK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn9879(m, b+240, b+120, b+104)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if L == 1 {
		goto x
	}
	if base.I32_wrap_i64(L) != 1 {
		goto h
	}
	goto b
q:
	if base.B2i32(K == 0) != 0 {
		o = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = d
	aA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	ad = Fn10003(m, b+8)
	a = m.M
	o = ad
	goto f
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
x:
	aS = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(aS, float64(-1)) != 0 {
		goto b
	}
	goto h
n:
	E = int32(aQ)
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(E+4)))
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	G = b + 188
	H = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if H == 0 {
		goto i
	}
	if G == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if ap == G {
		goto y
	}
	q = 0
z:
	if q != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+2348))
		ar = *(*int32)(unsafe.Add(a, uint32(b)+2344))
		r = q
		i = aq
		j = ar
		s = F
		goto j
	}
	Fn66(m, p, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	q = H
	goto z
}
func Fn6202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, n, c, d, P, e, j, Q, o, p, q, R, S int32
	var T, r, f, U, g, k, V, s, t, u, W, X, v, h, Y, i int32
	var l, Z, w, x, y, aa, ab, ac int32
	var z, ad, ae, af, ag, ah, ai, aj, ak, A, B, al, am, an, ao, ap int64
	var aq, ar, as, at, au, C, D, E, F, av, aw, ax, ay, az, aA, G int64
	var H, I, J, aB, aC, aD, aE, K int64
	var aF, aG, aH, aI, aJ, aK float64
	L = m.G0
	b = L - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = P
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[47])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + Q
	p = j & 65535
	q = p << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	aG = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aG
i:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn10157(m, b+288, b+192, 156064, 3845976)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn9876(m, b+272, b+176, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = U
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[48])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + V
	t = k & 65535
	u = t << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	aI = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aI
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	E = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn9870(m, b+272, b+96, b+80, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Y
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[49])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + Z
	x = l & 65535
	y = x << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	aK = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aK
q:
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		goto r
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
s:
	m.G0 = b + 2368
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aF)
	goto g
c:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	Fn9162(m, b+272, b+208, 443768, 3845904)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aH)
	goto k
d:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn9162(m, b+272, b+112, 444056, 3846048)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aJ)
	goto o
e:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9162(m, b+272, b+48, 444056, 3846120)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto q
r:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto s
}
func Fn6702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var P, r, f, Q, g, k, R, s, t, u, S, T, v, h, U, i int32
	var l, V, w, x, y, W, X, Y, Z int32
	var z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, A, B, C, D, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, E, F, aC, aD, aE, aF, aG, aH, G int64
	var aI, aJ, aK, aL, aM, aN float64
	H = m.G0
	b = H - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[50])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	aJ = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aJ
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10157(m, b+256, b+192, 111656, 3801480)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Q
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[51])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + R
	t = k & 65535
	u = t << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aL = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aL
m:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4687714223831121920
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn9870(m, b+240, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[52])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + V
	x = l & 65535
	y = x << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aN = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aN
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn10157(m, b+240, b+48, 129200, 3801696)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto r
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aI)
	goto g
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn9162(m, b+240, b+208, 443768, 3801408)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aK)
	goto k
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9162(m, b+240, b+128, 241168, 3801552)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aM)
	goto o
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn9162(m, b+240, b+64, 443768, 3801624)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto s
}
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, b, A, B, i, c, C, j, D, E, F, G, H, I, J, K int32
	var L int32
	var d, k, N, l, n, e, O, P, Q, R, o, S, T, U, V, W int64
	var f, p, q, X, Y, Z, aa, ab, ac, ad, ae, af, r, s, g, t int64
	var u, ag, ah, ai, aj, h, v, ak, al, am, an, ao, ap, aq, ar, as int64
	var w int64
	var at, x, y, au, av, aw float64
	z = m.G0
	b = z - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + C
	at = *(*float64)(unsafe.Add(a, uint32(j)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = at
	k = int64(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	Fn10157(m, b+544, b+352, 6328, 2754456)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 4681728207651602432
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	O = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	Fn9876(m, b+496, b+336, b+320, b+304, b+288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(o+-1) {
		goto e
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+496))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto c
	}
d:
	aw = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aw
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn9933(m, b+416, b+64, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto g
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
h:
	m.G0 = b + 2624
	return
a:
	return
c:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	au = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = au
	V = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn10157(m, b+512, b+256, 131160, 2754528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	p = 4683746636122292224
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	Fn9933(m, b+416, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	av = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = av
	ae = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn10157(m, b+416, b+160, 141216, 2754600)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	t = 4684092157651320832
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn9933(m, b+416, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
e:
	if o == 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	F = Fn10003(m, b+272)
	a = m.M
	if F == 0 {
		goto d
	}
	goto c
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto h
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, p, j, c, I, J, q, K, L, h, N, O, P int32
	var Q int32
	var e, k, r, R, S, T, s, U, V, W, t, X, Y, i, u, v int64
	var w, x, Z, l, y, z, A, B, aa, n, C, D, E, ab, o, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var d, ao, ap, aq, ar, f, g float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 3
	Fn9120(m, b+272, p)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = j + base.I32_trunc_sat_f64_u(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	J = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681678179872538624
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	if q != 0 {
		goto i
	}
	K = Fn10115(m, 182304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9394(m, b+224, b+136, 2168592, b+120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	h = j + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ap = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ap
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn10157(m, b+224, b+104, 101016, 2778936)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aq
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	ar = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 162888, 2779008)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	l = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	n = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674191800
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	C = k + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	o = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto t
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto j
b:
	l = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
n:
	if base.F64_ge(g, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	aa = Fn9997(m, g)
	a = m.M
	n = aa
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	o = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	ab = Fn9997(m, d)
	a = m.M
	o = ab
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto u
}
func Fn7124(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var u, a, v, w, x, c, y, e, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L int32
	var N, f, O, d, P, Q, R, S, T, U, g, V, h, i, W, X int64
	var Y, Z, j, aa, ab, ac, k, ad, ae, af, ag, ah, l, ai, n, o int64
	var p, q, aj, ak, r, al, am, an, s, ao, ap, aq, ar, as, t int64
	var at, au, av, aw, ax, ay float64
	_ = z
	u = m.G0
	a = u - 2560
	m.G0 = a
	if 33030144 <= uint32(a+512) {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+512)) < 131073 {
		goto b
	}
	Fn8678(m, a+512)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(b, _consts[1]))
	c = x + l1
	N = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	at = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = N
	au = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = au
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	O = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = O
	Fn10157(m, a+448, a+336, 97168, 5443080)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[17]))
	z = Fn10113(m, e+7278, l1)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	P = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	R = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = U
	Fn7122(m, a+496, a+320, A, a+304, a+288, a+272, a+256)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = av
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	V = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	Fn10157(m, a+480, a+240, 711600, 5443152)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = h
	i = 4694360153145737216
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	W = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Z
	Fn9870(m, a+368, a+224, a+208, a+192)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = aw
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	aa = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aa
	Fn10157(m, a+368, a+176, 711616, 5443224)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ac
	F = Fn10113(m, e+7280, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(F)
	k = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	ad = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ah
	Fn9870(m, a+368, a+160, a+144, a+128)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = ax
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	ai = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ai
	Fn10157(m, a+368, a+112, 711600, 5443368)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = o
	p = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = n
	aj = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ak
	Fn9870(m, a+368, a+96, a+80, a+64)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = ay
	r = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	al = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = al
	Fn10157(m, a+368, a+48, 711616, 5443440)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = an
	K = Fn10113(m, e+7281, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(K)
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	ao = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a))) = as
	Fn9870(m, a+368, a+32, a+16, a)
	b = m.M
	L = m.ExcPending
	if L == 0 {
		t = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(b, uint32(l0))) = t
		m.G0 = a + 2560
		return
	}
a:
	return
}
func Fn7158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, R, q, c, g, S, h, l, T, r, s, t, U int32
	var V, u, e, W, i, n, X, v, w, x, Y, Z, y, aa, z, f int32
	var ab, j, o, ac, A, B, C, D, ad, ae, af int32
	var k, E, ag, ah, p, ai, aj, ak, al, am, an, ao, ap, aq, ar, F int64
	var G, d, H, I, as, J, at, au, av, aw, ax, ay int64
	var K, L, az, aA, aB, N, aC float64
	O = m.G0
	b = O - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(E+-1) {
		goto i
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 436608)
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
d:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ai == 7 {
		goto k
	}
	g = q
l:
	if g == 0 {
		h = q
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = S
m:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[54])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + T
	s = l & 65535
	t = s << 3
	*(*int64)(unsafe.Add(a, uint32(r+t+l&65528)+8)) = 0
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))) = uint8(U)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	u = 0
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if an == 7 {
		goto o
	}
	e = u
p:
	if e == 0 {
		i = u
		goto q
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	i = W
q:
	if i == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[55])))
	if int32(uint32(n)>>16) != i {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + X
	w = n & 65535
	x = w << 3
	*(*int64)(unsafe.Add(a, uint32(v+x+n&65528)+8)) = 0
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))) = uint8(Y)
	Fn10056(m, e)
	a = m.M
r:
	F = 4680778779361017856
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	y = c + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(y)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	aB = *(*float64)(unsafe.Add(a, uint32(y)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aB
	N = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	Fn9513(m, b+256, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = p
	z = 0
	if p == 7 {
		goto s
	}
	f = z
t:
	if f == 0 {
		j = z
		goto u
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	j = ab
u:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[56])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	ac = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + ac
	B = o & 65535
	C = 3
	D = B << (uint(C) % 32)
	aC = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(A+D+o&65528)+8)) = aC
	*(*uint8)(unsafe.Add(a, uint32(A+B+D&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(C) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	m.G0 = b + 2368
	return
i:
	if E == 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	R = Fn10003(m, b+176)
	a = m.M
	if R == 0 {
		goto e
	}
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = base.I32_trunc_sat_f64_u(az)
	goto l
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	Fn9166(m, b+2352, b+160, 125312, b+144, 3749352, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
o:
	e = base.I32_trunc_sat_f64_u(aA)
	goto p
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn9166(m, b+2352, b+128, 177440, b+112, 3749424, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto r
s:
	f = base.I32_trunc_sat_f64_u(N)
	goto t
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn9166(m, b+2352, b+16, 436512, b, 3749496, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, o, c, e, G, f, l, H, p, q, r, I, s int32
	var t, g, J, h, n, K, u, v, w, L, N, O, P, Q, R, i int32
	var j, x, y, S, T, U, V int32
	var d, W, X, Y, Z, k, aa, ab, ac, ad, ae, z, A, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, B, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, C int64
	var aE, aF, aG, aH, aI float64
	D = m.G0
	b = D - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = o
		goto i
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = G
i:
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[57])))
	if int32(uint32(l)>>16) != f {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + H
	q = l & 65535
	r = q << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	aF = *(*float64)(unsafe.Add(a, uint32(p+r+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aF
j:
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	if k == 0 {
		goto e
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+352))
	s = base.I32_trunc_sat_f64_u(aG)
	if k != 7 {
		goto k
	}
	if s == 0 {
		goto e
	}
k:
	t = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto l
	}
	g = t
m:
	if g == 0 {
		h = t
		goto n
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = J
n:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[58])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + K
	v = n & 65535
	w = v << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	aI = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aI
o:
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	Fn9870(m, b+320, b+208, b+192, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if base.I32_wrap_i64(k) != 72 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	if O == 0 {
		goto q
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	Fn10157(m, b+304, b+96, 111680, 2983416)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn9870(m, b+272, b+80, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2416
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aE)
	goto h
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9162(m, b+272, b+240, 261336, 2983272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
e:
	Fn10017(m, 42, 97192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g = base.I32_trunc_sat_f64_u(aH)
	goto m
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	Fn9162(m, b+272, b+224, 261744, 2983344)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto o
p:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	Fn10157(m, b+288, b+160, 111680, 6198432)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn9870(m, b+272, b+144, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
q:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	i = Fn10049(m, R, 72)
	a = m.M
	j = c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	x = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	Fn10109(m, i, y, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(i)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn9301(m, b+272, b+x, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, p, j, c, I, J, q, K, L, h, N, O, P int32
	var Q int32
	var d, k, r, R, S, T, s, U, V, W, t, X, Y, i, u, v int64
	var w, x, Z, l, y, z, A, B, aa, n, C, D, E, ab, o, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var e, ao, ap, aq, ar, f, g float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	e = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 4
	Fn9120(m, b+272, p)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = j + base.I32_trunc_sat_f64_u(ao)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	J = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(J)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681674881337655296
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	if q != 0 {
		goto i
	}
	K = Fn10115(m, 182032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9394(m, b+224, b+136, 2168304, b+120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	h = j + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ap = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ap
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn10157(m, b+224, b+104, 100968, 2777928)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aq
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	ar = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 162888, 2778000)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	l = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	n = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674191800
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	C = k + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	o = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto t
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto j
b:
	l = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
n:
	if base.F64_ge(g, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	aa = Fn9997(m, g)
	a = m.M
	n = aa
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	o = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
q:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	ab = Fn9997(m, e)
	a = m.M
	o = ab
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto u
}
func Fn7457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, p, j, c, I, J, q, K, L, h, N, O, P int32
	var Q int32
	var e, k, r, R, S, T, s, U, V, W, t, X, Y, i, u, v int64
	var w, x, Z, l, y, z, A, B, aa, n, C, D, E, ab, o, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var d, ao, ap, aq, ar, f, g float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 3
	Fn9120(m, b+272, p)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = j + base.I32_trunc_sat_f64_u(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	J = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681683127674863616
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	if q != 0 {
		goto i
	}
	K = Fn10115(m, 181848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9394(m, b+224, b+136, 2168088, b+120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	h = j + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ap = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ap
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn10157(m, b+224, b+104, 101088, 2777208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aq
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	ar = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 111736, 2777280)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	l = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	n = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	C = k + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	o = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto t
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto j
b:
	l = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
n:
	if base.F64_ge(g, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	aa = Fn9997(m, g)
	a = m.M
	n = aa
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	o = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	ab = Fn9997(m, d)
	a = m.M
	o = ab
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto u
}
func Fn7713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, p, j, c, I, J, q, K, L, h, N, O, P int32
	var Q int32
	var d, k, r, R, S, T, s, U, V, W, t, X, Y, i, u, v int64
	var w, x, Z, l, y, z, A, B, aa, n, C, D, E, ab, o, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var e, ao, ap, aq, ar, f, g float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	e = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 4
	Fn9120(m, b+272, p)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = j + base.I32_trunc_sat_f64_u(ao)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	J = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(J)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681676530605096960
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	if q != 0 {
		goto i
	}
	K = Fn10115(m, 182168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9394(m, b+224, b+136, 2168448, b+120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	h = j + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ap = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ap
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn10157(m, b+224, b+104, 100992, 2778432)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aq
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	ar = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 162888, 2778504)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	l = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	n = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674191800
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	C = k + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	o = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto t
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto j
b:
	l = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
n:
	if base.F64_ge(g, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	aa = Fn9997(m, g)
	a = m.M
	n = aa
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	o = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
q:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	ab = Fn9997(m, e)
	a = m.M
	o = ab
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto u
}
func Fn7966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, l, G, H, n, I, e, o, f, J, g, j int32
	var K, p, q, r, L, N, O, P, d, s, h, Q, i, k, R, t int32
	var u, v, S, T, U, V int32
	var c, W, X, w, Y, Z, aa, ab, ac, ad, ae, af, x, y, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, z int64
	var A, B, aI, aJ, aK, aL float64
	C = m.G0
	b = C - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	c = 0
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
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Fn10157(m, b+304, b+192, 134064, 3969168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(w+-1) {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*float64)(unsafe.Add(a, uint32(b)+304))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		e = l
		goto d
	}
	d = l
b:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	s = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto h
	}
	h = s
i:
	if h == 0 {
		i = s
		goto j
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = Q
j:
	if i == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[62])))
	if int32(uint32(k)>>16) != i {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	t = d + R
	u = k & 65535
	v = u << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	aL = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aL
k:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn10157(m, b+256, b+48, 134064, 3969528)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	Fn9870(m, b+208, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto l
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
m:
	m.G0 = b + 2368
	return
a:
	return
d:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	o = 0
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 7 {
		goto n
	}
	f = o
o:
	if f == 0 {
		g = o
		goto p
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = J
p:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[63])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	p = e + K
	q = j & 65535
	r = q << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	aJ = *(*float64)(unsafe.Add(a, uint32(p+r+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aJ
q:
	x = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	Fn10157(m, b+240, b+144, 134064, 3969312)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn10157(m, b+224, b+128, 139248, 3969384)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn9870(m, b+208, b+112, b+96, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = e
	goto b
g:
	if w == 0 {
		G = *(*int32)(unsafe.Add(a, _consts[1]))
		d = G
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	H = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn10003(m, b+176)
	a = m.M
	if I == H {
		d = n
		goto b
	}
	e = n
	goto d
n:
	f = base.I32_trunc_sat_f64_u(aI)
	goto o
f:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn9162(m, b+208, b+160, 443768, 3969240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto q
h:
	h = base.I32_trunc_sat_f64_u(aK)
	goto i
e:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	Fn9162(m, b+208, b+64, 443768, 3969456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
l:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto m
}
func Fn8015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, p, j, c, I, J, q, K, L, h, N, O, P int32
	var Q int32
	var e, k, r, R, S, T, s, U, V, W, t, X, Y, i, u, v int64
	var w, x, Z, l, y, z, A, B, aa, n, C, D, E, ab, o, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var d, ao, ap, aq, ar, f, g float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 3
	Fn9120(m, b+272, p)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = j + base.I32_trunc_sat_f64_u(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	J = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681844755884146688
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	if q != 0 {
		goto i
	}
	K = Fn10115(m, 186992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9394(m, b+224, b+136, 2173488, b+120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	h = j + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ap = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ap
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn10157(m, b+224, b+104, 103440, 2798520)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aq
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	ar = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 3152, 2798592)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	l = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	n = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	C = k + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	o = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto t
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto j
b:
	l = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
n:
	if base.F64_ge(g, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	aa = Fn9997(m, g)
	a = m.M
	n = aa
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	o = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	ab = Fn9997(m, d)
	a = m.M
	o = ab
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto u
}
func Fn8021(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, K, j, k, L, N, O, l, e, f, P, g, h int32
	var Q, n, o, p, R, S, T, U, V, W int32
	var c, X, Y, q, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var r, s, al, am, t, an, ao, u, v, ap, aq, ar, as, i, at, au int64
	var av, w, x, aw, ax, ay, az int64
	var y, z, A, B, d, C, aA, aB, D, E, F, G float64
	H = m.G0
	b = H - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+336)) < 131073 {
		goto e
	}
	Fn8678(m, b+336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn10157(m, b+320, b+208, 130528, 3341256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(q+-1) {
		goto j
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+320))
	z = float64(0)
	j = base.F64_gt(y, z) | base.F64_lt(y, z)
	if j == 0 {
		goto c
	}
	if j != 0 {
		goto k
	}
	A = float64(1)
l:
	d = A
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	C = float64(0)
	if base.F64_gt(d, C)|base.F64_lt(d, C) != 1 {
		goto m
	}
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 7 {
		goto n
	}
	f = l
o:
	if f == 0 {
		g = l
		goto p
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = P
p:
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[65])))
	if int32(uint32(h)>>16) != g {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	n = e + Q
	o = h & 65535
	p = o << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aB = *(*float64)(unsafe.Add(a, uint32(n+p+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aB
q:
	r = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn9881(m, b+288, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(t+-1) {
		goto r
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+288))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto d
	}
h:
	i = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	if 1 < uint64(i+-1) {
		goto s
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+288))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto b
	}
i:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
m:
	m.G0 = b + 2384
	return
a:
	return
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn10157(m, l0, b+176, 130592, 3341328)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	Fn10157(m, b+304, b+160, 97528, 3341400)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	O = Fn10129(m, b+144, 102208, 10)
	a = m.M
	d = base.F64_convert_i32_s(O)
	goto f
j:
	if q == 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	k = Fn10003(m, b+192)
	a = m.M
	if k == 0 {
		goto c
	}
	if k != 0 {
		goto t
	}
	B = float64(1)
u:
	d = B
	goto f
k:
	A = float64(0)
	goto l
t:
	B = float64(0)
	goto u
n:
	f = base.I32_trunc_sat_f64_u(aA)
	goto o
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn9162(m, b+256, b+128, 268824, 3341472)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto q
d:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn9906(m, b+256, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	goto h
r:
	if t == 0 {
		goto d
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	T = Fn10003(m, b+80)
	a = m.M
	if T != 0 {
		goto h
	}
	goto d
b:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	x = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9906(m, b+272, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
s:
	if i == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	V = Fn10003(m, b+32)
	a = m.M
	if V != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn8239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, c, l, H, I, J, K, d, L, e, h, N int32
	var n, o, p, O, P, Q, R, S, q, f, T, g, i, U, r, s int32
	var t, V, W, X int32
	var u, v, Y, Z, aa, w, x, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, y, z, an, ao, A, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, j, k, aB, aC, aD, aE int64
	var aF, aG, aH, B, C, aI, aJ float64
	D = m.G0
	b = D - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	l = c + l1
	aF = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aF
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Fn10157(m, b+352, b+256, 376, 3618744)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn8763(m, b+304, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	x = 4688806176316456960
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	Fn9218(m, b+336, b+224, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	Fn9881(m, l0, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj == 7 {
		goto h
	}
	d = 0
i:
	if d == 0 {
		e = G
		goto j
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = L
j:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[66])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + N
	o = h & 65535
	p = o << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	aH = *(*float64)(unsafe.Add(a, uint32(n+p+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aH
k:
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn9881(m, b+320, b+128, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(A+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+320))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto e
	}
b:
	m.G0 = b + 2448
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(aG)
	goto i
d:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	Fn9162(m, b+272, b+144, 306272, 3618816)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
m:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R == 0 {
		goto m
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	Fn9166(m, b+384, b+80, 127912, b+64, 3618888, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	q = 0
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto n
	}
	f = q
o:
	if f == 0 {
		g = q
		goto p
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = T
p:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[67])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + U
	s = i & 65535
	t = s << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	aJ = *(*float64)(unsafe.Add(a, uint32(r+t+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aJ
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
l:
	if A == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Q = Fn10003(m, b+96)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto e
n:
	f = base.I32_trunc_sat_f64_u(aI)
	goto o
f:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9162(m, b+272, b+48, 245744, 3618960)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn8262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, k, d, e, u, v, l, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K int32
	var c, n, L, N, h, O, P, Q, R, S, T, U, V, f, W, X int64
	var Y, Z, o, aa, ab, ac, i, g, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, j, p, aA float64
	q = m.G0
	b = q - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	s = m.ExcPending
	if s != 0 {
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
	t = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, t, 2)
	a = m.M
	e = k + d
	az = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = az
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	Fn9551(m, b+352, b+288)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = j
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = j
	v = 0
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	w = Fn10113(m, l+5905, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(w)
	x = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(j))+12))
	if x == v {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Fn10157(m, b+384, b+272, 97256, 5516088)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	Fn9870(m, b+400, b+256, b+240, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	if B != 0 {
		p = float64(87832)
		goto h
	}
	C = Fn9365(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = base.F64_convert_i32_u(C)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = p
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	Fn8940(m, b+432, b+160, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto i
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		goto c
	}
i:
	F = Fn10113(m, l+5906, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(F)
	if base.I32_wrap_i64(i) != 32 {
		goto j
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn8768(m, b+352, b+64, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto l
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10004(m, l0, b+16, b)
	a = m.M
m:
	m.G0 = b + 2496
	return
a:
	return
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	Fn8733(m, b+400, b+208, b+192, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
c:
	Fn10017(m, 42, 97192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn10157(m, b+368, b+128, 54560, 6293544)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn9870(m, b+352, b+112, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	goto k
l:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto m
}
func Fn8795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, w, l, x, y, Y, Z, aa, ab, ac, ad, n, ae, z, h, af int64
	var ag, ah, A, B, C, ai, aj, o, D, E, F, ak, al, p, G, am int64
	var an, H, ao, ap, aq, ar, as, at, au int64
	var av, b, q, r, I, J, aw, ax, ay, K, L, az, aA, aB, aC, aD int32
	var aE, j, g, aF, c, N, aG, s, O, t, P, aH, aI, aJ, d, aK int32
	var aL, Q, i, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, e, R, S, k, T, U, aU, V, W, X, u, v float64
	_ = aG
	f = 0
	av = m.G0
	b = av - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	q = base.I32_wrap_i64(w)
	if q&-129 == 67 {
		goto c
	}
	if q < 6 {
		goto c
	}
	l = w & 4294967295
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(aT)
	if base.B2i32(l == 7)&base.B2i32(r == 0) != 0 {
		goto c
	}
	switch q + -11 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = 4678197675814813696
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn9303(m, b+288, b+176, b+160, -893598986)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aD != 1 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
k:
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = e
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	j = b + 224
	g = b + 128
	aF = m.G0
	c = aF - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if z == n {
		goto l
	}
	R = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(j))) = R
	if z != 1 {
		goto n
	}
	S = *(*float64)(unsafe.Add(a, uint32(g)))
	h = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	N = Fn10151(m, c+16, c)
	a = m.M
	if N != 2 {
		d = N
		goto b
	}
	aG = base.B2i32(base.I32_wrap_i64(h) == 2)
	if base.I32_wrap_i64(h) == 2 {
		goto o
	}
	k = S
p:
	if base.I32_wrap_i64(h) == 2 {
		goto q
	}
	A = h
r:
	s = base.I32_wrap_i64(A)
	O = s & -129
	if O != 67 {
		goto e
	}
	if s != 1 {
		goto e
	}
	if base.F64_eq(k, float64(0)) != 0 {
		goto f
	}
	d = 0
b:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	if d != 0 {
		goto s
	}
	T = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(j))) = T
n:
	m.G0 = c + 32
	U = float64(0)
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aU, U) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = e
	V = float64(0)
	if base.F64_gt(e, V)|base.F64_lt(e, V) != 1 {
		v = U
		goto g
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		u = e
		goto v
	}
	W = float64(0)
	X = base.F64_trunc(e)
	if base.F64_eq(X, W) != 0 {
		v = W
		goto g
	}
	u = X
v:
	if base.F64_lt(u, float64(0)) != 0 {
		goto w
	}
	v = u
g:
	B = 4678206471907835904
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9303(m, b+224, b+112, b+96, -1535856657)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	if base.I32_wrap_i64(o) != 6 {
		goto x
	}
	E = 4678213068977602560
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9303(m, b+224, b+80, b+64, -536118777)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	if base.I32_wrap_i64(p) == 6 {
		Q = 0
		i = Fn10106(m, Q, 4)
		a = m.M
		am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
		Fn10112(m, i, Q, b+48)
		a = m.M
		*(*float64)(unsafe.Add(a, uint32(b)+288)) = v
		H = 1
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
		ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
		Fn10112(m, i, 1, b+32)
		a = m.M
		ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
		Fn10112(m, i, 2, b+16)
		a = m.M
		ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
		as = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
		at = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b))) = at
		au = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
		Fn10112(m, i, 3, b)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
		m.G0 = b + 304
		return
	}
	Fn10017(m, 42, 58072)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 58024)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 45, 57984)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 57960)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 51720)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 51664)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 57912)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l != 11 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = K + r
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(K+az)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_sub(base.F64_convert_i32_u(aA), base.F64_convert_i32_s(aB))
	goto d
i:
	if l != 12 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = I + r
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = *(*int32)(unsafe.Add(a, uint32(I+aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_sub(base.F64_convert_i32_u(ax), base.F64_convert_i32_s(ay))
	goto d
a:
	return
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	Fn9062(m, b+224, b+144)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto k
l:
	R = float64(1)
	goto m
o:
	k = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(S))
	goto p
f:
	P = base.I32_trunc_sat_f64_u(k)
	if P != 0 {
		goto A
	}
	d = 1
	goto b
e:
	t = 0
	if s != 1 {
		d = t
		goto b
	}
	if O != 67 {
		d = t
		goto b
	}
	if base.F64_ne(k, float64(0)) != 0 {
		d = t
		goto b
	}
	goto f
q:
	A = 1
	goto r
A:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+P)))
	d = base.B2i32(aJ == aH)
	goto b
s:
	T = float64(0)
	goto t
}
func Fn8999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, ax, b, P, Q, R, q, r, s, t, u, y, S, ay, v, az int32
	var T, z, w, A, aA, aB, U, e, V, f, g, h, j, W, B, l int32
	var n, C, c, D, o, E, X, F, aC, Y, aD, aE, Z, G, H, p int32
	var aa, aF, aG, ab, aH, ac, aI, ad, ae, I, aJ, aK, aL, af, aM, aN int32
	var aO, aP, ag, aQ, aR, J, x, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aS, K, L, aT, aq, ar, N, as, at, aU, O, aV, aW, aX, aY, aZ int32
	var a0, a1 int32
	var au, i, av, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var aw int64
	var bf, k, bg, bh, bi float64
	_, _, _, _, _ = aC, aE, aF, aO, aQ
	d = 0
	ax = m.G0
	b = ax - 160
	m.G0 = b
	P = -1
	Q = d
	R = d
	q = d
	r = d
	s = d
	t = d
	u = d
	y = d
	S = d
j:
	if P == 1 {
		goto k
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	ay = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(bf))))
	k = base.F64_add(base.F64_convert_i32_u(az), float64(-1))
	if base.F64_gt(k, float64(-2.147483649e+09)) == ay {
		goto c
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto c
	}
	w = base.I32_trunc_sat_f64_s(k)
	A = u
l:
	if w < 0 {
		ai = v
		aj = w
		ak = q
		al = r
		am = s
		an = t
		ao = A
		ap = y
		goto d
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[42]))
	U = aA
	e = v
	V = w
	f = b + 112
	g = b + 96
	h = l2 + 8
	j = A
	W = aB
m:
	l = U
	C = V
	D = r
	E = W
	F = S
	B = l
	n = C
	c = D
	o = E
	X = F
e:
	switch B {
	case 0:
		goto n
	default:
	}
	if X != 0 {
		goto o
	}
	if c == 2147483647 {
		goto p
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = e + base.I32_trunc_sat_f64_u(bg)
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aJ) <= uint32(c) {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(aK) <= uint32(c) {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aL+c<<3)))
	if i != 0 {
		goto q
	}
f:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
a:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
r:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	Fn9116(m, b+72, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		K = n
		L = o
		goto b
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[42]))
	ag = aP + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = ag
	x = ag
g:
	ah = c + -1
	if c <= 0 {
		ai = e
		aj = ah
		ak = f
		al = c
		am = g
		an = h
		ao = j
		ap = x
		goto d
	}
	l = 0
	C = ah
	E = x
	B = l
	n = C
	o = E
	goto e
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 160
	return
b:
	aT = int32(m.ExcTag)
	be = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aT == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
d:
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(bi, float64(0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	Fn10015(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		K = aj
		L = ap
		goto b
	}
	goto s
k:
	U = 1
	e = Q
	V = R
	f = q
	g = s
	h = t
	j = u
	W = y
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	if base.F64_lt(k, float64(0)) != 0 {
		goto w
	}
	T = 2147483647
x:
	if base.F64_ne(k, k) != 0 {
		goto y
	}
	z = T
z:
	w = z
	A = z
	goto l
w:
	T = -2147483648
	goto x
y:
	z = 0
	goto z
n:
	aC = 0
	Y = o + 1
	*(*int32)(unsafe.Add(a, _consts[42])) = Y
	aD = *(*int32)(unsafe.Add(a, _consts[43]))
	if o < aD {
		ac = Y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	aE = 0
	Z = *(*int32)(unsafe.Add(a, _consts[42]))
	G = *(*int32)(unsafe.Add(a, _consts[43]))
	if Z <= G {
		aa = G
		goto A
	}
	H = G
B:
	if H != 0 {
		goto C
	}
	p = 8
D:
	if p < Z {
		H = p
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = p
	aa = p
A:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	ab = Fn8674(m, aG, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = ab
	if ab != 0 {
		goto E
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = *(*int32)(unsafe.Add(a, _consts[44]))
	ad = aI + ac*164 + -164
	ae = b + 68
	if ae == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	l = 1
	D = n
	F = 0
	B = l
	c = D
	X = F
	goto e
E:
	aH = *(*int32)(unsafe.Add(a, _consts[42]))
	ac = aH
	goto h
C:
	p = H << 1
	goto D
F:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[42]))
	J = aR + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = J
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(bh, float64(0)) != 0 {
		x = J
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	ba = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bb
	x = J
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_convert_i32_u(c)
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn9290(m, b+120, b+48, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		K = n
		L = o
		goto b
	}
	goto r
q:
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(f))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
		goto a
	}
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
		af = b + 104
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto a
u:
	aq = int32(be)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 68
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if at == 0 {
		goto i
	}
	if as == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if aU == as {
		goto G
	}
	O = 0
H:
	if O != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)+156))
		aW = *(*int32)(unsafe.Add(a, uint32(b)+152))
		aX = *(*int32)(unsafe.Add(a, uint32(b)+148))
		aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
		P = O
		Q = aV
		R = K
		q = aZ
		r = a0
		s = aY
		t = aX
		u = aW
		y = L
		S = ar
		goto j
	}
	Fn66(m, N, ar)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	O = at
	goto H
}
func Fn9240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, o, p, G, i, c, q, j, H, k, I, e, r, f int32
	var s, J, t, u, l, g, K, L, N, h, O, n, v, P, Q, R int32
	var S, w, x, T, y, z, U, V, W, A, X, Y int32
	var B, Z float64
	var d, C, aa, ab, D, ac, ad int64
	E = m.G0
	b = E - 48
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	o = F + l1
	B = *(*float64)(unsafe.Add(a, uint32(o)+8))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if d != 58 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	p = b + 32
	G = m.G0
	i = G - 16
	m.G0 = i
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	c = base.I32_trunc_sat_f64_u(Z)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	j = q + c
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = *(*int32)(unsafe.Add(a, uint32(q+H)+8))
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if I != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	e = 195
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	f = r << (uint(k) % 32)
	s = int32(int64(f) + int64(int32(4)))
	if uint32(s) < 8193 {
		goto f
	}
	J = Fn10019(m, s, e)
	a = m.M
	h = J
b:
	O = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	v = n + h
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	if f == O {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+c)+4))
	base.MemoryCopy(m, v+4, n+P+12, f)
g:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R+c)+8)) = h
	if c == Q {
		goto a
	}
	S = 0
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	if w == S {
		goto a
	}
	x = int32(uint32(c) >> 4)
	if uint32(c) < uint32(w) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[76]))
	y = int32(uint32(c) >> 5)
	z = T + y&134217472 + y&224
	aa = *(*int64)(unsafe.Add(a, uint32(z)))
	ab = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if aa&(int64(1)<<(uint(base.I64_extend_i32_u(x))%64))&(ab^-1) == 0 {
		goto i
	}
h:
	U = *(*int32)(unsafe.Add(a, _consts[75]))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(c)>>9)))) = uint8(V)
i:
	W = *(*int32)(unsafe.Add(a, _consts[73]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(W+x))))
	if A == 58 {
		goto a
	}
	if A == 246 {
		goto a
	}
	Fn10053(m, c, 58)
	a = m.M
a:
	if k != 0 {
		goto j
	}
	D = 195
k:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = D
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+c)+8))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(Y)
	m.G0 = i + 16
	ac = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
l:
	m.G0 = b + 48
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	goto l
d:
	e = 67
	goto e
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(f)+int64(int32(11))))>>3))+uint32(_consts[69]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[70]))))
	l = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	if !(uint32(K) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71]))) = g + u
		L = *(*int32)(unsafe.Add(a, _consts[73]))
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(g)>>4)))) = uint8(e)
		h = g
		goto b
	}
	N = Fn10019(m, u, e)
	a = m.M
	h = N
	goto b
j:
	D = 67
	goto k
}
func Fn9886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, d, q, r, s, t, u, v, w, x, y, z, A int32
	var B int32
	var c, C, D, e, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var f, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, g, h, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC int64
	var i, j, k, l float64
	n = m.G0
	b = n - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+464)) < 131073 {
		goto f
	}
	Fn8678(m, b+464)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	switch d + -30 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	Fn10157(m, b+432, b+48, 58016, 6358496)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 2512
	return
a:
	return
g:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto b
c:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn8803(m, b+448, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
h:
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto b
d:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn8758(m, b+448, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
l:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	Fn8809(m, l0, b+368, b+352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	Fn8813(m, l0, b+336, b+320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
j:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	Fn8778(m, b+384, b+304)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(f+-1) {
		goto m
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto e
	}
	goto d
i:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	Fn8778(m, b+400, b+176)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(e+-1) {
		goto n
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto c
	}
o:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	Fn10157(m, b+416, b+144, 58016, 6358352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9870(m, b+448, b+128, b+112, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
n:
	if e == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	q = Fn10003(m, b+160)
	a = m.M
	if q == 0 {
		goto c
	}
	goto o
e:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	Fn10157(m, b+416, b+272, 58016, 6358424)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn9870(m, b+448, b+256, b+240, b+224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
m:
	if f == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	t = Fn10003(m, b+288)
	a = m.M
	if t == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn10147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, b, E, F, Y, Z, d, aa, k, ab, e, c, l, ac, ad, aP int32
	var f, n, aQ, aR, aS, G, aT, ae, H, u, aU, aV, af, aW, aX, aY int32
	var aZ, ag, ah, I, v, a0, a1, a2, ai, a3, g, o, a4, a5, a6, J int32
	var a7, aj, K, w, a8, a9, ak, ba, bb, bc, bd, p, be, al, am, an int32
	var ao, ap, aq, ar, as, bf, h, q, bg, bh, bi, L, bj, at, N, x int32
	var bk, bl, au, bm, bn, bo, bp, av, aw, O, y, bq, br, bs, ax, bt int32
	var i, r, bu, bv, bw, P, bx, ay, Q, z, by, bz, az, bA, bB, bC int32
	var bD, j, R, aA, S, T, U, aB, bE, aC, aD, aE, bF, V, W, aF int32
	var bG, aG, aH, bH, A int32
	var s, t, bI, bJ, X, bK, bL, aI, bM, bN, aJ, bO, bP, bQ, bR, aK int64
	var bS, bT, bU, bV, aL, bW, bX, bY, bZ, aM, b0, b1, aN, B int64
	var b2, b3, b4, b5, b6, b7, b8, C, b9, ca, cb, D, cc, cd float64
	_, _, _, _, _, _, _, _, _, _, _, _ = aR, aW, aZ, a5, ba, bd, bh, bm, bp, bv, bA, bD
	aO = m.G0
	b = aO - 80
	m.G0 = b
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto i
	}
	if s != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	b2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	b3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(b2, b3)
j:
	m.G0 = b + 80
	return
i:
	if t == 1 {
		goto c
	}
	E = base.I32_wrap_i64(t)
	if E&-129 == 67 {
		goto a
	}
	switch E + -6 {
	case 0:
		goto a
	case 1:
		goto u
	default:
	}
	if E != 72 {
		goto c
	}
a:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	Fn10142(m, b+56, b+16)
	a = m.M
	cc = *(*float64)(unsafe.Add(a, uint32(b)+56))
	d = base.I32_trunc_sat_f64_u(cc)
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto v
	}
	aa = d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn10142(m, b+32, b)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	k = base.I32_trunc_sat_f64_u(cd)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(ab+k)))
	c = *(*int32)(unsafe.Add(a, uint32(ab+d)))
	l = e + c
	if X != 195 {
		goto k
	}
	if aI != 195 {
		goto k
	}
	ac = l + 4
	if uint32(ac) < 8193 {
		goto x
	}
	ad = 195
	aP = m.G0
	f = aP - 32
	m.G0 = f
	n = ac
l:
	aQ = *(*int32)(unsafe.Add(a, _consts[74]))
	if aQ != 0 {
		goto y
	}
	Fn10023(m)
	a = m.M
	goto l
c:
	if s == 1 {
		goto m
	}
	F = base.I32_wrap_i64(s)
	if F&-129 == 67 {
		goto a
	}
	switch F + -6 {
	case 0:
		goto a
	case 1:
		goto z
	default:
	}
	if F == 72 {
		goto a
	}
m:
	if t != 1 {
		goto A
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = b6
d:
	if s != 1 {
		goto B
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = b9
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(C, D)
	goto j
u:
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b4) != 0 {
		goto a
	}
	goto c
z:
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(b5) == 0 {
		goto m
	}
	goto a
A:
	Y = base.I32_wrap_i64(t)
	if Y == 7 {
		goto C
	}
	if Y == 2 {
		b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
		C = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b7))
		goto d
	}
D:
	C = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
C:
	b8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b8) != 0 {
		goto D
	}
	C = float64(0)
	goto d
B:
	Z = base.I32_wrap_i64(s)
	if Z == 7 {
		goto E
	}
	if Z == 2 {
		ca = *(*float64)(unsafe.Add(a, uint32(l2)))
		D = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ca))
		goto e
	}
F:
	D = math.Float64frombits(uint64(0x7ff8000000000000))
	goto e
E:
	cb = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cb) != 0 {
		goto F
	}
	D = float64(0)
	goto e
v:
	aa = 0
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(A)
	goto j
k:
	aq = l << 1
	ar = aq + 4
	if uint32(ar) < 8193 {
		goto G
	}
	as = 67
	bf = m.G0
	h = bf - 32
	m.G0 = h
	q = ar
n:
	bg = *(*int32)(unsafe.Add(a, _consts[74]))
	if bg != 0 {
		goto H
	}
	Fn10023(m)
	a = m.M
	goto n
f:
	be = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = al + p
	*(*int32)(unsafe.Add(a, uint32(am))) = l
	if c == be {
		goto I
	}
	an = 4
	base.MemoryCopy(m, am+an, al+d+an, c)
I:
	if e == 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = 4
	base.MemoryCopy(m, ao+p+c+ap, ao+k+ap, e)
J:
	B = 195
	A = p
	goto b
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+11)>>3))+uint32(_consts[69]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[70]))))
	I = ag * 12
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	if uint32(a0) <= uint32(v) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71]))) = v + ah
	a1 = *(*int32)(unsafe.Add(a, _consts[73]))
	a2 = 195
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(v)>>4)))) = uint8(a2)
	p = v
	goto f
L:
	p = af
	goto f
M:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aX
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	bP = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bP) >> 20)
	aY = *(*int32)(unsafe.Add(a, _consts[79]))
	aZ = Fn9991(m, aY, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = f + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71]))) = u + ae
	aV = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(u)>>4)))) = uint8(ad)
	af = u
	goto o
y:
	aR = 0
	bM = *(*int64)(unsafe.Add(a, _consts[80]))
	bN = *(*int64)(unsafe.Add(a, _consts[81]))
	aJ = bM + bN
	bO = Fn10050(m)
	a = m.M
	if aJ < bO {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, aJ)
	a = m.M
O:
	if !(uint32(n) < 8193) {
		aS = Fn10052(m, n, ad)
		a = m.M
		af = aS
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[69]))))
	aT = Fn10048(m, G)
	a = m.M
	if aT == 0 {
		goto M
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[70]))))
	H = G * 12
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71])))
	aU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	if uint32(aU) <= uint32(u) {
		n = ae
		goto l
	}
	goto N
K:
	ai = 195
	a3 = m.G0
	g = a3 - 32
	m.G0 = g
	o = ah
p:
	a4 = *(*int32)(unsafe.Add(a, _consts[74]))
	if a4 != 0 {
		goto P
	}
	Fn10023(m)
	a = m.M
	goto p
Q:
	p = ak
	goto f
R:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bb
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	bT = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bT) >> 20)
	bc = *(*int32)(unsafe.Add(a, _consts[79]))
	bd = Fn9991(m, bc, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = g + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71]))) = w + aj
	a9 = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(w)>>4)))) = uint8(ai)
	ak = w
	goto q
P:
	a5 = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[80]))
	bR = *(*int64)(unsafe.Add(a, _consts[81]))
	aK = bQ + bR
	bS = Fn10050(m)
	a = m.M
	if aK < bS {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, aK)
	a = m.M
T:
	if !(uint32(o) < 8193) {
		a6 = Fn10052(m, o, ai)
		a = m.M
		ak = a6
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[69]))))
	a7 = Fn10048(m, J)
	a = m.M
	if a7 == 0 {
		goto R
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[70]))))
	K = J * 12
	w = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71])))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	if uint32(a8) <= uint32(w) {
		o = aj
		goto p
	}
	goto S
g:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = R + j
	*(*int32)(unsafe.Add(a, uint32(aA))) = l
	S = aA + 4
	if X != 195 {
		goto U
	}
	if c == 0 {
		goto h
	}
	T = R + d + 4
	U = S
	aB = c
V:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(bE)
	aC = aB + -1
	if aC != 0 {
		T = T + 1
		U = U + 2
		aB = aC
		goto V
	}
h:
	aE = S + c<<1
	if aI != 195 {
		goto W
	}
	aN = 67
	if e == 0 {
		B = aN
		A = j
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	V = aE
	W = bF + k + 4
	aF = e
X:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(bG)
	aG = aF + -1
	if aG != 0 {
		V = V + 2
		W = W + 1
		aF = aG
		goto X
	}
	B = aN
	A = j
	goto b
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq+11)>>3))+uint32(_consts[69]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[70]))))
	O = av * 12
	y = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	bq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[72])))
	if uint32(bq) <= uint32(y) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71]))) = y + aw
	br = *(*int32)(unsafe.Add(a, _consts[73]))
	bs = 67
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(y)>>4)))) = uint8(bs)
	j = y
	goto g
Z:
	j = au
	goto g
aa:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bn
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	bX = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bX) >> 20)
	bo = *(*int32)(unsafe.Add(a, _consts[79]))
	bp = Fn9991(m, bo, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = h + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71]))) = x + at
	bl = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(x)>>4)))) = uint8(as)
	au = x
	goto r
H:
	bh = 0
	bU = *(*int64)(unsafe.Add(a, _consts[80]))
	bV = *(*int64)(unsafe.Add(a, _consts[81]))
	aL = bU + bV
	bW = Fn10050(m)
	a = m.M
	if aL < bW {
		goto ac
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, aL)
	a = m.M
ac:
	if !(uint32(q) < 8193) {
		bi = Fn10052(m, q, as)
		a = m.M
		au = bi
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[69]))))
	bj = Fn10048(m, L)
	a = m.M
	if bj == 0 {
		goto aa
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[70]))))
	N = L * 12
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[72])))
	if uint32(bk) <= uint32(x) {
		q = at
		goto n
	}
	goto ab
Y:
	ax = 67
	bt = m.G0
	i = bt - 32
	m.G0 = i
	r = aw
s:
	bu = *(*int32)(unsafe.Add(a, _consts[74]))
	if bu != 0 {
		goto ad
	}
	Fn10023(m)
	a = m.M
	goto s
ae:
	j = az
	goto g
af:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bB
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	b1 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(b1) >> 20)
	bC = *(*int32)(unsafe.Add(a, _consts[79]))
	bD = Fn9991(m, bC, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = i + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71]))) = z + ay
	bz = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(z)>>4)))) = uint8(ax)
	az = z
	goto t
ad:
	bv = 0
	bY = *(*int64)(unsafe.Add(a, _consts[80]))
	bZ = *(*int64)(unsafe.Add(a, _consts[81]))
	aM = bY + bZ
	b0 = Fn10050(m)
	a = m.M
	if aM < b0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn10051(m, aM)
	a = m.M
ah:
	if !(uint32(r) < 8193) {
		bw = Fn10052(m, r, ax)
		a = m.M
		az = bw
		goto t
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[69]))))
	bx = Fn10048(m, P)
	a = m.M
	if bx == 0 {
		goto af
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[70]))))
	Q = P * 12
	z = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71])))
	by = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[72])))
	if uint32(by) <= uint32(z) {
		r = ay
		goto s
	}
	goto ag
U:
	aD = c << 1
	if aD == 0 {
		goto h
	}
	base.MemoryCopy(m, S, R+d+4, aD)
	goto h
W:
	aH = e << 1
	if aH == 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aE, bH+k+4, aH)
ai:
	B = 67
	A = j
	goto b
}
