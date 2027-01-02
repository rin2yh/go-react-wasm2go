package p294

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p293"
	"math"
	"unsafe"
)

func Fn31(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, p, c, e, O, f, j, P, q, r, s, Q, t int32
	var d, R, g, k, S, u, v, w, x, T, y, h, U, i, l, V int32
	var z, A, B, W, X, Y, Z int32
	var C, aa, ab, ac, ad, n, ae, o, D, af, ag, ah, ai, aj, ak, al int64
	var am, E, F, G, H, an, ao, ap, aq, I int64
	var ar, as, at, J, au, av, aw float64
	K = m.G0
	b = K - 2240
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto g
	}
	e = p
h:
	if e == 0 {
		f = p
		goto i
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = O
i:
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(j)>>16) != f {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + P
	r = j & 65535
	s = r << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ab
	as = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = as
j:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	if n == 0 {
		goto k
	}
	if n != 7 {
		goto b
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(at) != 0 {
		goto b
	}
k:
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+128, 2)
	a = m.M
	if base.I32_wrap_i64(o) == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = J
	t = 0
	if o == 7 {
		goto m
	}
	d = t
n:
	if d == 0 {
		g = t
		goto o
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = R
o:
	if g == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(k)>>16) != g {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	S = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	u = c + S
	v = k & 65535
	w = 3
	x = v << (uint(w) % 32)
	au = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(u+x+k&65528)+8)) = au
	*(*uint8)(unsafe.Add(a, uint32(u+v+x&524224))) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < uint32(w) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	y = 0
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj == 7 {
		goto p
	}
	h = y
q:
	if h == 0 {
		i = y
		goto r
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
r:
	if i == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[4])))
	if int32(uint32(l)>>16) != i {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + V
	A = l & 65535
	B = A << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ak
	aw = *(*float64)(unsafe.Add(a, uint32(z+B+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = aw
s:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	Fn9873(m, b+2224, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto t
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
u:
	m.G0 = b + 2240
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(ar)
	goto h
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	Fn9162(m, b+2224, b+96, 429368, 4197408)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
l:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = base.I32_trunc_sat_f64_u(J)
	goto n
e:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn9166(m, b+2224, b+80, 429368, b+64, 4197480, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
p:
	h = base.I32_trunc_sat_f64_u(av)
	goto q
f:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9162(m, b+2224, b+48, 429368, 4197552)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
t:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto u
}
func Fn54(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683572088651382784
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(216)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5683488)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5683560)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5683632)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn99(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var y, a, z, A, d, e, B, C, D, E, f, g, h, F, i, G int32
	var H, I, J, K, L, N int32
	var j, k, O, P, Q, R, S, l, T, U, n, V, W, X, o, p int64
	var Y, Z, aa, ab, ac, ad, ae, af, c, ag, ah, ai, aj, ak, al, q int64
	var r, s, t, am, an, u int64
	var ao, v, w, x float64
	y = m.G0
	a = y - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(z-(a+416)) < 131073 {
		goto b
	}
	Fn8678(m, a+416)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 37
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = j
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	e = d + l1
	ao = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = ao
	k = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	O = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = O
	Fn10157(m, a+384, a+240, 721248, 5627616)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Q
	Fn10157(m, a+368, a+224, 721928, 5627688)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = S
	Fn10157(m, a+352, a+208, 473728, 5627760)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(l+-1) {
		goto e
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+352))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto c
	}
d:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
f:
	m.G0 = a + 2464
	return
a:
	return
c:
	f = 0
	g = Fn10106(m, f, 2)
	b = m.M
	h = d + g
	*(*int32)(unsafe.Add(b, uint32(h))) = f
	x = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = x
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	V = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = X
	Fn9212(m, a+304, a+176, a+160)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = x
	i = 0
	G = *(*int32)(unsafe.Add(b, _consts[5]))
	H = Fn10113(m, G+6353, i)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(H)
	I = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if I == i {
		goto g
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = o
	Fn10157(m, a+336, a+144, 129848, 5627832)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	Fn9870(m, a+304, a+128, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = af
h:
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = q
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	t = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	am = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = an
	Fn8869(m, l0, a+32, a+16, a)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
e:
	if l == 0 {
		goto d
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = U
	E = Fn10003(m, a+192)
	b = m.M
	if E == 0 {
		goto d
	}
	goto c
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	ag = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn8724(m, a+304, a+80, a+64, a+48)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = al
	goto h
}
func Fn100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694893003968348160
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(773656)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4694893141407301632
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5675352)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5675424)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5675496)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695128574334599168
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(801080)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5720280)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5720352)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5720424)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695024533046820864
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(788968)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5702712)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5702784)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5702856)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695035940479959040
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(790304)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5705520)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5705592)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5705664)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	var c, O, P, e, Q, R, S, T, f, g, h, i, U, V, W, X int64
	var d, Y, j, Z, aa, ab, ac, ad, k, l, n, o, p, q, ae, af int64
	var r int64
	var ag, s, t, ah float64
	u = m.G0
	b = u - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+320)) < 131073 {
		goto d
	}
	Fn8678(m, b+320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(ag))))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(z)
g:
	e = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(e+-1) {
		goto h
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+304))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto b
	}
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2368
	return
a:
	return
f:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Fn9872(m, b+304, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	Fn10157(m, b+256, b+176, 97312, 4379208)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Fn10157(m, b+272, b+160, 97328, 4379280)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	i = 4692377939839287296
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn9870(m, b+256, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto i
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto e
	}
i:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = Fn10113(m, G+4318, F)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(H)
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn9892(m, b+256, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn10157(m, b+256, b+64, 97312, 4379640)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn10157(m, b+256, b+48, 97328, 4379712)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	p = 4692379039350915072
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	Fn9870(m, b+256, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
h:
	if e == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	B = Fn10003(m, b+192)
	a = m.M
	if B == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F int32
	var c, d, G, H, e, f, I, J, g, h, K, L, i, j, N, O int64
	var k, l, P, Q, n, o, R, S, p, q, T, U, r, s, V, W int64
	var X, Y int64
	t = m.G0
	b = t - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 0 {
		goto c
	}
	Fn10017(m, 42, 96824)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	d = 4693342142817370112
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	Fn9166(m, b+384, b+240, 589576, b+224, 5847720, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	f = 4693863036451028992
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9166(m, b+384, b+208, 623984, b+192, 5847792, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	h = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	Fn9166(m, b+384, b+176, 840400, b+160, 5847864, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	j = 4693811153246093312
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn9166(m, b+384, b+144, 624112, b+128, 5847936, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	l = 4693897052592013312
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn9166(m, b+384, b+112, 840408, b+96, 5848008, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	o = 4693634338032451584
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	Fn9166(m, b+384, b+80, 840440, b+64, 5848080, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	q = 4693897258750443520
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn9166(m, b+384, b+48, 624000, b+32, 5848152, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	s = 4693896915153059840
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn9166(m, b+384, b+16, 840464, b, 5848224, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2448
	return
}
func Fn547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695204646795345920
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(809936)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5736768)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5736840)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5736912)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, f, C, D, E int32
	var c, g, F, G, h, i, H, I, J, K, L, N, O, P, Q, R int64
	var j, k, l, S, T, n, U, d, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var o, p, aj, e, q, ak float64
	r = m.G0
	b = r - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+352, b+224, 97528, 2640192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	x = Fn10129(m, b+208, 102696, 19)
	a = m.M
	if x != 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	y = Fn10129(m, b+192, 102344, 23)
	a = m.M
	if y != 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	z = Fn10129(m, b+176, 102184, 18)
	a = m.M
	if z == 0 {
		goto h
	}
e:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = B + l1
	ak = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ak
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn10157(m, b+320, b+160, 6328, 2640264)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn9876(m, b+272, b+144, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
k:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2416
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
f:
	if g == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	u = Fn10003(m, b+240)
	a = m.M
	if u != 0 {
		goto g
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aj = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0))
	goto j
h:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		S = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto a
}
func Fn594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695176128212500480
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(806616)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4695176196931977216
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5731296)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5731368)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5731440)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C int32
	var D, d, e, f float64
	var g, E, F, G, h, i, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, j, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, k int64
	l = m.G0
	b = l - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	c = p + l1
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = D
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	E = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	Fn10157(m, b+368, b+288, 376, 3567984)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	Fn8763(m, b+336, b+272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	i = 4688566620220555264
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn9218(m, b+352, b+256, b+240, b+224)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn9924(m, b+304, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(j+-1) {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) == 1 {
		goto c
	}
d:
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	z = Fn10129(m, b+48, 97528, 4)
	a = m.M
	if z != 0 {
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	A = Fn10129(m, b+32, 123920, 6)
	a = m.M
	if A == 0 {
		goto g
	}
f:
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
h:
	if ag == 0 {
		goto i
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9166(m, b+304, b+16, 148536, b, 3568128, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2448
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	w = Fn10129(m, b+96, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 195
	if w != 0 {
		goto k
	}
	f = float64(3152)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = f
	if v == 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn9166(m, b+304, b+80, 146680, b+64, 3568056, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
e:
	if j == 0 {
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	u = Fn10003(m, b+112)
	a = m.M
	if u == 0 {
		goto d
	}
	goto c
k:
	f = float64(97528)
	goto l
m:
	Fn10017(m, 42, 96824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4659149736375222272
	goto h
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, i, c, d, y, e, f, z, j, k, l, A, B int32
	var C, D, E, F, G, H, I, J, K, L int32
	var n, N, O, P, Q, R, S, g, h, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, o, p, q, r, s, t, aj int64
	var ak, al, am, u int64
	var an, ao, ap, aq float64
	v = m.G0
	b = v - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto f
	}
	d = i
g:
	if d == 0 {
		e = i
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = y
h:
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[8])))
	if int32(uint32(f)>>16) != e {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + z
	k = f & 65535
	l = k << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	ao = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ao
e:
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn9876(m, b+240, b+208, b+192, b+176, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn10157(m, b+304, b+144, 594632, 6095976)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if D != 7 {
		goto i
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto b
	}
i:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn10157(m, b+288, b+128, 594632, 6096048)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn10157(m, b+272, b+112, 183536, 6096120)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn10157(m, b+256, b+96, 368, 6096192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if H != 7 {
		goto b
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn10157(m, b+240, b+80, 594632, 6096264)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn10157(m, b+240, b+64, 183536, 6096336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn10157(m, b+240, b+48, 593888, 6096408)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn9901(m, b+240, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2368
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(an)
	goto g
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	Fn9162(m, b+240, b+224, 872088, 6095904)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, k, I, J, K, L, N, O, P, Q, R, S, T int32
	var h, f, U, c, p, V, l, q, n, r, W, X, Y, e int32
	var i, s, o, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai, aj int64
	var ak, v, w, al, am, an, ao, x, g, ap, aq, ar, y, as, at, au int64
	var d, av, aw, ax, z, A, B, C, j, D, ay, E float64
	_ = V
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(s)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	I = Fn10129(m, b+128, 216, 6)
	a = m.M
	if I != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	J = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if J == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676845276512649216
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	h = b + 160
	f = b + 112
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	x = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if x == 1 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = B
	if x != 1 {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	p = Fn10151(m, c+16, c)
	a = m.M
	if p != 2 {
		e = p
		goto c
	}
	V = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = C
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	y = g
x:
	l = base.I32_wrap_i64(y)
	q = l & -129
	if q != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	D = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
t:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto A
	}
	E = float64(771632)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto e
q:
	if s&4294967295 != 7 {
		goto C
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
C:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9364(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 7 {
		goto D
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if N == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
D:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5669880)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(u+-1) {
		goto E
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+192))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto d
	}
F:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5669952)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn10157(m, b+176, b, 368, 5670024)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto e
E:
	if u == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	R = Fn10003(m, b+32)
	a = m.M
	if R == 0 {
		goto d
	}
	goto F
r:
	B = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto v
i:
	r = base.I32_trunc_sat_f64_u(j)
	if r != 0 {
		goto G
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if q != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	y = 1
	goto x
G:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	e = base.B2i32(Y == W)
	goto c
y:
	D = float64(0)
	goto z
A:
	E = float64(432352)
	goto B
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, h, e, i, B, C, D int32
	var E, F, f, d, G, j, H, I, J int32
	var c, k, K, L, N, O, P, Q, l, R, S, T, U, V, n, W int64
	var X, o, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var p, q, al, r, am, an, g, ao float64
	s = m.G0
	b = s - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(k+-1) {
		goto e
	}
	p = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
f:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	Fn10157(m, b+352, b+192, 513400, 4420680)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	Fn10157(m, b+336, b+176, 514280, 4420752)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i = e + l1
	al = *(*float64)(unsafe.Add(a, uint32(i)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = al
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn10157(m, b+304, b+160, 513104, 4420824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn10157(m, b+288, b+144, 513128, 4420896)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn10157(m, b+272, b+128, 511200, 4420968)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = float64(0)
	n = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if n == 0 {
		g = r
		f = h
		goto d
	}
	if n != 7 {
		goto g
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(am) == 0 {
		g = r
		f = h
		goto d
	}
g:
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn10157(m, b+240, b+112, 368, 4421040)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	an = *(*float64)(unsafe.Add(a, uint32(b)+240))
	g = an
	f = F
d:
	Fn9120(m, b+256, 2)
	a = m.M
	ao = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = e + base.I32_trunc_sat_f64_u(ao)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = g
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(G)
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if j != 0 {
		goto h
	}
	H = Fn10115(m, 515288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(H)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn9394(m, b+240, b+96, 2312592, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	m.G0 = b + 2416
	return
a:
	return
b:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn10113(m, x+4516, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	goto j
e:
	if k == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	v = Fn10003(m, b+208)
	a = m.M
	if v != 0 {
		goto f
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto i
}
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, f, C, D, E int32
	var c, g, F, G, h, i, H, I, J, K, L, N, O, P, Q, R int64
	var j, k, l, S, T, n, U, d, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var o, p, aj, e, q, ak float64
	r = m.G0
	b = r - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+352, b+224, 97528, 2653872)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	x = Fn10129(m, b+208, 105704, 4)
	a = m.M
	if x != 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	y = Fn10129(m, b+192, 98296, 11)
	a = m.M
	if y != 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	z = Fn10129(m, b+176, 105712, 21)
	a = m.M
	if z == 0 {
		goto h
	}
e:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = B + l1
	ak = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ak
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn10157(m, b+320, b+160, 6328, 2653944)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn9876(m, b+272, b+144, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
k:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2416
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
f:
	if g == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	u = Fn10003(m, b+240)
	a = m.M
	if u != 0 {
		goto g
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aj = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0))
	goto j
h:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		S = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto a
}
func Fn923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695189597229940736
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(777328)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5734032)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5734104)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5734176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, f, C, D, E int32
	var c, g, F, G, h, i, H, I, J, K, L, N, O, P, Q, R int64
	var j, k, l, S, T, n, U, d, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var o, p, aj, e, q, ak float64
	r = m.G0
	b = r - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+352, b+224, 97528, 2653656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	x = Fn10129(m, b+208, 98512, 12)
	a = m.M
	if x != 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	y = Fn10129(m, b+192, 98440, 11)
	a = m.M
	if y != 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	z = Fn10129(m, b+176, 98576, 18)
	a = m.M
	if z == 0 {
		goto h
	}
e:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = B + l1
	ak = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ak
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn10157(m, b+320, b+160, 6328, 2653728)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn9876(m, b+272, b+144, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
k:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2416
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
f:
	if g == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	u = Fn10003(m, b+240)
	a = m.M
	if u != 0 {
		goto g
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aj = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0))
	goto j
h:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		S = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto a
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, k, c, e, C, f, i, D, l, n, o, E, F int32
	var G, H, p, g, I, h, j, J, q, r, s, K, L, N int32
	var d, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var t, u, v, ad, ae, af, ag, ah, ai, aj, ak, al, am, w, x, an int64
	var ao, ap, aq, y int64
	var ar, as, at, au float64
	z = m.G0
	b = z - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q == 7 {
		goto e
	}
	e = k
f:
	if e == 0 {
		f = k
		goto g
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = C
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[10])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + D
	n = i & 65535
	o = n << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	as = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = as
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn10157(m, b+240, b+112, 3152, 3969744)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Y&4294967167 != 67 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
j:
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4691449539708583936
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	Fn10143(m, b+208, 3, b+144)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn9870(m, b+192, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj == 7 {
		goto k
	}
	g = p
l:
	if g == 0 {
		h = p
		goto m
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = I
m:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[11])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + J
	r = j & 65535
	s = r << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	au = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = au
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn9881(m, b+192, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto o
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
p:
	m.G0 = b + 2336
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(ar)
	goto f
c:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn9162(m, b+192, b+128, 241168, 3969672)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn9072(m, b+192, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(at)
	goto l
d:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn9162(m, b+192, b+32, 448552, 3969816)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
o:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto p
}
func Fn1131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695350950561316864
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(826968)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4695351088000270336
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5762472)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5762544)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5762616)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, b, z, A, j, B, C, k, D, E, l, n, F, G, H, I int32
	var J, h, K int32
	var e, f, o, g, L, N, O, P, Q, R, S, T, c, U, V, W int64
	var X, Y, Z, p, aa, ab, ac, ad, ae, af, ag, ah int64
	var d, q, r, ai, aj, i, s, t, u, v, ak, w, x float64
	y = m.G0
	b = y - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+240)) < 131073 {
		goto e
	}
	Fn8678(m, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	d = *(*float64)(unsafe.Add(a, uint32(l6)))
	f = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if f != 1 {
		goto j
	}
	j = base.F64_eq(d, float64(211))
	if j == 0 {
		goto b
	}
	if j != 0 {
		goto k
	}
	q = float64(0)
l:
	i = q
	c = 2
f:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	if 1 < uint64(c+-1) {
		goto m
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+224))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto c
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto n
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2288
	return
a:
	return
b:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	k = C + l1
	ai = *(*float64)(unsafe.Add(a, uint32(k)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ai
	o = int64(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn9933(m, b+224, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+224))
	i = aj
	c = T
	goto f
j:
	if base.I32_wrap_i64(f) != 1 {
		goto b
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(d) == 211)
	if B == 0 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(d) == 211 {
		goto p
	}
	r = float64(0)
q:
	i = r
	c = 2
	goto f
k:
	q = float64(1)
	goto l
p:
	r = float64(1)
	goto q
c:
	if f != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	l = base.F64_eq(d, float64(181))
	if l != 0 {
		goto s
	}
	u = float64(0)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = u
	if l != 0 {
		goto h
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	goto g
m:
	if c == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	E = Fn10003(m, b+64)
	a = m.M
	if E != 0 {
		goto g
	}
	goto c
h:
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn10157(m, b+192, b+48, 128816, 3794496)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if G != 72 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+192))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(ak))))
	x = base.F64_convert_i32_u(I)
v:
	h = base.F64_eq(x, float64(1))
i:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(h)
	goto d
r:
	if base.I32_wrap_i64(f) == 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	goto d
s:
	u = float64(1)
	goto t
w:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	n = base.I32_trunc_sat_f64_u(d)
	if n == 181 {
		goto x
	}
	v = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = v
	if n != 181 {
		goto d
	}
	goto h
x:
	v = float64(1)
	goto y
z:
	if base.I32_wrap_i64(p) != 1 {
		h = 0
		goto i
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(w) == 1)
	goto i
u:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn9872(m, b+160, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+160))
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if p != 1 {
		goto z
	}
	x = w
	goto v
n:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto o
}
func Fn1386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, h, d, e, v, f, g, w, i int32
	var j, k, x, y, z, A, B, C, D, E int32
	var c, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var V, l, n, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at float64
	o = m.G0
	b = o - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	Fn10157(m, l0, b+208, 133880, 3180192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn10157(m, b+304, b+192, 127912, 3180264)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if t == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn9166(m, b+288, b+176, 127912, b+160, 3180336, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = v
h:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + w
	j = g & 65535
	k = j << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	at = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = at
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn10157(m, b+224, b+128, 133880, 3180480)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+272, b+112, 127912, 3180552)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	Fn10157(m, b+256, b+96, 128032, 3180624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	Fn10157(m, b+240, b+80, 128040, 3180696)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn9876(m, b+224, b+64, b+48, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn10157(m, b+224, b, 133880, 3180768)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ar
		m.G0 = b + 2384
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = base.I32_trunc_sat_f64_u(as)
	goto g
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	Fn9162(m, b+224, b+144, 245744, 3180408)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var J, b, K, L, i, f, N, j, O, n, P, Q, R, o, p, S int32
	var q, r, s, T, U, V, t, W int32
	var g, u, v, w, X, Y, Z, x, aa, ab, ac, ad, ae, af, ag, ah int64
	var y, z, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var h, A, B, c, C, as, at, au, d, D, k, E, e, F, l, G float64
	var H, I float64
	_ = N
	J = m.G0
	b = J - 2304
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	u = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if u != 1 {
		goto f
	}
	A = float64(1)
	if base.F64_eq(h, float64(239)) != 0 {
		c = A
		goto b
	}
	if base.F64_eq(h, float64(90)) != 0 {
		c = A
		goto b
	}
	j = base.F64_eq(h, float64(4))
d:
	c = base.F64_convert_i32_u(j)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = c
	C = float64(0)
	if base.F64_gt(c, C)|base.F64_lt(c, C) != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	n = O + l1
	as = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = as
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	at = *(*float64)(unsafe.Add(a, uint32(l7)))
	w = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn10157(m, b+176, b+144, 442360, 3789312)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	Fn10157(m, b+160, b+128, 442448, 3789384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if base.I32_wrap_i64(w) == 4 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if x&4294967295 == 4 {
		goto e
	}
	if w == 1 {
		d = at
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	Fn9067(m, b+2288, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	d = au
h:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	if x == 1 {
		q = b + 160
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	Fn9067(m, b+2272, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = b + 2272
k:
	e = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
m:
	I = base.F64_convert_i32_s(s & p)
n:
	t = base.F64_gt(I, float64(0))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(t)
g:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto p
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn10004(m, l0, b+16, b)
	a = m.M
q:
	m.G0 = b + 2304
	return
a:
	return
f:
	i = base.I32_trunc_sat_f64_u(h)
	B = float64(1)
	f = base.I32_wrap_i64(u)
	N = base.B2i32(f != 1)
	if f != 1 {
		goto r
	}
	if i == 239 {
		c = B
		goto b
	}
r:
	if f != 1 {
		goto s
	}
	if i == 90 {
		c = B
		goto b
	}
s:
	if f != 1 {
		j = 0
		goto d
	}
	j = base.B2i32(i == 4)
	goto d
t:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	U = Fn10149(m, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = base.B2i32(U == 1)
	goto o
e:
	ae = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn9070(m, b+2288, 6, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = z
	if y != z {
		goto t
	}
	I = H
	goto n
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto u
	}
	D = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), D)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto v
	}
	E = k
w:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
u:
	p = o
	goto j
v:
	E = base.F64_add(k, D)
	goto w
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto x
	}
	F = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), F)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto y
	}
	G = l
z:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
x:
	s = r
	goto m
y:
	G = base.F64_add(l, F)
	goto z
p:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto q
}
func Fn2082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D int32
	var d, E, F, G, H, e, f, I, J, K, L, g, h, N, O, i int64
	var P, Q, j, k, R, S, T, U, V, W, c, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai int64
	var l, n float64
	_ = B
	o = m.G0
	b = o - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+400)) < 131073 {
		goto d
	}
	Fn8678(m, b+400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	Fn10157(m, b+384, b+256, 97528, 3573672)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	s = Fn10129(m, b+240, 102208, 10)
	a = m.M
	if s == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto g
	}
	e = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	Fn10004(m, l0, b+224, b+208)
	a = m.M
b:
	m.G0 = b + 2448
	return
a:
	return
f:
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn10157(m, b+352, b+192, 97528, 3573744)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	v = Fn10129(m, b+176, 101888, 16)
	a = m.M
	if v == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+368, b+160, 130528, 3573816)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(i+-1) {
		goto h
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+368))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto c
	}
e:
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn10157(m, b+352, b+128, 111656, 3573888)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = Fn10113(m, A+2463, l2)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn2082(m, b+304, b+112, l2, b+96, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D == 0 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
c:
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y == 0 {
		goto j
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
h:
	if i == 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	x = Fn10003(m, b+144)
	a = m.M
	if x == 0 {
		goto e
	}
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto b
}
func Fn2228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, v, h, c, d, w, e, g, x, i, j int32
	var k, y, z, A, B, l, C, D, E, F int32
	var f, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, n, ad, ae, af, o, p, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au float64
	q = m.G0
	b = q - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	Fn10157(m, b+384, b+272, 97528, 3608520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	u = Fn10129(m, b+256, 308888, 20)
	a = m.M
	if u != 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	v = Fn10129(m, b+144, 105472, 19)
	a = m.M
	if v == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 2448
	return
a:
	return
g:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	l = B + l1
	au = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = au
	n = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn10157(m, b+352, b+128, 376, 3608736)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	Fn8763(m, b+304, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = 4687669693610196992
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	Fn9218(m, b+336, b+96, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
f:
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if N == 7 {
		goto h
	}
	d = h
i:
	if d == 0 {
		e = h
		goto j
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = w
j:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(g)>>16) != e {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + x
	j = g & 65535
	k = j << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	at = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = at
e:
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	Fn10157(m, b+336, b+224, 133880, 3608664)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn9876(m, l0, b+208, b+192, b+176, b+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
h:
	d = base.I32_trunc_sat_f64_u(as)
	goto i
d:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn9162(m, b+320, b+240, 245336, 3608592)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var g, h, c, i, F, G, H int32
	var d, I, J, K, L, j, N, O, k, l, P, Q, R, S, T, U int64
	var e, f, V, W, X, Y, n, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj int64
	var ak, o, p, al, am, an float64
	q = m.G0
	b = q - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	Fn10157(m, b+320, b+208, 710344, 5637912)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if u != 72 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	w = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(ak))))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(w)
f:
	j = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(j+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn10157(m, b+240, b+128, 721928, 5638056)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	Fn10157(m, b+288, b+112, 455464, 5638128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn10157(m, b+240, b+96, 710344, 5638200)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	g = 2
	Fn9120(m, b+272, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = h + base.I32_trunc_sat_f64_u(an)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = am
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = al
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	if i != 0 {
		goto h
	}
	F = Fn10115(m, 757832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(F)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn9394(m, b+240, b+80, 2504040, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
j:
	m.G0 = b + 2384
	return
a:
	return
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	Fn9872(m, b+304, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto k
	}
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	Fn9166(m, b+288, b+160, 268408, b+144, 5637984, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto j
g:
	if j == 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	y = Fn10003(m, b+176)
	a = m.M
	if y == 0 {
		goto d
	}
	goto c
k:
	Fn10017(m, 42, 96824)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto i
}
func Fn2632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694924546208169984
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(777328)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5680752)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5680824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5680896)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn2659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, D, E, F, k, c, d, G, e, i, H, l, n int32
	var o, I, J, p, f, g, K, h, j, L, q, r, s, N, O int32
	var P, Q, R, S, t, T, U, V, W, X, Y, Z, aa, u, v, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, w, x, an, ao, ap int64
	var aq, ar, as int64
	var y, z, at, au, av, aw, ax float64
	A = m.G0
	b = A - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	Fn9878(m, b+272, b+224, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(t+-1) {
		goto h
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto b
	}
i:
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	Fn8719(m, b+256, b+176)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_eq(at, float64(0)) != 0 {
		goto j
	}
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto k
	}
	d = k
l:
	if d == 0 {
		e = k
		goto m
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = G
m:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[15])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + H
	n = i & 65535
	o = n << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	av = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = av
n:
	u = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	m.G0 = b + 2336
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
h:
	if t == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	E = Fn10003(m, b+192)
	a = m.M
	if E != 0 {
		goto i
	}
	goto b
j:
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto o
	}
	g = p
p:
	if g == 0 {
		h = p
		goto q
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = K
q:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[16])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	q = f + L
	r = j & 65535
	s = r << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	ax = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ax
g:
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn9876(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
k:
	d = base.I32_trunc_sat_f64_u(au)
	goto l
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn9162(m, b+240, b+80, 465088, 4185672)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(aw)
	goto p
f:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	Fn9162(m, b+240, b+160, 465128, 4185744)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, l, g, k, x, n, y, f, h, z, A, B, e int32
	var i, o, p, C int32
	var D, q, E, F, G, H, c, r, I, J, K, L, N, j, O, P int64
	var Q, R, S, T, U, V, W, X, d, s, Y, Z, aa, ab, ac, ad int64
	var ae int64
	var af, t float64
	u = m.G0
	b = u - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	k = g + l1
	D = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	af = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = af
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	n = g + x
	q = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	t = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = t
	y = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	f = Fn10049(m, y, 72)
	a = m.M
	h = g + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = F
	Fn10109(m, f, l, b+304)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	Fn10109(m, f, 1, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn2947(m, b+464, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	O = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn9870(m, b+448, b+176, b+160, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	e = Fn10049(m, B, 72)
	a = m.M
	i = g + e
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 3
	o = 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn10109(m, e, p, b+128)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	Fn10109(m, e, 1, b+112)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Fn10109(m, e, 2, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn2947(m, l0, b+80, b+64, b+48, b+32, b+o, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 2576
		return
	}
a:
	return
}
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, h, d, e, v, f, g, w, i int32
	var j, k, x, y, z, A, B, C, D, E int32
	var c, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var V, l, n, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at float64
	o = m.G0
	b = o - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	Fn10157(m, l0, b+208, 133880, 3613992)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	Fn10157(m, b+304, b+192, 127912, 3614064)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if t == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn9166(m, b+288, b+176, 127912, b+160, 3614136, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = v
h:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[19])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + w
	j = g & 65535
	k = j << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	at = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = at
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn10157(m, b+224, b+128, 133880, 3614280)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn10157(m, b+272, b+112, 127912, 3614352)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	Fn10157(m, b+256, b+96, 128032, 3614424)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	Fn10157(m, b+240, b+80, 128040, 3614496)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn9876(m, b+224, b+64, b+48, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn10157(m, b+224, b, 133880, 3614568)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ar
		m.G0 = b + 2384
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = base.I32_trunc_sat_f64_u(as)
	goto g
c:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	Fn9162(m, b+224, b+144, 245744, 3614208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695408125165961216
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(833624)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5773416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5773488)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5773560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn3503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, f, e, B, C, D, E, F, G, H, I, J int32
	var k, l, n, d, o, p, K, L int32
	var c, N, O, q, P, Q, R, S, T, r, U, s, t, V, W, u int64
	var X, v, Y, Z, g, aa, h, w, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, i, al, j, am float64
	_ = A
	x = m.G0
	b = x - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	ae = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ae
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	af = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = af
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = Fn10113(m, B+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(C)
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	Fn7139(m, b+368, b+176, D, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ag
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn10157(m, b+352, b+80, 111736, 4611768)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+352))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn3499(m, b+304, G, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aj = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aj
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn10157(m, b+288, b+48, 214592, 4611840)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if v == 0 {
		goto b
	}
	if v != 7 {
		goto e
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto b
	}
e:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10157(m, b+208, b+32, 128032, 4611912)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if g == 0 {
		goto b
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if g != 7 {
		h = g
		j = i
		goto d
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		h = g
		j = i
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	l = f + k
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))))
	al = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	h = aa
	j = al
d:
	n = 5
	Fn9120(m, l0, n)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = f + base.I32_trunc_sat_f64_u(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(W)
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693384474015039488
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ai
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = j
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if p != 0 {
		goto f
	}
	K = Fn10115(m, 614000)
	a = m.M
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(K)
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9394(m, b+208, b+16, 2370552, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	m.G0 = b + 2432
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto g
}
func Fn3558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695237838302609408
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(813800)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5742312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5742384)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5742456)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn3704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, T, q, U, V, W, X, Y, Z, aa, ab, ac, r, ad int64
	var ae, af, ag, ah, ai, aj, ak, s, t, u, v, al, j, w, x, am int64
	var an, ao, ap, aq, ar, as, at int64
	var au, av, aw, g, ax, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	au = *(*float64)(unsafe.Add(a, uint32(k)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*float64)(unsafe.Add(a, uint32(l5)))
	aw = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 3
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(T)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694449900782354432
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aw
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = av
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 725712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn9394(m, b+224, b+184, 2482440, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	Fn8721(m, c+32, c+16)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(ax))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[24]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn10157(m, b+272, b+120, 376, 5494560)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	al = Fn9997(m, g)
	a = m.M
	j = al
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto q
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, f, C, D, E int32
	var c, g, F, G, h, i, H, I, J, K, L, N, O, P, Q, R int64
	var j, k, l, S, T, n, U, d, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var o, p, aj, e, q, ak float64
	r = m.G0
	b = r - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+352, b+224, 97528, 2661792)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	x = Fn10129(m, b+208, 99256, 20)
	a = m.M
	if x != 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	y = Fn10129(m, b+192, 98576, 18)
	a = m.M
	if y != 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	z = Fn10129(m, b+176, 106768, 11)
	a = m.M
	if z == 0 {
		goto h
	}
e:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = B + l1
	ak = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ak
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn10157(m, b+320, b+160, 6328, 2661864)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn9876(m, b+272, b+144, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
k:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2416
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
f:
	if g == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	u = Fn10003(m, b+240)
	a = m.M
	if u != 0 {
		goto g
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aj = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0))
	goto j
h:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		S = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto a
}
func Fn3797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695255705366560768
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(815872)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5745984)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5746056)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5746128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, c, i, y, z, A, B, C, D, E, d, F int32
	var e, f, G, j, k, l, H, I, J int32
	var K, L, N float64
	var n, O, P, Q, o, p, R, S, T, U, V, W, X, Y, Z, aa int64
	var q, r, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, g, h int64
	var s, t, an, ao, ap, aq int64
	u = m.G0
	b = u - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + l1
	K = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = K
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	Fn10157(m, b+368, b+256, 376, 2964552)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn8763(m, b+336, b+240)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	p = 4687653750691594240
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn9218(m, b+352, b+224, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn9870(m, b+416, b+176, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	r = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Fn8736(m, b+288, b+128, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D == 0 {
		goto e
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn9166(m, b+400, b+96, 368, b+80, 2964624, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj == 7 {
		goto f
	}
	d = 0
g:
	if d == 0 {
		e = x
		goto h
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
h:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[25])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	j = c + G
	k = f & 65535
	l = k << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	N = *(*float64)(unsafe.Add(a, uint32(j+l+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = N
d:
	g = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	s = 4687654575325315072
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 2480
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = base.I32_trunc_sat_f64_u(L)
	goto g
c:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn9162(m, b+288, b+64, 244464, 2964696)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, k, H, I, J, K, L, N, O, P, Q, R, S int32
	var h, f, T, c, o, U, l, p, n, q, V, W, X, e int32
	var i, r, s, Y, Z, aa, ab, ac, ad, ae, af, ag, t, ah, ai, aj int64
	var ak, u, v, al, am, an, ao, ap, aq, w, g, ar, as, at, x, au int64
	var d, av, aw, ax, y, z, A, B, j, C, ay, D float64
	_ = U
	E = m.G0
	b = E - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+208)) < 131073 {
		goto f
	}
	Fn8678(m, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(r)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	H = Fn10129(m, b+128, 216, 6)
	a = m.M
	if H != 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	I = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if I == 0 {
		goto q
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn8719(m, b+160, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(av, float64(0)) != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694862698679107584
d:
	m.G0 = b + 2256
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694862836118061056
	goto d
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	w = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if w == 1 {
		goto s
	}
	A = float64(0)
t:
	*(*float64)(unsafe.Add(a, uint32(h))) = A
	if w != 1 {
		goto u
	}
	B = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	o = Fn10151(m, c+16, c)
	a = m.M
	if o != 2 {
		e = o
		goto c
	}
	U = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto v
	}
	j = B
w:
	if base.I32_wrap_i64(g) == 2 {
		goto x
	}
	x = g
y:
	l = base.I32_wrap_i64(x)
	p = l & -129
	if p != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto z
	}
	C = float64(1)
A:
	*(*float64)(unsafe.Add(a, uint32(h))) = C
u:
	m.G0 = c + 32
	ay = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	if base.F64_ne(ay, float64(0)) != 0 {
		goto B
	}
	D = float64(770136)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = D
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	goto d
q:
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto d
r:
	if r&4294967295 != 7 {
		goto D
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto d
	}
D:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn8763(m, b+144, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9364(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if O != 7 {
		goto E
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if L == base.I32_trunc_sat_f64_u(ax) {
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn10157(m, b+192, b+48, 80, 5667144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(t+-1) {
		goto F
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+192))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto e
	}
G:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn10157(m, b+160, b+16, 80, 5667216)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn10157(m, b+176, b, 368, 5667288)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto d
F:
	if t == 0 {
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Q = Fn10003(m, b+32)
	a = m.M
	if Q == 0 {
		goto e
	}
	goto G
s:
	A = float64(1)
	goto t
v:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(B))
	goto w
i:
	q = base.I32_trunc_sat_f64_u(j)
	if q != 0 {
		goto H
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if p != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
x:
	x = 1
	goto y
H:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(W+q)))
	e = base.B2i32(X == V)
	goto c
z:
	C = float64(0)
	goto A
B:
	D = float64(432352)
	goto C
}
func Fn4583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, f, C, D, E int32
	var c, g, F, G, h, i, H, I, J, K, L, N, O, P, Q, R int64
	var j, k, l, S, T, n, U, d, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var o, p, aj, e, q, ak float64
	r = m.G0
	b = r - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+352, b+224, 97528, 2641704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	x = Fn10129(m, b+208, 98352, 14)
	a = m.M
	if x != 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	y = Fn10129(m, b+192, 98496, 12)
	a = m.M
	if y != 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	z = Fn10129(m, b+176, 98400, 14)
	a = m.M
	if z == 0 {
		goto h
	}
e:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = B + l1
	ak = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ak
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn10157(m, b+320, b+160, 6328, 2641776)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn9876(m, b+272, b+144, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
k:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2416
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
f:
	if g == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	u = Fn10003(m, b+240)
	a = m.M
	if u != 0 {
		goto g
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aj = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0))
	goto j
h:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		S = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto a
}
func Fn4714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var u, a, v, w, x, c, y, f, z, A, B, C, D, E, F, G int32
	var H int32
	var e, g, I, J, K, h, L, N, O, P, Q, R, i, j, k, S int64
	var T, U, l, V, W, X, n, o, d, p, q, r, s, Y, Z, aa int64
	var ab, ac, ad, ae, t int64
	var af, ag, ah, ai, aj, ak, al float64
	u = m.G0
	a = u - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(v-(a+416)) < 131073 {
		goto c
	}
	Fn8678(m, a+416)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	c = x + l1
	af = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = af
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	I = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = K
	Fn9900(m, a+400, a+272, a+256)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if h == 0 {
		goto f
	}
	if h != 7 {
		goto d
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+400))
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		goto d
	}
f:
	ah = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = ah
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = base.I64_extend_i32_u(f)
	switch f + -11 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = R
	Fn10157(m, a+368, a+208, 293344, 5909784)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = j
	ai = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = ai
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	S = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	Fn9901(m, a+336, a+192, a+176, a+160)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	aj = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = aj
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	V = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	Fn9900(m, a+352, a+144, a+128)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+360))
	if E != 0 {
		goto e
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+352))
	if base.I32_trunc_sat_f64_u(ak) != 0 {
		goto e
	}
	n = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = o
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	p = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn8869(m, a+336, a+112, a+96, a+80)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = r
	s = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	al = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	Y = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	aa = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aa
	Fn9901(m, a+336, a+64, a+48, a+32)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ae
	Fn9887(m, a+336, a+16, a)
	b = m.M
	H = m.ExcPending
	if H == 0 {
		t = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(b, uint32(l0))) = t
		m.G0 = a + 2464
		return
	}
a:
	return
g:
	O = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	Fn8796(m, a+368, a+240)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	L = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = N
	Fn8760(m, a+368, a+224)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695370741770616832
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(829280)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5765208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5765280)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5765352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, g, c, A, B, C, j, i, k, d, D, l, E int32
	var F, G, H int32
	var e, n, o, I, J, K, L, N, O, h, p, q, P, Q, R, S int64
	var r, s, t, f, u, T, v, U, V, W, X, Y, Z, aa, ab, ac int64
	var w int64
	var ad, ae, af, ag, ah, ai, aj float64
	x = m.G0
	b = x - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	ad = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ad
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	I = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	Fn9933(m, b+400, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ag
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9876(m, b+400, b+176, b+160, b+144, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if r == 0 {
		goto c
	}
	if r != 7 {
		goto d
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto c
	}
d:
	s = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Fn9121(m, b+336, b+112, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+336))
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	j = 0
	i = 2
	k = Fn10106(m, j, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+k))) = j
	Fn9120(m, b+384, i)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = g + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(T)
	D = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ai
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	if l != 0 {
		goto e
	}
	E = Fn10115(m, 871736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(E)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn9394(m, b+336, b+64, 2584464, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn9901(m, b+336, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		*(*int64)(unsafe.Add(a, uint32(l0))) = w
		m.G0 = b + 2496
		return
	}
a:
	return
c:
	Fn10017(m, 42, 97192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto f
}
func Fn5239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, w, g, c, x, y, z, A, B, C, e, D int32
	var h, i, E, F, G int32
	var H, I, J, K, j, k, l, L, N, O, P, Q, R, S, T, U int64
	var V, n, W, X, Y, Z, aa, ab, ac, o, p, ad, ae, af, q int64
	var d, ag, ah, ai, f, r, aj float64
	s = m.G0
	b = s - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	Fn10157(m, b+240, b+176, 721928, 5530200)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn10157(m, b+224, b+160, 723760, 5530272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	k = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn10157(m, b+192, b+144, 444352, 5530344)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if y == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn9166(m, b+2320, b+128, 444352, b+112, 5530416, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = d
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	ah = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ah
	A = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if A == 0 {
		goto f
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn9166(m, b+208, b+96, 725136, b+80, 5530488, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = d
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ai = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9166(m, b+2320, b+64, 724936, b+48, 5530560, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	f = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto g
	}
	r = float64(0)
	if base.F64_gt(f, r)|base.F64_lt(f, r) == 1 {
		goto b
	}
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2336
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = 37
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(h)
	i = g + h
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))))
	aj = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn9166(m, b+2320, b+16, 137896, b, 5530632, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
g:
	if e&255 == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	D = Fn10003(m, b+32)
	a = m.M
	if D == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var u, a, v, w, x, c, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	var J, K, L, N, O, P, Q, R, S, f, g, T, d, e, U, V int64
	var W, X, h, Y, Z, i, aa, ab, ac, j, ad, ae, af, ag, ah, k int64
	var l, n, o, ai, aj, p int64
	var ak, al, am, q, r, an, s, t, ao float64
	u = m.G0
	a = u - 2416
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(v-(a+368)) < 131073 {
		goto e
	}
	Fn8678(m, a+368)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	c = x + l1
	J = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = J
	ak = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = ak
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = L
	Fn10157(m, a+320, a+240, 183536, 5170560)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = O
	Fn10157(m, a+304, a+224, 593888, 5170632)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = S
	Fn9900(m, a+352, a+208, a+192)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if f == 0 {
		goto b
	}
	if f != 7 {
		goto f
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+352))
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto b
	}
f:
	am = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = am
	g = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	T = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = T
	Fn10157(m, a+288, a+176, 680168, 5170704)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	U = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = X
	Fn9870(m, a+272, a+160, a+144, a+128)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+280))
	if 1 < uint64(h+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+272))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto d
	}
b:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(b, uint32(l0))) = p
	m.G0 = a + 2416
	return
a:
	return
d:
	an = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = an
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	aa = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	Fn9886(m, a+256, a+96, a+80)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if 1 < uint64(j+-1) {
		goto h
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+256))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto c
	}
	goto b
g:
	if h == 0 {
		goto d
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = Z
	D = Fn10003(m, a+112)
	b = m.M
	if D != 0 {
		goto b
	}
	goto d
c:
	af = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = af
	ao = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = ao
	ag = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ah
	Fn10157(m, a+288, a+48, 183536, 5170776)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	Fn10157(m, a+288, a+32, 593888, 5170848)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = o
	ai = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	Fn9887(m, a+288, a+16, a)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	if j == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ae
	F = Fn10003(m, a+64)
	b = m.M
	if F != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, c, z, A, B, C, D, E, F, G, H, I int32
	var f, p, q, J, K, L, N, O, P, Q, R, S, T, i, d, U int64
	var V, r, s, j, W, X, Y, Z, l, aa, ab, ac, t, u, ad, ae int64
	var af, ag, k, g int64
	var ah, ai, n, e, aj, ak, al, o, h float64
	v = m.G0
	b = v - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	c = y + l1
	ah = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	ai = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn9876(m, b+336, b+240, b+224, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Fn10157(m, b+320, b+176, 111736, 5892576)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	Fn9900(m, b+272, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if i == 0 {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if i != 7 {
		d = i
		e = n
		goto d
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		d = i
		e = n
		goto d
	}
f:
	d = 7
	e = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	if d != 7 {
		g = d
		h = e
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		g = d
		h = e
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	Fn10157(m, b+272, b+128, 128032, 5892648)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if D == 5 {
		g = d
		h = e
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aj
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	ak = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ak
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	Fn9876(m, b+272, b+112, b+96, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	if l == 0 {
		goto e
	}
	if l != 7 {
		goto g
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto e
	}
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn10157(m, b+272, b+48, 128032, 5892720)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn6060(m, b+304, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn9900(m, b+272, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if k == 0 {
		goto h
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if k != 7 {
		g = k
		h = o
		goto b
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		g = k
		h = o
		goto b
	}
h:
	g = 7
	h = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2432
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, H, I, h, l, n, o, J, K, L, N, O, P, Q, p int64
	var c, q, r, R, S, T, U, V, W, X, Y, Z, aa, s int64
	var ab, b, t, ac, ad, u, ae, g, af, ag, ah, ai, i, v, aj, w int32
	var x, y, ak, j, al, am, z, an, A, k, ao, ap, aq, B, ar, e int32
	var as, C, at, D, E, au, av int32
	var aw, ax, F, G float64
	_ = ag
	f = 0
	ab = m.G0
	b = ab - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if t != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= ac {
		goto h
	}
	h = -2251799813685248
i:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn9115(m, b+112, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ai != 1 {
		z = 0
		goto j
	}
k:
	i = l1 + 64
l:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aj == v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	J = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if J == 38 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
o:
	j = i
p:
	K = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	al = *(*int32)(unsafe.Add(a, _consts[37]))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if am == 1 {
		goto l
	}
	z = al
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn9150(m, b+80, b+32, b+16, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+112))
	k = A + base.I32_trunc_sat_f64_u(ax)
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ao) < 3 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 2 < uint32(ap) {
		goto r
	}
q:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
a:
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(r+-1) {
		goto s
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+64))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto b
	}
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	X = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = Y
	e = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if e == 0 {
		goto c
	}
	as = 0
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	if C == as {
		goto c
	}
	if uint32(e) < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, _consts[39]))
	D = int32(uint32(e) >> 5)
	E = at + D&134217472 + D&224
	Z = *(*int64)(unsafe.Add(a, uint32(E)))
	aa = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if Z&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(aa^-1) == 0 {
		goto c
	}
t:
	au = *(*int32)(unsafe.Add(a, _consts[40]))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(e)>>9)))) = uint8(av)
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
u:
	m.G0 = b + 144
	return
g:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	if t == 1 {
		goto k
	}
	ae = m.G0
	g = ae - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(g))) = 33554836
	af = *(*int32)(unsafe.Add(a, _consts[41]))
	ag = Fn9991(m, af, 33554854, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	d = *(*int64)(unsafe.Add(a, uint32(l1+ad)+168))
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
		goto d
	}
	if d&4398046511104 == 0 {
		h = d
		goto i
	}
	u = b + 96
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	goto d
e:
	return
m:
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = ak
	goto o
n:
	aw = *(*float64)(unsafe.Add(a, uint32(i)))
	w = base.I32_trunc_sat_f64_u(aw)
	if w != 0 {
		goto v
	}
	x = 2
w:
	*(*int32)(unsafe.Add(a, _consts[37])) = x
	if w != 0 {
		goto x
	}
	y = l1 + 48
y:
	j = y
	goto p
v:
	x = 1
	goto w
x:
	y = i
	goto y
r:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = *(*int64)(unsafe.Add(a, uint32(A+aq)+16))
	if c == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		B = b + 64
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	T = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto u
s:
	if r == 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	ar = Fn10003(m, b)
	a = m.M
	if ar == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn7245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, i, k, l, n, d, D, o, E, F, f, h, G int32
	var c, p, H, I, J, K, L, N, O, P, Q int32
	var e, R, S, T, q, U, V, W, X, Y, Z, aa, ab, ac, r, ad int64
	var ae, af, ag, ah, ai, aj, ak, s, t, u, v, al, j, w, x, am int64
	var an, ao, ap, aq, ar, as, at int64
	var au, av, aw, g, ax, y, z float64
	A = m.G0
	b = A - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	k = i + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2320)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	au = *(*float64)(unsafe.Add(a, uint32(k)+2312))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*float64)(unsafe.Add(a, uint32(l5)))
	aw = *(*float64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 3
	Fn9120(m, b+304, l)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+304))
	n = base.I32_trunc_sat_f64_u(g)
	d = i + n
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(T)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694466187298340864
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aw
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = av
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 724000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	Fn9394(m, b+224, b+184, 2479416, b+168)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	f = b + 208
	h = b + 152
	G = m.G0
	c = G - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	Fn8721(m, c+32, c+16)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(r+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(ax))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[24]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(J)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn10157(m, b+272, b+120, 376, 5491104)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	u = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u) {
		goto n
	}
	v = u
o:
	j = v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2384
	return
l:
	if r == 0 {
		goto f
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	K = Fn10003(m, b+136)
	a = m.M
	if K == 0 {
		goto f
	}
	goto e
b:
	j = s<<43 | base.I64_extend_i32_u(n) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	al = Fn9997(m, g)
	a = m.M
	j = al
	goto g
n:
	v = 9221120237041090560
	goto o
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto q
}
func Fn7380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4694815900715450368
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(764680)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5657928)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5658000)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5658072)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn7518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, f, C, D, E int32
	var c, g, F, G, h, i, H, I, J, K, L, N, O, P, Q, R int64
	var j, k, l, S, T, n, U, d, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai int64
	var o, p, aj, e, q, ak float64
	r = m.G0
	b = r - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto f
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn10157(m, b+352, b+224, 97528, 2638392)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	x = Fn10129(m, b+208, 99776, 20)
	a = m.M
	if x != 0 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	y = Fn10129(m, b+192, 99848, 24)
	a = m.M
	if y != 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	z = Fn10129(m, b+176, 99912, 22)
	a = m.M
	if z == 0 {
		goto h
	}
e:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(j == 0) == 0 {
		goto i
	}
	e = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = B + l1
	ak = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ak
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn10157(m, b+320, b+160, 6328, 2638464)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn9876(m, b+272, b+144, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
k:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn10004(m, l0, b+80, b+64)
	a = m.M
a:
	m.G0 = b + 2416
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto m
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
f:
	if g == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	u = Fn10003(m, b+240)
	a = m.M
	if u != 0 {
		goto g
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aj = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0))
	goto j
h:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		k = 2
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
		l = 0
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		S = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
		T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		Fn10004(m, l0, b+48, b+32)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto a
}
func Fn7773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, d, e, D, E, f, g, F, G, H, h int32
	var I, J, K, L, i int32
	var j, k, N, O, P, Q, R, l, S, T, U, V, W, n, X, Y int64
	var Z, aa, ab, o, ac, ad, ae, af, ag, p, ah, ai, aj, ak, al, q int64
	var am, an, ao, ap, aq int64
	var ar, as, r, s, at, t, u, au, v, c, w, av, aw, x float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4631952216750555136
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N != k {
		goto h
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ar, float64(48)) != 0 {
		goto e
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4634274385308418048
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = n
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X != n {
		goto i
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.F64_ge(at, float64(65))
	if f != 0 {
		goto f
	}
	if f != 0 {
		goto j
	}
	t = float64(0)
k:
	c = t
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	w = float64(0)
	if base.F64_gt(c, w)|base.F64_lt(c, w) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4636526185122103296
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah != p {
		goto m
	}
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(av, float64(97)) != 0 {
		goto g
	}
n:
	x = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
l:
	m.G0 = b + 2256
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4633218854145753088
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = l
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S != l {
		goto p
	}
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.F64_le(as, float64(57))
	if d == 0 {
		goto c
	}
	if d != 0 {
		goto q
	}
	r = float64(0)
r:
	c = r
	goto b
h:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	B = Fn10149(m, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 1 < uint32(B) {
		goto c
	}
	goto e
p:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	e = Fn10149(m, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = base.B2i32(e < 1)
	if E == 0 {
		goto c
	}
	if e < 1 {
		goto s
	}
	s = float64(0)
t:
	c = s
	goto b
q:
	r = float64(1)
	goto r
s:
	s = float64(1)
	goto t
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4634626229029306368
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac != o {
		goto u
	}
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.F64_le(au, float64(70))
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	v = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	c = v
	goto b
i:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	g = Fn10149(m, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if uint32(g) <= 1 {
		goto f
	}
	if uint32(g) < 2 {
		goto w
	}
	u = float64(0)
x:
	c = u
	goto b
j:
	t = float64(1)
	goto k
w:
	u = float64(1)
	goto x
u:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	G = Fn10149(m, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = base.B2i32(G < 1)
	goto v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4636878028842991616
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = q
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am != q {
		goto y
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.F64_le(aw, float64(102))
z:
	x = base.F64_convert_i32_u(i)
	goto o
m:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	I = Fn10149(m, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 1 < uint32(I) {
		goto n
	}
	goto g
y:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	K = Fn10149(m, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = base.B2i32(K < 1)
	goto z
}
func Fn7776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, l, c, e, G, f, i, H, n, o, p, I, J int32
	var K, q, g, L, h, j, N, r, s, t, O, u, P, Q, R, k int32
	var S int32
	var d, T, U, V, W, v, w, x, X, Y, Z, aa, ab, ac, ad, ae int64
	var y, af, ag, ah, z, A, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, B, C, as, at, au float64
	D = m.G0
	b = D - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if T == 7 {
		goto h
	}
	e = l
i:
	if e == 0 {
		f = l
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = G
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[43])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + H
	o = i & 65535
	p = o << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	ar = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ar
k:
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	Fn10157(m, b+256, b+144, 263400, 3515712)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(x+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+256))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto d
	}
e:
	u = c + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	au = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn10157(m, b+240, b+96, 376, 3515856)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn8763(m, b+192, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	A = 4688760958900764672
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn9218(m, b+224, b+64, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = b + 224
m:
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9881(m, l0, b+16, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 2336
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aq)
	goto i
c:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	Fn9162(m, b+208, b+160, 245536, 3515640)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto k
d:
	q = 0
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Z == 7 {
		goto n
	}
	g = q
o:
	if g == 0 {
		h = q
		goto p
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = L
p:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[44])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + N
	s = j & 65535
	t = s << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	at = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = at
g:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	k = b + 240
	goto m
l:
	if x == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	K = Fn10003(m, b+128)
	a = m.M
	if K == 0 {
		goto e
	}
	goto d
n:
	g = base.I32_trunc_sat_f64_u(as)
	goto o
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn9162(m, b+208, b+112, 306640, 3515784)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn7941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var h, f, W, c, q, X, l, r, n, s, Y, Z, aa, e, t int32
	var i, u, o, v, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al int64
	var am, x, y, an, ao, ap, aq, z, g, ar, as, at, A, p, au, av int64
	var aw int64
	var d, ax, ay, az, B, C, D, E, j, F, aA, G float64
	_ = X
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+224)) < 131073 {
		goto f
	}
	Fn8678(m, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(u)
	switch k {
	case 0:
		goto j
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto k
	case 3:
		goto g
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	}
	if k == 67 {
		goto o
	}
	if k != 195 {
		goto g
	}
o:
	d = float64(2856)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	K = Fn10129(m, b+128, 216, 6)
	a = m.M
	if K != 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	L = Fn10129(m, b+96, 111656, 6)
	a = m.M
	if L == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn8719(m, b+160, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695333152216842240
e:
	m.G0 = b + 2272
	return
a:
	return
k:
	d = float64(96584)
	goto b
g:
	d = float64(111656)
	goto b
l:
	d = float64(96632)
	goto b
m:
	d = float64(96616)
	goto b
n:
	d = float64(96600)
	goto b
j:
	d = float64(536)
	goto b
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto e
p:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	h = b + 160
	f = b + 112
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	if z == 1 {
		goto r
	}
	D = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(h))) = D
	if z != 1 {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(f)))
	g = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	q = Fn10151(m, c+16, c)
	a = m.M
	if q != 2 {
		e = q
		goto c
	}
	X = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto u
	}
	j = E
v:
	if base.I32_wrap_i64(g) == 2 {
		goto w
	}
	A = g
x:
	l = base.I32_wrap_i64(A)
	r = l & -129
	if r != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto i
	}
	e = 0
c:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if e != 0 {
		goto y
	}
	F = float64(1)
z:
	*(*float64)(unsafe.Add(a, uint32(h))) = F
t:
	m.G0 = c + 32
	aA = *(*float64)(unsafe.Add(a, uint32(b)+160))
	t = base.F64_ne(aA, float64(0))
	if t != 0 {
		goto A
	}
	p = 67
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	if t != 0 {
		goto C
	}
	G = float64(813800)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	goto e
q:
	if u&4294967295 != 7 {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto e
	}
E:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn8763(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9364(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if R != 7 {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if P == base.I32_trunc_sat_f64_u(az) {
		goto d
	}
F:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+192, b+48, 80, 5759592)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto G
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
H:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn10157(m, b+160, b+16, 80, 5759664)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn10157(m, b+176, b, 368, 5759736)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto e
G:
	if w == 0 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	T = Fn10003(m, b+32)
	a = m.M
	if T == 0 {
		goto d
	}
	goto H
r:
	D = float64(1)
	goto s
u:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(E))
	goto v
i:
	s = base.I32_trunc_sat_f64_u(j)
	if s != 0 {
		goto I
	}
	e = 1
	goto c
h:
	n = 0
	if l != 1 {
		e = n
		goto c
	}
	if r != 67 {
		e = n
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		e = n
		goto c
	}
	goto i
w:
	A = 1
	goto x
I:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+s)))
	e = base.B2i32(aa == Y)
	goto c
y:
	F = float64(0)
	goto z
A:
	p = 195
	goto B
C:
	G = float64(432352)
	goto D
}
func Fn8275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, d, e, D, E, f, g, F, G, H, h int32
	var I, J, K, L, i int32
	var j, k, N, O, P, Q, R, l, S, T, U, V, W, n, X, Y int64
	var Z, aa, ab, o, ac, ad, ae, af, ag, p, ah, ai, aj, ak, al, q int64
	var am, an, ao, ap, aq int64
	var ar, as, r, s, at, t, u, au, v, c, w, av, aw, x float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4631952216750555136
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N != k {
		goto h
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ar, float64(48)) != 0 {
		goto e
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4634274385308418048
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = n
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X != n {
		goto i
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.F64_ge(at, float64(65))
	if f != 0 {
		goto f
	}
	if f != 0 {
		goto j
	}
	t = float64(0)
k:
	c = t
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	w = float64(0)
	if base.F64_gt(c, w)|base.F64_lt(c, w) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4636526185122103296
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = p
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah != p {
		goto m
	}
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(av, float64(97)) != 0 {
		goto g
	}
n:
	x = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
l:
	m.G0 = b + 2256
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4633218854145753088
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = l
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S != l {
		goto p
	}
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.F64_le(as, float64(57))
	if d == 0 {
		goto c
	}
	if d != 0 {
		goto q
	}
	r = float64(0)
r:
	c = r
	goto b
h:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	B = Fn10149(m, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 1 < uint32(B) {
		goto c
	}
	goto e
p:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	e = Fn10149(m, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = base.B2i32(e < 1)
	if E == 0 {
		goto c
	}
	if e < 1 {
		goto s
	}
	s = float64(0)
t:
	c = s
	goto b
q:
	r = float64(1)
	goto r
s:
	s = float64(1)
	goto t
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4634626229029306368
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac != o {
		goto u
	}
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.F64_le(au, float64(70))
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	v = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	c = v
	goto b
i:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	g = Fn10149(m, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if uint32(g) <= 1 {
		goto f
	}
	if uint32(g) < 2 {
		goto w
	}
	u = float64(0)
x:
	c = u
	goto b
j:
	t = float64(1)
	goto k
w:
	u = float64(1)
	goto x
u:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	G = Fn10149(m, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = base.B2i32(G < 1)
	goto v
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4636878028842991616
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = q
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am != q {
		goto y
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.F64_le(aw, float64(102))
z:
	x = base.F64_convert_i32_u(i)
	goto o
m:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	I = Fn10149(m, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 1 < uint32(I) {
		goto n
	}
	goto g
y:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	K = Fn10149(m, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = base.B2i32(K < 1)
	goto z
}
func Fn8344(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, v, w int32
	var c, x, y, z, A, h, e, i, f, B, C, j, g, D, E, F int64
	var G, H, I, J, k, l, d, K, L, N, O, P, Q int64
	var R, n float64
	o = m.G0
	a = o - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(p-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	Fn10157(m, a+320, a+64, 732208, 5521560)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+328))
	if s != 1 {
		goto g
	}
	z = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	Fn10157(m, a+320, a+48, 732208, 5521632)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if h == 1 {
		goto h
	}
	if base.I32_wrap_i64(h) == 1 {
		goto c
	}
i:
	B = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	Fn10157(m, a+320, a+32, 732208, 5521704)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+320))
	j = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if j != 1 {
		goto j
	}
	if base.F64_eq(n, float64(0)) != 0 {
		goto d
	}
e:
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	Fn10157(m, a+336, a+16, 732208, 5521776)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if F&4294967167 != 67 {
		goto k
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
f:
	k = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = l
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = 4694633931541053440
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4694633519224193024
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4683344489744433152
	Fn10143(m, a+352, 5, a+128)
	b = m.M
l:
	K = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = L
m:
	N = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = O
n:
	P = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(l0))) = Q
	m.G0 = a + 2448
	return
a:
	return
g:
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4694634137699483648
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 4694633519224193024
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 0
	Fn10143(m, a+384, 3, a+80)
	b = m.M
	goto n
c:
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = 4694633519224193024
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = i
	Fn10143(m, a+368, 3, a+272)
	b = m.M
	goto m
h:
	R = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if base.F64_ne(R, float64(-1)) != 0 {
		goto i
	}
	goto c
d:
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4694633794102099968
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4694633519224193024
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 0
	Fn10143(m, a+352, 3, a+224)
	b = m.M
	goto l
j:
	if base.I32_wrap_i64(j) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto e
	}
	goto d
k:
	I = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	Fn9072(m, a+208, a)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, n, K, d, h, L, c, o, N, O, P, Q int32
	var R, S, T, U int32
	var i, V, p, W, X, Y, Z, q, aa, ab, ac, ad, r, ae, af, ag int64
	var ah, ai, aj, ak, al, s, t, u, am, j, v, w, x, an, k, y int64
	var z, A, B, ao, l, C, D, ap, aq int64
	var ar, e, f, as, E, F, g float64
	G = m.G0
	b = G - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+256)) < 131073 {
		goto e
	}
	Fn8678(m, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	n = J + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(n)+848)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	ar = *(*float64)(unsafe.Add(a, uint32(n)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ar
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn10157(m, b+192, b+136, 45288, 3092784)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	f = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = b + 176
	h = b + 120
	L = m.G0
	c = L - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto l
	}
	if o != 33 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab
	Fn8721(m, c+32, c+16)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	Fn8779(m, d, c)
	a = m.M
f:
	m.G0 = c + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(r+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+176))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto g
	}
h:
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
l:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(as))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[24]))))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(int32(uint32(P)>>4) & 1)
	goto f
m:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto f
g:
	Fn9120(m, b+224, 8)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn10157(m, b+208, b+88, 376, 3092856)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn9306(m, b+192, b+72, b+56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = p + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	t = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(t) {
		goto p
	}
	u = t
q:
	j = u
i:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	v = q + -1
	if 3 < uint64(v) {
		goto c
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto s
	}
	x = w
t:
	k = x
j:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto d
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto u
	}
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto v
	}
	B = A
w:
	l = B
k:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn9895(m, l0, b+40, b+24, b+8, 3, b+152)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = b + 2304
	return
n:
	if r == 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Q = Fn10003(m, b+104)
	a = m.M
	if Q == 0 {
		goto h
	}
	goto g
b:
	j = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
o:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	am = Fn9997(m, e)
	a = m.M
	j = am
	goto i
p:
	u = 9221120237041090560
	goto q
c:
	k = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
r:
	if base.F64_ge(f, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
y:
	an = Fn9997(m, f)
	a = m.M
	k = an
	goto j
s:
	x = 9221120237041090560
	goto t
d:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
u:
	if base.F64_ge(g, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
z:
	ao = Fn9997(m, g)
	a = m.M
	l = ao
	goto k
v:
	B = 9221120237041090560
	goto w
}
func Fn8744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, A, B, C, D, E, F, o, G, H, I, J, K, p, L, N int64
	var O, P, Q, q, R, S, T, U, V, W, X, r, Y, Z, aa, ab int64
	var ac int64
	var ad, b, ae, af, ag, ah, ai, s, d, t, h, aj, ak, u, i, al int32
	var v, j, am int32
	var f, an, ao, e, k, w, x, g, y, l, ap, c, aq, z float64
	n = 0
	ad = m.G0
	b = ad - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn8723(m, b+304, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	Fn9188(m, b+320, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+320))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag != 1 {
		goto g
	}
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = an
h:
	k = float64(0)
	if base.F64_gt(e, k)|base.F64_lt(e, k) != 1 {
		g = k
		goto b
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto i
	}
	g = e
b:
	if base.F64_lt(g, float64(0)) != 0 {
		goto j
	}
	y = math.Float64frombits(uint64(0x8000000000000000))
k:
	l = base.F64_add(g, y)
	if base.F64_ge(l, f) != 0 {
		goto d
	}
	if base.F64_lt(l, float64(0)) != 0 {
		goto d
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = f
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	Fn8745(m, b+272, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	ap = *(*float64)(unsafe.Add(a, uint32(b)+272))
	s = base.I32_trunc_sat_f64_u(ap)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(s)
	if base.F64_gt(f, float64(0)) == 0 {
		goto l
	}
	d = 0
	c = float64(0)
m:
	if base.F64_ne(l, c) != 0 {
		goto n
	}
	if -1 < d {
		h = d
		goto o
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto p
	}
	t = 0
q:
	h = t
o:
	if 2147483646 < uint32(h) {
		goto e
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn10112(m, s, h, b)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
c:
	v = d + 1
	if v < d {
		goto r
	}
	j = v
s:
	z = base.F64_convert_i32_s(j)
	if base.F64_gt(f, z) != 0 {
		d = j
		c = z
		goto m
	}
l:
	m.G0 = b + 336
	return
a:
	return
g:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	Fn9062(m, b+320, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+320))
	e = ao
	goto h
i:
	w = float64(0)
	x = base.F64_trunc(e)
	if base.F64_eq(x, w) != 0 {
		g = w
		goto b
	}
	g = x
	goto b
d:
	Fn10017(m, 45, 60128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	y = f
	goto k
n:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = c
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn9193(m, b+288, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if -1 < d {
		i = d
		goto t
	}
	if base.F64_gt(c, float64(0)) != 0 {
		goto u
	}
	u = 0
v:
	i = u
t:
	if 2147483646 < uint32(i) {
		goto f
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn10112(m, base.I32_trunc_sat_f64_u(aq), i, b+64)
	a = m.M
	goto c
p:
	t = -1
	goto q
e:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn9292(m, b+320, b+48, b+32, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
u:
	u = -1
	goto v
f:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = c
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn9292(m, b+272, b+112, b+96, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
r:
	j = 2147483647
	goto s
}
func Fn8797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, r, s, f, t, P, Q, u, R, S, T, v, w, U, V int32
	var x, i, j, c, y, W, X, z, Y, A, Z, B, C, D, aa, E int32
	var ab, ac, ad, F, G, k, H, I, ae, l, af, ag, ah, ai, aj int32
	var ak, n, al, g, o, am, h float64
	var p, J, K, an, ao, ap, d, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, q, L, N, aA, aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL int64
	_, _, _, _, _ = T, V, W, ag, ai
	O = m.G0
	b = O - 304
	m.G0 = b
	r = -1
	s = 0
k:
	if r == 1 {
		D = s
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f&-129 == 67 {
		goto d
	}
	if f < 6 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = 0
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ak) == t) == t {
		goto l
	}
d:
	Fn10017(m, 42, 58488)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 304
	return
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = aj + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = ah + -1
	goto b
a:
	ad = int32(m.ExcTag)
	aL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ad == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if D != 0 {
		goto n
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(q) != 7 {
		h = o
		e = q
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		h = o
		e = q
		goto e
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	N = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn9293(m, b+256, b+72, b+56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+256))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	h = am
	e = aC
e:
	E = base.I32_wrap_i64(e)
	if E != 5 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	Fn8736(m, l0, b+24, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
l:
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(p) != 7 {
		g = n
		d = p
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		g = n
		d = p
		goto g
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn9293(m, b+208, b+152, b+136)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	g = al
	d = ap
g:
	u = base.I32_wrap_i64(d)
	if u != 5 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
h:
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = av
	if f != 33 {
		goto s
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn9307(m, l0, b+104, b+88)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	if u&-129 == 67 {
		aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn9072(m, b+192, b+120)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	w = v + 1
	*(*int32)(unsafe.Add(a, _consts[45])) = w
	U = *(*int32)(unsafe.Add(a, _consts[46]))
	if v < U {
		A = w
		goto i
	}
	V = 0
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	if x <= i {
		y = i
		goto t
	}
	j = i
u:
	if j != 0 {
		goto v
	}
	c = 8
w:
	if c < x {
		j = c
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	y = c
t:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[47]))
	z = Fn8674(m, X, y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = z
	if z != 0 {
		goto x
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	B = Z + A*164 + -164
	C = b + 172
	if C == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = 0
	goto c
x:
	Y = *(*int32)(unsafe.Add(a, _consts[45]))
	A = Y
	goto i
v:
	c = j << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = h
	if E&-129 == 67 {
		aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	Fn9072(m, b+176, b+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
o:
	F = int32(aL)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 172
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I == 0 {
		goto j
	}
	if H == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae == H {
		goto z
	}
	l = 0
A:
	if l != 0 {
		goto B
	}
	Fn66(m, k, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	r = l
	s = G
	goto k
j:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = I
	goto A
}
func Fn8852(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, aD, b, aE, K, L, aF, aG, aH, N, x, O, y, c, i, aI int32
	var j, P, e, aJ, aK, aL, Q, aM, R, aN, S, z, aO, T, aP, aQ int32
	var aR, k, d, U, V, A, aS, W, l, X, Y, aT, aU, aV, Z, aa int32
	var ab, n, aW, B, aX, ac, C, t, aY, aZ, ad, D, ae, u, a0, a1 int32
	var af, a2, o, f, ag, ah, E, a3, ai, p, aj, ak, a4, a5, a6, al int32
	var am, an, q, ao, v, a7, a8, F int32
	var ap, aq, a9, ba, ar, as, g, at, bb, bc, bd, au, be, bf, bg, bh int64
	var bi int64
	var bj, bk, av, w, aw, G, bl, h, H, ax, bm, r, I, ay, az, bn float64
	var bo, bp, s, J, aA, aB, bq float64
	_, _, _, _, _, _ = aC, aE, aT, aU, a4, a5
	aC = 0
	ap = 0
	aD = m.G0
	b = aD - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	a9 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	aE = 8
	ba = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	bj = *(*float64)(unsafe.Add(a, _consts[48]))
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[49])))
	K = Fn10151(m, b+80, b+64)
	a = m.M
	if K != 2 {
		N = K
		goto l
	}
	if ar == 2 {
		goto b
	}
	if ar&4294967167 != 67 {
		goto b
	}
	L = base.I32_trunc_sat_f64_u(bj)
	if L == 0 {
		goto c
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+L)))
	N = base.B2i32(aH == aF)
l:
	if N != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, _consts[49])) = 1
	x = 0
	bk = *(*float64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, _consts[48])) = 0
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	O = base.I32_trunc_sat_f64_u(bk)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(O)
	y = Fn10106(m, x, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(y)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + O
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI == x {
		T = x
		goto m
	}
	av = float64(0)
	w = av
	j = 0
	aw = av
n:
	if -1 < j {
		e = j
		goto o
	}
	if base.F64_gt(w, float64(0)) != 0 {
		goto p
	}
	P = 0
q:
	e = P
o:
	if 2147483646 < uint32(e) {
		goto d
	}
	if base.F64_ne(w, base.F64_convert_i32_u(e)) != 0 {
		goto d
	}
	G = float64(0)
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aJ) <= uint32(e) {
		h = G
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(aK) <= uint32(e) {
		h = G
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aL+e<<3)))
	if g == 0 {
		h = G
		goto a
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	h = base.F64_reinterpret_i64(g)
a:
	R = base.I32_trunc_sat_f64_u(h)
	aN = *(*int32)(unsafe.Add(a, uint32(c+R)))
	if aN != 0 {
		goto s
	}
	H = float64(1)
t:
	S = j + 1
	if S < j {
		goto u
	}
	z = S
v:
	ax = base.F64_convert_i32_s(z)
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(ax, base.F64_convert_i32_u(aO)) != 0 {
		w = ax
		j = z
		aw = H
		goto n
	}
	T = base.F64_ne(H, float64(0))
m:
	aP = 8
	aQ = 0
	aR = m.G0
	k = aR - 16
	m.G0 = k
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	U = d + 1
	V = U * 24
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	if A < V {
		goto w
	}
	bm = *(*float64)(unsafe.Add(a, _consts[52]))
	az = bm
x:
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = U
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = d*24 + base.I32_trunc_sat_f64_u(az)
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto y
	}
	ab = aa
z:
	n = aV + ab
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aP)
	m.G0 = k + 16
	aW = *(*int32)(unsafe.Add(a, uint32(c+y)))
	if aW != 0 {
		goto A
	}
	bn = *(*float64)(unsafe.Add(a, _consts[52]))
	ad = d * 24
	D = base.I32_trunc_sat_f64_u(bn)
B:
	ae = c + ad
	u = ae + D
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if a0 != -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l0
D:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l0
	if T == 0 {
		F = d
		goto e
	}
	af = 0
	a2 = m.G0
	o = a2 - 16
	m.G0 = o
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	ag = f + 1
	ah = ag * 24
	E = *(*int32)(unsafe.Add(a, _consts[51]))
	if E < ah {
		goto E
	}
	bp = *(*float64)(unsafe.Add(a, _consts[52]))
	aB = bp
F:
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = ag
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	al = f*24 + base.I32_trunc_sat_f64_u(aB)
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto G
	}
	an = am
H:
	q = a6 + an
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(af)
	m.G0 = o + 16
	bq = *(*float64)(unsafe.Add(a, _consts[52]))
	ao = base.I32_trunc_sat_f64_u(bq)
	v = ae + ao
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if a7 != -1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
J:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = f
	F = d
e:
	m.G0 = b + 176
	return F
c:
	F = l0
	goto e
p:
	P = -1
	goto q
f:
	bl = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = bl
	goto a
d:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = w
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	bb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	bd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	Fn9290(m, b+160, b+48, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto g
	}
	goto f
r:
	if g&4398046511104 != 0 {
		Q = b + 160
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	h = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto a
g:
	return 0
s:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(R)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	be = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	Fn10120(m, b+160, y, b+16)
	a = m.M
	H = aw
	goto t
u:
	z = 2147483647
	goto v
w:
	if A != 0 {
		goto K
	}
	r = float64(8192)
L:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	W = base.I32_trunc_sat_f64_s(r)
M:
	l = W
N:
	if l < V {
		l = l << 1
		goto N
	}
	Fn8829(m, k, l)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(k)+8))
	I = *(*float64)(unsafe.Add(a, uint32(k)))
	ay = *(*float64)(unsafe.Add(a, _consts[52]))
	if base.F64_eq(ay, float64(0)) != 0 {
		goto i
	}
	X = d * 24
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, Y+base.I32_trunc_sat_f64_u(I), Y+base.I32_trunc_sat_f64_u(ay), X)
i:
	*(*int64)(unsafe.Add(a, _consts[53])) = bf
	aT = 0
	*(*float64)(unsafe.Add(a, _consts[52])) = I
	*(*int32)(unsafe.Add(a, _consts[51])) = l
	az = I
	goto x
h:
	aS = Fn10005(m, r)
	a = m.M
	W = aS
	goto M
K:
	r = base.F64_convert_i32_s(A)
	goto L
y:
	ab = Z
	goto z
A:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	B = Fn8848(m, b, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	ac = d * 24
	bo = *(*float64)(unsafe.Add(a, _consts[52]))
	C = base.I32_trunc_sat_f64_u(bo)
	t = c + ac + C
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aY != -1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = B
P:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	ad = ac
	D = C
	goto B
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(c+aZ*24+C)+16)) = B
	goto P
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(c+a1*24+D)+16)) = l0
	goto D
E:
	if E != 0 {
		goto Q
	}
	s = float64(8192)
R:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(s)
S:
	p = ai
T:
	if p < ah {
		p = p << 1
		goto T
	}
	Fn8829(m, o, p)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(o)+8))
	J = *(*float64)(unsafe.Add(a, uint32(o)))
	aA = *(*float64)(unsafe.Add(a, _consts[52]))
	if base.F64_eq(aA, float64(0)) != 0 {
		goto k
	}
	aj = f * 24
	if aj == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ak+base.I32_trunc_sat_f64_u(J), ak+base.I32_trunc_sat_f64_u(aA), aj)
k:
	*(*int64)(unsafe.Add(a, _consts[53])) = bi
	a4 = 0
	*(*float64)(unsafe.Add(a, _consts[52])) = J
	*(*int32)(unsafe.Add(a, _consts[51])) = p
	aB = J
	goto F
j:
	a3 = Fn10005(m, s)
	a = m.M
	ai = a3
	goto S
Q:
	s = base.F64_convert_i32_s(E)
	goto R
G:
	an = al
	goto H
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(c+a8*24+ao)+16)) = f
	goto J
}
func Fn9772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, y, z, f, A, B int32
	var C, D int32
	var d, E, F, G, H, I, J, K, L, N, O, P, Q, e, R, S int64
	var T, U, V, W, X, Y, g, h, Z, aa, ab, ac, i, j, ad, ae int64
	var k, c, l, n, af, ag, ah, ai int64
	var aj float64
	o = m.G0
	b = o - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+416)) < 131073 {
		goto d
	}
	Fn8678(m, b+416)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	r = Fn10129(m, b+256, 1141536, 8)
	a = m.M
	if r == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
b:
	m.G0 = b + 2464
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	s = Fn10129(m, b+240, 1141552, 9)
	a = m.M
	if s != 0 {
		K = *(*int64)(unsafe.Add(a, _consts[56]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
		L = *(*int64)(unsafe.Add(a, _consts[57]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	t = Fn10129(m, b+224, 1155736, 8)
	a = m.M
	if t == 0 {
		goto f
	}
	Fn9661(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	v = Fn10129(m, b+208, 1141952, 15)
	a = m.M
	if v == 0 {
		goto g
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	R = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn9881(m, l0, b+192, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	x = Fn10129(m, b+160, 1155752, 8)
	a = m.M
	if x == 0 {
		goto h
	}
	Fn9660(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	z = Fn10129(m, b+144, 1155792, 4)
	a = m.M
	if z != 0 {
		X = *(*int64)(unsafe.Add(a, _consts[60]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
		Y = *(*int64)(unsafe.Add(a, _consts[61]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f < 6 {
		goto c
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aj) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	h = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn9293(m, b+400, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	j = 4697714934920773632
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn9233(m, b+384, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	n = 4680773281802878976
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn9122(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn10015(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	goto i
}
func Fn9873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, k, J, o, h, K, L, N, p, i, q, r int32
	var s, l, O, P, d, t, u, Q, R, S, v, w, x, y, z, T int32
	var A, B, U, V, e, W int32
	var j, C, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH int64
	var aI, f, aJ, aK, c, g, aL, aM, D, n, E float64
	F = m.G0
	b = F - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+240)) < 131073 {
		goto c
	}
	Fn8678(m, b+240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I != 1 {
		goto h
	}
	k = base.I32_wrap_i64(C)
	if k == 72 {
		goto i
	}
	if k == 81 {
		goto j
	}
	if k != 0 {
		goto k
	}
	Fn10017(m, 42, 1236440)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	Fn10017(m, 42, 1236440)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	m.G0 = b + 2288
	return
h:
	if C == 0 {
		goto l
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	Fn9292(m, b+208, b+176, b+160, b+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = b + 208
	goto b
k:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn9292(m, b+224, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = b + 224
	goto b
j:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aj != 1 {
		goto m
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = aJ
n:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto d
	}
	i = base.I32_trunc_sat_f64_u(g)
o:
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = q + base.I32_trunc_sat_f64_u(aL)
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		z = s
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	l = b + 112
	O = 0
	P = m.G0
	d = P - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(l)))
	u = t + base.I32_trunc_sat_f64_u(aM)
	Q = *(*int32)(unsafe.Add(a, uint32(u)+4))
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	S = *(*int32)(unsafe.Add(a, uint32(Q-R+t)))
	if S&2147483647 == 2147483646 {
		y = O
		goto q
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	v = Fn9061(m, d)
	a = m.M
	w = 0
	if w < v {
		goto r
	}
	x = w
s:
	y = x
q:
	m.G0 = d + 16
	z = y
p:
	if uint32(z) <= uint32(i) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
u:
	*(*uint8)(unsafe.Add(a, uint32(q+T+i)+4)) = uint8(B)
e:
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	e = b + 224
	goto b
i:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto f
	}
	h = base.I32_trunc_sat_f64_u(f)
v:
	if 2147483646 < uint32(h) {
		goto g
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn10112(m, base.I32_trunc_sat_f64_u(aI), h, b+48)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
w:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	e = b + 224
	goto b
f:
	if base.F64_gt(f, float64(0)) != 0 {
		goto x
	}
	o = 0
y:
	h = o
	goto v
x:
	o = -1
	goto y
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn9292(m, b+208, b+96, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto w
m:
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L != 1 {
		goto z
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
A:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = aK
	goto n
z:
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	Fn9062(m, b+192, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto A
d:
	if base.F64_gt(g, float64(0)) != 0 {
		goto B
	}
	p = 0
C:
	i = p
	goto o
B:
	p = -1
	goto C
r:
	x = v
	goto s
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		A = 0
		goto D
	}
	D = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), D)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto E
	}
	E = n
F:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
D:
	B = A
	goto u
E:
	E = base.F64_add(n, D)
	goto F
}
func Fn9883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, c, n, u, v, d, e, w, x, y, o, z, A int32
	var f, g, B, C, D int32
	var h, E, F, p, i, G, H, I, J, K, j, L, N, O, P, k int64
	var Q, R, S, T, U, V, q, l, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai int64
	r = m.G0
	b = r - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < c {
		goto e
	}
	if c == 67 {
		goto f
	}
	if c != 72 {
		goto d
	}
	n = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	d = Fn10049(m, v, 72)
	a = m.M
	e = u + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	Fn10109(m, d, n, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(d)
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	Fn8732(m, l0, b+160, b+144, b+128, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 2480
	return
a:
	return
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn10157(m, b+416, b+48, 1236704, 6358136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	o = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	f = Fn10049(m, A, 72)
	a = m.M
	g = z + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	Fn10109(m, f, o, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(f)
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Fn8958(m, l0, b+288, b+272, b+256, b+240)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn9612(m, l0, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	if c == 81 {
		goto g
	}
	if c != 195 {
		goto d
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn9201(m, l0, b+224, b+208, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
