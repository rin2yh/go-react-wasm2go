package p78

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p77"
	"math"
	"unsafe"
)

func Fn43(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, f, d, G, H, I, J, K int32
	var L, N, g, O, P, Q, R, S, T int32
	var c, U, V, W, X, Y, Z, aa, ab, h, i, j, ac, ad, k, l int64
	var ae, af, ag, ah, ai, aj, ak, al, n, am, an, o, ao, ap, p, aq int64
	var q, r, s, t, ar, as, u int64
	var at, au, e, v, w, x, av, aw, ax float64
	y = m.G0
	b = y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+368)) < 131073 {
		goto f
	}
	Fn1427(m, b+368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	Fn3806(m, b+2416, b+256, 3152, 1266056)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if C != 0 {
		goto h
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.I32_trunc_sat_f64_u(at) == 0 {
		goto b
	}
h:
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Fn3806(m, b+2416, b+240, 102256, 1266128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+2424))
	if E != 0 {
		goto i
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.I32_trunc_sat_f64_u(au) == 0 {
		goto b
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	f = F + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1632)))
	e = *(*float64)(unsafe.Add(a, uint32(f)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto j
	}
	v = float64(0)
	if base.F64_gt(e, v)|base.F64_lt(e, v) != 1 {
		goto e
	}
b:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn3806(m, b+288, b+96, 90728, 1266344)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if n == 0 {
		goto c
	}
	if n != 7 {
		goto k
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto c
	}
k:
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn3806(m, b+288, b+80, 3152, 1266416)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if o == 0 {
		goto l
	}
	if o != 7 {
		goto c
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aw) != 0 {
		goto c
	}
l:
	ao = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn3806(m, b+288, b+64, 84560, 1266488)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ax
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	Fn3806(m, b+336, b+48, 84576, 1266560)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 4685087215674458112
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	Fn2464(m, b+288, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2432
	return
a:
	return
e:
	aa = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	Fn3806(m, b+352, b+208, 84560, 1266200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	Fn3806(m, b+320, b+192, 84576, 1266272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn37(m, b+2416, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(j+-1) {
		goto m
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto d
	}
g:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	l = 4685075121046552576
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn2469(m, b+288, b+160, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	g = N + l1
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+1632)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(g)+1624)) = 4607182418800017408
	goto b
j:
	if d&255 == 0 {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	G = Fn3680(m, b+224)
	a = m.M
	if G != 0 {
		goto b
	}
	goto e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 4685038562284929024
	goto g
m:
	if j == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	K = Fn3680(m, b+176)
	a = m.M
	if K != 0 {
		goto g
	}
	goto d
	goto d
}
func Fn290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, i, l, h, j, I, c, n, J, o, k, K, L int32
	var N, O, P, Q, R, S, T, U, V, p, d, W, q, X, Y, Z int32
	var f, r, aa, s, e, t, u, v, w, ab, ac, ad, ae, af, ag, ah int64
	var ai, x, y, aj, ak, z, A, g, B, al, am, C, an, ao, ap int64
	var aq, ar, as, D, E, at, au, av float64
	F = m.G0
	b = F - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+368)) < 131073 {
		goto c
	}
	Fn1427(m, b+368)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	l = i + l1
	aq = *(*float64)(unsafe.Add(a, uint32(l)+3912))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aq
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3920)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	h = b + 304
	j = b + 200
	I = m.G0
	c = I - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if n == 6 {
		goto g
	}
	if n != 33 {
		goto h
	}
	J = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(j)))
	k = o + base.I32_trunc_sat_f64_u(ar)
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == J {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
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
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	Fn1891(m, h, c)
	a = m.M
d:
	m.G0 = c + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(w+-1) {
		goto k
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+304))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn3694(m, 42, 86776)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(as))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
j:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+N)))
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
		Fn3675(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
e:
	Fn1511(m, b+336, 4)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn3806(m, b+320, b+168, 376, 1409120)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	Fn1786(m, b+288, b+152, b+136)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -2251799813685248
	x = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn2513(m, b+288, b+120, b+104, b+88, 0, b+280)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	at = *(*float64)(unsafe.Add(a, uint32(b)+288))
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn1512(m, b+288, b+72, b+56, b+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+288))
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	p = 3
	Fn1511(m, l0, p)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = i + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(al)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = at
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if q != 0 {
		goto l
	}
	X = Fn3774(m, 191176)
	a = m.M
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = base.F64_convert_i32_u(X)
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	Fn2020(m, b+288, b+24, 1074680, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	m.G0 = b + 2416
	return
k:
	if w == 0 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	R = Fn3680(m, b+184)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto m
}
func Fn311(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var x, a, y, z, A, B, C, h, D, E, F, G, i, H, I, J int32
	var K, L int32
	var c, j, N, O, P, Q, R, k, l, n, d, o, S, T, p, U int64
	var V, q, e, W, X, Y, Z, aa, f, g, r, s, ab, ac, ad, ae int64
	var t, u, af, ag, v, w float64
	x = m.G0
	a = x - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(y-(a+320)) < 131073 {
		goto e
	}
	Fn1427(m, a+320)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	A = Fn1861(m)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(A)
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = N
	Fn3806(m, a+288, a+176, 160248, 1068344)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+296))
	switch h {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 33:
		goto o
	case 67:
		goto f
	default:
	}
	if h == 195 {
		goto f
	}
l:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4673071752606121984
b:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = R
	D = Fn3786(m, a+144, 536, 9)
	b = m.M
	if D != 0 {
		goto p
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = k
	l = 4684746092191940608
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	Fn1978(m, a+256, a+128, -2002227945)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
q:
	d = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	o = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	if 1 < uint64(d+-1) {
		goto r
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+256))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto d
	}
g:
	e = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	W = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = W
	if 1 < uint64(e+-1) {
		goto s
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+304))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto c
	}
h:
	m.G0 = a + 2368
	return
a:
	return
f:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4658498825491578880
	goto b
o:
	O = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Fn1896(m, a+272, a+160)
	b = m.M
	goto b
m:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4680518744861048832
	goto b
n:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4673067354559610880
	goto b
i:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4647925921678884864
	goto b
k:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4680517645349421056
	goto b
j:
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4641803840935428096
	goto b
p:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = n
	goto q
d:
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(l1)
	G = *(*int32)(unsafe.Add(b, _consts[1]))
	i = G + l1
	p = int64(*(*uint8)(unsafe.Add(b, uint32(i)+912)))
	af = *(*float64)(unsafe.Add(b, uint32(i)+904))
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = p
	U = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = U
	Fn3806(m, a+208, a+96, 85768, 1227320)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = V
	q = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = 2
	ag = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(q) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0))
	goto g
r:
	if d == 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = T
	F = Fn3680(m, a+112)
	b = m.M
	if F != 0 {
		goto g
	}
	goto d
c:
	Z = *(*int64)(unsafe.Add(b, _consts[2]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Z
	aa = *(*int64)(unsafe.Add(b, _consts[3]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	Fn3806(m, a+208, a+64, 84560, 1227392)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	Fn3806(m, a+240, a+48, 84576, 1227464)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = r
	s = 4684747191703568384
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = s
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = r
	ab = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ae
	Fn2464(m, a+208, a+32, a+16, a)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto h
s:
	if e == 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	I = Fn3680(m, a+80)
	b = m.M
	if I != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, g, h, i, j, O, P int32
	var Q, R, S, T int32
	var c, k, l, n, U, V, W, X, o, Y, Z, p, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, an, q, r, ao, ap, s, t int64
	var aq, ar, e, as, at, au, av, aw, ax, ay, az, aA, u, aB, aC, aD int64
	var v, w, x, y, d, z, f, A, B, C, D, aE float64
	E = m.G0
	b = E - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+272)) < 131073 {
		goto c
	}
	Fn1427(m, b+272)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(n+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+240))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
b:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	Fn3806(m, b+192, b+48, 5712, 1189592)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	if 1 < uint64(e+-1) {
		goto k
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+224))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn3806(m, b+192, b, 86328, 1189736)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	if u != 1 {
		goto g
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aE, float64(3)) != 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
l:
	m.G0 = b + 2320
	return
a:
	return
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn3806(m, b+224, b+160, 147936, 1189304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(o+-1) {
		goto m
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+224))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto b
	}
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	if base.I32_wrap_i64(p) != 9 {
		goto n
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn1996(m, b+192, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
o:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if aj == 1 {
		g = b + 224
		goto p
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn1523(m, b+192, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = b + 192
p:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = i & 4098
	if j != 0 {
		goto s
	}
	B = float64(0)
t:
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	if j == 0 {
		goto u
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn3806(m, b+208, b+80, 5712, 1189448)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
u:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn3806(m, b+192, b+64, 5712, 1189520)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	goto i
j:
	if n == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	H = Fn3680(m, b+176)
	a = m.M
	if H == 0 {
		goto b
	}
	goto d
m:
	if o == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	J = Fn3680(m, b+144)
	a = m.M
	if J != 0 {
		goto b
	}
	goto h
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn3806(m, b+192, b+128, 48512, 1189376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	goto o
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		h = 0
		goto v
	}
	z = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto w
	}
	A = f
x:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
v:
	i = h
	goto r
w:
	A = base.F64_add(f, z)
	goto x
s:
	B = float64(1)
	goto t
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	Fn3806(m, l0, b+16, 5712, 1189664)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	goto b
k:
	if e == 0 {
		goto f
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	R = Fn3680(m, b+32)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto l
}
func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, g, N, h, i, O, j, P, Q, R, S, T int32
	var U, V int32
	var c, k, W, X, Y, l, Z, aa, ab, ac, ad, ae, af, ag, n, ah int64
	var ai, o, aj, ak, p, al, am, q, an, ao, ap, r, aq, s, t, u int64
	var v, ar, as, at, au, av, aw int64
	var ax, e, w, x, y, z, A, B, C, D, E, F, G, H, f, ay float64
	var d float64
	I = m.G0
	b = I - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+416)) < 131073 {
		goto g
	}
	Fn1427(m, b+416)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	g = L + l1
	ax = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Fn2464(m, b+400, b+272, b+256, b+240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(l+-1) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = float64(0)
	w = *(*float64)(unsafe.Add(a, uint32(b)+400))
	h = base.F64_gt(w, e) | base.F64_lt(w, e)
	if h != 0 {
		goto k
	}
	x = float64(1)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	if h == 0 {
		goto b
	}
h:
	n = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(n+-1) {
		goto m
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+400))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto c
	}
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(p+-1) {
		goto n
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+400))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto e
	}
	f = float64(183216)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = f
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn3806(m, b+304, b+112, 84560, 1598408)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ay
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn3806(m, b+352, b+96, 84576, 1598480)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	t = 4686763146273095680
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	u = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn2507(m, b+304, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2464
	return
a:
	return
b:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	Fn399(m, b+384, l1, b+208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if j != 33 {
		goto o
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn1896(m, b+320, b+192)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	P = Fn3786(m, b+176, 26696, 8)
	a = m.M
	A = base.F64_convert_i32_s(P)
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	goto h
j:
	if l == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	i = Fn3680(m, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if i != 0 {
		goto q
	}
	y = float64(1)
r:
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	if i != 0 {
		goto h
	}
	goto b
k:
	x = e
	goto l
q:
	y = float64(0)
	goto r
o:
	if j == 6 {
		goto s
	}
	z = float64(0)
t:
	A = z
	goto p
s:
	z = float64(1)
	goto t
c:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(o+-1) {
		goto u
	}
	D = *(*float64)(unsafe.Add(a, uint32(l0)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto d
	}
	d = float64(1)
	goto f
m:
	if n == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	Q = Fn3680(m, b+160)
	a = m.M
	if Q != 0 {
		goto d
	}
	goto c
u:
	F = float64(1)
	if o == 0 {
		d = F
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	R = Fn3680(m, b+144)
	a = m.M
	if R == 0 {
		d = F
		goto f
	}
	goto d
e:
	f = float64(218936)
	goto i
n:
	if p == 0 {
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	S = Fn3680(m, b+128)
	a = m.M
	if S == 0 {
		goto e
	}
	f = float64(183216)
	goto i
}
func Fn437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, b, D, E, F, e, g, G, h, c, i, H, I, j, k, d int32
	var l, J, K, L, N, O, P, Q, n, R, S, T, U, V int32
	var f, o, p, W, X, q, Y, Z, aa, ab, r, ac, ad, ae, af, ag int64
	var s, ah, ai, aj, ak, al, am, an, t, u, v, ao, ap, aq, ar, as int64
	var at, w, x, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var y, aE, aF, aG, aH, z, aI, aJ, A, B float64
	C = m.G0
	b = C - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+416)) < 131073 {
		goto b
	}
	Fn1427(m, b+416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	Fn416(m, b+400, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+400))
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	o = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if o != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		goto c
	}
	z = float64(0)
	j = 7
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	aI = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	k = 2
	Fn1511(m, b+320, k)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	d = e + base.I32_trunc_sat_f64_u(aJ)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = z
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aI
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	if l != 0 {
		goto e
	}
	J = Fn3774(m, 219504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(J)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	Fn2020(m, b+320, b+208, 1085048, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if L == 0 {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn1559(m, b+320, b+176, 149152, b+160, 1604672, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if t == 7 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
i:
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn417(m, b+320, l1, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn427(m, b+320, l1, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn1160(m, b+320, l1, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t == 7 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
l:
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn1104(m, b+320, l1, b+80, b+64, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
m:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S == 0 {
		goto n
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn1559(m, b+400, b+16, 148232, b, 1605104, 1)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		m.G0 = b + 2464
		return
	}
a:
	return
c:
	g = e + l1
	aE = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aE
	p = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	Fn3806(m, b+368, b+256, 90768, 1604600)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+368))
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = 2
	Fn1511(m, b+352, h)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+352))
	c = e + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = y
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aF
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if i != 0 {
		goto o
	}
	H = Fn3774(m, 219472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(H)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	Fn2020(m, b+400, b+240, 1084976, b+224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
p:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	aH = *(*float64)(unsafe.Add(a, uint32(b)+400))
	z = aH
	j = base.I32_wrap_i64(r)
	goto d
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto p
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto f
n:
	Fn3694(m, 42, 85048)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3694(m, 42, 85048)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto j
	}
	goto i
k:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	n = base.I32_trunc_sat_f64_u(A)
	if n != 0 {
		goto q
	}
	B = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	if n == 0 {
		goto m
	}
	goto l
q:
	B = float64(1)
	goto r
}
func Fn442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	X = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(X-(a+448)) < 131073 {
		goto b
	}
	Fn1427(m, a+448)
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
	B = 4684332675819896832
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = B
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	Fn1777(m, a+400, a+256, a+240, -1595575382)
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
	Fn1523(m, a+336, a+224)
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
	Fn1523(m, a+320, a+208)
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
	Fn1559(m, a+432, a+192, 148216, a+176, 1599632, 1)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ay
	Fn3806(m, a+336, a+160, 147936, 1599704)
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
	Fn3806(m, a+336, a+48, 5712, 1599848)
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
	Fn1102(m, a+336, a+32, a+16, a)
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
	Fn3694(m, 42, 85048)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3694(m, 42, 85048)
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
	H = 4684332675819896832
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = G
	Fn1777(m, a+384, a+144, a+128, -1595575382)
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
	Fn1523(m, a+320, a+112)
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
	Fn1523(m, a+272, a+96)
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
	Fn1559(m, a+336, a+80, 148216, a+64, 1599776, 1)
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
func Fn446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, e, A, B, C, f, D int32
	var E, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, g, T, U, V, W, X, h, Y int64
	var Z, i, aa, ab, d, ac, ad, ae, af, j, ag, ah, ai, aj, ak, al int64
	var k, l, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var n, o, aM, p, q float64
	_ = B
	r = m.G0
	b = r - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+480)) < 131073 {
		goto d
	}
	Fn1427(m, b+480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	Fn3806(m, l0, b+320, 86568, 1638440)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	Fn3806(m, b+448, b+304, 150192, 1638512)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	g = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	T = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	Fn3806(m, b+432, b+288, 3152, 1638584)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	h = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Fn1878(m, b+368, b+272, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	if 1 < uint64(d+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto c
	}
e:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(j+-1) {
		goto h
	}
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
f:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn413(m, b+368, l1, b+128, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn3806(m, b+416, b+80, 90728, 1638800)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	Fn434(m, b+368, l1, b+64, b+48, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn3806(m, b+368, b, 146088, 1638872)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		aK = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aL
		m.G0 = b + 2528
		return
	}
a:
	return
c:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	e = z + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	aM = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aM
	goto e
g:
	if d == 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	y = Fn3680(m, b+240)
	a = m.M
	if y != 0 {
		goto e
	}
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	f = C + l1
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = 4607182418800017408
	ai = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn3806(m, b+400, b+208, 84560, 1638656)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn3806(m, b+384, b+192, 84576, 1638728)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	l = 4687008337366089728
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn2464(m, b+368, b+176, b+160, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
h:
	if j == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	A = Fn3680(m, b+224)
	a = m.M
	if A != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+432)) < 131073 {
		goto d
	}
	Fn1427(m, b+432)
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1559(m, b+2480, b+224, 209600, b+208, 1517048, 1)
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
	Fn3806(m, b+2480, b+192, 89080, 1517120)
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
	Fn3806(m, b+384, b+176, 209552, 1517192)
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
	Fn3806(m, b+2480, b+96, 209656, 1517336)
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
	Fn3694(m, 42, 85048)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+304, b+144, 209552, 1517264)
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
	Fn664(m, b+368, W, b+128, b+112)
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
	T = Fn3680(m, b+160)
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
	Fn3806(m, b+272, b+64, 209656, 1517408)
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
	Fn1559(m, b+272, b+48, 209656, b+32, 1517480, 1)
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
	Fn2475(m, b+272, b+16, b)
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
	aa = Fn3680(m, b+80)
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
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, c, R, q, S, T, U, V, r, W, X, Y int32
	var Z, s, aa, ab, ac, ad, ae, af int32
	var d, g, ag, h, ah, ai, t, aj, e, ak, al, am, u, an, f, ao int64
	var ap, aq, v, w, ar, as, x, y, at, au, av, aw, z int64
	var i, ax, A, j, B, C, k, D, ay, E, l, F, G, n, H, az float64
	var I, o, J, K, p, L, aA, aB, aC, aD float64
	N = m.G0
	b = N - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+192)) < 131073 {
		goto e
	}
	Fn1427(m, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Q + l1
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	i = base.F64_convert_i32_u(l1)
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	if g == 7 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	ax = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	B = ax
j:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	Fn1188(m, b+176, l1, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = C
	if 2 <= uint64(h+-1) {
		goto k
	}
	k = C
l:
	D = float64(0)
	if base.F64_gt(k, D)|base.F64_lt(k, D) == 1 {
		goto f
	}
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	if V == 7 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	ay = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	F = ay
n:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = F
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	Fn1188(m, b+2240, l1, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	G = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = G
	if 2 <= uint64(e+-1) {
		goto o
	}
	n = G
p:
	H = float64(0)
	if base.F64_gt(n, H)|base.F64_lt(n, H) == 1 {
		goto g
	}
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	if Z == 7 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	az = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	J = az
r:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = J
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	an = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn1188(m, b+2240, l1, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	K = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = K
	if 2 <= uint64(f+-1) {
		goto s
	}
	p = K
t:
	L = float64(0)
	if base.F64_gt(p, L)|base.F64_lt(p, L) == 1 {
		goto h
	}
d:
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	aA = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	aB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aB
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	ar = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	as = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	Fn2491(m, b+2240, b+48, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	aC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	aD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aD
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	at = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn2491(m, b+2240, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto u
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
v:
	m.G0 = b + 2256
	return
a:
	return
f:
	U = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	Fn3723(m, l1)
	a = m.M
	goto b
k:
	if h == 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	T = Fn3680(m, b+128)
	a = m.M
	if T == 0 {
		goto b
	}
	goto f
i:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	q = base.I32_trunc_sat_f64_u(A)
	if q != 0 {
		goto w
	}
	j = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = j
	if q == 0 {
		k = j
		goto l
	}
	B = A
	goto j
w:
	j = float64(1)
	goto x
g:
	Y = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	Fn3723(m, l1)
	a = m.M
	goto c
o:
	if e == 0 {
		goto c
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	X = Fn3680(m, b+96)
	a = m.M
	if X == 0 {
		goto c
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	E = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	r = base.I32_trunc_sat_f64_u(E)
	if r != 0 {
		goto y
	}
	l = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = l
	if r == 0 {
		n = l
		goto p
	}
	F = E
	goto n
y:
	l = float64(1)
	goto z
h:
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	Fn3723(m, l1)
	a = m.M
	goto d
s:
	if f == 0 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ab = Fn3680(m, b+64)
	a = m.M
	if ab == 0 {
		goto d
	}
	goto h
q:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	I = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	s = base.I32_trunc_sat_f64_u(I)
	if s != 0 {
		goto A
	}
	o = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	if s == 0 {
		p = o
		goto t
	}
	J = I
	goto r
A:
	o = float64(1)
	goto B
u:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto v
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var F, a, G, H, I, c, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W int32
	var e, X, Y, Z, aa, ab, ac, g float64
	var h, i, ad, ae, j, k, l, n, af, ag, ah, ai, o, p, q, r int64
	var s, t, u, v, aj, ak, al, am, w, x, y, z, A, B, C, D int64
	var an, ao, ap, aq, f, d, ar, as, at, E int64
	F = m.G0
	a = F - 2560
	m.G0 = a
	if 33030144 <= uint32(a+512) {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(G-(a+512)) < 131073 {
		goto b
	}
	Fn1427(m, a+512)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = e
	I = *(*int32)(unsafe.Add(b, _consts[1]))
	c = I + l1
	J = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(J)
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 4607182418800017408
	h = 4686271114819665920
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	Fn1978(m, a+496, a+304, -731454806)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ae
	Fn3806(m, a+464, a+288, 135336, 1467296)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+464))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = X
	j = *(*int64)(unsafe.Add(b, uint32(a)+472))
	Y = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = Y
	k = 4686271664575479808
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = j
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = n
	af = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	ag = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	ai = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ai
	Fn2469(m, a+464, a+272, a+256, a+240, a+224)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 4686271114819665920
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	Fn1978(m, a+464, a+208, -731454806)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = q
	Fn3806(m, a+464, a+192, 135336, 1467368)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+464))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = Z
	s = *(*int64)(unsafe.Add(b, uint32(a)+472))
	aa = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = e
	t = 4686276612377804800
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = s
	v = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = v
	aj = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = u
	ak = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = am
	Fn2469(m, a+368, a+176, a+160, a+144, a+128)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 4686271114819665920
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = x
	Fn1978(m, a+368, a+112, -731454806)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	Fn3806(m, a+368, a+96, 135336, 1467440)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(b, uint32(a)+368))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = ab
	A = *(*int64)(unsafe.Add(b, uint32(a)+376))
	ac = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = ac
	B = 4686281010424315904
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = A
	D = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = D
	an = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	ao = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	aq = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aq
	Fn2469(m, a+368, a+80, a+64, a+48, a+32)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = e
	g = *(*float64)(unsafe.Add(b, uint32(c)+8))
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if f != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(g) == 0 {
		goto d
	}
c:
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	ar = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ar
	Fn2475(m, a+368, a+16, a)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 7
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(V)
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	Fn3723(m, l1)
	b = m.M
d:
	W = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if W == 0 {
		goto e
	}
	as = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = at
f:
	m.G0 = a + 2560
	return
a:
	return
e:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
	goto f
}
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Y, b, Z, aa, x, c, d, ab, k, r, ac, y, z, A, B, ad int32
	var C, e, ae, l, s, af, D, E, F, G, ag, n, t, H, f, ah int32
	var o, u, ai, I, J, K, L, aj, ak, N, g, al, p, v, am, O int32
	var P, Q, R, an, ao, ap int32
	var w, aq, S, ar, as, at, au, av, T, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, h, aF, aG, aH, i, aI, aJ, aK, aL, aM, aN, U int64
	var aO, aP, aQ, aR, V, aS, W, j, X, aT, q float64
	Y = m.G0
	b = Y - 2240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+144)) < 131073 {
		goto c
	}
	Fn1427(m, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(w) == 0 {
		goto m
	}
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 7 {
		goto n
	}
	d = x
o:
	if d == 0 {
		k = x
		goto p
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = ab
p:
	if k == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[26])))
	if int32(uint32(r)>>16) != k {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + ac
	z = r & 65535
	A = 3
	B = z << (uint(A) % 32)
	aP = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(y+B+r&65528)+8)) = aP
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < uint32(A) {
		goto e
	}
	Fn3723(m, d)
	a = m.M
e:
	C = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if av == 7 {
		goto q
	}
	e = C
r:
	if e == 0 {
		l = C
		goto s
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = ae
s:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[27])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	D = c + af
	E = s & 65535
	F = 3
	G = E << (uint(F) % 32)
	aR = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(D+G+s&65528)+8)) = aR
	*(*uint8)(unsafe.Add(a, uint32(D+E+G&524224))) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < uint32(F) {
		goto g
	}
	Fn3723(m, e)
	a = m.M
g:
	n = c + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+64)))
	V = *(*float64)(unsafe.Add(a, uint32(n)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(t) & 255
	H = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aA == 7 {
		goto t
	}
	f = H
u:
	if f == 0 {
		o = H
		goto v
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = ah
v:
	if o == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[28])))
	if int32(uint32(u)>>16) != o {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	I = c + ai
	J = u & 65535
	K = 3
	L = J << (uint(K) % 32)
	*(*float64)(unsafe.Add(a, uint32(I+L+u&65528)+8)) = V
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(t)
	if uint32(t&255) < uint32(K) {
		goto i
	}
	Fn3723(m, f)
	a = m.M
i:
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = j
	if 1 < uint64(h+-1) {
		goto w
	}
	X = float64(0)
	if base.F64_gt(j, X)|base.F64_lt(j, X) != 1 {
		goto b
	}
	i = h
	q = j
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = W
	N = 0
	if w == 7 {
		goto x
	}
	g = N
y:
	if g == 0 {
		p = N
		goto z
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	p = al
z:
	if p == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[29])))
	if int32(uint32(v)>>16) != p {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	O = c + am
	P = v & 65535
	Q = 3
	R = P << (uint(Q) % 32)
	*(*float64)(unsafe.Add(a, uint32(O+R+v&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(O+P+R&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(Q) {
		goto l
	}
	Fn3723(m, g)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto A
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
B:
	m.G0 = b + 2240
	return
a:
	return
m:
	Fn3694(m, 42, 85048)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = base.I32_trunc_sat_f64_u(aO)
	goto o
d:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn1559(m, b+2224, b+128, 85032, b+112, 1087568, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
q:
	e = base.I32_trunc_sat_f64_u(aQ)
	goto r
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	Fn1559(m, b+2224, b+96, 85088, b+80, 1087640, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
t:
	f = base.I32_trunc_sat_f64_u(aS)
	goto u
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	Fn1559(m, b+2224, b+64, 85104, b+48, 1087712, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto i
b:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(n)+80)))
	aT = *(*float64)(unsafe.Add(a, uint32(n)+72))
	i = aH
	q = aT
	goto j
w:
	if h == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	ak = Fn3680(m, b+32)
	a = m.M
	if ak != 0 {
		i = h
		q = j
		goto j
	}
	goto b
x:
	g = base.I32_trunc_sat_f64_u(W)
	goto y
k:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1559(m, b+2224, b+16, 85112, b, 1087784, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto l
A:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto B
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, A, B, j, C, D, E, F, G, H, I, k, e, J int32
	var K, L, N, O, P int32
	var c, l, Q, R, S, T, U, V, W, X, Y, n, o, p, q, Z int64
	var aa, g, ab, ac, ad, ae, af, d, ag, ah, r, s, t, ai, aj, ak int64
	var al, u, v, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, w int64
	var ay, x, h, i, az, f, aA float64
	y = m.G0
	b = y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+368)) < 131073 {
		goto d
	}
	Fn1427(m, b+368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	j = B + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	ay = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ay
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	Fn2471(m, b+2416, b+240, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(l5))) = U
	x = *(*float64)(unsafe.Add(a, uint32(l5)))
	D = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch D {
	case 0:
		goto i
	default:
	case 7:
		goto j
	}
e:
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn3806(m, b+336, b+208, 84000, 1684304)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 4683157572767711232
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	Fn2464(m, b+2416, b+192, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = h
	if 1 < uint64(g+-1) {
		goto k
	}
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto f
	}
	d = 7
	f = i
g:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l5))) = f
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn3806(m, b+2416, b+112, 99032, 1288448)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aA
	if d == 0 {
		goto h
	}
	k = base.I32_trunc_sat_f64_u(f)
	if d != 7 {
		goto l
	}
	if k == 0 {
		goto h
	}
l:
	e = base.I32_wrap_i64(d)
	if e != 2 {
		goto m
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 0
n:
	if base.I32_wrap_i64(r) == 0 {
		goto o
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn1559(m, b+2416, b+16, 122544, b, 1288520, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto p
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
q:
	m.G0 = b + 2432
	return
a:
	return
b:
	d = 7
	f = float64(0)
	goto g
j:
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto b
	}
	goto e
i:
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto e
	}
	goto b
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn3806(m, b+352, b+128, 122544, 1288376)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	az = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = af
	f = az
	goto g
k:
	if g == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	G = Fn3680(m, b+144)
	a = m.M
	if G == 0 {
		goto b
	}
	goto f
m:
	if e < 6 {
		goto c
	}
	if base.B2i32(e == 7)&base.B2i32(k == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	t = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Fn1765(m, b+320, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
r:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	Fn1710(m, b+304, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn2493(m, b+2416, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	goto n
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	goto r
o:
	Fn3694(m, 42, 85048)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto q
}
func Fn843(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, n, Z, aa, g, h, ab int32
	var c, o, ac, p, i, ad, ae, af, ag, ah, ai, aj, ak, al, am, q int32
	var an, j, r, s, ao, ap, aq int32
	var e, k, ar, as, t, u, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, v, aF, w, f, x, y, z, A, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, B, C, D, E, l, F, G, aO, aP, aQ, aR, H, I, aS int64
	var aT, aU, aV int64
	var aW, J, K, L, N, aX, aY, aZ, O, P, d float64
	Q = m.G0
	b = Q - 2464
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+384)) < 131073 {
		goto d
	}
	Fn1427(m, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(k) != 72 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(aW))))
	K = base.F64_convert_i32_u(U)
m:
	if base.F64_gt(K, float64(1)) != 0 {
		goto e
	}
f:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn2471(m, b+2448, b+24, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
n:
	m.G0 = b + 2464
	return
a:
	return
e:
	ax = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	Fn3806(m, l0, b+216, 89472, 1099232)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 33 {
		goto o
	}
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	Fn1896(m, b+320, b+200)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	Z = Fn3786(m, b+184, 26696, 8)
	a = m.M
	N = base.F64_convert_i32_s(Z)
p:
	if base.F64_eq(N, float64(0)) != 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	Fn3806(m, b+2448, b+168, 89472, 1099304)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aX
	v = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	g = b + 304
	h = b + 152
	ab = m.G0
	c = ab - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o == 6 {
		goto q
	}
	if o != 33 {
		goto r
	}
	ac = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(h)))
	i = p + base.I32_trunc_sat_f64_u(aY)
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad == ac {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ae != 0 {
		goto t
	}
s:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
b:
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	Fn1891(m, g, c)
	a = m.M
g:
	m.G0 = c + 48
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(A+-1) {
		goto u
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
i:
	Fn3694(m, 42, 86776)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	W = Fn3800(m, b+248, b+232)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto f
	}
	goto e
l:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	Fn2465(m, b+2448, b+264)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	t = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = J
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = u
	if t != u {
		goto v
	}
	K = J
	goto m
o:
	if n == 6 {
		goto w
	}
	L = float64(0)
x:
	N = L
	goto p
w:
	L = float64(1)
	goto x
q:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(aZ))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[4]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ai)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto g
t:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+af)))
	if f == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn3675(m, c+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
h:
	Fn1511(m, b+352, 4)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn3806(m, b+336, b+120, 376, 1099376)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	Fn1786(m, b+2448, b+104, b+88)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = k + -1
	if 3 < uint64(B) {
		goto c
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto y
	}
	C = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(C) {
		goto z
	}
	D = C
A:
	l = D
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn2513(m, b+2448, b+72, b+56, b+40, 1, b+296)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto n
u:
	if A == 0 {
		goto i
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aj = Fn3680(m, b+136)
	a = m.M
	if aj == 0 {
		goto i
	}
	goto h
c:
	l = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
y:
	if base.F64_ge(d, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
C:
	l = base.I64_extend_i32_u(s) | -2212217395085312
	goto j
z:
	D = 9221120237041090560
	goto A
k:
	am = 0
	q = Fn3674(m, am, 4)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	j = q + an
	E = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(d, float64(0))
	if uint64(E) < 4294967296 {
		goto D
	}
	r = 2
E:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	s = q
	goto C
D:
	r = 1
	goto E
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, d, e, J, f, K, L, N, O, i, P, Q, R int32
	var S, T, U, V, W, j, X, Y, Z, aa, k, ab, l, ac, ad, ae int32
	var af, ag, ah int32
	var c, n, o, ai, aj, p, ak, al, am, q, r, an, ao, ap, aq, s int64
	var ar, as, at, t, au, u, v, av, aw, w, x, y, z, A, ax, B int64
	var g, ay, az, aA, C, h, aB, aC, aD, aE, aF, D int64
	var aG, aH, aI, aJ, E, F, aK, aL, aM, aN, aO float64
	G = m.G0
	b = G - 2640
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+560)) < 131073 {
		goto b
	}
	Fn1427(m, b+560)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	f = d + J
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	aG = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	o = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	aH = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	Fn844(m, b+2624, K, b+304, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(d+N)))
	i = d + O
	aI = *(*float64)(unsafe.Add(a, uint32(i)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aI
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	Fn3806(m, b+528, b+272, 85888, 1101248)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if Q != 72 {
		goto d
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	R = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aJ))))
	F = base.F64_convert_i32_u(R)
e:
	if base.F64_gt(F, float64(0)) != 0 {
		goto c
	}
f:
	aO = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aO
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn2464(m, b+2624, b+208, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
i:
	m.G0 = b + 2640
	return
a:
	return
c:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(d+V)))
	j = d + W
	aK = *(*float64)(unsafe.Add(a, uint32(j)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aK
	s = int64(*(*uint8)(unsafe.Add(a, uint32(j)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	Fn3806(m, b+464, b+160, 85888, 1101320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn843(m, l4, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	k = d + aa
	aL = *(*float64)(unsafe.Add(a, uint32(k)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aL
	t = int64(*(*uint8)(unsafe.Add(a, uint32(k)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn3806(m, b+432, b+128, 85888, 1101392)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if l == 72 {
		goto j
	}
	if l == 0 {
		goto k
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn1559(m, b+2624, b+64, 352, b+48, 1101464, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
l:
	aN = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aN
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn2464(m, b+2624, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	T = Fn3800(m, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto f
	}
	goto c
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn2465(m, b+2624, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = E
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = r
	if q != r {
		goto m
	}
	F = E
	goto e
k:
	Fn3694(m, 42, 85048)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aM))
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	Fn1677(m, b+2624, b+112, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto l
h:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto i
}
func Fn957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var T, b, U, V, f, u, v, l, h, W, X, Y, Z, c, aa, i int32
	var w, x, ab, y, ac, z, A, ad, n, o, ae, af, ag, ah, B, ai int32
	var aj, C, d, D, ak, al, am, E, F, an, G, ao, H, ap, I, J int32
	var e, K, aq, ar, as, at, p, q, r int32
	var j, L, g, au, av, N, aw, k, O, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, P, aI, aJ, aK, aL, aM, Q, aN, aO, aP, R, S int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var s, a2, a3, t, a4, a5, a6, a7, a8, a9, ba float64
	T = m.G0
	b = T - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+368)) < 131073 {
		goto b
	}
	Fn1427(m, b+368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[33]))))
	l = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if uint32(W) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))) = h + v
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	Y = 37
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(h)>>4)))) = uint8(Y)
	c = h
i:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aa+c))) = l1
	i = c + 32
	w = 0
j:
	x = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ab + i
	*(*uint8)(unsafe.Add(a, uint32(y+-16))) = uint8(x)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(y+-24))) = L
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ac + i
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(z+-8))) = L
	A = w + 2
	if 2 != A {
		i = i + 32
		w = A
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ad+c)+4)) = 2
	n = f + c
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = s
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(g)
	o = base.I32_wrap_i64(g)
	if uint32(o) < 3 {
		goto k
	}
	Fn3723(m, c)
	a = m.M
l:
	if g != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto c
	}
m:
	au = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn3806(m, b+304, b+224, 84560, 1113632)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a2
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	Fn3806(m, b+336, b+208, 84576, 1113704)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if g != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto d
	}
	t = float64(552)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = t
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	O = 4681126225035395072
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	Fn2469(m, b+304, b+192, b+176, b+160, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	B = f + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+304)))
	a4 = *(*float64)(unsafe.Add(a, uint32(B)+296))
	aj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aj != 0 {
		goto f
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 0
n:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	C = 3
	Fn1511(m, b+320, C)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = f + base.I32_trunc_sat_f64_u(a7)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a4
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = a8
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a6
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	if D != 0 {
		goto o
	}
	ak = Fn3774(m, 93072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ak)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	Fn2020(m, b+304, b+128, 1056248, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
p:
	am = 0
	E = *(*int32)(unsafe.Add(a, _consts[38]))
	F = Fn3674(m, am, 6)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	G = F + an
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G))) = E + 97
	ao = 0
	H = Fn3674(m, ao, 6)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	I = H + ap
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I))) = E + 98
	J = 4
	Fn1511(m, b+304, J)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	e = f + base.I32_trunc_sat_f64_u(a9)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 101057026
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = base.F64_convert_i32_u(H)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	if K != 0 {
		goto q
	}
	aq = Fn3774(m, 93136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(aq)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	Fn2020(m, b+304, b+96, 1056392, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = 4680544583384301568
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn1778(m, b+304, b+64, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto s
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto g
	}
	if q&2147483519 == 67 {
		goto g
	}
	ba = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0) != 0 {
		r = p
		goto t
	}
g:
	r = b
t:
	aY = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
u:
	m.G0 = b + 2416
	return
a:
	return
h:
	Z = Fn3696(m, v, 37)
	a = m.M
	c = Z
	goto i
k:
	if g == 0 {
		goto m
	}
	goto l
d:
	if !(uint32(o) <= 6) {
		t = float64(26712)
		goto e
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[40])))
	t = a3
	goto e
f:
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(D)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(K)
	goto r
s:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto u
}
func Fn976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+336)) < 131073 {
		goto b
	}
	Fn1427(m, b+336)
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
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ai + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	P = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = P
	if G == 1 {
		d = P
		goto f
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn1523(m, b+288, b+208)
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
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	S = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = S
	if H == 1 {
		e = S
		goto i
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn1523(m, b+288, b+192)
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
	Fn1559(m, b+288, b+16, 149152, b, 1399256, 1)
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
	Fn3694(m, 42, 85048)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3694(m, 42, 85048)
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
	Fn1559(m, b+288, b+176, 149152, b+160, 1399328, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn977(m, l2, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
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
	K = 4684332675819896832
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn1777(m, b+304, b+144, b+128, -1595575382)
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
	Fn1523(m, b+240, b+112)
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
	Fn1523(m, b+224, b+96)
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
	Fn1559(m, b+288, b+80, 148216, b+64, 1399544, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	Z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Z
	if O == 1 {
		f = Z
		goto v
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	Fn1523(m, b+288, b+48)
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
	Fn1523(m, b+240, b+32)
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
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = base.F64_convert_i32_s(E | B)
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
func Fn992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Y, b, Z, aa, x, c, d, ab, k, r, ac, y, z, A, B, ad int32
	var C, e, ae, l, s, af, D, E, F, G, ag, n, t, H, f, ah int32
	var o, u, ai, I, J, K, L, aj, ak, N, g, al, p, v, am, O int32
	var P, Q, R, an, ao, ap int32
	var w, aq, S, ar, as, at, au, av, T, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, h, aF, aG, aH, i, aI, aJ, aK, aL, aM, aN, U int64
	var aO, aP, aQ, aR, V, aS, W, j, X, aT, q float64
	Y = m.G0
	b = Y - 2240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+144)) < 131073 {
		goto c
	}
	Fn1427(m, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(w) == 0 {
		goto m
	}
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 7 {
		goto n
	}
	d = x
o:
	if d == 0 {
		k = x
		goto p
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = ab
p:
	if k == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[49])))
	if int32(uint32(r)>>16) != k {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	y = c + ac
	z = r & 65535
	A = 3
	B = z << (uint(A) % 32)
	aP = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(y+B+r&65528)+8)) = aP
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < uint32(A) {
		goto e
	}
	Fn3723(m, d)
	a = m.M
e:
	C = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if av == 7 {
		goto q
	}
	e = C
r:
	if e == 0 {
		l = C
		goto s
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = ae
s:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	D = c + af
	E = s & 65535
	F = 3
	G = E << (uint(F) % 32)
	aR = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(D+G+s&65528)+8)) = aR
	*(*uint8)(unsafe.Add(a, uint32(D+E+G&524224))) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < uint32(F) {
		goto g
	}
	Fn3723(m, e)
	a = m.M
g:
	n = c + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+64)))
	V = *(*float64)(unsafe.Add(a, uint32(n)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(t) & 255
	H = 0
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aA == 7 {
		goto t
	}
	f = H
u:
	if f == 0 {
		o = H
		goto v
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = ah
v:
	if o == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[51])))
	if int32(uint32(u)>>16) != o {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	I = c + ai
	J = u & 65535
	K = 3
	L = J << (uint(K) % 32)
	*(*float64)(unsafe.Add(a, uint32(I+L+u&65528)+8)) = V
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(t)
	if uint32(t&255) < uint32(K) {
		goto i
	}
	Fn3723(m, f)
	a = m.M
i:
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = j
	if 1 < uint64(h+-1) {
		goto w
	}
	X = float64(0)
	if base.F64_gt(j, X)|base.F64_lt(j, X) != 1 {
		goto b
	}
	i = h
	q = j
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = W
	N = 0
	if w == 7 {
		goto x
	}
	g = N
y:
	if g == 0 {
		p = N
		goto z
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	p = al
z:
	if p == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[52])))
	if int32(uint32(v)>>16) != p {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	O = c + am
	P = v & 65535
	Q = 3
	R = P << (uint(Q) % 32)
	*(*float64)(unsafe.Add(a, uint32(O+R+v&65528)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(O+P+R&524224))) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < uint32(Q) {
		goto l
	}
	Fn3723(m, g)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto A
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
B:
	m.G0 = b + 2240
	return
a:
	return
m:
	Fn3694(m, 42, 85048)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = base.I32_trunc_sat_f64_u(aO)
	goto o
d:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn1559(m, b+2224, b+128, 85032, b+112, 1088864, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
q:
	e = base.I32_trunc_sat_f64_u(aQ)
	goto r
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	Fn1559(m, b+2224, b+96, 85088, b+80, 1088936, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
t:
	f = base.I32_trunc_sat_f64_u(aS)
	goto u
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	Fn1559(m, b+2224, b+64, 85104, b+48, 1089008, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto i
b:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(n)+80)))
	aT = *(*float64)(unsafe.Add(a, uint32(n)+72))
	i = aH
	q = aT
	goto j
w:
	if h == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	ak = Fn3680(m, b+32)
	a = m.M
	if ak != 0 {
		i = h
		q = j
		goto j
	}
	goto b
x:
	g = base.I32_trunc_sat_f64_u(W)
	goto y
k:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1559(m, b+2224, b+16, 85112, b, 1089080, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto l
A:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto B
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, K, L, N, i, l, O int32
	var P, Q, R, S, T, U, V, W, X, n, o, p int32
	var e, Y, Z, aa, ab, ac, ad, ae, af, q, ag, ah, ai, aj, ak, r int64
	var al, am, s, an, ao, j, ap, aq, ar, as, t, at, au, av, aw, ax int64
	var h, ay, az, aA, aB, aC, aD, aE, aF, aG, c int64
	var aH, aI, aJ, aK, u, v, aL, w, aM, x, aN, f, y, g, z, k float64
	var A, d float64
	B = m.G0
	b = B - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+272)) < 131073 {
		goto c
	}
	Fn1427(m, b+272)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	Fn3806(m, b+2320, b+224, 86328, 1292768)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if aa != 1 {
		goto d
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.F64_ne(aH, float64(31)) != 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn3806(m, b+2320, b+208, 149152, 1292840)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2328)))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	Fn3806(m, b+2320, b+192, 149152, 1292912)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 2
	H = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	if H != 7 {
		goto i
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		c = q
		d = float64(0)
		goto b
	}
i:
	c = q
	d = base.F64_convert_i32_u(base.B2i32(ad == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aI) == 0))
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2336
	return
a:
	return
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn3806(m, b+2320, b+176, 86328, 1292984)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if ai != 1 {
		goto e
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.F64_ne(aK, float64(13)) != 0 {
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn3806(m, b+2320, b+160, 149152, 1293056)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l1))) = u
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	Fn3806(m, b+2320, b+144, 149152, 1293128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
	if base.I32_wrap_i64(r) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto f
	}
	i = 0
j:
	j = 2
	if i != 0 {
		goto k
	}
	c = j
	d = base.F64_convert_i32_u(i)
	goto b
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn3806(m, b+2320, b+96, 86328, 1293344)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 2
	x = float64(0)
	at = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if at != 1 {
		c = t
		d = x
		goto b
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.F64_ne(aN, float64(3)) != 0 {
		c = t
		d = x
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn3806(m, b+256, b+80, 149152, 1293416)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn3806(m, b+2320, b+64, 155504, 1293488)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = f
	if 1 < uint64(h+-1) {
		goto l
	}
	y = float64(0)
	if base.F64_gt(f, y)|base.F64_lt(f, y) == 1 {
		goto g
	}
	c = h
	d = f
	goto b
f:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn3806(m, b+2320, b+128, 155488, 1293200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	N = *(*int32)(unsafe.Add(a, uint32(b)+2328))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	i = base.B2i32(N != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aL) != 0)
	goto j
k:
	if base.I32_wrap_i64(s) != 7 {
		goto h
	}
	l = base.I32_trunc_sat_f64_u(v)
	if l != 0 {
		goto h
	}
	if l != 0 {
		goto m
	}
	w = float64(1)
n:
	c = j
	d = w
	goto b
h:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	Fn3806(m, b+240, b+112, 155488, 1293272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = j
	d = base.F64_convert_i32_u(base.B2i32(P == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aM) == 0))
	goto b
m:
	w = float64(0)
	goto n
g:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U != 9 {
		goto o
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	Fn1996(m, b+240, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if aE == 1 {
		n = b + 240
		goto q
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn1523(m, b+2320, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = b + 2320
q:
	g = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
s:
	c = 2
	d = base.F64_convert_i32_u(int32(uint32(p^-1)>>8) & 1)
	goto b
l:
	if h == 0 {
		c = 0
		d = f
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	T = Fn3680(m, b+48)
	a = m.M
	if T == 0 {
		c = h
		d = f
		goto b
	}
	goto g
o:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn3806(m, b+240, b+32, 48512, 1293560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		o = 0
		goto t
	}
	z = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), z)), g)
	if base.F64_lt(k, float64(0)) != 0 {
		goto u
	}
	A = k
v:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
t:
	p = o
	goto s
u:
	A = base.F64_add(k, z)
	goto v
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, ac, b, D, l, n, o, E, ad, ae, p, af, ag, ah, d, s int32
	var t, u, ai, F, G, aj, ak, H, v, w, i, I, al, am, J, an int32
	var K, ao, L, N, e, c, f, O, ap, aq, ar, as, P, at, au, av int32
	var x, y, z, aw, Q, R, A, S, T, ax, B, ay, az, aA, aB int32
	var q, j, C, aC, g, aD, aE float64
	var U, h, V, W, aF, aG, X, r, aH, aI, aJ, aK, Y, Z, aL, aM int64
	var aa, aN, aO, aP, aQ, aR, aS, aT, aU, aV, ab, aW, aX int64
	_, _, _, _ = af, ak, al, ar
	k = 0
	ac = m.G0
	b = ac - 2288
	m.G0 = b
	D = -1
	l = k
	n = k
	q = float64(0)
	o = k
	E = k
j:
	if D == 1 {
		e = l
		c = n
		g = q
		f = o
		O = E
		goto e
	}
	if 33030144 <= uint32(b+208) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+208)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = o
	Fn1427(m, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if h != 1 {
		goto k
	}
	if base.F64_eq(j, float64(1)) != 0 {
		goto a
	}
	if base.F64_eq(j, float64(2)) != 0 {
		goto a
	}
	if base.F64_eq(j, float64(3)) != 0 {
		goto a
	}
	if base.F64_ne(j, float64(4)) != 0 {
		goto d
	}
a:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	d = ah + l1
	C = *(*float64)(unsafe.Add(a, uint32(d)+136))
	aC = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = aC
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(X)
	t = d + 144
	u = d + 136
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = u
	Fn3723(m, l1)
	a = m.M
l:
	ai = 0
	F = *(*int32)(unsafe.Add(a, _consts[53]))
	G = F + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[54]))
	if F < aj {
		K = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = u
	ak = 0
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	if H <= v {
		I = v
		goto m
	}
	w = v
n:
	if w != 0 {
		goto o
	}
	i = 8
p:
	if i < H {
		w = i
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = i
	I = i
m:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[55]))
	J = Fn1423(m, am, I*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = J
	if J != 0 {
		goto q
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2288
	return
r:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto b
s:
	if aa == 0 {
		goto t
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto b
c:
	aw = int32(m.ExcTag)
	aT = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aw == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
e:
	if O != 0 {
		goto w
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn2475(m, b+152, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 2
	aq = *(*int32)(unsafe.Add(a, _consts[53]))
	P = aq
x:
	*(*float64)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, _consts[53])) = P + -1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	if uint32(c&255) < 3 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn3723(m, l1)
	a = m.M
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if at != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	aL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn3692(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = o
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	ag = Fn3804(m, b+96, b+80)
	a = m.M
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4613937818241073152
	goto a
k:
	p = base.I32_trunc_sat_f64_u(j)
	af = base.B2i32(base.I32_wrap_i64(h) != 1)
	if base.I32_wrap_i64(h) != 1 {
		goto A
	}
	if p == 1 {
		goto a
	}
A:
	if base.I32_wrap_i64(h) != 1 {
		goto B
	}
	if p == 2 {
		goto a
	}
B:
	if base.I32_wrap_i64(h) != 1 {
		goto C
	}
	if p == 3 {
		goto a
	}
C:
	if base.I32_wrap_i64(h) != 1 {
		goto d
	}
	if p == 4 {
		goto a
	}
	goto d
g:
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	L = ao + K*164 + -164
	N = b + 116
	if N == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	e = t
	c = s
	g = C
	f = u
	O = 0
	goto e
q:
	an = *(*int32)(unsafe.Add(a, _consts[53]))
	K = an
	goto g
o:
	i = w << 1
	goto p
D:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[53]))
	Y = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 1
	P = as
	goto x
z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if av != 2 {
		goto s
	}
	if aa == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	x = b + 32
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto h
	}
	if y&2147483519 == 67 {
		goto h
	}
	aD = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0) != 0 {
		z = x
		goto E
	}
h:
	z = b + 16
E:
	aR = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
u:
	Q = int32(aT)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	A = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 116
	T = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if T == 0 {
		goto i
	}
	if S == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if ax == S {
		goto F
	}
	B = 0
G:
	if B != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2284))
		aE = *(*float64)(unsafe.Add(a, uint32(b)+2272))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2268))
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2267)))
		D = B
		l = az
		n = aA
		q = aE
		o = ay
		E = R
		goto j
	}
	Fn21(m, A, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	B = T
	goto G
t:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto b
}
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, I, J, n, o, p, K, L, N, g, O, P, Q int32
	var q, R, S, r, T, U, V, s, t, u, W, X, Y, Z, aa, ab int32
	var ac int32
	var d, ad, ae, af, ag, ah, ai, aj, v, ak, j, c, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, w, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, x int64
	var e, y, k, z, A, aN, f, B, l, C, i, D, E float64
	F = m.G0
	b = F - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+384)) < 131073 {
		goto b
	}
	Fn1427(m, b+384)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	Fn3806(m, b+368, b+240, 148856, 1282688)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if af == 1 {
		n = b + 368
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn1523(m, b+352, b+224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = b + 352
e:
	e = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	if p&1024 == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	Fn3806(m, b+352, b+208, 146088, 1282760)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l5))) = A
	if base.I32_wrap_i64(v) != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto c
	}
h:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	g = N + l2
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	P = Fn3674(m, L, 6)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	q = P + Q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 817
	j = ak
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn1110(m, b+256, b+192, l2, b+176, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	Fn3806(m, b+256, b+128, 86328, 1282832)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+256))
	r = base.B2i32(ar == 1) & base.F64_eq(aN, float64(5))
	if r == 1 {
		goto i
	}
	i = base.F64_convert_i32_u(r)
	w = 2
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = i
	D = float64(0)
	if base.F64_gt(i, D)|base.F64_lt(i, D) != 1 {
		goto k
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	Fn3806(m, b+320, b+64, 147208, 1282976)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))) = 4607182418800017408
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn3806(m, b+304, b+48, 101784, 1283048)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	Fn2475(m, b+256, b+32, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))) = 0
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn3806(m, b+256, b, 149136, 1283120)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+256))
	h = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l5))) = E
	if base.I32_wrap_i64(h) != 7 {
		j = h
		goto d
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		j = h
		goto d
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac == 0 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
m:
	m.G0 = b + 2432
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		o = 0
		goto n
	}
	y = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), y)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto o
	}
	z = k
p:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
n:
	p = o
	goto g
o:
	z = base.F64_add(k, y)
	goto p
i:
	if base.I32_wrap_i64(j) != 9 {
		goto q
	}
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn1996(m, b+336, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
r:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if ay == 1 {
		s = b + 336
		goto s
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	Fn1523(m, b+256, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = b + 256
s:
	f = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	i = base.F64_convert_i32_u(u & 1024)
	w = 1
	goto j
q:
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn3806(m, b+256, b+112, 48512, 1282904)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	goto r
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		t = 0
		goto v
	}
	B = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), B)), f)
	if base.F64_lt(l, float64(0)) != 0 {
		goto w
	}
	C = l
x:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
v:
	u = t
	goto u
w:
	C = base.F64_add(l, B)
	goto x
l:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto m
}
func Fn1191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, g, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H int32
	var c, I, J, K, L, N, O, h, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, d, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, e, f, au, av, aw, ax, ay, az int64
	var i, j, aA, aB, aC, aD, aE, aF, k int64
	var aG, aH, aI float64
	l = m.G0
	b = l - 4672
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+512)) < 131073 {
		goto b
	}
	Fn1427(m, b+512)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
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
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	Fn1150(m, b+2624, b+384, b+368)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l5))) = O
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if h != 7 {
		goto e
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aG) == 0 {
		goto c
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	Fn3806(m, b+496, b+352, 149152, 1450952)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	Fn1201(m, b+2624, l1, b+336, b+320, b+304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l6))) = Y
	if h == 0 {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn1559(m, b+2624, b+288, 149152, b+272, 1451024, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	Fn1559(m, b+2624, b+256, 158224, b+240, 1451096, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	g = u + l1
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	aH = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aH
	v = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn1511(m, b+464, 2)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn3806(m, b+448, b+224, 159616, 1451168)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn2469(m, b+432, b+208, b+192, b+176, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	Fn1559(m, b+2624, b+144, 159616, b+128, 1451240, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4611686018427387904
	if 33030144 <= uint32(b+2624) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+2624)) < 131073 {
		goto d
	}
	Fn1427(m, b+2624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn1101(m, b+2576, l1, b+112, b+96, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn492(m, l6, l1, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if D != 7 {
		goto h
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto c
	}
h:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	j = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	aA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn300(m, b+2624, l1, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto i
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
j:
	m.G0 = b + 4672
	return
a:
	return
g:
	Fn3694(m, 42, 85048)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 85048)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto j
}
func Fn1194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, g, I, J, K, L int32
	var c, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, f, ad, ae, af, ag, ah, h, i, ai, aj, ak, al, am, an, d int64
	var e, ao, ap, aq, ar, as, at, j, k, au, av, aw, ax, ay, az, l int64
	var n, o, aA, p float64
	q = m.G0
	b = q - 4576
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+416)) < 131073 {
		goto c
	}
	Fn1427(m, b+416)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	Fn3806(m, b+384, b+304, 159616, 1452176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	Fn1201(m, b+368, l1, b+288, b+272, b+256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if v == 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn1559(m, b+352, b+240, 150192, b+224, 1452248, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	Fn3806(m, b+400, b+208, 147936, 1452320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	if 1 < uint64(f+-1) {
		goto g
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+400))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4611686018427387904
	if 33030144 <= uint32(b+2528) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+2528)) < 131073 {
		goto e
	}
	Fn1427(m, b+2528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = d
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn1101(m, b+2480, l1, b+112, b+96, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn492(m, l5, l1, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if H == 7 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
i:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	k = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn300(m, b+2528, l1, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
l:
	m.G0 = b + 4576
	return
a:
	return
m:
	Fn3694(m, 42, 85048)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 85048)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn3806(m, b+2528, b+176, 147936, 1452392)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn3806(m, b+336, b+160, 150192, 1452464)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if B == 0 {
		goto m
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn1559(m, b+2528, b+144, 150192, b+128, 1452536, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	if f == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	y = Fn3680(m, b+192)
	a = m.M
	if y == 0 {
		goto b
	}
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	aA = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.I32_trunc_sat_f64_u(aA)
	if g != 0 {
		goto n
	}
	p = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = p
	if g == 0 {
		goto j
	}
	goto i
n:
	p = float64(1)
	goto o
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto l
}
func Fn1298(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var t, a, u, v, w, x, y, z, A, B, j, C, D, E, k, F int32
	var G, H, h int32
	var c, I, J, d, K, L, f, N, O, i, P, Q, R, S, T, U int64
	var V, W, l, X, Y, Z, aa, ab, n, o, ac, ad, ae int64
	var e, p, g, q, r, af, s, ag, ah float64
	t = m.G0
	a = t - 2384
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(u-(a+320)) < 131073 {
		goto e
	}
	Fn1427(m, a+320)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	I = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	Fn3806(m, a+2368, a+160, 122000, 1494368)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+2368))
	d = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = e
	if 1 < uint64(d+-1) {
		goto j
	}
	p = float64(0)
	if base.F64_gt(e, p)|base.F64_lt(e, p) != 1 {
		goto c
	}
	g = e
	f = d
f:
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = g
	N = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	Fn3806(m, a+288, a+128, 121056, 1494440)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = i
	P = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = P
	if 1 < uint64(i+-1) {
		goto k
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+288))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto d
	}
g:
	if f == 1 {
		s = g
		goto l
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = T
	Fn1523(m, a+208, a+96)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(b, uint32(a)+208))
	s = af
l:
	U = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	if U == 1 {
		j = a + 2368
		goto m
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	Fn1523(m, a+192, a+80)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = a + 192
m:
	ag = *(*float64)(unsafe.Add(b, uint32(j)))
	C = Fn1861(m)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_u(C)
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	X = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = X
	Fn3806(m, a+256, a+64, 207848, 1080800)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+264))
	switch k {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 33:
		goto t
	case 67:
		goto h
	default:
	}
	if k == 195 {
		goto h
	}
q:
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4673071752606121984
b:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ab
	F = Fn3786(m, a+32, 216, 6)
	b = m.M
	if F != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 4607182418800017408
	h = a + 224
i:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	ah = *(*float64)(unsafe.Add(b, uint32(h)))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_mul(base.F64_mul(base.F64_mul(s, ag), ah), float64(0.25))
	m.G0 = a + 2384
	return
a:
	return
c:
	g = float64(100)
	f = 1
	goto f
j:
	if d == 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	x = Fn3680(m, a+144)
	b = m.M
	if x != 0 {
		g = e
		f = d
		goto f
	}
	goto c
d:
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = 4636737291354636288
	goto g
k:
	if i == 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = R
	z = Fn3680(m, a+112)
	b = m.M
	if z != 0 {
		goto g
	}
	goto d
h:
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4658498825491578880
	goto b
t:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Z
	Fn1896(m, a+240, a+48)
	b = m.M
	goto b
r:
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4680518744861048832
	goto b
s:
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4673067354559610880
	goto b
n:
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4647925921678884864
	goto b
p:
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4680517645349421056
	goto b
o:
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = 4641803840935428096
	goto b
u:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	o = 4686381615738257408
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	Fn1978(m, a+224, a+16, -42305111)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if ac == 1 {
		h = a + 224
		goto i
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = ae
	Fn1523(m, a+208, a)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = a + 208
	goto i
}
func Fn1340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, f, e, c, u, g, v, w, d, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, h, W, X, Y, i, Z, j, aa int64
	var k, ab, ac, ad, ae, af, ag, l, n, ah, ai, o, p, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, q float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+352)) < 131073 {
		goto b
	}
	Fn1427(m, b+352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	aH = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = 5
	Fn1511(m, b+304, f)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	c = e + base.I32_trunc_sat_f64_u(aJ)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aI
	aK = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aK
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(U)
	aL = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aL
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(V)
	u = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	if g != 0 {
		goto f
	}
	v = Fn3774(m, 187672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(v)
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Fn2020(m, b+272, b+256, 1072088, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	d = e + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))))
	aM = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	Fn3806(m, b+320, b+224, 147224, 1394648)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aa
	if base.I32_wrap_i64(j) != 7 {
		goto c
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto c
	}
	Fn1335(m, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l1)
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	aO = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	if k == 0 {
		goto h
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	Fn1559(m, b+272, b+208, 147224, b+192, 1394720, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn3806(m, b+272, b+176, 162136, 1394792)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l4))) = q
	n = l & 4294967295
	if n != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	o = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn1559(m, b+272, b+48, 5336, b+32, 1072232, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	C = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if C == 0 {
		goto i
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn1559(m, b+272, b+16, 162136, b, 1394864, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 2400
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto g
j:
	Fn3694(m, 42, 85048)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3694(m, 42, 85048)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3694(m, 42, 85048)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3694(m, 42, 85048)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	Fn3806(m, b+336, b+160, 5336, 1394936)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n == 0 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn1559(m, b+272, b+144, 5336, b+128, 1395008, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	Fn1559(m, b+272, b+112, 5336, b+96, 1072304, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == 0 {
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn1559(m, b+272, b+80, 162136, b+64, 1395080, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1345(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, b, R, S, T, i, g, U, V, o, p, q, r, s, W, X int32
	var t, u, Y, v, w, x, h, Z, aa, y, ab, ac, ad, ae, af, ag int32
	var ah int32
	var c, z, A, ai, aj, B, ak, al, am, C, an, ao, ap, D, aq, ar int64
	var as, at, au, av, E, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, F int64
	var aN, e, G, j, H, I, k, J, K, aO, d, L, l, N, f, O float64
	var n, P, aP, aQ float64
	Q = m.G0
	b = Q - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+432)) < 131073 {
		goto b
	}
	Fn1427(m, b+432)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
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
	Fn1334(m, b+416, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	g = i + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	aN = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aN
	if z == 0 {
		goto d
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	B = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	Fn1777(m, b+368, b+224, b+208, -1554927784)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if ak == 1 {
		o = b + 368
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	Fn1523(m, b+272, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = b + 272
e:
	e = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
i:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(s | q)
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn1559(m, b+384, b+176, 48512, b+160, 1394576, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	K = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = K
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if D == 1 {
		d = K
		goto j
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn1523(m, b+272, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = aO
j:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if at == 1 {
		v = l3
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	Fn1523(m, b+256, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = b + 256
m:
	f = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(x | u)
	Fn1511(m, b+352, 2)
	a = m.M
	aP = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = i + base.I32_trunc_sat_f64_u(aP)
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aa)
	y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	if y != 0 {
		goto p
	}
	ab = Fn3774(m, 187808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn2020(m, b+272, b+112, 1072376, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ad != 0 {
		goto c
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aQ) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 0
r:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn1340(m, b+320, l1, b+80, b+64, b+48, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if aq == 0 {
		goto s
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn1559(m, b+272, b+16, 149152, b, 1395152, 1)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
		*(*int64)(unsafe.Add(a, uint32(l0))) = F
		m.G0 = b + 2480
		return
	}
a:
	return
s:
	Fn3694(m, 42, 85048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3694(m, 42, 85048)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto t
	}
	G = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), G)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto u
	}
	H = j
v:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
t:
	q = p
	goto g
u:
	H = base.F64_add(j, G)
	goto v
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		r = 0
		goto w
	}
	I = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), I)), l2)
	if base.F64_lt(k, float64(0)) != 0 {
		goto x
	}
	J = k
y:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
w:
	s = r
	goto i
x:
	J = base.F64_add(k, I)
	goto y
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto z
	}
	L = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), L)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto A
	}
	N = l
B:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
z:
	u = t
	goto l
A:
	N = base.F64_add(l, L)
	goto B
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		w = 0
		goto C
	}
	O = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), O)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto D
	}
	P = n
E:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
C:
	x = w
	goto o
D:
	P = base.F64_add(n, O)
	goto E
p:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(y)
	goto q
c:
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	goto r
}
func Fn1438(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, n, o, I, J, K, L, N, O, p, q int32
	var r, j, g, P, Q, R, f, h, s, S, T, U, V, W int32
	var c, X, Y, Z, aa, t, ab, ac, ad, ae, u, af, ag, ah, ai, aj int64
	var ak, al, am, e, v, an, ao, ap, aq, i, ar, as, at, au, av, aw int64
	var d, w, ax, ay, az, x, y, aA, aB, aC, k, aD, aE, aF, aG, aH int64
	var aI int64
	var z, A, B, C, aJ, l float64
	_, _ = I, J
	D = m.G0
	b = D - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+592)) < 131073 {
		goto c
	}
	Fn1427(m, b+592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	Fn1759(m, b+576, b+352, b+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+576))
	t = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	if base.I32_wrap_i64(t) != 0 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	Fn1759(m, b+576, b+320, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+576))
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if u != 1 {
		goto f
	}
	n = base.F64_ne(A, float64(0))
	if n != 0 {
		goto b
	}
	if n != 0 {
		goto g
	}
	B = float64(0)
h:
	l = B
	k = 2
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn1764(m, b+384, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	m.G0 = b + 2640
	return
a:
	return
i:
	Fn3694(m, 42, 81080)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = 0
	af = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	J = 8
	ag = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	am = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	Fn1759(m, b+544, b+288, b+272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	Fn2469(m, b+528, b+256, b+240, b+224, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	Fn2464(m, b+512, b+192, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	q = 72
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[33]))))
	j = p * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	if uint32(P) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = g + r
	Q = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(g)>>4)))) = uint8(q)
	f = g
k:
	h = O + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	s = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn3768(m, f, s, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn1657(m, b+496, b+128, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = 4680306539116888064
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn2482(m, b+384, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = aJ
	k = aC
	goto e
f:
	if base.I32_wrap_i64(u) != 1 {
		goto b
	}
	o = base.I32_trunc_sat_f64_u(A)
	if o != 0 {
		goto b
	}
	if o != 0 {
		goto l
	}
	C = float64(0)
m:
	l = C
	k = 2
	goto e
g:
	B = float64(1)
	goto h
l:
	C = float64(1)
	goto m
j:
	R = Fn3696(m, r, q)
	a = m.M
	f = R
	goto k
}
func Fn1513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	X = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn1765(m, b+224, b+192, b+176)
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
	am = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aD = Fn1394(m, base.F64_convert_i64_u(aa|base.I64_extend_i32_u(t)), h<<5-k+-64)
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
	Fn1514(m, b+240, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto p
m:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = 1
	O = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	P = 35
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(av)%32))+uint32(_consts[33]))))
	A = O * 12
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	aw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	if uint32(aw) <= uint32(u) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34]))) = u + Q
	ax = *(*int32)(unsafe.Add(a, _consts[36]))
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
	if base.I32_trunc_sat_f64_u(aF) == 73752 {
		c = e
		d = o
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = e
	ac = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1777(m, b+256, b+48, b+32, 132808088)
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
	Fn1786(m, b+224, b+16, b)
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
	ar = Fn3680(m, b+64)
	a = m.M
	if ar == 0 {
		c = e
		d = o
		goto a
	}
	goto h
t:
	ay = Fn3696(m, Q, P)
	a = m.M
	B = ay
	goto u
v:
	af = 9221120237041090560
	goto w
e:
	q = 35
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aH) == 73752 {
		c = f
		d = q
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 35
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = f
	ai = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn1777(m, b+256, b+128, b+112, 132808088)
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
	Fn1786(m, b+224, b+96, b+80)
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
	az = Fn3680(m, b+144)
	a = m.M
	if az == 0 {
		c = f
		d = ah
		goto a
	}
	goto e
	goto e
}
func Fn1572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, T, b, i, e, g, U, V, v, W, h, X, Y, w, x, y int32
	var o, j, Z, aa, ab, ac, k, ad, z, l, A, ae, p, af, ag, ah int32
	var B, C, ai, q, aj int32
	var f, D, c, E, ak, al, F, d, G, am, an, H, I, ao, ap, aq int64
	var ar, as, at, au, J, av, aw, K, L, ax, ay, N, O, az, aA, n int64
	var r, P, Q, s, aB, aC int64
	var aD, aE, t, R, aF, aG, u float64
	S = 0
	f = 0
	T = m.G0
	b = T - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = i + base.I32_trunc_sat_f64_u(aD)
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == S {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U != 0 {
		goto j
	}
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	h = g
a:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	if uint32(h) < 2 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(X) {
		goto l
	}
k:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
b:
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	x = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[33]))))
	o = x * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	if uint32(Z) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))) = j + y
	aa = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = 72
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(j)>>4)))) = uint8(ab)
	k = j
n:
	ad = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	l = z + k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	A = k + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, z+A, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(k)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn3639(m, b+304, b+176, b+160, b+144, b+128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if p&-129 == 67 {
		goto e
	}
	if p < 6 {
		goto e
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aE) == 0) != 0 {
		goto e
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	K = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn1777(m, b+288, b+112, b+96, 931225541)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(L+-1) {
		goto o
	}
	t = float64(0)
	R = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_gt(R, t)|base.F64_lt(R, t) != 1 {
		goto f
	}
	u = t
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 336
	return
j:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(i+V)))
	if c == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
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
		v = b + 320
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		W = *(*int32)(unsafe.Add(a, uint32(e)))
		h = W
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	h = g
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+Y)+8))
	if d == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		w = b + 320
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
m:
	ac = Fn3696(m, y, 72)
	a = m.M
	k = ac
	goto n
c:
	return
e:
	Fn3694(m, 42, 58496)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn1777(m, b+320, b+64, b+48, 344506837)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	r = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	s = n & 4294967295
	aF = *(*float64)(unsafe.Add(a, uint32(b)+288))
	B = Fn3801(m, b+32, b+16)
	a = m.M
	if B != 2 {
		q = B
		goto h
	}
	if s == 2 {
		goto d
	}
	if s&4294967167 != 67 {
		goto d
	}
	C = base.I32_trunc_sat_f64_u(aF)
	if C != 0 {
		goto p
	}
	q = 1
h:
	if s != 1 {
		goto d
	}
	if q == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
d:
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	Fn3771(m, base.I32_trunc_sat_f64_u(aG), 0, b)
	a = m.M
	u = float64(1)
	goto g
o:
	if L == 0 {
		goto f
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	ag = Fn3680(m, b+80)
	a = m.M
	if ag != 0 {
		u = float64(0)
		goto g
	}
	goto f
p:
	ai = *(*int32)(unsafe.Add(a, uint32(i+C)))
	q = base.B2i32(ai == 0)
	goto h
}
func Fn1612(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	z = Fn3801(m, b+192, b+176)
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
	as = *(*int32)(unsafe.Add(a, _consts[1]))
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
	C = Fn3801(m, b+160, b+144)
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
	av = *(*int32)(unsafe.Add(a, _consts[1]))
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
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	K = Fn3801(m, b+96, b+80)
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
	Fn2171(m, b+224, b+64, b+48)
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
	Fn3779(m, b+320, H, b)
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
	Fn1759(m, b+272, b+128, b+112)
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
	Fn1759(m, b+256, b+32, b+16)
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
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aJ = Fn3799(m, b+176, b+160)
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
	aK = Fn3799(m, b+144, b+128)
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
	Q = Fn3801(m, b+96, b+80)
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
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*int32)(unsafe.Add(a, _consts[1]))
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
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1514(m, b+240, b+112)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		goto w
	}
a:
	return
x:
	Fn3694(m, 42, 3456)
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
	aj = Fn1977(m, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if aj == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+aj)+16)))
	if bc&8 != 0 {
		goto i
	}
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(bl, float64(0)) != 0 {
		goto c
	}
	Fn3694(m, 42, 3272)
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
	Fn3694(m, 45, 3248)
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
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+R)))
	q = base.B2i32(aO == aM)
	goto e
q:
	aQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[75]))
	if S == aQ {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&28)+uint32(_consts[76])))
	if int32(uint32(aR)>>(uint(g)%32))&1 == 0 {
		goto b
	}
	aS = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, uint32(k+S)))
	if aT == aS {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	if T != 0 {
		U = T
		goto z
	}
	Fn1918(m, b+240)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[77]))
	U = aU
z:
	aV = *(*int32)(unsafe.Add(a, _consts[78]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[75]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[77]))
	a1 = *(*int32)(unsafe.Add(a, _consts[78]))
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
		aX = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Fn1514(m, b+240, b+64)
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
	Fn1514(m, b+240, b+48)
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
	p = *(*int32)(unsafe.Add(a, _consts[1]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1795(m, b+240, b+16, b)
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
func Fn1744(m *base.Module) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	an = *(*int32)(unsafe.Add(a, _consts[80]))
	if an <= j {
		q = j
		goto j
	}
	dH = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_eq(dH, float64(0)) != 0 {
		goto w
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*float64)(unsafe.Add(a, _consts[82]))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+base.I32_trunc_sat_f64_u(dI)+j<<1)+4)))
	ao = bR
x:
	if ao != 94 {
		q = j
		goto j
	}
	ap = j + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4607182418800017408
	q = ap
j:
	if an <= q {
		bu = q
		goto y
	}
	bV = 0
	c = *(*int32)(unsafe.Add(a, _consts[83]))
	bW = *(*int32)(unsafe.Add(a, _consts[84]))
	aq = bW & 16
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	D = q
z:
	bX = 0
	dK = *(*float64)(unsafe.Add(a, _consts[82]))
	ar = r + base.I32_trunc_sat_f64_u(dK)
	dL = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_eq(dL, float64(0)) != 0 {
		goto A
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ar+D<<1)+4)))
	as = bY
B:
	if as == 93 {
		goto C
	}
	d = Fn1745(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if d != -2 {
		goto D
	}
	b1 = 0
	E = *(*int32)(unsafe.Add(a, _consts[79]))
	at = *(*int32)(unsafe.Add(a, _consts[80]))
	if at <= E {
		goto b
	}
	b2 = 0
	dM = *(*float64)(unsafe.Add(a, _consts[82]))
	F = r + base.I32_trunc_sat_f64_u(dM)
	dN = *(*float64)(unsafe.Add(a, _consts[81]))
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
	*(*int32)(unsafe.Add(a, _consts[79])) = s
	ax = b + 160
	b8 = *(*int32)(unsafe.Add(a, _consts[83]))
	ay = (b8 + 1) << 3
	R = *(*int32)(unsafe.Add(a, _consts[85]))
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
	ca = Fn3696(m, e, 0)
	a = m.M
	t = ca
d:
	aB = 2147483647
	if uint32(t) < uint32(aB) {
		goto P
	}
	T = aB
Q:
	bv = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(bv, float64(0)) != 0 {
		goto l
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[83]))
	aC = cj << 3
	if aC == ci {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aD+T, aD+base.I32_trunc_sat_f64_u(bv), aC)
l:
	*(*int64)(unsafe.Add(a, _consts[87])) = 195
	ck = 0
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(T)
	*(*int32)(unsafe.Add(a, _consts[85])) = e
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
	dB = *(*int32)(unsafe.Add(a, _consts[83]))
	dV = *(*float64)(unsafe.Add(a, _consts[86]))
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
	dD = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = dD + 1
b:
	dE = 0
	am = *(*int32)(unsafe.Add(a, _consts[79]))
	dF = *(*int32)(unsafe.Add(a, _consts[80]))
	if am < dF {
		D = am
		goto z
	}
	bu = am
y:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = 4676464845489438720
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	Fn1718(m, bu, b+16)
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
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = *(*float64)(unsafe.Add(a, _consts[82]))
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
	bK = 4676481338163855360
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn1718(m, d, b+64)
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
	bI = 4676475840605716480
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	Fn1718(m, d, b+48)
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
	bG = 4676475840605716480
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	Fn1718(m, s, b+32)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = D + 1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	do = *(*int32)(unsafe.Add(a, _consts[83]))
	P = Fn1723(m, c, do-c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[84]))
	if bf&2 == dn {
		Q = P
		goto n
	}
	if P < 1 {
		Q = P
		goto n
	}
	dp = Fn1722(m, c, P, base.B2i32(bf&144 == 0))
	a = m.M
	Q = dp
n:
	dR = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(dR, float64(0)) != 0 {
		goto W
	}
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = Q
	aj = dq
X:
	if ai != 1 {
		goto e
	}
	dT = *(*float64)(unsafe.Add(a, _consts[86]))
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
	*(*int32)(unsafe.Add(a, _consts[83])) = c
	dv = Fn1607(m, 3, du)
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
	H = *(*int32)(unsafe.Add(a, _consts[79]))
	aE = *(*int32)(unsafe.Add(a, _consts[80]))
	if aE <= H {
		goto c
	}
	cm = 0
	dO = *(*float64)(unsafe.Add(a, _consts[82]))
	I = r + base.I32_trunc_sat_f64_u(dO)
	dP = *(*float64)(unsafe.Add(a, _consts[81]))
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
	*(*int32)(unsafe.Add(a, _consts[79])) = J
	U = Fn1745(m)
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
	ct = *(*int32)(unsafe.Add(a, _consts[83]))
	aJ = (ct + 1) << 3
	V = *(*int32)(unsafe.Add(a, _consts[85]))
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
	cv = Fn3696(m, f, 0)
	a = m.M
	u = cv
f:
	aM = 2147483647
	if uint32(u) < uint32(aM) {
		goto ak
	}
	X = aM
al:
	bw = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto p
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[83]))
	aN = cE << 3
	if aN == cD {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aO+X, aO+base.I32_trunc_sat_f64_u(bw), aN)
p:
	*(*int64)(unsafe.Add(a, _consts[87])) = 195
	cF = 0
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(X)
	*(*int32)(unsafe.Add(a, _consts[85])) = f
ae:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(aI))) = bB
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[83]))
	dQ = *(*float64)(unsafe.Add(a, _consts[86]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = aT + 1
	aU = b + 160
	aV = (aT + 2) << 3
	Y = *(*int32)(unsafe.Add(a, _consts[85]))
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
	cK = Fn3696(m, g, 0)
	a = m.M
	v = cK
g:
	aY = 2147483647
	if uint32(v) < uint32(aY) {
		goto au
	}
	aa = aY
av:
	bx = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(bx, float64(0)) != 0 {
		goto r
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[83]))
	aZ = cT << 3
	if aZ == cS {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, a0+aa, a0+base.I32_trunc_sat_f64_u(bx), aZ)
r:
	*(*int64)(unsafe.Add(a, _consts[87])) = 195
	cU = 0
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(aa)
	*(*int32)(unsafe.Add(a, _consts[85])) = g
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
	b9 = Fn3683(m, y)
	a = m.M
	az = b9
	goto M
K:
	y = base.F64_convert_i32_s(R)
	goto L
O:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[88]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[33]))))
	S = aA * 12
	k = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	if uint32(cb) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34]))) = k + G
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[36]))
	ce = 254
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(k)>>4)))) = uint8(ce)
	if G == cc {
		t = k
		goto d
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cg+k, cf, G)
	t = k
	goto d
aw:
	ch = Fn3696(m, G, 0)
	a = m.M
	t = ch
	goto d
P:
	T = t
	goto Q
c:
	a8 = b + 160
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[83]))
	a9 = (da + 1) << 3
	ae = *(*int32)(unsafe.Add(a, _consts[85]))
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
	dc = Fn3696(m, i, 0)
	a = m.M
	x = dc
h:
	bc = 2147483647
	if uint32(x) < uint32(bc) {
		goto aD
	}
	ag = bc
aE:
	bz = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto t
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[83]))
	bd = dl << 3
	if bd == dk {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, be+ag, be+base.I32_trunc_sat_f64_u(bz), bd)
t:
	*(*int64)(unsafe.Add(a, _consts[87])) = 195
	dm = 0
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(ag)
	*(*int32)(unsafe.Add(a, _consts[85])) = i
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
	cW = *(*int32)(unsafe.Add(a, _consts[83]))
	a2 = (cW + 1) << 3
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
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
	cY = Fn3696(m, h, 0)
	a = m.M
	w = cY
i:
	a5 = 2147483647
	if uint32(w) < uint32(a5) {
		goto aL
	}
	ad = a5
aM:
	by = *(*float64)(unsafe.Add(a, _consts[86]))
	if base.F64_eq(by, float64(0)) != 0 {
		goto v
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[83]))
	a6 = c7 << 3
	if a6 == c6 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, a7+ad, a7+base.I32_trunc_sat_f64_u(by), a6)
v:
	*(*int64)(unsafe.Add(a, _consts[87])) = 195
	c8 = 0
	*(*float64)(unsafe.Add(a, _consts[86])) = base.F64_convert_i32_u(ad)
	*(*int32)(unsafe.Add(a, _consts[85])) = h
aF:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(a1))) = bD
	ak = d
	al = U
	goto m
o:
	cu = Fn3683(m, z)
	a = m.M
	aK = cu
	goto ah
af:
	z = base.F64_convert_i32_s(V)
	goto ag
aj:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[88]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[33]))))
	W = aL * 12
	l = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	if uint32(cw) <= uint32(l) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34]))) = l + K
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[36]))
	cz = 254
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(l)>>4)))) = uint8(cz)
	if K == cx {
		u = l
		goto f
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cB+l, cA, K)
	u = l
	goto f
aN:
	cC = Fn3696(m, K, 0)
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
	cJ = Fn3683(m, A)
	a = m.M
	aW = cJ
	goto ar
ap:
	A = base.F64_convert_i32_s(Y)
	goto aq
at:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[88]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[33]))))
	Z = aX * 12
	n = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34])))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	if uint32(cL) <= uint32(n) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34]))) = n + L
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[36]))
	cO = 254
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(n)>>4)))) = uint8(cO)
	if L == cM {
		v = n
		goto g
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cQ+n, cP, L)
	v = n
	goto g
aO:
	cR = Fn3696(m, L, 0)
	a = m.M
	v = cR
	goto g
au:
	aa = v
	goto av
u:
	cX = Fn3683(m, B)
	a = m.M
	a3 = cX
	goto aI
aG:
	B = base.F64_convert_i32_s(ab)
	goto aH
aK:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[88]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[33]))))
	ac = a4 * 12
	o = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	if uint32(cZ) <= uint32(o) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34]))) = o + N
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[36]))
	c2 = 254
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(o)>>4)))) = uint8(c2)
	if N == c0 {
		w = o
		goto i
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, c4+o, c3, N)
	w = o
	goto i
aP:
	c5 = Fn3696(m, N, 0)
	a = m.M
	w = c5
	goto i
aL:
	ad = w
	goto aM
s:
	db = Fn3683(m, C)
	a = m.M
	ba = db
	goto aA
ay:
	C = base.F64_convert_i32_s(ae)
	goto az
aC:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[88]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[33]))))
	af = bb * 12
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[34])))
	dd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[35])))
	if uint32(dd) <= uint32(p) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[34]))) = p + O
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[36]))
	dg = 254
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(p)>>4)))) = uint8(dg)
	if O == de {
		x = p
		goto h
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, di+p, dh, O)
	x = p
	goto h
aQ:
	dj = Fn3696(m, O, 0)
	a = m.M
	x = dj
	goto h
aD:
	ag = x
	goto aE
W:
	dr = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = Fn1723(m, c, Q)
	a = m.M
	ah = Fn1725(m, c, bh, 1114111)
	a = m.M
	bi = ah << 3
	if bi == dr {
		goto aR
	}
	dS = *(*float64)(unsafe.Add(a, _consts[86]))
	bj = bg + base.I32_trunc_sat_f64_u(dS)
	bk = 3
	base.MemoryCopy(m, bj+c<<(uint(bk)%32), bj+(bh+c)<<(uint(bk)%32), bi)
aR:
	*(*int32)(unsafe.Add(a, _consts[83])) = ah + c
	ai = ah
	aj = bg
	goto X
e:
	dw = 0
	bm = Fn1607(m, 2, dw)
	a = m.M
	dU = *(*float64)(unsafe.Add(a, _consts[89]))
	bn = aj + bm*24 + base.I32_trunc_sat_f64_u(dU)
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = c
	bo = bm
	goto Y
S:
	bs = bq
	goto T
}
func Fn1851(m *base.Module) int32 {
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
	g = *(*int32)(unsafe.Add(b, _consts[90]))
	if g != 0 {
		o = g
		goto b
	}
	T = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[33]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[34])))
	U = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[35])))
	if uint32(U) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[34]))) = d + j
	V = *(*int32)(unsafe.Add(b, _consts[36]))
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
	*(*int32)(unsafe.Add(b, _consts[90])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(c)
	p = 4677274086047481856
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	q = 4680248265000615936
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
	Fn1811(m, a+688, a+384, a+368, a+352, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = v
	w = 4680247715244802048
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
	Fn1811(m, a+688, a+336, a+320, a+304, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	A = 4680248814756429824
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
	Fn1811(m, a+688, a+288, a+272, a+256, 10)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 4678155894372958208
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	E = 4680247165488988160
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
	Fn1811(m, a+688, a+240, a+224, a+208, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = H
	I = 4680249364512243712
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
	Fn1811(m, a+688, a+192, a+176, a+160, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4635329916471083008
	ac = *(*int32)(unsafe.Add(b, _consts[92]))
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[92])) = 1
	K = 4679811758884388864
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	Fn1767(m, a+688, a+144)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = 4645322278144311296
	ae = Fn1851(m)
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
	Fn1531(m, a+624, a+128, a+112, a+96, 0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = O
	P = 4679811758884388864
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
	Fn1811(m, a+688, a+80, a+64, a+48, 10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Q = 4676834281396371456
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = R
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	aC = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aD
	aE = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aE
	aF = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aF
	Fn1811(m, a+688, a+32, a+16, a, 2)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[90]))
	o = aj
b:
	m.G0 = a + 704
	return o
c:
	W = Fn3696(m, j, i)
	b = m.M
	c = W
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, u, n, g, N, O, P, Q, R, S, v, w, T, U, h, x int64
	var V, W, X, y, Y, Z, aa, ab, z, ac, ad, ae, af, A, B, ag int64
	var ah, ai, aj int64
	var ak, b, al, o, am, an, ao, ap, C, f, aq, ar, D, as, p, at int32
	var au, av, aw int32
	var ax, E, i, ay, az, e, q, F, G, r, j, k, H, l, I, s float64
	var t, J, K, L, c float64
	_ = aq
	d = 0
	ak = m.G0
	b = ak - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al != 0 {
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
	ax = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	Fn1909(m, b+240, b+224, b+208, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
n:
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn1760(m, b+320, b+176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	E = float64(0)
	i = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_eq(i, E) != 0 {
		c = E
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 1 {
		goto o
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = ay
p:
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 1 {
		j = q
		goto e
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		r = e
		goto q
	}
	F = float64(0)
	G = base.F64_trunc(e)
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
	Fn3694(m, 42, 4816)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	goto n
b:
	return
o:
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Fn1514(m, b+320, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+320))
	e = az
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
	f = base.I32_wrap_i64(h)
	aq = base.B2i32(f&-129 == 67)
	t = l
t:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Fn1762(m, b+256, b+144, b+128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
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
	if f&-129 == 67 {
		goto y
	}
x:
	if D != f {
		goto c
	}
	if base.I32_trunc_sat_f64_u(J) != C {
		goto c
	}
	c = float64(1)
	goto a
y:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	as = Fn3787(m, b+112, b+96)
	a = m.M
	if as == 0 {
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
	au = Fn3801(m, b+48, b+32)
	a = m.M
	if au&-3 != 0 {
		goto d
	}
	if h&4294967295 != 1 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	av = Fn3801(m, b+16, b)
	a = m.M
	if av&-3 != 0 {
		goto d
	}
	c = float64(1)
	goto a
w:
	p = base.I32_wrap_i64(z)
	if p&-129 != 67 {
		goto z
	}
	if f&-129 == 67 {
		goto A
	}
z:
	if p != f {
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
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	at = Fn3787(m, b+80, b+64)
	a = m.M
	if at == 0 {
		goto j
	}
	c = float64(1)
	goto a
}
func Fn1969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, i, e, O, P, Q, R, S, T, U, V, p, q, W, X, Y int64
	var Z, r, s, aa, ab, ac, ad, t, u, v, w, ae, af, x, y, z int64
	var A, ag, ah, j, B, C, ai, aj, ak, d, al, am, an, ao, D, E int64
	var ap, aq, ar, as, F int64
	var at, b, k, au, av, aw, ax, G, H, I, l, f, ay, az, aA, g int32
	var n, J, K, L, aB, aC, aD, aE, aF, N, aG, aH, aI, aJ int32
	var aK, aL, aM, o, aN, h float64
	c = 0
	at = m.G0
	b = at - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i == c {
		goto c
	}
	if i != 7 {
		goto f
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	Fn1909(m, b+432, b+320, b+304, b+288)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av == 6 {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(aL, float64(0)) != 0 {
		goto j
	}
	Fn3694(m, 42, 55776)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3694(m, 42, 55744)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3694(m, 42, 4816)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	goto h
a:
	return
i:
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	H = 7
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[33]))))
	l = G * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if uint32(ay) <= uint32(f) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))) = f + I
	az = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(f)>>4)))) = uint8(H)
	g = f
l:
	n = ax + g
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
	aM = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(aM, float64(0)) != 0 {
		goto o
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	q = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn1780(m, b+512, b+224, b+208, b+192, 1512546099)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
p:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn1780(m, b+512, b+176, b+160, b+144, -2091850227)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = 4658921037956644864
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
	ag = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn1780(m, b+512, b+128, b+112, b+96, 378559351)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 7 {
		d = j
		h = o
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		d = j
		h = o
		goto e
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	C = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn1765(m, b+496, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	d = ak
	h = aN
e:
	N = base.I32_wrap_i64(d)
	if N != 5 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = h
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = E
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn1778(m, b+512, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 528
	return
k:
	aA = Fn3696(m, I, H)
	a = m.M
	g = aA
	goto l
m:
	L = J
	goto n
o:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn1780(m, b+512, b+272, b+256, b+240, -1892672149)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = h
	if N&-129 == 67 {
		al = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn1506(m, b+496, b+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aL = Fn3801(m, b+112, b+96)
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
	aR = *(*int32)(unsafe.Add(a, _consts[80]))
	if aR <= o {
		x = -1
		goto j
	}
	aS = 0
	a0 = *(*float64)(unsafe.Add(a, _consts[82]))
	af = base.I32_trunc_sat_f64_u(a0)
	a1 = *(*float64)(unsafe.Add(a, _consts[81]))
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
	aV = Fn3801(m, b+48, b+32)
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
	aO = Fn3801(m, b+80, b+64)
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
	aY = Fn3801(m, b+16, b)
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
func Fn1998(m *base.Module, l0 int32, l1 int32) {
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
	Fn1880(m, r, 9)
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
	q = float64(51952)
b:
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(p) & 255
	m.G0 = r + 16
	return
t:
	H = 195
	bq = float64(51952)
	bH = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3694(m, 42, 51960)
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
	bM = *(*int32)(unsafe.Add(a, _consts[95]))
	if bM != 0 {
		goto z
	}
	Fn3698(m)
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
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+15)>>3))+uint32(_consts[88]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[33]))))
	K = aC * 12
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	bW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	if uint32(bW) <= uint32(C) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34]))) = C + aD
	bX = *(*int32)(unsafe.Add(a, _consts[36]))
	bY = 195
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(C)>>4)))) = uint8(bY)
	E = C
	goto e
Z:
	E = aB
	goto e
aa:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	cr = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cr) >> 20)
	bU = *(*int32)(unsafe.Add(a, _consts[98]))
	bV = Fn3668(m, bU, 33562026, n)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = n + 32
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34]))) = B + aA
	bR = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(B)>>4)))) = uint8(az)
	aB = B
	goto o
z:
	bN = 0
	cn = *(*int64)(unsafe.Add(a, _consts[99]))
	co = *(*int64)(unsafe.Add(a, _consts[100]))
	a8 = cn + co
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	cp = *(*int64)(unsafe.Add(a, _consts[102]))
	if cp < 51 {
		ad = ab
		goto ac
	}
	cq = *(*int64)(unsafe.Add(a, _consts[103]))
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
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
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
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3717(m, a8)
	a = m.M
an:
	if uint32(s) < 8193 {
		goto ao
	}
	bO = Fn3718(m, s, az)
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[88]))))
	bP = Fn3716(m, I)
	a = m.M
	if bP == 0 {
		goto aa
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[33]))))
	J = I * 12
	B = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34])))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[35])))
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
	b0 = *(*int32)(unsafe.Add(a, _consts[95]))
	if b0 != 0 {
		goto ap
	}
	Fn3698(m)
	a = m.M
	goto p
aq:
	E = aG
	goto e
ar:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = b7
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	cw = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cw) >> 20)
	b8 = *(*int32)(unsafe.Add(a, _consts[98]))
	b9 = Fn3668(m, b8, 33562026, o)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = o + 32
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34]))) = D + aF
	b5 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(D)>>4)))) = uint8(aE)
	aG = D
	goto q
ap:
	b1 = 0
	cs = *(*int64)(unsafe.Add(a, _consts[99]))
	ct = *(*int64)(unsafe.Add(a, _consts[100]))
	bh = cs + ct
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	cu = *(*int64)(unsafe.Add(a, _consts[102]))
	if cu < 51 {
		ag = ae
		goto at
	}
	cv = *(*int64)(unsafe.Add(a, _consts[103]))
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
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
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
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3717(m, bh)
	a = m.M
aE:
	if uint32(t) < 8193 {
		goto aF
	}
	b2 = Fn3718(m, t, aE)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[88]))))
	b3 = Fn3716(m, L)
	a = m.M
	if b3 == 0 {
		goto ar
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[33]))))
	N = L * 12
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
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
func Fn2016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1759(m, b+352, b+208, b+192)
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
	Fn1759(m, b+352, b+144, b+128)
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
	Fn1764(m, b+352, b+96, b+80, b+64)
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
	Fn1764(m, b+352, b+32, b+16, b)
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
	Fn1679(m, b+352, b+240, b+224)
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
	Fn1679(m, b+352, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
f:
	Fn3694(m, 42, 47184)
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
	Fn3694(m, 42, 57096)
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
	Fn3771(m, base.I32_trunc_sat_f64_u(z), 1, b+112)
	a = m.M
	goto p
i:
	Fn3694(m, 42, 47232)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3694(m, 42, 57096)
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
	Fn3771(m, base.I32_trunc_sat_f64_u(A), 2, b+48)
	a = m.M
	goto s
}
func Fn2212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, C, D, l, E, F, G, n, H, I, J, c, o, K, L, N int64
	var O, p, P, Q, R, S, T, U, V, q, W, X, Y, Z, aa, r int64
	var ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, am, an int64
	var ao, b, ap, aq, ar, as, s, t, i, g, at, au, av, aw, e, ax int32
	var u, h, v, ay, d, j, az, aA, aB, w, aC, x, aD, aE, y, aF int32
	var aG, aH, z, aI, aJ, A, aK, B, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ float64
	k = 0
	ao = m.G0
	b = ao - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap != 11 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	Fn1571(m, b+416, b+320)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aT))
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	Fn1570(m, b+416, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 72
	aU = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aU))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	Fn2174(m, b+416, b+288)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	aV = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aV))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[33]))))
	i = s * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	if uint32(at) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = g + t
	au = *(*int32)(unsafe.Add(a, _consts[36]))
	av = 72
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(g)>>4)))) = uint8(av)
	e = g
h:
	ax = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	h = u + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	v = e + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, u+v, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(e)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	Fn1572(m, b+416, b+272, b+256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(aW, float64(0)) != 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	j = d + e
j:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if az == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(d+aB)))
	if c == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(c) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 11 {
		goto l
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aX))+8))
	if x == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	aD = Fn2101(m, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(aD)
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	y = Fn2102(m, b+224, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if y == -1 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+x+y<<2)))
	if aG == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aH != 11 {
		goto m
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aY))+8))
	if z == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	aI = Fn2101(m, b+176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(aI)
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	A = Fn2102(m, b+160, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+z+A<<2)))
	if B == 0 {
		goto b
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(B + -1)
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn2121(m, b+400, b+112, b+96, b+80)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn1572(m, b+416, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(aZ, float64(0)) != 0 {
		goto j
	}
i:
	m.G0 = b + 432
	return
f:
	Fn3694(m, 42, 58704)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aw = Fn3696(m, t, 72)
	a = m.M
	e = aw
	goto h
n:
	Fn3694(m, 42, 49120)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 52216)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3694(m, 42, 54920)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	goto d
k:
	if c&4398046511104 != 0 {
		w = b + 416
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto d
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM != 11 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn1591(m, b+400, b+64, b+48, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, s, H, I, J, K, L, k, t, u, l, g, N, O, P int32
	var Q, f, R, v, h, w, x, y, i, j, S, T, U, V, W, z int32
	var d, X, Y, Z, A, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var B, ak, al, am, C, an, ao, ap, aq, n, ar, as, at, au, av, e int64
	var aw, o, D, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, p, E, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, c, aV, q, aW, aX, F, aY, r float64
	_ = S
	G = m.G0
	b = G - 4496
	m.G0 = b
	s = 33030144
	if uint32(s) <= uint32(b+352) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+352)) < 131073 {
		goto d
	}
	Fn1427(m, b+352)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	Fn2266(m, b+2448, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = am
	C = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	Fn2342(m, b+336, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[33]))))
	l = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	N = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if uint32(N) <= uint32(g) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))) = g + u
	O = *(*int32)(unsafe.Add(a, _consts[36]))
	P = 72
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(g)>>4)))) = uint8(P)
	f = g
l:
	R = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	h = v + f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	w = f + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	base.MemoryFill(m, v+w, int32(0), int32(32))
	x = k + f
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(f)
	aU = *(*float64)(unsafe.Add(a, uint32(b)+336))
	y = base.I32_trunc_sat_f64_u(aU)
	i = k + y
	j = *(*int32)(unsafe.Add(a, uint32(b)+344))
	S = base.B2i32(j != 72)
	c = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	if j != 72 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.F64_convert_i32_u(T)
	n = 1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = q
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ar != 1 {
		goto e
	}
	if n != 1 {
		goto e
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.F64_lt(aW, q) != 0 {
		goto f
	}
p:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	Fn2325(m, b+304, b+176)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	Fn2270(m, l0, b+160)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		m.G0 = b + 4496
		return
	}
a:
	return
k:
	Q = Fn3696(m, u, 72)
	a = m.M
	f = Q
	goto l
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	Fn2465(m, b+2448, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	q = aV
	n = aq
	goto o
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = c
	if j != 72 {
		goto q
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	d = base.I32_trunc_sat_f64_u(c)
r:
	if 2147483646 < uint32(d) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(X) <= uint32(d) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(Y) <= uint32(d) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+Z+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto s
	}
	r = base.F64_reinterpret_i64(e)
	p = 1
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = r
	if uint32(s) <= uint32(b+2448) {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+2448)) < 131073 {
		goto j
	}
	Fn1427(m, b+2448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(ag)
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = E
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	aN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	Fn2466(m, b+2416, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto m
e:
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	V = Fn3800(m, b+208, b+192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		goto p
	}
	goto f
b:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	r = aY
	p = aK
	goto i
q:
	if j&-129 != 67 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn1679(m, b+2448, b+112, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto u
	}
	z = 0
v:
	d = z
	goto r
u:
	z = -1
	goto v
h:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn2471(m, b+2448, b+80, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(y)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	Fn2157(m, b+2448, b+48, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	if e&4398046511104 == 0 {
		goto w
	}
	A = b + 2448
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	F = aX
	o = aw
x:
	if base.I32_wrap_i64(o) != 0 {
		r = F
		p = o
		goto i
	}
	goto c
w:
	F = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	o = int64(uint64(e)>>43) & 255
	goto x
t:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn2471(m, b+2448, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, s, t, n, h, L, N, O, P, g, Q, u, i int32
	var v, R, o, w, j, k, S, T, U, V, W, X, x, e, Y, Z int32
	var aa, y, ab, ac, ad, z, l, ae int32
	var d, af, ag, A, B, C, ah, ai, aj, ak, al, am, D, an, ao, ap int64
	var aq, ar, as, at, au, f, av, p, E, aw, ax, q, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, c, F, G, aR, H, aS, r, aT float64
	_ = S
	I = m.G0
	b = I - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+304)) < 131073 {
		goto d
	}
	Fn1427(m, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[33]))))
	n = s * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	if uint32(L) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))) = h + t
	N = *(*int32)(unsafe.Add(a, _consts[36]))
	O = 72
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(h)>>4)))) = uint8(O)
	g = h
n:
	Q = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	i = u + g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	v = g + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, u+v, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	R = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g+o))) = R
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(aQ)
	j = o + w
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = base.B2i32(k != 72)
	c = float64(0)
e:
	if k != 72 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	G = base.F64_convert_i32_u(T)
p:
	if base.F64_lt(c, G) == 0 {
		goto f
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	if k != 72 {
		goto g
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(c)
q:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(Y) <= uint32(e) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(Z) <= uint32(e) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(o+aa+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	r = base.F64_reinterpret_i64(f)
	q = 1
j:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = r
c:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	l = base.I32_trunc_sat_f64_u(c)
s:
	if 2147483646 < uint32(l) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto l
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn3771(m, base.I32_trunc_sat_f64_u(aT), l, b)
	a = m.M
	c = base.F64_add(c, float64(1))
	goto e
a:
	return
m:
	P = Fn3696(m, t, 72)
	a = m.M
	g = P
	goto n
f:
	m.G0 = b + 2384
	return
t:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	Fn2471(m, b+2368, b+160, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	goto c
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto u
	}
	x = 0
v:
	e = x
	goto q
g:
	if k&-129 != 67 {
		goto t
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn1679(m, b+2368, b+128, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	goto c
w:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	V = Fn3800(m, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		goto f
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	goto g
o:
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	Fn2465(m, b+2368, b+208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = F
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = B
	if A != B {
		goto w
	}
	G = F
	goto p
u:
	x = -1
	goto v
i:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn2471(m, b+240, b+96, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(w)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	Fn2157(m, b+2368, b+64, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	r = aS
	q = ax
	goto j
r:
	if f&4398046511104 == 0 {
		goto x
	}
	y = b + 2368
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	av = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	H = aR
	p = av
y:
	if base.I32_wrap_i64(p) != 0 {
		r = H
		q = p
		goto j
	}
	goto b
x:
	H = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto y
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto z
	}
	z = 0
A:
	l = z
	goto s
z:
	z = -1
	goto A
l:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn1764(m, b+2368, b+48, b+32, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto e
}
func Fn2345(m *base.Module, l0 int32) {
	a := m.M
	var H, b, I, J, K, L, h, N, o, p, e, q, k, O, P, Q int32
	var r, R, S, T, s, i, U, V, W, X, Y int32
	var c, t, Z, aa, u, f, ab, l, v, ac, ad, j, ae, af, ag, ah int64
	var ai, w, x, y, z, A, aj, ak, al, am, B, C, an, ao, ap, aq int64
	var D, E, ar, as, at, au int64
	var av, aw, d, ax, ay, F, az, n, g, G, aA float64
	H = m.G0
	b = H - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+416)) < 131073 {
		goto d
	}
	Fn1427(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	Z = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	Fn2464(m, l0, b+240, b+224, b+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, _consts[106]))
	N = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(av))))
	if N == L {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = base.I32_wrap_i64(u)
	d = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto f
	}
	e = base.I32_trunc_sat_f64_u(d)
l:
	if 2147483646 < uint32(e) {
		goto g
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto g
	}
	ax = *(*float64)(unsafe.Add(a, _consts[106]))
	q = base.I32_trunc_sat_f64_u(ax)
	k = h + q
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(O) <= uint32(e) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(P) <= uint32(e) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+Q+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto m
	}
	j = 1
	n = base.F64_reinterpret_i64(f)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = n
	w = j
n:
	if base.I32_wrap_i64(w) != 1 {
		goto o
	}
	if o == 72 {
		goto p
	}
	if o != 0 {
		goto q
	}
	Fn3694(m, 42, 363568)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	Fn3694(m, 42, 363568)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 2464
	return
f:
	if base.F64_gt(d, float64(0)) != 0 {
		goto s
	}
	p = 0
t:
	e = p
	goto l
s:
	p = -1
	goto t
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn1759(m, b+384, b+192, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+392)))
	w = ai
	goto n
c:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	Fn2157(m, b+336, b+160, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	az = *(*float64)(unsafe.Add(a, uint32(b)+336))
	j = ad
	n = az
	goto h
m:
	if f&4398046511104 == 0 {
		goto u
	}
	r = b + 336
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+336))
	l = ab
	F = ay
v:
	if base.I32_wrap_i64(l) != 0 {
		j = l
		n = F
		goto h
	}
	goto c
u:
	l = int64(uint64(f)>>43) & 255
	F = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto v
b:
	G = base.F64_add(d, float64(1))
	aA = *(*float64)(unsafe.Add(a, _consts[106]))
	X = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aA))))
	if base.F64_lt(G, base.F64_convert_i32_u(X)) != 0 {
		d = G
		goto k
	}
	goto e
o:
	if u&4294967295 == 0 {
		goto r
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn1764(m, b+336, b+144, b+128, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn1764(m, b+336, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	g = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto i
	}
	i = base.I32_trunc_sat_f64_u(g)
w:
	if 2147483646 < uint32(i) {
		goto j
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto j
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn3771(m, base.I32_trunc_sat_f64_u(aw), i, b+48)
	a = m.M
	goto b
i:
	if base.F64_gt(g, float64(0)) != 0 {
		goto x
	}
	s = 0
y:
	i = s
	goto w
x:
	s = -1
	goto y
j:
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn1764(m, b+336, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2392(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, u, v, w, x, d, y, z, A, B, C, D, E int32
	var F, G, H, I int32
	var c, J, K, L, N, O, P, Q, R, f, S, T, g, U, V, h int64
	var W, X, i, Y, Z, e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, j, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var k, az, aA, l int64
	var aB, n, o, aC, aD, p, q float64
	_, _ = u, v
	r = m.G0
	a = r - 2624
	m.G0 = a
	if 33030144 <= uint32(a+576) {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(s-(a+576)) < 131073 {
		goto e
	}
	Fn1427(m, a+576)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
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
	u = 8
	J = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = J
	v = 0
	K = *(*int64)(unsafe.Add(b, _consts[109]))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	L = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = L
	N = *(*int64)(unsafe.Add(b, _consts[109]))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	O = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = P
	Fn2464(m, a+560, a+320, a+304, a+288)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = R
	Fn3806(m, a+544, a+272, 370808, 1718368)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if d < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+544))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aB) == 0) != 0 {
		goto c
	}
	if d|128 == 195 {
		goto c
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	S = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = T
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	Fn1765(m, a+528, a+256, a+240)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h
	W = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = X
	i = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	Fn1710(m, a+512, a+224, a+208)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Z
	Fn3806(m, a+496, a+192, 370832, 1718440)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	aa = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aa
	if 1 < uint64(e+-1) {
		goto j
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+496))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto d
	}
f:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ae
	Fn2371(m, a+464, a+160)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if af != 1 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if ag != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = 1
	aC = *(*float64)(unsafe.Add(b, uint32(a)+512))
	aD = *(*float64)(unsafe.Add(b, uint32(a)+464))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_add(aC, aD)
k:
	al = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = am
	an = *(*int64)(unsafe.Add(b, _consts[110]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = an
	ao = *(*int64)(unsafe.Add(b, _consts[111]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ao
	Fn2471(m, a+432, a+112, a+96)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(j+-1) {
		goto l
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+432))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
h:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	az = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aA
	l = 4689989250827943936
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = l
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	Fn2240(m, l0, a+16, a)
	b = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = a + 2624
		return
	}
a:
	return
c:
	U = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = V
	goto i
d:
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = 0
	goto f
j:
	if e == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ac
	B = Fn3680(m, a+176)
	b = m.M
	if B != 0 {
		goto f
	}
	goto d
g:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ak
	Fn1974(m, a+448, a+144, a+128)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto k
b:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = as
	Fn3806(m, a+416, a+64, 370808, 1718512)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, _consts[111]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = at
	au = *(*int64)(unsafe.Add(b, _consts[110]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aw
	Fn2471(m, a+352, a+48, a+32)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ay
	goto h
l:
	if j == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aq
	F = Fn3680(m, a+80)
	b = m.M
	if F != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn2394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, d, e int32
	var f, g, O, P, Q, R, S, h, T, U, V, W, X, i, Y, Z int64
	var aa, ab, ac, j, ad, ae, af, ag, ah, k, ai, aj, ak, al, am, l int64
	var an, ao, ap, aq, ar, n, as, at, au, av, aw, o, ax, ay, az, aA int64
	var aB, p, q int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, r, c, s, t float64
	u = m.G0
	b = u - 2320
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+256)) < 131073 {
		goto g
	}
	Fn1427(m, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4683462137488605184
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = g
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O != g {
		goto n
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aC, float64(126976)) != 0 {
		goto h
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4666573638885965824
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y != i {
		goto o
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aE, float64(9728)) != 0 {
		goto i
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4666151426420899840
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai != k {
		goto p
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aG, float64(8960)) != 0 {
		goto j
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4667277326327742464
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = n
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if as != n {
		goto q
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aI, float64(11008)) != 0 {
		goto k
	}
f:
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if p != 1 {
		goto r
	}
	d = base.F64_eq(r, float64(169))
l:
	c = base.F64_convert_i32_u(d)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	s = float64(0)
	if base.F64_gt(c, s)|base.F64_lt(c, s) != 0 {
		goto s
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q != 1 {
		goto t
	}
	e = base.F64_eq(t, float64(174))
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
s:
	m.G0 = b + 2320
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4683655582815617024
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T != h {
		goto u
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aD, float64(129791)) == 0 {
		goto c
	}
	c = float64(1)
	goto b
n:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	x = Fn3800(m, b+240, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 1 < uint32(x) {
		goto c
	}
	goto h
u:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	z = Fn3800(m, b+208, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 1 <= z {
		goto c
	}
	c = float64(1)
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4666819379734773760
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad != j {
		goto v
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aF, float64(10175)) == 0 {
		goto d
	}
	c = float64(1)
	goto b
o:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	B = Fn3800(m, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 1 < uint32(B) {
		goto d
	}
	goto i
v:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	D = Fn3800(m, b+144, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 1 <= D {
		goto d
	}
	c = float64(1)
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4666291614153441280
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an != l {
		goto w
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aH, float64(9215)) == 0 {
		goto e
	}
	c = float64(1)
	goto b
p:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	F = Fn3800(m, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 1 < uint32(F) {
		goto e
	}
	goto j
w:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	H = Fn3800(m, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 1 <= H {
		goto e
	}
	c = float64(1)
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4667417514060283904
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = o
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ax != o {
		goto x
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aJ, float64(11263)) == 0 {
		goto f
	}
	c = float64(1)
	goto b
q:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	J = Fn3800(m, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 1 < uint32(J) {
		goto f
	}
	goto k
x:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	L = Fn3800(m, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 1 <= L {
		goto f
	}
	c = float64(1)
	goto b
r:
	if base.I32_wrap_i64(p) != 1 {
		d = 0
		goto l
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(r) == 169)
	goto l
t:
	if base.I32_wrap_i64(q) != 1 {
		e = 0
		goto m
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(t) == 174)
	goto m
}
func Fn2481(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+464)) < 131073 {
		goto c
	}
	Fn1427(m, b+464)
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
	Fn3806(m, b+432, b+128, 3120, 1723552)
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
	Fn2463(m, b+384, b+112, b+96, b+80)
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
	Fn2124(m, b+448, b+160, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(g))) = 33561850
	L = *(*int32)(unsafe.Add(a, _consts[98]))
	N = Fn3668(m, L, 33561868, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(f))) = 33561850
	I = *(*int32)(unsafe.Add(a, _consts[98]))
	J = Fn3668(m, I, 33561868, f)
	a = m.M
	Fn2089(m)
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
	Fn2224(m, l0, b+368, b+352)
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
	Fn1927(m, b+400, b+336)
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
	Fn3806(m, b+416, b+304, 3120, 1723480)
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
	Fn2463(m, b+384, b+288, b+272, b+256)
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
	t = Fn3680(m, b+320)
	a = m.M
	if t == 0 {
		goto b
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	h = base.I32_trunc_sat_f64_u(aF)
	i = *(*int32)(unsafe.Add(a, uint32(x+h)))
	if 2646 <= uint32(i) {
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
	y = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[112])))
	m.T0[y].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(h)|4294967296, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
i:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+432))
	j = base.I32_trunc_sat_f64_u(aG)
	k = *(*int32)(unsafe.Add(a, uint32(E+j)))
	if 2646 <= uint32(k) {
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
	F = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[112])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+384, base.I64_extend_i32_u(j)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3783(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = *(*int32)(unsafe.Add(a, _consts[1]))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[95]))
	if b6 != 0 {
		goto s
	}
	Fn3698(m)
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
	Fn3782(m, l0, b+16, b)
	a = m.M
	goto h
q:
	c6 = 0
	I = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	n = *(*int32)(unsafe.Add(a, _consts[34]))
	c7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(c7) <= uint32(n) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = n + I
	c8 = *(*int32)(unsafe.Add(a, _consts[36]))
	c9 = -2
	*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(n)>>4)))) = uint8(c9)
	if I == 0 {
		bk = n
		goto i
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, db+n, da, I)
	am = n
u:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(am+de)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	bl = 58
	bm = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	J = *(*int32)(unsafe.Add(a, _consts[34]))
	df = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(df) <= uint32(J) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = J + bm
	dg = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(J)>>4)))) = uint8(bl)
	an = J
w:
	bn = 0
	di = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3782(m, b+80, b+48, b+32)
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
	cw = *(*int32)(unsafe.Add(a, _consts[95]))
	if cw != 0 {
		goto y
	}
	Fn3698(m)
	a = m.M
	goto j
c:
	cu = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = 4
	base.MemoryCopy(m, aP+r+c+aQ, aP+h+aQ, e)
A:
	v = 195
	u = r
	goto a
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+11)>>3))+uint32(_consts[88]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[33]))))
	R = aH * 12
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[35])))
	if uint32(cg) <= uint32(y) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34]))) = y + aI
	ch = *(*int32)(unsafe.Add(a, _consts[36]))
	ci = 195
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(y)>>4)))) = uint8(ci)
	r = y
	goto c
C:
	r = aG
	goto c
D:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cd
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	dq = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dq) >> 20)
	ce = *(*int32)(unsafe.Add(a, _consts[98]))
	cf = Fn3668(m, ce, 33562026, i)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[34]))) = x + aF
	cb = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(x)>>4)))) = uint8(aE)
	aG = x
	goto k
s:
	b7 = 0
	dm = *(*int64)(unsafe.Add(a, _consts[99]))
	dn = *(*int64)(unsafe.Add(a, _consts[100]))
	bp = dm + dn
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	do = *(*int64)(unsafe.Add(a, _consts[102]))
	if do < 51 {
		as = aq
		goto F
	}
	dp = *(*int64)(unsafe.Add(a, _consts[103]))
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
	bu = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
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
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3717(m, bp)
	a = m.M
Q:
	if uint32(p) < 8193 {
		goto R
	}
	b8 = Fn3718(m, p, aE)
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[88]))))
	b9 = Fn3716(m, P)
	a = m.M
	if b9 == 0 {
		goto D
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[33]))))
	Q = P * 12
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[34])))
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[35])))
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
	ck = *(*int32)(unsafe.Add(a, _consts[95]))
	if ck != 0 {
		goto S
	}
	Fn3698(m)
	a = m.M
	goto l
T:
	r = aL
	goto c
U:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cr
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	dv = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dv) >> 20)
	cs = *(*int32)(unsafe.Add(a, _consts[98]))
	ct = Fn3668(m, cs, 33562026, j)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34]))) = z + aK
	cp = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(z)>>4)))) = uint8(aJ)
	aL = z
	goto m
S:
	cl = 0
	dr = *(*int64)(unsafe.Add(a, _consts[99]))
	ds = *(*int64)(unsafe.Add(a, _consts[100]))
	by = dr + ds
	at = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	dt = *(*int64)(unsafe.Add(a, _consts[102]))
	if dt < 51 {
		av = at
		goto W
	}
	du = *(*int64)(unsafe.Add(a, _consts[103]))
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
	bD = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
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
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3717(m, by)
	a = m.M
ah:
	if uint32(q) < 8193 {
		goto ai
	}
	cm = Fn3718(m, q, aJ)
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[88]))))
	cn = Fn3716(m, S)
	a = m.M
	if cn == 0 {
		goto U
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[33]))))
	T = S * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	co = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	if uint32(co) <= uint32(z) {
		q = aK
		goto l
	}
	goto V
d:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR+11)>>3))+uint32(_consts[88]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[33]))))
	W = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	cG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	if uint32(cG) <= uint32(B) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34]))) = B + aX
	cH = *(*int32)(unsafe.Add(a, _consts[36]))
	cI = 67
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(B)>>4)))) = uint8(cI)
	d = B
	goto d
as:
	d = aV
	goto d
at:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cD
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	dA = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dA) >> 20)
	cE = *(*int32)(unsafe.Add(a, _consts[98]))
	cF = Fn3668(m, cE, 33562026, k)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = k + 32
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34]))) = A + aU
	cB = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(A)>>4)))) = uint8(aT)
	aV = A
	goto n
y:
	cx = 0
	dw = *(*int64)(unsafe.Add(a, _consts[99]))
	dx = *(*int64)(unsafe.Add(a, _consts[100]))
	bH = dw + dx
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	dy = *(*int64)(unsafe.Add(a, _consts[102]))
	if dy < 51 {
		ay = aw
		goto av
	}
	dz = *(*int64)(unsafe.Add(a, _consts[103]))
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
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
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
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3717(m, bH)
	a = m.M
aG:
	if uint32(s) < 8193 {
		goto aH
	}
	cy = Fn3718(m, s, aT)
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
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[88]))))
	cz = Fn3716(m, U)
	a = m.M
	if cz == 0 {
		goto at
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[33]))))
	V = U * 12
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[35])))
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
	cK = *(*int32)(unsafe.Add(a, _consts[95]))
	if cK != 0 {
		goto aI
	}
	Fn3698(m)
	a = m.M
	goto o
aJ:
	d = a0
	goto d
aK:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cR
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	dF = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dF) >> 20)
	cS = *(*int32)(unsafe.Add(a, _consts[98]))
	cT = Fn3668(m, cS, 33562026, l)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = l + 32
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34]))) = C + aZ
	cP = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(cP+int32(uint32(C)>>4)))) = uint8(aY)
	a0 = C
	goto p
aI:
	cL = 0
	dB = *(*int64)(unsafe.Add(a, _consts[99]))
	dC = *(*int64)(unsafe.Add(a, _consts[100]))
	bQ = dB + dC
	az = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	dD = *(*int64)(unsafe.Add(a, _consts[102]))
	if dD < 51 {
		aB = az
		goto aM
	}
	dE = *(*int64)(unsafe.Add(a, _consts[103]))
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
	bV = int64(*(*uint32)(unsafe.Add(a, _consts[96])))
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
	*(*int64)(unsafe.Add(a, _consts[99])) = 0
	Fn3717(m, bQ)
	a = m.M
aX:
	if uint32(t) < 8193 {
		goto aY
	}
	cM = Fn3718(m, t, aY)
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
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[88]))))
	cN = Fn3716(m, X)
	a = m.M
	if cN == 0 {
		goto aK
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[33]))))
	Y = X * 12
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[35])))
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
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, a2+c<<1, c5+h+4, bj)
aZ:
	v = 67
	u = d
	goto a
i:
	am = bk
	goto u
t:
	dc = Fn3696(m, I, c6)
	a = m.M
	bk = dc
	goto i
v:
	dh = Fn3696(m, bm, bl)
	a = m.M
	an = dh
	goto w
}
func Fn3848(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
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
