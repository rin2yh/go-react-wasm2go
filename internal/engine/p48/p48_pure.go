package p48

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p47"
	"unsafe"
)

func Fn32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, c, e, t, u, v, w, x, y, f, z, A int32
	var B, C, D, E, F int32
	var g, G, H, h, I, J, K, L, i, N float64
	var d, O, j, k, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, l, n, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, o int64
	p = m.G0
	b = p - 2400
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(q-(b+272)) < 131073 {
		goto b
	}
	Fn936(m, b+272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	c = s + l1
	g = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	d = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	Fn2647(m, b+240, b+224, 69816, 1395872)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = j
	G = *(*float64)(unsafe.Add(a, uint32(c)+360))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = G
	if k != 1 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = Q
e:
	H = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(v)
	h = base.F64_add(H, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = h
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = T
	I = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = I
	U = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	Fn2647(m, b+2352, b+192, 69816, 1395728)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn1718(m, b+2336, b+176, b+160, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e&255 == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn1564(m, b+2336, b+128, 69816, b+112, 1395800, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	J = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(f) & 255
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = l
	K = *(*float64)(unsafe.Add(a, uint32(c)+360))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = K
	if n != 1 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ah
c:
	L = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(A)
	i = base.F64_add(L, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = i
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ak
	N = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = N
	al = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn2647(m, b+2352, b+80, 69816, 1395728)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	Fn1718(m, b+2336, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f&255 == 0 {
		goto h
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1564(m, b+2336, b+16, 69816, b, 1395800, 1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2400
		return
	}
a:
	return
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	Fn1022(m, b+2368, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
h:
	Fn2536(m, 42, 67584)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2536(m, 42, 67584)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	Fn1022(m, b+2368, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn60(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, F, l, G, H, I, J, K, n, L, N, O, o int32
	var p, q, P, Q, R, r, S, T, U int32
	var s, V, W, t, u, f, g, X, Y, Z, aa, ab, c, v, ac, ad int64
	var ae, af, ag, ah, w, ai, aj, ak, d, al, am, an, ao, h, i, ap int64
	var aq, j, x, ar, as, y int64
	var z, at, e, A, k, B, au float64
	C = m.G0
	b = C - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+384)) < 131073 {
		goto b
	}
	Fn936(m, b+384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn2647(m, b+352, b+224, 87864, 1254464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+352))
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l5))) = z
	if base.I32_wrap_i64(t) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto g
	}
f:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	u = 0
	f = u
	g = u
c:
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn2647(m, b+320, b+208, 87808, 1254536)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if Z != 1 {
		goto d
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_ne(at, float64(30)) != 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	Fn2647(m, b+368, b+192, 87864, 1254608)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f != 6 {
		I = 0
		J = Fn2516(m, I, 6)
		a = m.M
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		n = J + K
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(n))) = l + 580
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	Fn52(m, b+320, b+176, l2, b+160, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 6
	i = g
e:
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn2647(m, b+320, b, 87832, 1254752)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	x = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	*(*int64)(unsafe.Add(a, uint32(l5))) = x
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = j
	au = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_wrap_i64(j) != 7 {
		f = h
		g = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(au) != 0 {
		f = h
		g = i
		goto c
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U == 0 {
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
i:
	m.G0 = b + 2432
	return
a:
	return
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn2647(m, b+320, b+96, 88032, 1254680)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	if w == 1 {
		o = b + 368
		goto j
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn1034(m, b+320, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = b + 320
j:
	e = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	if q&33554432 == 0 {
		h = f
		i = g
		goto e
	}
	if g != 6 {
		P = 0
		Q = Fn2516(m, P, 6)
		a = m.M
		R = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Q + R
		*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(r))) = l + 588
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	Fn60(m, b+320, b+64, l2, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = f
	i = 6
	goto e
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto m
	}
	A = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), A)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto n
	}
	B = k
o:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
m:
	q = p
	goto l
n:
	B = base.F64_add(k, A)
	goto o
h:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto i
}
func Fn113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, z, A, an, ao, ap, B, C, aq, ar, D, s, t, k, E int32
	var as, at, F, au, G, av, H, I, J, aw, ax, ay, az, aA, aB, aC int32
	var aD, l, h, aE, e, K, L, aF, n, o, i, aG, aH, c, N, u int32
	var aI, aJ, aK, O, aL, aM, P, j, aN, aO, d, Q, v, aP, aQ, aR int32
	var R, aS, aT, p, aU, S, aV, T, U, aW, aX, aY, aZ, a0, V, W int32
	var w, X, Y, a1, x, a2 int32
	var q, a3, a4, a5, a6, r, a7, a8, a9, ba, Z, aa, bb, bc, bd, be int64
	var ab, bf, bg, bh, bi, bj, ac, bk, bl, ad, f, ae, af, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, ag, g, ah, ai, bv, bw, bx, by, bz, bA int64
	var bB, aj, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, y, bM, bN, ak, al, bO, bP float64
	_, _, _, _, _, _ = ap, ar, as, az, aB, aD
	am = m.G0
	b = am - 2416
	m.G0 = b
	z = -1
	A = 0
n:
	if z == 1 {
		J = A
		goto g
	}
	if 33030144 <= uint32(b+368) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+368)) < 131073 {
		goto h
	}
	Fn936(m, b+368)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = C
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	if B < aq {
		G = C
		goto i
	}
	ar = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if D <= s {
		E = s
		goto o
	}
	t = s
p:
	if t != 0 {
		goto q
	}
	k = 8
r:
	if k < D {
		t = k
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = k
	E = k
o:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	F = Fn932(m, at, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[5])) = F
	if F != 0 {
		goto s
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto t
j:
	goto u
a:
	a0 = int32(m.ExcTag)
	bF = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a0 == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
g:
	if J != 0 {
		goto x
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	Fn2647(m, b+352, b+72, 68280, 1118816)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	Fn2647(m, b+336, b+56, 68296, 1118888)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	Fn1715(m, l0, b+40, b+24, b+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = aA + -1
	m.G0 = b + 2416
	return
i:
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	H = av + G*164 + -164
	I = b + 236
	if I == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = 0
	goto g
s:
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	G = au
	goto i
q:
	k = t << 1
	goto r
y:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = aC + -1
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	bb = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	aD = 8
	bc = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	bd = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	l = b + 216
	h = b + 200
	aE = m.G0
	e = aE - 32
	m.G0 = e
	ab = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if ab != 1 {
		goto z
	}
	bf = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bG = *(*float64)(unsafe.Add(a, uint32(l)))
	bH = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(bf == 1) & base.F64_eq(bG, bH)
d:
	m.G0 = e + 32
	if n != 0 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	o = base.I32_wrap_i64(ac)
	if o != 33 {
		goto A
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	i = b + 272
	aG = 0
	aH = m.G0
	c = aH - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, uint32(b+184)))
	u = N + base.I32_trunc_sat_f64_u(bK)
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI == aG {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aJ != 0 {
		goto C
	}
B:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ad
b:
	af = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	bm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm
	O = base.I32_wrap_i64(af)
	if O == 33 {
		goto D
	}
	if O != 6 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
k:
	m.G0 = c + 48
	bp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	aL = Fn2628(m, b+168, 7664, 6)
	a = m.M
	y = base.F64_convert_i32_s(aL)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = y
	if base.F64_eq(y, float64(0)) != 0 {
		goto e
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	Fn2647(m, b+352, b+152, 31320, 1118960)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if P != 33 {
		goto G
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	j = b + 256
	aN = 0
	aO = m.G0
	d = aO - 48
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = *(*float64)(unsafe.Add(a, uint32(b+136)))
	v = Q + base.I32_trunc_sat_f64_u(bM)
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if aP == aN {
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aQ != 0 {
		goto I
	}
H:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
c:
	ai = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	bv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bv
	R = base.I32_wrap_i64(ai)
	if R == 33 {
		goto J
	}
	if R != 6 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665131079630323712
l:
	m.G0 = d + 48
	by = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	aS = Fn2628(m, b+120, 7648, 8)
	a = m.M
	al = base.F64_convert_i32_s(aS)
L:
	if base.F64_eq(al, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l1)
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aT + l1
	*(*uint8)(unsafe.Add(a, uint32(p)+2432)) = uint8(ac)
	bO = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(p)+2424)) = bO
	if uint32(o) < 3 {
		goto f
	}
	aU = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if S == aU {
		goto f
	}
	if uint32(l1) < uint32(S) {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	T = int32(uint32(l1) >> 5)
	U = aV + T&134217472 + T&224
	bA = *(*int64)(unsafe.Add(a, uint32(U)))
	bB = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if bA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bB^-1) == 0 {
		goto f
	}
M:
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(l1)>>9)))) = uint8(aX)
f:
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(p)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	bP = *(*float64)(unsafe.Add(a, uint32(p)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	bC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	Fn2534(m, b+104)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto j
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = base.I32_wrap_i64(ab)
	if L&-129 != 67 {
		goto N
	}
	if K&-129 == 67 {
		bg = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bh
		bi = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bi
		bj = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bj
		aF = Fn2629(m, e+16, e)
		a = m.M
		n = aF
		goto d
	}
N:
	if L != K {
		n = 0
		goto d
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l)))
	bJ = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(base.I32_trunc_sat_f64_u(bI) == base.I32_trunc_sat_f64_u(bJ))
	goto d
e:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	Fn2534(m, b+88)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
A:
	y = base.F64_convert_i32_u(base.B2i32(2 < uint32(o&-5)) & base.B2i32(o&-129 != 67))
	goto F
C:
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int64)(unsafe.Add(a, uint32(N+aK)))
	if f == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ae
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ae
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn2517(m, c+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto k
D:
	bn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bo
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bL = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bL))
	goto k
G:
	if P == 6 {
		goto O
	}
	ak = float64(0)
P:
	al = ak
	goto L
I:
	aR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(Q+aR)))
	if g == 0 {
		ah = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn2517(m, d+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(j))) = 4665148671816368128
	goto l
J:
	bw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bx
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 195
	bN = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bN))
	goto l
O:
	ak = float64(1)
	goto P
v:
	V = int32(bF)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 236
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Y == 0 {
		goto m
	}
	if X == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a1 == X {
		goto Q
	}
	x = 0
R:
	if x != 0 {
		goto S
	}
	Fn21(m, w, W)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	z = x
	A = W
	goto n
m:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	x = Y
	goto R
}
func Fn128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, j, k, B, l, n, i, c, C int32
	var D, E, F, d, G, H, e, o, p, q, I, J, K, L, N, O int32
	var P, Q, R int32
	var f, S, T, U, V, W, X, g, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, h, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, r, aD, aE, aF, aG, aH, aI, aJ int64
	var s int64
	var t, aK, aL float64
	u = m.G0
	b = u - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+352)) < 131073 {
		goto b
	}
	Fn936(m, b+352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	Fn2647(m, b+336, b+240, 87960, 1426472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l3))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	Fn1722(m, b+288, b+224, b+208, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l4))) = af
	t = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch z {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = A + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	aK = *(*float64)(unsafe.Add(a, uint32(j)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aK
	k = b + 304
	B = 2
	l = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[12]))))
	i = l * 12
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	if uint32(C) <= uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = c + n
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	E = 7
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(c)>>4)))) = uint8(E)
	d = c
i:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(d)
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	e = H + d
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 65536
	o = d + 16
	p = 2147483647
	if uint32(o) < uint32(p) {
		goto j
	}
	q = p
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn2474(m, b+288, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l4))) = au
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn1564(m, b+288, b+80, 87960, b+64, 1426544, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn2647(m, b+288, b+48, 88064, 1426616)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	if r != 1 {
		goto d
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_ne(aL, float64(0)) != 0 {
		goto d
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	Fn2647(m, b+320, b+32, 87984, 1426688)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if O == 0 {
		goto n
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn1564(m, b+288, b+16, 88808, b, 1426760, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2400
	return
a:
	return
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	goto l
g:
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto e
	}
	goto c
f:
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto c
	}
	goto e
h:
	F = Fn2538(m, n, 7)
	a = m.M
	d = F
	goto i
j:
	q = o
	goto k
n:
	Fn2536(m, 42, 67584)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2536(m, 42, 67584)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, S, o, p, i, e, T, U, V, W, c, X, f int32
	var q, r, Y, s, Z, t, u, aa, d, ab, v, ac, w, x, ad, ae int32
	var af, y, ag, z, A, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, B, ay, C int32
	var g, D, E, az, aA, F, aB, aC, aD, aE, j, aF, aG, aH, aI, aJ int64
	var aK, k, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, G, aV, H, aW int64
	var aX, aY, aZ, a0, a1, I, a2, a3, a4, a5, a6, l int64
	var a7, a8, J, K, a9, L, ba, h, N, bb, O, bc, n float64
	P = m.G0
	b = P - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+240)) < 131073 {
		goto f
	}
	Fn936(m, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[12]))))
	i = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	if uint32(T) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = e + p
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	V = 37
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(e)>>4)))) = uint8(V)
	c = e
m:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X+c))) = l1
	f = c + 32
	q = 0
n:
	r = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	s = Y + f
	*(*uint8)(unsafe.Add(a, uint32(s+-16))) = uint8(r)
	D = 0
	*(*int64)(unsafe.Add(a, uint32(s+-24))) = D
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Z + f
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(t+-8))) = D
	u = q + 2
	if 2 != u {
		f = f + 32
		q = u
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aa+c)+4)) = 2
	d = S + c
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a7
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto b
	}
	ab = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	if v == ab {
		goto b
	}
	if uint32(c) < uint32(v) {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	w = int32(uint32(c) >> 5)
	x = ac + w&134217472 + w&224
	az = *(*int64)(unsafe.Add(a, uint32(x)))
	aA = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if az&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aA^-1) == 0 {
		goto b
	}
o:
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(c)>>9)))) = uint8(ae)
b:
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a8
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto c
	}
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	if y == af {
		goto c
	}
	if uint32(c) < uint32(y) {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	z = int32(uint32(c) >> 5)
	A = ag + z&134217472 + z&224
	aB = *(*int64)(unsafe.Add(a, uint32(A)))
	aC = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aC^-1) == 0 {
		goto c
	}
p:
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(c)>>9)))) = uint8(ai)
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn2647(m, b+224, b+192, 106912, 1328120)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	aF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	if 1 < uint64(j+-1) {
		goto q
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+224))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto g
	}
h:
	ba = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = ba
r:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = h
	if 1 < uint64(k+-1) {
		goto s
	}
	N = float64(0)
	if base.F64_gt(h, N)|base.F64_lt(h, N) == 1 {
		goto i
	}
d:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn2647(m, b+2288, b+80, 68944, 1328336)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = H
	if G != H {
		goto t
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_gt(bb, float64(0)) == 0 {
		goto j
	}
e:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	B = Fn2516(m, aw, 6)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	C = B + ay
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = ax + 830
	l = 6
	n = base.F64_convert_i32_u(B)
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2304
	return
a:
	return
l:
	W = Fn2538(m, p, 37)
	a = m.M
	c = W
	goto m
g:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn2647(m, b+2288, b+160, 68944, 1328192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	L = base.F64_convert_i32_u(base.B2i32(aK == 1) & base.F64_eq(a9, float64(0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = L
	h = L
	goto r
q:
	if j == 0 {
		goto h
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	ak = Fn2522(m, b+176)
	a = m.M
	if ak == 0 {
		goto h
	}
	goto g
i:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn2647(m, b+208, b+128, 106912, 1328264)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	Fn154(m, b+2288, ao, b+112, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
s:
	if k == 0 {
		goto d
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	am = Fn2522(m, b+144)
	a = m.M
	if am == 0 {
		goto d
	}
	goto i
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn2647(m, l0, b+32, 106928, 1328408)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if a2 != I {
		goto u
	}
	O = float64(0)
	bc = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(bc, O) != 0 {
		goto e
	}
	l = 7
	n = O
	goto k
t:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	ar = Fn2641(m, b+64, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto e
	}
	goto j
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	au = Fn2641(m, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		goto e
	}
	l = 7
	n = float64(0)
	goto k
}
func Fn159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, c, e, F, n, G, H, o, g, I, J, K, L int32
	var p, N, O, P, q, Q, R, r, S, T, U, V int32
	var d, s, W, h, X, Y, i, Z, aa, ab, ac, ad, t, ae, j, af int64
	var ag, u, ah, ai, v, w, x, aj, ak, f, al, am, an, ao, y int64
	var ap, k, z, A, aq, l, B, ar, as, at float64
	C = m.G0
	b = C - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+320)) < 131073 {
		goto d
	}
	Fn936(m, b+320)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	n = c + F
	ap = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	Fn2647(m, b+2368, b+176, 106912, 1328552)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = k
	if 1 < uint64(h+-1) {
		goto g
	}
	z = float64(0)
	if base.F64_gt(k, z)|base.F64_lt(k, z) == 1 {
		goto e
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	p = c + L
	aq = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aq
	t = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn2647(m, b+2368, b+96, 107040, 1328696)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = l
	if 1 < uint64(j+-1) {
		goto h
	}
	B = float64(0)
	if base.F64_gt(l, B)|base.F64_lt(l, B) == 1 {
		goto f
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto i
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
j:
	m.G0 = b + 2384
	return
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = c + o
	A = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(o)
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	Fn2647(m, b+240, b+144, 106912, 1328624)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	Fn154(m, b+2368, J, b+128, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	if h == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	H = Fn2522(m, b+160)
	a = m.M
	if H == 0 {
		goto b
	}
	goto e
k:
	Fn2536(m, 42, 67584)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	q = c + P
	ar = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ar
	u = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn2647(m, b+2368, b+64, 107040, 1328768)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	as = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	r = c + R
	v = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	at = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = at
	if v == 0 {
		goto k
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn1564(m, b+2368, b+48, 107040, b+32, 1328840, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn1726(m, b+2368, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
h:
	if j == 0 {
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	O = Fn2522(m, b+80)
	a = m.M
	if O == 0 {
		goto c
	}
	goto f
i:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto j
}
func Fn161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I int32
	var c, J, K, L, N, O, P, Q, R, h, S, T, U, V, e, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, f, ai, aj, ak, al int64
	var am, an, ao, i, j, ap, aq, ar, as, d, at, au, k int64
	var av, aw, l, n, g, o, p, q float64
	r = m.G0
	b = r - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+336)) < 131073 {
		goto e
	}
	Fn936(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn2647(m, b+2384, b+240, 68944, 1321568)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if L != 1 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_ne(av, float64(0)) != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	Fn2647(m, b+2384, b+224, 106928, 1321640)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if P != 1 {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_eq(aw, float64(0)) != 0 {
		goto c
	}
h:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	Fn2647(m, b+320, b+208, 106984, 1321712)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(h+-1) {
		goto i
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) != 1 {
		goto c
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2400
	return
a:
	return
j:
	Fn2536(m, 42, 67584)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn2647(m, b+2384, b+176, 106912, 1321784)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = g
	if 1 < uint64(e+-1) {
		goto k
	}
	o = float64(0)
	if base.F64_gt(g, o)|base.F64_lt(g, o) == 1 {
		goto f
	}
g:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn2647(m, b+2384, b+96, 107040, 1323944)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	if 1 < uint64(f+-1) {
		goto l
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto d
	}
	goto b
i:
	if h == 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	x = Fn2522(m, b+192)
	a = m.M
	if x != 0 {
		goto b
	}
	goto c
f:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn2647(m, b+304, b+144, 106912, 1323872)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn154(m, b+2384, l1, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
k:
	if e == 0 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	z = Fn2522(m, b+160)
	a = m.M
	if z == 0 {
		goto g
	}
	goto f
d:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn2647(m, b+304, b+64, 107040, 1324016)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ao
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto j
	}
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	Fn1564(m, b+288, b+48, 107040, b+32, 1324088, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	at = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	Fn1726(m, b+288, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	if f == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	D = Fn2522(m, b+80)
	a = m.M
	if D == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, b, aA, aB, u, i, aC, aD, c, L, v, aE, aF, aG, N, aH int32
	var w, n, aI, aJ, O, aK, P, Q, x, o, aL, aM, aN, aO, p, aP int32
	var aQ, q, R, S, T, d, aR, U, aS, aT, e, aU, k, y, V, z int32
	var aV, aW, aX, A, B, C, aY, aZ, W, X, a0, a1, a2, Y, a3, Z int32
	var aa, D, r, a4, a5, a6, a7, s, a8, a9, t, ab, ac, ad, ae, f int32
	var ba, af, bb, bc, g, bd, l, E, ag, F, be, bf, bg, G, H, I int32
	var bh, bi, ah, ai, bj int32
	var j, aj, bk, bl, ak, h, al, am, bm, bn, bo, bp, bq, J, an, br int64
	var bs, bt, ao, bu, bv, bw, bx, by, bz, ap, aq, bA, ar, bB, bC, bD int64
	var as, bE, bF, bG, bH, bI, bJ, bK, at, bL, bM, au, av, bN, aw, bO int64
	var bP, bQ, bR, bS int64
	var bT, bU, ax, K, bV, ay, bW, bX, bY, bZ, b0, b1, b2 float64
	az = m.G0
	b = az - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+320)) < 131073 {
		goto c
	}
	Fn936(m, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = base.I32_wrap_i64(aj)
	if u != 33 {
		goto g
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	i = b + 256
	aC = 0
	aD = m.G0
	c = aD - 48
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, uint32(b+192)))
	v = L + base.I32_trunc_sat_f64_u(bT)
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if aE == aC {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aF != 0 {
		goto i
	}
h:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ak
b:
	am = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	bm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm
	N = base.I32_wrap_i64(am)
	if N == 33 {
		goto j
	}
	if N != 6 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
d:
	m.G0 = c + 48
	bp = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	aH = Fn2628(m, b+176, 7664, 6)
	a = m.M
	ax = base.F64_convert_i32_s(aH)
l:
	J = aj & 4294967295
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto e
	}
	if J != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto e
	}
m:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	n = w + l1
	an = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1792)))
	bV = *(*float64)(unsafe.Add(a, uint32(n)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	br = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	Fn1713(m, b+240, b+160, b+144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+240))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if base.I32_wrap_i64(ao) != 0 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		goto o
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l0))) = ay
f:
	m.G0 = b + 2368
	return
a:
	return
g:
	ax = base.F64_convert_i32_u(base.B2i32(2 < uint32(u&-5)) & base.B2i32(u&-129 != 67))
	goto l
i:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(L+aG)))
	if h == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = al
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn2517(m, c+32, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto d
j:
	bn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bo
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bU = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bU))
	goto d
e:
	b0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	Fn236(m, b+304, l1, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Y = b + 288
	a3 = 3
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[12]))))
	D = Z * 12
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	if uint32(a4) <= uint32(r) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13]))) = r + aa
	a5 = *(*int32)(unsafe.Add(a, _consts[15]))
	a6 = 7
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(a6)
	s = r
q:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(s)
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = a9 + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(a3)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(a8)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	ab = s + 16
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto r
	}
	ad = ac
s:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	f = ae + base.I32_trunc_sat_f64_u(b1)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = b0
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = K
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(at)
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = b2
	bM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bM)
	ba = 3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ba)
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[17])))
	if af != 0 {
		goto t
	}
	bb = 0
	bc = m.G0
	g = bc - 32
	m.G0 = g
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[18])))
	E = Fn2607(m, l, l)
	a = m.M
	ag = l << 3
	if ag == bb {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*int32)(unsafe.Add(a, uint32(F+E)+4))
	base.MemoryCopy(m, F+be, F+91392, ag)
u:
	if l < 1 {
		goto v
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	G = 91392
	H = bf
	I = bg
w:
	au = *(*int64)(unsafe.Add(a, uint32(I+G)))
	if au&-8796093022208 != -1618481116086272 {
		ah = I
		goto x
	}
	bh = Fn2616(m, base.I32_wrap_i64(au))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bh)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = av
	bN = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = bN
	Fn2613(m, E, H, g)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bi
x:
	ai = H + 1
	if l != ai {
		G = G + 8
		H = ai
		I = ah
		goto w
	}
v:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(E)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	bO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	Fn1489(m, b+240, b+16, 1059920, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
y:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto f
o:
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	Fn236(m, b+288, l1, b+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = b + 272
	aK = 3
	P = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[12]))))
	x = P * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	if uint32(aL) <= uint32(o) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13]))) = o + Q
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
	aN = 7
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(o)>>4)))) = uint8(aN)
	p = o
A:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(p)
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aQ + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aK)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aP)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	R = p + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto B
	}
	T = S
C:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	bW = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = w + base.I32_trunc_sat_f64_u(bW)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = K
	bX = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bX
	by = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(by)
	bY = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bY
	bz = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bz)
	aR = 3
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aR)
	U = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	if U != 0 {
		goto D
	}
	aS = 0
	aT = m.G0
	e = aT - 32
	m.G0 = e
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[20])))
	y = Fn2607(m, k, k)
	a = m.M
	V = k << 3
	if V == aS {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, uint32(z+y)+4))
	base.MemoryCopy(m, z+aV, z+91352, V)
E:
	if k < 1 {
		goto F
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	A = 91352
	B = aW
	C = aX
G:
	ap = *(*int64)(unsafe.Add(a, uint32(C+A)))
	if ap&-8796093022208 != -1618481116086272 {
		W = C
		goto H
	}
	aY = Fn2616(m, base.I32_wrap_i64(ap))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(aY)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aq
	bA = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bA
	Fn2613(m, y, B, e)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aZ
H:
	X = B + 1
	if k != X {
		A = A + 8
		B = X
		C = W
		goto G
	}
F:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(y)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	bB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	Fn1489(m, b+240, b+112, 1059848, b+96)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
I:
	as = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1792)))
	bZ = *(*float64)(unsafe.Add(a, uint32(n)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	bE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	Fn1720(m, b+240, b+80, b+64, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto f
z:
	aO = Fn2538(m, Q, 7)
	a = m.M
	p = aO
	goto A
B:
	T = R
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(U)
	goto I
p:
	a7 = Fn2538(m, aa, 7)
	a = m.M
	s = a7
	goto q
r:
	ad = ab
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(af)
	goto y
}
func Fn290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, x, y, o, h, ag, ah, ai, aj, d, ak int32
	var i, z, A, al, B, am, C, D, an, j, g, ao, E, ap, F, G int32
	var aq, ar, f, as, at, c, H, p, au, av, aw, I, ax, ay, az, aA int32
	var J, aB, K, L, aC, aD, aE, aF, N, aG, O, aH, q, r, s, aI int32
	var aJ, aK, aL, aM, P, aN, Q, aO, t, u, v, aP int32
	var R, S, T, aQ, aR, aS, aT, U, e, V, W, aU, aV, aW, aX, aY int64
	var k, aZ, a0, a1, a2, l, a3, a4, a5, a6, X, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, Y, n, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by int64
	var w, bz, bA, Z, aa, bB, bC, bD float64
	ab = m.G0
	b = ab - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+336)) < 131073 {
		goto e
	}
	Fn936(m, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[12]))))
	o = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if uint32(ag) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = h + y
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = 37
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(h)>>4)))) = uint8(ai)
	d = h
n:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak+d))) = ae
	i = d + 32
	z = 0
o:
	A = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	B = al + i
	*(*uint8)(unsafe.Add(a, uint32(B+-16))) = uint8(A)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(B+-24))) = S
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	C = am + i
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(C+-8))) = S
	D = z + 2
	if 2 != D {
		i = i + 32
		z = D
		goto o
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an+d)+4)) = 2
	j = af + d
	w = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = w
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(T)
	g = base.I32_wrap_i64(T)
	if uint32(g) < 3 {
		goto f
	}
	ao = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	if E == ao {
		goto g
	}
	if uint32(d) < uint32(E) {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	F = int32(uint32(d) >> 5)
	G = ap + F&134217472 + F&224
	aQ = *(*int64)(unsafe.Add(a, uint32(G)))
	aR = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if aQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(aR^-1) == 0 {
		goto g
	}
p:
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(d)>>9)))) = uint8(ar)
g:
	if g != 33 {
		goto f
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	f = b + 304
	as = 0
	at = m.G0
	c = at - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(b+224)))
	p = H + base.I32_trunc_sat_f64_u(bz)
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if au == as {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if av != 0 {
		goto r
	}
q:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
c:
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	aU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aU
	I = base.I32_wrap_i64(W)
	if I == 33 {
		goto s
	}
	if I != 6 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
h:
	m.G0 = c + 48
	aX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	ax = Fn2628(m, b+208, 7648, 8)
	a = m.M
	aa = base.F64_convert_i32_s(ax)
u:
	if base.F64_eq(aa, float64(0)) != 0 {
		goto v
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	Fn1726(m, b+288, b+96, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a2
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn1715(m, b+288, b+64, b+48, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+288))
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = bB
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto d
	}
	aA = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	if J == aA {
		goto d
	}
	if uint32(d) < uint32(J) {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	K = int32(uint32(d) >> 5)
	L = aB + K&134217472 + K&224
	a7 = *(*int64)(unsafe.Add(a, uint32(L)))
	a8 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if a7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(a8^-1) == 0 {
		goto d
	}
w:
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>9)))) = uint8(aD)
d:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	N = Fn2516(m, aE, 6)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	O = N + aG
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 445
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(N)
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == 0 {
		goto x
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto i
	}
	if r&2147483519 == 67 {
		goto i
	}
	bC = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bC) != 0) != 0 {
		s = q
		goto y
	}
i:
	s = b
y:
	bd = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
b:
	m.G0 = b + 2384
	return
a:
	return
m:
	aj = Fn2538(m, y, 37)
	a = m.M
	d = aj
	goto n
f:
	if g == 6 {
		goto z
	}
	Z = float64(0)
A:
	aa = Z
	goto u
r:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(H+aw)))
	if e == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		Fn2517(m, c+32, e)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto h
s:
	aV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aW
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	bA = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bA))
	goto h
z:
	Z = float64(1)
	goto A
B:
	Fn2536(m, 42, 67584)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	switch g {
	case 0:
		goto C
	default:
	case 7:
		goto D
	}
j:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Fn1726(m, b+288, b+192, b+176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bm
	if g == 0 {
		goto B
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	Fn1564(m, b+288, b+160, 69816, b+144, 1135664, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	P = Fn2516(m, aL, 6)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = P + aN
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM + 446
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(P)
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aO == 0 {
		goto E
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	t = b + 128
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto k
	}
	if u&2147483519 == 67 {
		goto k
	}
	bD = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bD) != 0) != 0 {
		v = t
		goto F
	}
k:
	v = b + 112
F:
	bv = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto b
x:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto b
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto G
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
D:
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto j
	}
	goto l
C:
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto l
	}
	goto j
G:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto b
E:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto b
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var u, a, v, w, x, d, y, z, A, B, C, D, E, F, G, H int32
	var I, f, g, h int32
	var c, i, J, j, k, K, L, N, O, P, e, Q, R, S, l, n int64
	var o, p, T, U, V, W, q, X, Y, Z, r, s, t, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq float64
	u = m.G0
	a = u - 2512
	m.G0 = a
	if 33030144 <= uint32(a+464) {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(v-(a+464)) < 131073 {
		goto b
	}
	Fn936(m, a+464)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	d = x + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[21]))))
	an = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = i
	J = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = J
	Fn2647(m, a+432, a+288, 103040, 1282832)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	K = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = O
	Fn1715(m, a+416, a+272, a+256, a+240)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)+424))
	if A != 32 {
		goto d
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	S = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = R
	Fn1454(m, a+400, a+160, a+144, a+128)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	E = *(*int32)(unsafe.Add(b, uint32(a)+408))
	if E != 32 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(l1)
	q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[23]))))
	ao = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	X = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	Z = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Z
	Fn1319(m, a+384, a+48, a+32)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if I == 0 {
		goto h
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ai
	f = a + 16
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if g < 6 {
		goto c
	}
	if g&2147483519 == 67 {
		goto c
	}
	aq = *(*float64)(unsafe.Add(b, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aq) != 0) != 0 {
		h = f
		goto i
	}
c:
	h = a
i:
	aj = *(*int64)(unsafe.Add(b, uint32(h)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(h)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ak
j:
	m.G0 = a + 2512
	return
a:
	return
d:
	l = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn2647(m, a+368, a+224, 31320, 1477088)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	T = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = W
	Fn1715(m, a+400, a+208, a+192, a+176)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	r = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	Fn2647(m, a+352, a+112, 91120, 1477160)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = ap
	t = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = t
	aa = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	ae = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ae
	Fn1715(m, a+384, a+96, a+80, a+64)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
h:
	al = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(l0))) = am
	goto j
}
func Fn402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N int32
	var c, O, P, Q, R, S, T, U, d, e, f, g, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var h, i, ap, aq, j, k, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC float64
	l = m.G0
	b = l - 4464
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(n-(b+304)) < 131073 {
		goto b
	}
	Fn936(m, b+304)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p != 7 {
		goto f
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto c
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Fn2647(m, b+2368, b+272, 87808, 1124936)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if Q != 1 {
		goto c
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_eq(aC, float64(6)) != 0 {
		goto g
	}
c:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn2647(m, b+288, b+128, 88024, 1125080)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(s+l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = U
	if 33030144 <= uint32(b+2368) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+2368)) < 131073 {
		goto d
	}
	Fn936(m, b+2368)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = d
	e = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn808(m, b+2352, t, b+112, b+96, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if x == 0 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn1564(m, b+4416, b+48, 88064, b+32, 1125008, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ae
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z == 0 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1564(m, b+2368, b+16, 4488, b, 1125152, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 4464
	return
a:
	return
j:
	Fn2536(m, 42, 67584)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2536(m, 42, 67584)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2536(m, 42, 67584)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2536(m, 42, 67584)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ak
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(B+l1)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn108(m, b+4416, C, b+256, b+240)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if E == 0 {
		goto k
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = i
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	Fn1564(m, b+2368, b+224, 30944, b+208, 1118096, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	Fn1564(m, b+2368, b+192, 87832, b+176, 1118168, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = au
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == 0 {
		goto j
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	Fn1564(m, b+2368, b+160, 4488, b+144, 1125224, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, d, e, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var f, g, ap, aq, h, i, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC float64
	j = m.G0
	b = j - 4448
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+304)) < 131073 {
		goto b
	}
	Fn936(m, b+304)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n != 7 {
		goto f
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto c
	}
f:
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	Fn2647(m, b+2352, b+272, 87808, 1125512)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if O != 1 {
		goto c
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.F64_eq(aC, float64(7)) != 0 {
		goto g
	}
c:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn2647(m, b+288, b+128, 88024, 1125584)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q+l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = S
	if 33030144 <= uint32(b+2352) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+2352)) < 131073 {
		goto d
	}
	Fn936(m, b+2352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	e = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l6)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn808(m, b+4400, r, b+112, b+96, b+80, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if v == 0 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn1564(m, b+4416, b+48, 88064, b+32, 1119464, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ae
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x == 0 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1564(m, b+2352, b+16, 4488, b, 1125656, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 4448
	return
a:
	return
j:
	Fn2536(m, 42, 67584)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2536(m, 42, 67584)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2536(m, 42, 67584)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2536(m, 42, 67584)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ak
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z+l1)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn108(m, b+4400, A, b+256, b+240)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if C == 0 {
		goto k
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = g
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	Fn1564(m, b+2352, b+224, 30944, b+208, 1118096, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	Fn1564(m, b+2352, b+192, 87832, b+176, 1118168, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = au
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F == 0 {
		goto j
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	Fn1564(m, b+2352, b+160, 4488, b+144, 1125728, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C int32
	var c, D, E, F, G, H, I, J, K, L, N, d, e, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, f int64
	var ag, ah, ai, aj, ak, al, g int64
	var am, an, ao, h, i float64
	j = m.G0
	a = j - 4448
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(k-(a+304)) < 131073 {
		goto d
	}
	Fn936(m, a+304)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	Fn2647(m, a+2400, a+256, 87808, 1187216)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if F != 1 {
		goto g
	}
	am = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.F64_eq(am, float64(13)) != 0 {
		goto h
	}
g:
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = H
	Fn2647(m, a+2400, a+240, 87808, 1187288)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	if I != 1 {
		goto b
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+2400))
	if base.F64_ne(an, float64(31)) != 0 {
		goto b
	}
h:
	Fn746(m, a+288, l1)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = K
	Fn731(m, a+2400, a+224)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = N
	if 33030144 <= uint32(a+2400) {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(r-(a+2400)) < 131073 {
		goto e
	}
	Fn936(m, a+2400)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d
	O = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = R
	Fn381(m, a+2352, l1, a+208, a+192, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	Fn733(m, a+272, l1, a+144)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+280))
	if v != 7 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(b, uint32(a)+272))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto j
	}
i:
	U = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	Y = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	Fn749(m, a+2400, l1, a+128, a+112, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
j:
	if 33030144 <= uint32(a+2400) {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(x-(a+2400)) < 131073 {
		goto f
	}
	Fn936(m, a+2400)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ad
	Fn657(m, a+2384, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = af
	Fn2647(m, a+2384, a+48, 87848, 1179656)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if 1 < uint64(f+-1) {
		goto k
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
b:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 4448
	return
a:
	return
c:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = al
	Fn657(m, a+2368, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	if f == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ah
	B = Fn2522(m, a+32)
	b = m.M
	if B == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, s, J, t, u, i, e, K, L, N, O, f, P int32
	var Q, g, v, w, x, y, h, R, S, z, T, U, c, V, d, j int32
	var A, k, W, X, Y, l, n, o, Z, aa, B, C, ab, ac, p, q int32
	var r int32
	var ad, ae float64
	var D, E, af, F, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	G = m.G0
	b = G - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+112)) < 131073 {
		goto a
	}
	Fn936(m, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	s = b + 96
	J = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[12]))))
	i = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	if uint32(K) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = e + u
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(N)
	f = e
e:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(f)
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Q + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	v = f + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto f
	}
	x = w
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+96))
	h = y + base.I32_trunc_sat_f64_u(ad)
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(S)
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	if z != 0 {
		goto h
	}
	T = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	j = Fn2607(m, d, d)
	a = m.M
	A = d << 3
	if A == T {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(k+j)+4))
	base.MemoryCopy(m, k+W, k+69848, A)
i:
	if d < 1 {
		goto j
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 69848
	n = X
	o = Y
k:
	D = *(*int64)(unsafe.Add(a, uint32(o+l)))
	if D&-8796093022208 != -1618481116086272 {
		B = o
		goto l
	}
	Z = Fn2616(m, base.I32_wrap_i64(D))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(Z)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	Fn2613(m, j, n, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aa
l:
	C = n + 1
	if d != C {
		l = l + 8
		n = C
		o = B
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(j)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn1489(m, b+64, b+48, 1053728, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto c
	}
	if q&2147483519 == 67 {
		goto c
	}
	ae = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0) != 0 {
		r = p
		goto o
	}
c:
	r = b
o:
	an = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
p:
	m.G0 = b + 2160
	return
b:
	return
d:
	O = Fn2538(m, u, 7)
	a = m.M
	f = O
	goto e
f:
	x = v
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(z)
	goto m
n:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto p
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var p, a, q, r, s, d, t, u, v, w, x, y, z, A, B int32
	var c, j, C, D, E, e, F, G, H, I, k, J, l, n, K, L int64
	var N, O, P, Q, R, S, f, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, g, ae, af, ag, ah, ai, aj, ak, o int64
	var al, h, am, an, i float64
	p = m.G0
	a = p - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(q-(a+480)) < 131073 {
		goto b
	}
	Fn936(m, a+480)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	d = s + l1
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+304)))
	al = *(*float64)(unsafe.Add(b, uint32(d)+296))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	C = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	Fn1716(m, a+320, a+272, a+256)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if e == 0 {
		goto d
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if e != 7 {
		g = e
		i = h
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		g = e
		i = h
		goto c
	}
d:
	F = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = G
	am = *(*float64)(unsafe.Add(b, uint32(d)+312))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = am
	H = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = I
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d)+320)))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	J = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = J
	Fn2647(m, a+400, a+240, 105640, 1319480)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	n = 4680376907861065728
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn1543(m, a+384, a+224, -1925467671)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	Fn2647(m, a+368, a+208, 106888, 1319552)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = S
	Fn1715(m, a+352, a+192, a+176, a+160)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	T = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	Fn1715(m, a+336, a+144, a+128, a+112)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	ab = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Z
	Fn1718(m, a+320, a+96, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+328))
	an = *(*float64)(unsafe.Add(b, uint32(a)+320))
	g = ad
	i = an
c:
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	ae = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ae
	Fn2647(m, a+432, a+48, 69872, 1319624)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ak
	Fn1715(m, a+320, a+32, a+16, a)
	b = m.M
	B = m.ExcPending
	if B == 0 {
		o = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(b, uint32(l0))) = o
		m.G0 = a + 2528
		return
	}
a:
	return
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, j, h, T, U, c, u, o, V, W, X, v, Y int32
	var i, Z, aa, d, w, p, ab, ac, ad, x, ae, q, y, k, l, af int32
	var n, r, ag, z, A, B, ah, C, ai, aj, ak, al, am int32
	var D, s, an, ao, E, f, F, G, ap, aq, ar, as, at, au, av, H int64
	var g, I, J, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, t, aG, K int64
	var L, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, N, e, O int64
	var P, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1 float64
	Q = m.G0
	b = Q - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+448)) < 131073 {
		goto e
	}
	Fn936(m, b+448)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j = base.I32_wrap_i64(s)
	if j != 33 {
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	h = b + 400
	T = 0
	U = m.G0
	c = U - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(b+256)))
	o = u + base.I32_trunc_sat_f64_u(aV)
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V == T {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if W != 0 {
		goto l
	}
k:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
b:
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	v = base.I32_wrap_i64(G)
	if v == 33 {
		goto m
	}
	if v != 6 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
f:
	m.G0 = c + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Y = Fn2628(m, b+240, 7664, 6)
	a = m.M
	if Y != 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	i = b + 384
	Z = 0
	aa = m.G0
	d = aa - 48
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b+224)))
	p = w + base.I32_trunc_sat_f64_u(aX)
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if ab == Z {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ac != 0 {
		goto p
	}
o:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
d:
	J = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = J
	aw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aw
	x = base.I32_wrap_i64(J)
	if x == 33 {
		goto q
	}
	if x != 6 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665131079630323712
g:
	m.G0 = d + 48
	az = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	ae = Fn2628(m, b+208, 7648, 8)
	a = m.M
	q = base.B2i32(ae == 0)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(q)
	if s == 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	if s != 7 {
		goto h
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		goto h
	}
c:
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto t
	}
	l = y
u:
	if l == 0 {
		n = y
		goto v
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k+l)+6)))
	n = af
v:
	if n == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(k+n<<2&28)+uint32(_consts[35])))
	if int32(uint32(r)>>16) != n {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k+l)+12))
	z = k + ag
	A = r & 65535
	B = A << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	t = aC
	C = z + B + r&65528 + 8
w:
	a1 = *(*float64)(unsafe.Add(a, uint32(C)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	Fn2647(m, b+416, b+96, 67496, 1075184)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = 4679387897151881216
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn2475(m, b+288, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak == 0 {
		goto x
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
y:
	m.G0 = b + 2496
	return
a:
	return
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	O = 4679388996663508992
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn1017(m, b+368, b+192, b+176, b+160, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	Fn2534(m, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if uint32(j&-5) < 3 {
		goto z
	}
	if j&-129 != 67 {
		goto c
	}
z:
	q = base.B2i32(j != 6)
	goto s
l:
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(u+X)))
	if f == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Fn2517(m, c+32, f)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto f
m:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	aW = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
	goto f
p:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(w+ad)))
	if g == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = I
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = I
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn2517(m, d+32, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
r:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665148671816368128
	goto g
q:
	ax = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	Fn1316(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	aY = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aY))
	goto g
t:
	l = base.I32_trunc_sat_f64_u(a0)
	goto u
i:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	Fn1558(m, b+288, b+112, 67648, 1075112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	t = aF
	C = b + 288
	goto w
x:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto y
}
func Fn474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, ac, b, A, p, q, r, B, ad, ae, af, ag, k, l, n, h int32
	var ah, ai, C, aj, D, E, ak, al, am, F, G, an, ao, H, s, t int32
	var i, I, ap, aq, J, ar, K, as, L, N, c, d, e, O, at, au int32
	var av, aw, P, ax, Q, ay, R, S, az, aA, aB, aC, aD, u, v, w int32
	var aE, T, U, x, V, W, aF, y, aG, aH, aI, aJ int32
	var z, f, g, aK, aL float64
	var X, aM, aN, o, aO, aP, aQ, aR, Y, Z, aS, aT, aU, aV, aa, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, ab, a5, a6 int64
	_, _, _ = ao, ap, av
	j = 0
	ac = m.G0
	b = ac - 2240
	m.G0 = b
	A = -1
	p = j
	z = float64(0)
	q = j
	r = j
	B = j
l:
	if A == 1 {
		c = p
		g = z
		d = q
		e = r
		O = B
		goto e
	}
	if 33030144 <= uint32(b+160) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+160)) < 131073 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = r
	Fn936(m, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
f:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ag + l1
	l = k + 288
	n = k + 280
	f = *(*float64)(unsafe.Add(a, uint32(k)+280))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(k)+288)))
	if h != 1 {
		goto m
	}
	if base.F64_eq(f, float64(3)) != 0 {
		goto g
	}
	if base.F64_eq(f, float64(1)) != 0 {
		goto g
	}
	if base.F64_ne(f, float64(2)) != 0 {
		goto c
	}
g:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(n))) = 4613937818241073152
c:
	am = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = F + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = G
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	if F < an {
		K = G
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = n
	ao = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if H <= s {
		I = s
		goto n
	}
	t = s
o:
	if t != 0 {
		goto p
	}
	i = 8
q:
	if i < H {
		t = i
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = i
	I = i
n:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	J = Fn932(m, aq, I*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[5])) = J
	if J != 0 {
		goto r
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 2240
	return
s:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto a
t:
	if aa == 0 {
		goto u
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto a
b:
	aE = int32(m.ExcTag)
	a2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aE == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
e:
	if O != 0 {
		goto x
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = e
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn1726(m, b+120, b+64, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 2
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	P = au
y:
	*(*float64)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, _consts[3])) = P + -1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	if uint32(c&255) < 3 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = e
	ax = 0
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if Q == ax {
		goto d
	}
	if uint32(l1) < uint32(Q) {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	R = int32(uint32(l1) >> 5)
	S = ay + R&134217472 + R&224
	aS = *(*int64)(unsafe.Add(a, uint32(S)))
	aT = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if aS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aT^-1) == 0 {
		goto d
	}
z:
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(l1)>>9)))) = uint8(aA)
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aB != 1 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = e
	aU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn2534(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if uint32(h) < 3 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = n
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	if C == ai {
		goto i
	}
	if uint32(l1) < uint32(C) {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	D = int32(uint32(l1) >> 5)
	E = aj + D&134217472 + D&224
	aM = *(*int64)(unsafe.Add(a, uint32(E)))
	aN = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aN^-1) == 0 {
		goto i
	}
B:
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(l1)>>9)))) = uint8(al)
i:
	goto c
h:
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	L = as + K*164 + -164
	N = b + 84
	if N == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	c = h
	g = f
	d = l
	e = n
	O = 0
	goto e
r:
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	K = ar
	goto h
p:
	i = t << 1
	goto q
C:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	P = aw
	goto y
A:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aD != 2 {
		goto t
	}
	if aa == 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2231)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2236)) = e
	aW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	u = b + 32
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto j
	}
	if v&2147483519 == 67 {
		goto j
	}
	aK = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aK) != 0) != 0 {
		w = u
		goto D
	}
j:
	w = b + 16
D:
	a0 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto a
v:
	T = int32(a2)
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	x = *(*int32)(unsafe.Add(a, uint32(T)))
	V = b + 84
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if W == 0 {
		goto k
	}
	if V == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if aF == V {
		goto E
	}
	y = 0
F:
	if y != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(b)+2236))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+2232))
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2231)))
		aL = *(*float64)(unsafe.Add(a, uint32(b)+2216))
		A = y
		p = aI
		z = aL
		q = aH
		r = aG
		B = U
		goto l
	}
	Fn21(m, x, U)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	y = W
	goto F
u:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto a
}
func Fn488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, l, n, f, o, D, E, F, G, H, I, p int32
	var d, J, K, L, q, N, O, P int32
	var g, Q, R, r, S, T, s, t, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, u, e, ak, i, v, al, am, j int64
	var an, ao, ap, aq, h, ar, as int64
	var w, c, x, at, y, au, k float64
	z = m.G0
	b = z - 2352
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+272)) < 131073 {
		goto d
	}
	Fn936(m, b+272)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	Fn2647(m, b+2336, b+192, 94760, 1268072)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l1))) = w
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = base.I32_trunc_sat_f64_u(w)
	f = l + n
	o = base.I32_wrap_i64(r)
	c = float64(0)
j:
	if o == 72 {
		goto k
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	Fn1723(m, b+2336, b+176)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = x
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = t
	if s != t {
		goto l
	}
	if base.F64_lt(c, x) != 0 {
		goto e
	}
f:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2352
	return
a:
	return
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	ar = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn1726(m, b+2336, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto j
m:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	d = base.I32_trunc_sat_f64_u(c)
n:
	if 2147483646 < uint32(d) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(J) <= uint32(d) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(K) <= uint32(d) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+L+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	j = 1
	k = base.F64_reinterpret_i64(e)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(c, base.F64_convert_i32_u(I)) != 0 {
		goto m
	}
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
	if o&-129 != 67 {
		goto p
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn1119(m, b+2336, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	goto b
l:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	E = Fn2641(m, b+160, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != -1 {
		goto f
	}
	goto e
p:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn1716(m, b+2336, b+128, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto q
	}
	p = 0
r:
	d = p
	goto n
q:
	p = -1
	goto r
h:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn1716(m, b+240, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(n)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn1616(m, b+2336, b+32, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	au = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	j = am
	k = au
	goto i
o:
	if e&4398046511104 == 0 {
		goto s
	}
	q = b + 2336
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	at = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	i = ak
	y = at
t:
	if base.I32_wrap_i64(i) != 0 {
		j = i
		k = y
		goto i
	}
	goto c
s:
	i = int64(uint64(e)>>43) & 255
	y = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto t
}
func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, e, w, x, y, d, z, f, A, g, h, B, C int32
	var D, E, F, G, H, I, J int32
	var c, i, j, K, L, N, O, k, l, P, Q, n, R, S, o, T int64
	var U, p, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var q int64
	var az, aA, aB, r, s float64
	t = m.G0
	b = t - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+416)) < 131073 {
		goto d
	}
	Fn936(m, b+416)
	a = m.M
	v = m.ExcPending
	if v != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e < 6 {
		goto b
	}
	az = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(az) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	j = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	Fn1160(m, b+400, b+288, b+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	Fn1201(m, b+336, b+256, b+240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+336))
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	d = y + l1
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aA
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto c
	}
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if f == z {
		goto c
	}
	if uint32(l1) < uint32(f) {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	g = int32(uint32(l1) >> 5)
	h = A + g&134217472 + g&224
	R = *(*int64)(unsafe.Add(a, uint32(h)))
	S = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if R&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(S^-1) == 0 {
		goto c
	}
i:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(l1)>>9)))) = uint8(C)
c:
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	aB = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aB
	if o != 6 {
		goto j
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	Fn1540(m, b+304, b+144)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(p+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
f:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1715(m, b+336, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
m:
	m.G0 = b + 2464
	return
a:
	return
b:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = O
	goto h
j:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	Fn2647(m, b+368, b+224, 67064, 1471832)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn1722(m, b+336, b+208, b+192, b+176, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
e:
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn2647(m, b+384, b+112, 67064, 1201616)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn1722(m, b+336, b+96, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
k:
	if p == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	D = Fn2522(m, b+128)
	a = m.M
	if D == 0 {
		goto f
	}
	goto e
l:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto m
}
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, s, c, d, I, e, h, J, t, u, v, K, L int32
	var N, O, P, w, Q, R, S, T, i, U, j, k, l int32
	var f, V, W, X, Y, n, o, p, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, x, ak, al, am, q, an, ao, ap, aq, ar, as, at, y int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, z, A, aG, r, B, C, D, E, g, aH float64
	F = m.G0
	b = F - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+336)) < 131073 {
		goto c
	}
	Fn936(m, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V == 7 {
		goto j
	}
	d = s
k:
	if d == 0 {
		e = s
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
l:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[36])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	t = c + J
	u = h & 65535
	v = u << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	aF = *(*float64)(unsafe.Add(a, uint32(t+v+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aF
m:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Fn2647(m, b+256, b+208, 82696, 1105856)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	if 1 < uint64(p+-1) {
		goto n
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+304))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto e
	}
f:
	w = c + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1200)))
	aG = *(*float64)(unsafe.Add(a, uint32(w)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn1716(m, b+256, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = q
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l4))) = an
	if 1 < uint64(q+-1) {
		goto o
	}
	r = float64(0)
	B = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(B, r)|base.F64_lt(B, r) == 1 {
		goto g
	}
	g = r
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = g
p:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto h
	}
	if k&2147483519 == 67 {
		goto h
	}
	aH = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0) != 0 {
		l = j
		goto r
	}
h:
	l = b
r:
	aA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
s:
	m.G0 = b + 2384
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(aE)
	goto k
d:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Fn1558(m, b+256, b+224, 82360, 1105784)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	Fn2647(m, b+272, b+176, 82696, 1105928)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	Fn1715(m, b+288, b+160, b+144, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
n:
	if p == 0 {
		goto f
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	N = Fn2522(m, b+192)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
g:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn1716(m, b+240, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(y+-1) {
		goto t
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+240))
	E = float64(0)
	i = base.F64_gt(D, E) | base.F64_lt(D, E)
i:
	g = base.F64_convert_i32_s(i)
	goto b
o:
	C = float64(0)
	if q == 0 {
		g = C
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	R = Fn2522(m, b+80)
	a = m.M
	if R == 0 {
		g = C
		goto b
	}
	goto g
t:
	if base.B2i32(y == 0) != 0 {
		i = 0
		goto i
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	T = Fn2522(m, b+32)
	a = m.M
	i = T
	goto i
q:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto s
}
func Fn694(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32) {
	a := m.M
	var ac, b, ad, ae, af, k, v, ag, ah, w, x, y, z, A, ai, B int32
	var C, D, aj, E, F, l, g, ak, al, am, an, h, ao, ap, i, G int32
	var H, I, j, aq, ar, J, as, at, c, au, f, n, K, o, av, aw int32
	var ax, p, q, r, ay, az, L, N, aA, aB, aC, aD, aE, aF int32
	var d, O, P, aG, aH, Q, aI, aJ, aK, R, aL, aM, aN, aO, aP, aQ int64
	var S, T, aR, U, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, V int64
	var bb, e, W, s, X, Y, t, Z, aa, u, ab, bc, bd float64
	ac = m.G0
	b = ac - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+368)) < 131073 {
		goto b
	}
	Fn936(m, b+368)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	Fn682(m, b+352, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	v = k + l1
	O = int64(*(*uint8)(unsafe.Add(a, uint32(v)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	bb = *(*float64)(unsafe.Add(a, uint32(v)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bb
	if O == 0 {
		goto d
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	Q = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Fn1172(m, b+304, b+192, b+176, -1554927784)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if aI == 1 {
		w = b + 304
		goto e
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn1034(m, b+224, b+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = b + 224
e:
	e = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
g:
	if base.F64_lt(base.F64_abs(l2), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l2))
i:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(A | y)
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	aN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	Fn1564(m, b+320, b+144, 32888, b+128, 1135016, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+360)))
	if base.F64_lt(base.F64_abs(l3), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l3))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(C | 1)
	D = b + 224
	aj = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[12]))))
	l = E * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if uint32(ak) <= uint32(g) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13]))) = g + F
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	am = 7
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(g)>>4)))) = uint8(am)
	h = g
m:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(h)
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ap + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aj)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ao)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	G = h + 16
	H = 2147483647
	if uint32(G) < uint32(H) {
		goto n
	}
	I = H
o:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	aP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	bc = *(*float64)(unsafe.Add(a, uint32(b)+320))
	j = k + base.I32_trunc_sat_f64_u(bc)
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ar)
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	if J != 0 {
		goto p
	}
	as = 0
	at = m.G0
	c = at - 32
	m.G0 = c
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[38])))
	n = Fn2607(m, f, f)
	a = m.M
	K = f << 3
	if K == as {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(o+n)+4))
	base.MemoryCopy(m, o+av, o+89144, K)
q:
	if f < 1 {
		goto r
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	p = 89144
	q = aw
	r = ax
s:
	S = *(*int64)(unsafe.Add(a, uint32(r+p)))
	if S&-8796093022208 != -1618481116086272 {
		L = r
		goto t
	}
	ay = Fn2616(m, base.I32_wrap_i64(S))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ay)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	aR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aR
	Fn2613(m, n, q, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	L = az
t:
	N = q + 1
	if f != N {
		p = p + 8
		q = N
		r = L
		goto s
	}
r:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(n)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn1489(m, b+224, b+112, 1059056, b+96)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
u:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aB = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aB != 0 {
		goto c
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 0
v:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	Fn686(m, b+272, l1, b+80, b+64, b+48, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aO == 0 {
		goto w
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn1564(m, b+224, b+16, 87960, b, 1135592, 1)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
		m.G0 = b + 2416
		return
	}
a:
	return
w:
	Fn2536(m, 42, 67584)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2536(m, 42, 67584)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		x = 0
		goto x
	}
	W = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), W)), e)
	if base.F64_lt(s, float64(0)) != 0 {
		goto y
	}
	X = s
z:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
x:
	y = x
	goto g
y:
	X = base.F64_add(s, W)
	goto z
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(l2)&9223372036854775807 {
		z = 0
		goto A
	}
	Y = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(l2, base.F64_mul(base.F64_trunc(base.F64_mul(l2, float64(2.3283064365386963e-10))), Y)), l2)
	if base.F64_lt(t, float64(0)) != 0 {
		goto B
	}
	Z = t
C:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
A:
	A = z
	goto i
B:
	Z = base.F64_add(t, Y)
	goto C
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(l3)&9223372036854775807 {
		B = 0
		goto D
	}
	aa = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(l3, base.F64_mul(base.F64_trunc(base.F64_mul(l3, float64(2.3283064365386963e-10))), aa)), l3)
	if base.F64_lt(u, float64(0)) != 0 {
		goto E
	}
	ab = u
F:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
D:
	C = B
	goto k
E:
	ab = base.F64_add(u, aa)
	goto F
l:
	an = Fn2538(m, F, 7)
	a = m.M
	h = an
	goto m
n:
	I = G
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(J)
	goto u
c:
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	goto v
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, j, k int32
	var l, ao, t, u, n, f, ap, aq, ar, as, e, v, at, g, w, au int32
	var x, av, o, y, z, aw, ax, A, B, ay, C, az, p, D, E, aA int32
	var F, aB, aC, aD, q, r, s, aE int32
	var G, aF, aG, aH, aI, aJ, aK, aL, aM, H, I, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, J, aV, aW, K, L, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, N, O, P, Q, R, h, S, bd int64
	var be, T, U, V, W, X, i, Y, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq int64
	var br, bs, bt, Z, aa, bu, c, d, bv float64
	ab = m.G0
	b = ab - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+384)) < 131073 {
		goto f
	}
	Fn936(m, b+384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	Fn326(m, b+368, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if af != 0 {
		goto g
	}
	br = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(br) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 0
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn2647(m, b+352, b+240, 87960, 1272968)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	ah = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ah != 7 {
		goto q
	}
	bs = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bs) == 0 {
		goto b
	}
q:
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn1716(m, b+320, b+224, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aj != 7 {
		goto h
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(bt) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 0
r:
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(J+-1) {
		goto s
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto i
	}
b:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	ao = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[12]))))
	n = t * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	if uint32(ap) <= uint32(f) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = f + u
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	ar = 72
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(f)>>4)))) = uint8(ar)
	e = f
u:
	v = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	g = at + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	w = b + 80
	c = *(*float64)(unsafe.Add(a, uint32(w)))
	N = *(*int64)(unsafe.Add(a, uint32(w)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	P = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(P) {
		goto w
	}
	Q = P
x:
	h = Q
j:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ax + e
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	if h == 0 {
		goto y
	}
	S = h
z:
	*(*int64)(unsafe.Add(a, uint32(A+aw)+16)) = S
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	B = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(B)))
	T = *(*int64)(unsafe.Add(a, uint32(B)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto d
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	V = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(V) {
		goto B
	}
	W = V
C:
	i = W
k:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aA + e
	*(*int32)(unsafe.Add(a, uint32(F))) = 2
	if i == 0 {
		goto D
	}
	Y = i
E:
	*(*int64)(unsafe.Add(a, uint32(F+8)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(e)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aB == 0 {
		goto F
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	Fn1564(m, b+272, b+48, 87960, b+32, 1273040, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto G
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto l
	}
	if r&2147483519 == 67 {
		goto l
	}
	bv = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bv) != 0) != 0 {
		s = q
		goto H
	}
l:
	s = b
H:
	bn = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
e:
	m.G0 = b + 2432
	return
a:
	return
g:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	goto p
F:
	Fn2536(m, 42, 67584)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	Fn681(m, b+288, l1, b+192, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto r
i:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn1716(m, b+272, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto I
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	j = b + 112
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto m
	}
	if k&2147483519 == 67 {
		goto m
	}
	bu = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bu) != 0) != 0 {
		l = j
		goto J
	}
m:
	l = b + 96
J:
	a5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto e
s:
	if J == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	al = Fn2522(m, b+160)
	a = m.M
	if al == 0 {
		goto b
	}
	goto i
I:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto e
t:
	as = Fn2538(m, u, 72)
	a = m.M
	e = as
	goto u
c:
	h = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
v:
	if base.F64_ge(c, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
K:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	z = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
L:
	h = base.I64_extend_i32_u(z) | -2212217395085312
	goto j
w:
	Q = 9221120237041090560
	goto x
n:
	au = 0
	x = Fn2516(m, au, 4)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	o = x + av
	R = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(c, float64(0))
	if uint64(R) < 4294967296 {
		goto M
	}
	y = 2
N:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	z = x
	goto L
M:
	y = 1
	goto N
y:
	S = -2243003720663040
	goto z
d:
	i = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
A:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	E = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
P:
	i = base.I64_extend_i32_u(E) | -2212217395085312
	goto k
B:
	W = 9221120237041090560
	goto C
o:
	ay = 0
	C = Fn2516(m, ay, 4)
	a = m.M
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	p = C + az
	X = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(d, float64(0))
	if uint64(X) < 4294967296 {
		goto Q
	}
	D = 2
R:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	E = C
	goto P
Q:
	D = 1
	goto R
D:
	Y = -2243003720663040
	goto E
G:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto e
}
func Fn733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, Z, u, f, aa, ab, ac, ad, ae, af, ag, ah, v, w int32
	var x, l, h, ai, aj, ak, g, i, y, al, z, am, n, A, B, an int32
	var ao, C, ap, aq, ar int32
	var j, D, E, as, at, au, av, aw, ax, F, o, ay, az, p, aA, aB int64
	var G, aC, aD, aE, aF, q, H, I, J, K, L, N, O, P, k, Q int64
	var e, R, S, T, aG, c, aH, aI, aJ, aK int64
	var U, V, r, s, W, aL, aM, t, d float64
	X = m.G0
	b = X - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+416)) < 131073 {
		goto c
	}
	Fn936(m, b+416)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	f = u + l1
	U = *(*float64)(unsafe.Add(a, uint32(f)+1720))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1728)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4632233691727265792
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = U
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = E
	if D != E {
		goto i
	}
	if base.F64_gt(U, float64(50)) == 0 {
		goto d
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	ag = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+1744)) = uint8(ag)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(f)+1736)) = H
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1728)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(f)+1720)) = H
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	Fn2565(m, l1)
	a = m.M
	v = 72
	w = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[12]))))
	l = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	if uint32(ai) <= uint32(h) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13]))) = h + x
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(h)>>4)))) = uint8(v)
	g = h
l:
	i = u + g
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	I = 4640713125400674304
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	y = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(y)))
	K = *(*int64)(unsafe.Add(a, uint32(y)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto b
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto n
	}
	O = N
o:
	k = O
e:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ao + g
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	if k == 0 {
		goto p
	}
	Q = k
q:
	*(*int64)(unsafe.Add(a, uint32(C+an)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	R = 4640713125400674304
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(g)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	Fn830(m, b+400, b+128, b+112, b+96, b+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn1017(m, b+304, b+64, b+48, b+32, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	Fn2534(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn2647(m, b+2480, b+208, 4488, 1137320)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	F = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if base.I32_wrap_i64(F) != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto s
	}
r:
	r = V
	o = F
f:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l2))) = r
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	Fn2647(m, b+2480, b+192, 4488, 1137392)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if base.I32_wrap_i64(p) != 7 {
		r = s
		o = p
		goto f
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		r = s
		o = p
		goto f
	}
s:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	Fn2647(m, b+2480, b+176, 87808, 1137464)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 7
	W = float64(0)
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if aC != 1 {
		t = W
		q = G
		goto g
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if base.F64_ne(aL, float64(3)) != 0 {
		t = W
		q = G
		goto g
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	Fn2647(m, b+2480, b+160, 87880, 1137536)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	t = aM
	q = aF
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2496
	return
i:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aa = Fn2641(m, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto j
	}
	goto d
k:
	ak = Fn2538(m, x, v)
	a = m.M
	g = ak
	goto l
b:
	k = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
m:
	if base.F64_ge(d, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	B = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
u:
	k = base.I64_extend_i32_u(B) | -2212217395085312
	goto e
n:
	O = 9221120237041090560
	goto o
h:
	al = 0
	z = Fn2516(m, al, 4)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	n = z + am
	P = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(d, float64(0))
	if uint64(P) < 4294967296 {
		goto v
	}
	A = 2
w:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	B = z
	goto u
v:
	A = 1
	goto w
p:
	Q = -2243003720663040
	goto q
}
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, X, Y, Z, n, o, p, aa, ab, ac, q, r, s int32
	var ad, t, u, v, w, ae, x, y, z, A, B, af, ag, ah, ai int32
	var aj, ak, C, al, am, an, D, E, F, ao, ap, aq, ar, G, H, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, I int64
	var aO, c, J, h, K, d, L, i, N, e, O, j, P, g, f, Q float64
	var k, R, S, l, T float64
	U = m.G0
	b = U - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+256)) < 131073 {
		goto b
	}
	Fn936(m, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	Fn2647(m, b+240, b+176, 87984, 1271168)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l3))) = al
	if base.I32_wrap_i64(C) != 7 {
		goto d
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto c
	}
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn2647(m, b+224, b+160, 91600, 1271240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l3))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if F == 1 {
		n = l4
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	Fn1034(m, b+224, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = b + 224
e:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	if p&4194048 == 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	Fn2647(m, b+208, b+128, 88064, 1271312)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn2647(m, b+208, b+112, 87744, 1271384)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if aw == 1 {
		q = b + 224
		goto h
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn1034(m, b+208, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = b + 208
h:
	d = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if az == 1 {
		t = b + 240
		goto k
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn1034(m, b+192, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = b + 192
k:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
m:
	w = v & s
	if F == 1 {
		x = l4
		goto n
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn1034(m, b+208, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = b + 208
n:
	g = base.F64_convert_i32_s(w)
	f = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
p:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = w
		goto q
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto r
	}
	S = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), S)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto s
	}
	T = l
t:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
r:
	B = A
q:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(B | z)
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af == 0 {
		goto u
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	Fn1564(m, b+208, b+48, 88064, b+32, 1271456, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn197(m, b+208, l1, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2304
	return
a:
	return
u:
	Fn2536(m, 42, 67584)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto v
	}
	J = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), J)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto w
	}
	K = h
x:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
v:
	p = o
	goto g
w:
	K = base.F64_add(h, J)
	goto x
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto y
	}
	L = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), L)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto z
	}
	N = i
A:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
y:
	s = r
	goto j
z:
	N = base.F64_add(i, L)
	goto A
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto B
	}
	O = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto C
	}
	P = j
D:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
B:
	v = u
	goto m
C:
	P = base.F64_add(j, O)
	goto D
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		y = 0
		goto E
	}
	Q = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Q)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto F
	}
	R = k
G:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
E:
	z = y
	goto p
F:
	R = base.F64_add(k, Q)
	goto G
s:
	T = base.F64_add(l, S)
	goto t
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, c, d, n, J, K, L, f, g, N, o, O int32
	var p, q, P, Q, R, S, r, T, s, t, U, V, W, h, X, Y int32
	var Z, aa, ab, ac, u, ad, v, ae, af int32
	var w, x, ag, ah, ai, aj, ak, al, y, z, am, an, ao, ap, aq, ar int64
	var A, as, at, au, av, aw, B, e, ax, ay, az, C int64
	var i, D, aA, j, k, aB, l, E, aC float64
	F = m.G0
	b = F - 4320
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+160)) < 131073 {
		goto e
	}
	Fn936(m, b+160)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
e:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	c = I + l1
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x != 1 {
		goto j
	}
	if d != 1 {
		goto c
	}
	if base.F64_ne(D, i) != 0 {
		goto c
	}
a:
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = 4607182418800017408
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	l = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto k
	}
	E = float64(0)
	if base.F64_gt(l, E)|base.F64_lt(l, E) != 1 {
		goto d
	}
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 4320
	return
b:
	return
l:
	Fn2536(m, 42, 67584)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn2647(m, b+2272, b+96, 4208, 1142144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if L != 7 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	y = base.I64_extend_i32_u(f)
	if f != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = j
o:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn1564(m, b+2272, b+80, 4208, b+64, 1142216, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = aB
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto a
	}
p:
	S = 0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if r == S {
		goto g
	}
	if uint32(l1) < uint32(r) {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	s = int32(uint32(l1) >> 5)
	t = T + s&134217472 + s&224
	as = *(*int64)(unsafe.Add(a, uint32(t)))
	at = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if as&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(at^-1) == 0 {
		goto g
	}
q:
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(l1)>>9)))) = uint8(V)
g:
	goto a
j:
	n = base.I32_wrap_i64(x)
	if n&-129 != 67 {
		goto r
	}
	if d&127 == 67 {
		goto s
	}
r:
	if n != d {
		goto c
	}
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(i) {
		goto c
	}
	goto a
s:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	J = Fn2629(m, b+128, b+112)
	a = m.M
	if J != 0 {
		goto a
	}
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = j
	if f == 0 {
		goto l
	}
	goto o
n:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = k
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(z)
	g = base.I32_wrap_i64(z)
	if !(2 < uint32(g)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2352)) = uint8(g)
		*(*float64)(unsafe.Add(a, uint32(c)+2344)) = k
		goto a
	}
	N = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if o == N {
		goto h
	}
	if uint32(l1) < uint32(o) {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	p = int32(uint32(l1) >> 5)
	q = O + p&134217472 + p&224
	am = *(*int64)(unsafe.Add(a, uint32(q)))
	an = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if am&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(an^-1) == 0 {
		goto h
	}
t:
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(l1)>>9)))) = uint8(Q)
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+2352)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+2344)) = k
	goto p
d:
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = 4607182418800017408
	if 33030144 <= uint32(b+2272) {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+2272)) < 131073 {
		goto i
	}
	Fn936(m, b+2272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
i:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aw
	aC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = aC
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	u = Fn2516(m, ab, 6)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	v = u + ad
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 682
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(u)
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = B
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn1715(m, b+2208, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto f
k:
	if h&255 == 0 {
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	X = Fn2522(m, b+48)
	a = m.M
	if X != 0 {
		goto f
	}
	goto d
	goto d
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var I, b, J, K, L, q, N, r, s, j, g, O, P, Q, R, h int32
	var S, T, i, t, u, v, w, c, U, V, W, X, x, Y, Z, d int32
	var aa, e, k, y, l, ab, ac, ad, n, o, p, ae, af, z, A, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, B, C, av float64
	var aw, ax, f, D, E, ay, F, az, aA, aB, aC, aD, aE, aF, G, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, H int64
	I = m.G0
	b = I - 4432
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+320)) < 131073 {
		goto b
	}
	Fn936(m, b+320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	Fn746(m, b+304, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(l6)))
	aw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	at = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	q = b + 288
	N = 7
	r = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[12]))))
	j = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if uint32(O) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = g + s
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(g)>>4)))) = uint8(Q)
	h = g
h:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(h)
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	i = T + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	t = h + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto i
	}
	v = u
j:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = w + base.I32_trunc_sat_f64_u(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ax)
	U = 1793
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aw)
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(V)
	W = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(W)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f
	X = 7
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	if x != 0 {
		goto k
	}
	Y = 0
	Z = m.G0
	d = Z - 32
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[50])))
	k = Fn2607(m, e, e)
	a = m.M
	y = e << 3
	if y == Y {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+ab, l+90488, y)
l:
	if e < 1 {
		goto m
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 90488
	o = ac
	p = ad
n:
	D = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if D&-8796093022208 != -1618481116086272 {
		z = p
		goto o
	}
	ae = Fn2616(m, base.I32_wrap_i64(D))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	ay = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	Fn2613(m, k, o, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	z = af
o:
	A = o + 1
	if e != A {
		n = n + 8
		o = A
		p = z
		goto n
	}
m:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(k)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	Fn1489(m, b+2384, b+256, 1059200, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l6))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	Fn744(m, b+2384, l1, b+224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(G+-1) {
		goto q
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto c
	}
d:
	if 33030144 <= uint32(b+2384) {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+2384)) < 131073 {
		goto e
	}
	Fn936(m, b+2384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	Fn381(m, b+2368, l1, b+160, b+144, b+128, b+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	Fn733(m, l6, l1, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ao != 7 {
		goto r
	}
	av = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto f
	}
r:
	aW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	Fn749(m, b+2384, l1, b+80, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn750(m, b+2384, l1, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto s
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
t:
	m.G0 = b + 4432
	return
a:
	return
g:
	R = Fn2538(m, s, 7)
	a = m.M
	h = R
	goto h
i:
	v = t
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto p
c:
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	Fn748(m, b+2384, l1, b+192, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
q:
	if G == 0 {
		goto d
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	ai = Fn2522(m, b+208)
	a = m.M
	if ai == 0 {
		goto d
	}
	goto c
s:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto t
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, b, U, V, t, f, h, W, i, p, X, u, v, w, Y, Z int32
	var aa, ab, ac, x, y, z, q, j, ad, ae, af, g, k, A, ag, B int32
	var ah, r, C, D, ai, aj, E, ak, al, am int32
	var an, ao, ap, d float64
	var aq, ar, as, at, s, F, au, av, aw, ax, l, n, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, G, H, I, J, K, L, N, O, o, P int64
	var e, Q, R, S, aI, c, aJ, aK, aL, aM int64
	T = m.G0
	b = T - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+528)) < 131073 {
		goto c
	}
	Fn936(m, b+528)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 7 {
		goto g
	}
	h = t
h:
	if h == 0 {
		i = t
		goto i
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	i = W
i:
	if i == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+i<<2&28)+uint32(_consts[51])))
	if int32(uint32(p)>>16) != i {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	u = f + X
	v = p & 65535
	w = v << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	ao = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ao
j:
	s = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	F = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	if base.I32_wrap_i64(s) != 7 {
		goto k
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto l
	}
k:
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn2647(m, b+480, b+256, 69816, 1306088)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	Fn746(m, b+480, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	Fn766(m, b+288, l1, b+240, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto m
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
n:
	m.G0 = b + 2576
	return
a:
	return
g:
	h = base.I32_trunc_sat_f64_u(an)
	goto h
d:
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	Fn1558(m, b+480, b+272, 105264, 1306016)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
l:
	x = 72
	y = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[12]))))
	q = y * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	if uint32(ad) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13]))) = j + z
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(j)>>4)))) = uint8(x)
	g = j
p:
	k = f + g
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	H = 4645902820283777024
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	A = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(A)))
	J = *(*int64)(unsafe.Add(a, uint32(A)+8))
	K = J + -1
	if 3 < uint64(K) {
		goto b
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	L = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(L) {
		goto r
	}
	N = L
s:
	o = N
e:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aj + g
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	if o == 0 {
		goto t
	}
	P = o
u:
	*(*int64)(unsafe.Add(a, uint32(E+ai)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	Q = 4645902820283777024
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(g)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	Fn830(m, b+496, b+128, b+112, b+96, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn1017(m, b+384, b+64, b+48, b+32, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn2534(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto n
o:
	af = Fn2538(m, z, x)
	a = m.M
	g = af
	goto p
b:
	o = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	D = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
w:
	o = base.I64_extend_i32_u(D) | -2212217395085312
	goto e
r:
	N = 9221120237041090560
	goto s
f:
	ag = 0
	B = Fn2516(m, ag, 4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	r = B + ah
	O = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(O) < 4294967296 {
		goto x
	}
	C = 2
y:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	D = B
	goto w
x:
	C = 1
	goto y
t:
	P = -2243003720663040
	goto u
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, e, f, c, A, B, C, g, D, h, E, F, G int32
	var H, i, I, J, K, L, j, N, O, P, Q, k, R int32
	var l, n, o, S, T, U, V, W, X, Y, Z, aa, ab, p, q, ac int64
	var ad, ae, af, ag, r, s, ah, ai, t, u, aj, ak, v, w, al, am int64
	var an, ao, ap, aq, d float64
	x = m.G0
	b = x - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(y-(b+352)) < 131073 {
		goto d
	}
	Fn936(m, b+352)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e|128 != 195 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = f + base.I32_trunc_sat_f64_u(an)
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	switch A + -5 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	}
a:
	d = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2400
	return
c:
	return
h:
	if e != 195 {
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = P
j:
	if k != 109 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = 4680920066605187072
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	R = Fn2629(m, b+208, b+192)
	a = m.M
	if R == 0 {
		goto a
	}
	d = float64(1)
	goto b
g:
	if e != 195 {
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = K
l:
	switch j&65535 + -102 {
	case 0:
		goto m
	default:
		goto a
	case 5:
		goto n
	}
f:
	if e != 195 {
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = G
p:
	if i != 107 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	q = 4680564924349415424
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	I = Fn2629(m, b+112, b+96)
	a = m.M
	if I == 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn2647(m, b+336, b+80, 84784, 1173464)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d = base.F64_convert_i32_u(base.B2i32(ag != 1) | base.F64_ne(aq, float64(229)))
	goto b
e:
	if e != 195 {
		goto q
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = B
r:
	if g != 107 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = 4680566023861043200
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	D = Fn2629(m, b+64, b+48)
	a = m.M
	if D == 0 {
		goto a
	}
	h = f + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1264)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	ao = *(*float64)(unsafe.Add(a, uint32(h)+1256))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ao
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn2647(m, b+320, b+32, 84784, 1173392)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1729(m, b+224, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = base.F64_convert_i32_u(base.B2i32(ab != 1) | base.F64_ne(ap, float64(-1)))
	goto b
q:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = C
	goto r
o:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = H
	goto p
k:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = L
	goto l
m:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4680907971977281536
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	O = Fn2629(m, b+176, b+160)
	a = m.M
	if O == 0 {
		goto a
	}
	d = float64(1)
	goto b
n:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4680561625814532096
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	N = Fn2629(m, b+144, b+128)
	a = m.M
	if N == 0 {
		goto a
	}
	d = float64(1)
	goto b
i:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = Q
	goto j
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var az, b, aA, aB, aC, z, i, o, aD, c, A, aE, B, p, aF, aG int32
	var aH, aI, aJ, aK, aL, C, aM, D, E, q, j, aN, aO, aP, aQ, k int32
	var aR, aS, l, F, G, H, aT, aU, aV, I, aW, r, J, K, aX, L int32
	var aY, s, N, O, aZ, P, a0, t, Q, R, a1, S, a2, u, T, U int32
	var a3, a4 int32
	var n, V, a5, W, h, X, Y, Z, aa, a6, a7, a8, a9, ba, bb, bc int64
	var bd, ab, ac, ad, ae, af, v, ag, ah, ai, aj, ak, w, al, am, an int64
	var ao, ap, x, aq, ar, as, at, au, y, av, aw, be, bf int64
	var bg, bh, bi, ax, ay, d, e, f, g float64
	az = m.G0
	b = az - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+240)) < 131073 {
		goto g
	}
	Fn936(m, b+240)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aC + l1
	bg = *(*float64)(unsafe.Add(a, uint32(z)+1752))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = bg
	V = int64(*(*uint8)(unsafe.Add(a, uint32(z)+1760)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	i = b + 176
	o = b + 112
	aD = m.G0
	c = aD - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if A == 6 {
		goto s
	}
	if A != 33 {
		goto t
	}
	aE = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*float64)(unsafe.Add(a, uint32(o)))
	p = B + base.I32_trunc_sat_f64_u(bh)
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if aF == aE {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aG != 0 {
		goto v
	}
u:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
b:
	Y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	Fn1254(m, i, c)
	a = m.M
h:
	m.G0 = c + 48
	aa = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(aa+-1) {
		goto w
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+176))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto i
	}
j:
	Fn2536(m, 42, 68128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*float64)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(bi))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[52]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(aK)>>4) & 1)
	goto h
t:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
v:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(B+aH)))
	if h == 0 {
		X = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		Fn2517(m, c+32, h)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
i:
	C = b + 208
	aM = 16
	D = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[12]))))
	q = D * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	if uint32(aN) <= uint32(j) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13]))) = j + E
	aO = *(*int32)(unsafe.Add(a, _consts[15]))
	aP = 7
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(j)>>4)))) = uint8(aP)
	k = j
y:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(k)
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aS + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aM)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aR)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	F = k + 16
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto z
	}
	H = G
A:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn2647(m, b+192, b+80, 328, 1114928)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn1181(m, b+160, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto c
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto B
	}
	ad = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ad) {
		goto C
	}
	ae = ad
D:
	v = ae
k:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto d
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	ai = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ai) {
		goto F
	}
	aj = ai
G:
	w = aj
l:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	am = al + -1
	if 3 < uint64(am) {
		goto e
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	an = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(an) {
		goto I
	}
	ao = an
J:
	x = ao
m:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ar = aq + -1
	if 3 < uint64(ar) {
		goto f
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto K
	}
	as = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(as) {
		goto L
	}
	at = as
M:
	y = at
n:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	av = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	be = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1751(m, l0, b+32, b+16, b, 4, b+128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.G0 = b + 2288
	return
w:
	if aa == 0 {
		goto j
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	aL = Fn2522(m, b+96)
	a = m.M
	if aL == 0 {
		goto j
	}
	goto i
x:
	aQ = Fn2538(m, E, 7)
	a = m.M
	k = aQ
	goto y
z:
	H = F
	goto A
c:
	v = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
B:
	if base.F64_ge(d, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
N:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
O:
	v = base.I64_extend_i32_u(K) | -2212217395085312
	goto k
C:
	ae = 9221120237041090560
	goto D
o:
	aV = 0
	I = Fn2516(m, aV, 4)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	r = I + aW
	af = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(r))) = base.F64_lt(d, float64(0))
	if uint64(af) < 4294967296 {
		goto P
	}
	J = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = J
	K = I
	goto O
P:
	J = 1
	goto Q
d:
	w = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto l
E:
	if base.F64_ge(e, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
R:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	O = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
S:
	w = base.I64_extend_i32_u(O) | -2212217395085312
	goto l
F:
	aj = 9221120237041090560
	goto G
p:
	aX = 0
	L = Fn2516(m, aX, 4)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	s = L + aY
	ak = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(e, float64(0))
	if uint64(ak) < 4294967296 {
		goto T
	}
	N = 2
U:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	O = L
	goto S
T:
	N = 1
	goto U
e:
	x = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto m
H:
	if base.F64_ge(f, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
V:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	R = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
W:
	x = base.I64_extend_i32_u(R) | -2212217395085312
	goto m
I:
	ao = 9221120237041090560
	goto J
q:
	aZ = 0
	P = Fn2516(m, aZ, 4)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = P + a0
	ap = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(f, float64(0))
	if uint64(ap) < 4294967296 {
		goto X
	}
	Q = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	R = P
	goto W
X:
	Q = 1
	goto Y
f:
	y = aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto n
K:
	if base.F64_ge(g, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
Z:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	U = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aa:
	y = base.I64_extend_i32_u(U) | -2212217395085312
	goto n
L:
	at = 9221120237041090560
	goto M
r:
	a1 = 0
	S = Fn2516(m, a1, 4)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = S + a2
	au = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(g, float64(0))
	if uint64(au) < 4294967296 {
		goto ab
	}
	T = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = T
	U = S
	goto aa
ab:
	T = 1
	goto ac
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, X, Y, Z, aa, ab, u, v, n, h, ac, ad, ae int32
	var af, f, ag, w, i, x, ah, ai, aj, ak, al, am, y, an, z, A int32
	var o, j, ao, ap, aq, ar, k, as, at, l, B, C, D, E, c, au int32
	var av, F, aw, ax, d, ay, g, p, G, q, az, aA, aB, r, s, t int32
	var aC, aD, H, I, aE, aF, aG, aH, aI int32
	var e, aJ, aK, aL, aM, aN, J, aO, aP, K, L, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, N, a6, a7, O, a8 int64
	var P, Q, a9, R, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, S, T, bl, bm float64
	U = m.G0
	b = U - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+352)) < 131073 {
		goto b
	}
	Fn936(m, b+352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn2647(m, b+336, b+224, 69512, 1124072)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if Y != 7 {
		goto c
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto d
	}
c:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn2647(m, b+320, b+208, 69512, 1124144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+320))
	J = aN
	S = bk
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = S
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	Fn2647(m, b+304, b+192, 68320, 1124216)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	K = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	Fn808(m, b+272, l1, b+176, b+160, b+144, b+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aX
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj == 0 {
		goto f
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn1564(m, b+272, b+112, 88064, b+96, 1124288, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn2647(m, b+272, b+80, 72712, 1124360)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = T
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	Fn2647(m, b+272, b+64, 72736, 1124432)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	bl = *(*float64)(unsafe.Add(a, uint32(b)+304))
	y = b + 288
	an = 3
	z = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[12]))))
	o = z * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if uint32(ao) <= uint32(j) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = j + A
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(j)>>4)))) = uint8(aq)
	k = j
h:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(k)
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	l = at + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(an)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	B = k + 16
	C = 2147483647
	if uint32(B) < uint32(C) {
		goto i
	}
	D = C
j:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = E + base.I32_trunc_sat_f64_u(bm)
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bl
	av = 3
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(av)
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	if F != 0 {
		goto k
	}
	aw = 0
	ax = m.G0
	d = ax - 32
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[55])))
	p = Fn2607(m, g, g)
	a = m.M
	G = g << 3
	if G == aw {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(q+p)+4))
	base.MemoryCopy(m, q+az, q+88440, G)
l:
	if g < 1 {
		goto m
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	r = 88440
	s = aA
	t = aB
n:
	P = *(*int64)(unsafe.Add(a, uint32(t+r)))
	if P&-8796093022208 != -1618481116086272 {
		H = t
		goto o
	}
	aC = Fn2616(m, base.I32_wrap_i64(P))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aC)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a9
	Fn2613(m, p, s, d)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aD
o:
	I = s + 1
	if g != I {
		r = r + 8
		s = I
		t = H
		goto n
	}
m:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(p)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	ba = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	Fn1489(m, b+272, b+48, 1058408, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
p:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if aF == 0 {
		goto q
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn1564(m, b+272, b+16, 87880, b, 1124504, 1)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
		bi = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = bi
		m.G0 = b + 2400
		return
	}
a:
	return
d:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[12]))))
	n = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	if uint32(ac) <= uint32(h) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = h + v
	ad = *(*int32)(unsafe.Add(a, _consts[15]))
	ae = 72
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(h)>>4)))) = uint8(ae)
	f = h
s:
	ag = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	i = w + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	x = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	base.MemoryFill(m, w+x, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(ab+f))) = 0
	J = 72
	S = base.F64_convert_i32_u(f)
	goto e
r:
	af = Fn2538(m, v, 72)
	a = m.M
	f = af
	goto s
q:
	Fn2536(m, 42, 67584)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2536(m, 42, 67584)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = Fn2538(m, A, 7)
	a = m.M
	k = ar
	goto h
i:
	D = B
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(F)
	goto p
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, f, g, h, E, F, G, H, I, q, J int32
	var K, L, N, O, P, Q, R, i, j, k, S, l, n, o int32
	var T, U, V, r, W, X, Y, Z, aa, ab, ac, ad, ae, af, p, s int64
	var c, ag, ah, ai, aj, ak, al, t, u, d, am, an, ao, ap, aq, ar int64
	var v, w, x, y, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var e, aE, aF, aG, aH, aI, aJ, aK float64
	z = m.G0
	b = z - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+400)) < 131073 {
		goto d
	}
	Fn936(m, b+400)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	T = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn2647(m, b+368, b+272, 87808, 1308968)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	if r != 1 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(e, float64(5))&base.F64_ne(e, float64(26))&base.F64_ne(e, float64(27))&base.F64_ne(e, float64(6)) != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D == 0 {
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	f = b + 256
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	aE = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0) != 0 {
		h = f
		goto k
	}
f:
	h = b + 240
k:
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
b:
	m.G0 = b + 2448
	return
a:
	return
e:
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn2647(m, b+352, b+224, 87864, 1309040)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l5))) = s
	if base.I32_wrap_i64(p) != 7 {
		goto l
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto g
	}
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn2516(m, F, 6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	q = H + I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 135
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn831(m, b+384, b+208, l2, b+192, b+176, b+160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if K != 7 {
		goto c
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	Fn2647(m, b+304, b+144, 87832, 1309112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l5))) = u
m:
	N = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if N != 7 {
		goto n
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto g
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	Fn831(m, b+384, b+128, l2, b+112, b+96, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if P != 7 {
		goto c
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn2647(m, b+304, b+32, 87832, 1309112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l5))) = w
	goto m
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto b
c:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S == 0 {
		goto o
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	l = b + 64
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n < 6 {
		goto h
	}
	if n&2147483519 == 67 {
		goto h
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aK) != 0) != 0 {
		o = l
		goto p
	}
h:
	o = b + 48
p:
	aA = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto b
g:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R == 0 {
		goto q
	}
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto i
	}
	if j&2147483519 == 67 {
		goto i
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aJ) != 0) != 0 {
		k = i
		goto r
	}
i:
	k = b
r:
	au = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
o:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto b
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, i, j, J, K, L, N, O, k, P, Q, R, S, l, n int32
	var T, U, o, e, f, d, p, V, W, q, X, r, Y, s, t, u int32
	var Z, aa, ab, ac, ad, ae, af, ag, v, w, g, x, y, ah, h, ai int32
	var c, aj, ak, al, am, z, an, ao, ap, aq, A, B, ar, as, at, au int64
	var C, D, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, E int64
	var aK, aL, F, aM, G, H float64
	_, _, _, _, _ = S, U, V, aa, ac
	I = m.G0
	b = I - 2352
	m.G0 = b
	i = -1
	j = 0
h:
	if i == 1 {
		u = j
		goto c
	}
	if 33030144 <= uint32(b+304) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+304)) < 131073 {
		goto d
	}
	Fn936(m, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	Fn2647(m, b+224, b+152, 87960, 1239056)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if N != 7 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aK) != 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn2647(m, b+288, b+136, 87848, 1239128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = z
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l2))) = an
	if base.I32_wrap_i64(z) == 7 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
j:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn2647(m, b+256, b+120, 87960, 1239200)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aq
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(A) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0))
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(B+-1) {
		goto l
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+272))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto e
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2352
	return
a:
	ag = int32(m.ExcTag)
	aJ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ag == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
c:
	if u != 0 {
		goto o
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn661(m, b+192, l1, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = ab + -1
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_trunc_sat_f64_u(aL)
	if k != 0 {
		goto p
	}
	F = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
	if k == 0 {
		goto k
	}
	goto j
p:
	F = float64(1)
	goto q
e:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn2647(m, b+208, b+88, 94080, 1239272)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l2))) = D
	S = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	if l < T {
		r = n
		goto f
	}
	U = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if o <= e {
		p = e
		goto r
	}
	f = e
s:
	if f != 0 {
		goto t
	}
	d = 8
u:
	if d < o {
		f = d
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = d
	p = d
r:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	q = Fn932(m, W, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[5])) = q
	if q != 0 {
		goto v
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if B == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Q = Fn2522(m, b+104)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto e
f:
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Y + r*164 + -164
	t = b + 172
	if t == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto c
v:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	r = X
	goto f
t:
	d = f << 1
	goto u
w:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = ad + -1
	ax = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn2647(m, b+272, b+72, 4488, 1239344)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn763(m, b+176, l1, b+56, b+40, b+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	v = int32(aJ)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 172
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto g
	}
	if x == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah == x {
		goto x
	}
	h = 0
y:
	if h != 0 {
		goto z
	}
	Fn21(m, g, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	i = h
	j = w
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h = y
	goto y
}
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, i, j, J, K, L, N, O, k, P, Q, R, S, l, n int32
	var T, U, o, e, f, d, p, V, W, q, X, r, Y, s, t, u int32
	var Z, aa, ab, ac, ad, ae, af, ag, v, w, g, x, y, ah, h, ai int32
	var c, aj, ak, al, am, z, an, ao, ap, A, aq, ar, as, at, B, C int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, D int64
	var aL, aM, E, aN, aO, F, G, H float64
	_, _, _, _, _ = S, U, V, aa, ac
	I = m.G0
	b = I - 2352
	m.G0 = b
	i = -1
	j = 0
i:
	if i == 1 {
		u = j
		goto c
	}
	if 33030144 <= uint32(b+304) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+304)) < 131073 {
		goto d
	}
	Fn936(m, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	Fn2647(m, b+208, b+152, 87960, 1239416)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if N != 7 {
		goto b
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aL) != 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn2647(m, b+288, b+136, 87848, 1239488)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = z
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l2))) = an
	if base.I32_wrap_i64(z) == 7 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4607182418800017408
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn2647(m, b+256, b+120, 87960, 1239560)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aq
	if base.I32_wrap_i64(A) != 7 {
		goto e
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto e
	}
	F = float64(0)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = F
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(C+-1) {
		goto n
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+272))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto f
	}
b:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2352
	return
a:
	ag = int32(m.ExcTag)
	aK = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ag == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if u != 0 {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn661(m, b+192, l1, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = ab + -1
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_trunc_sat_f64_u(aM)
	if k != 0 {
		goto r
	}
	E = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = E
	if k == 0 {
		goto m
	}
	goto k
r:
	E = float64(1)
	goto s
e:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn2647(m, b+240, b+104, 94080, 1239632)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l2))) = at
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = B
	aO = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(B) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aO) != 0))
	goto l
f:
	S = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	if l < T {
		r = n
		goto g
	}
	U = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if o <= e {
		p = e
		goto t
	}
	f = e
u:
	if f != 0 {
		goto v
	}
	d = 8
w:
	if d < o {
		f = d
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = d
	p = d
t:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	q = Fn932(m, W, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[5])) = q
	if q != 0 {
		goto x
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if C == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	R = Fn2522(m, b+88)
	a = m.M
	if R == 0 {
		goto b
	}
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Y + r*164 + -164
	t = b + 172
	if t == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto c
x:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	r = X
	goto g
v:
	d = f << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = ad + -1
	ay = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn2647(m, b+272, b+72, 4488, 1239704)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn763(m, b+176, l1, b+56, b+40, b+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	v = int32(aK)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 172
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto h
	}
	if x == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah == x {
		goto z
	}
	h = 0
A:
	if h != 0 {
		goto B
	}
	Fn21(m, g, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	i = h
	j = w
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	h = y
	goto A
}
func Fn904(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	var Q, R, S, T, U, V, W, X, Y, A, g, Z, u, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, h, k, ak, al, am, an, ao, b, d int64
	var i, j, ap, B, C, D, aq, E, l, F, G, ar, as, at, au, e int64
	var av, aw, ax, ay, H, az, aA, aB int64
	var aC, aD, aE, aF, I, aG, aH, aI, aJ, J, aK, aL, aM, aN, v, w int32
	var K, aO, aP, aQ, o, c, L, aR, f, aS, x, aT, aU, aV, n, M int32
	var N, a, aW, aX, aY, aZ, p, a0, a1, a2, a3, q int32
	var a4, y, O, a5, z, a6, P, a7, a8, r, s, a9, ba, t float64
	Q = base.I64_reinterpret_f64(l0)
	aC = base.I32_wrap_i64(int64(uint64(Q) >> 52))
	aD = aC & 2047
	if aD != 0 {
		S = Q
		I = aD
		goto f
	}
	R = base.I64_reinterpret_f64(base.F64_mul(l0, float64(9.223372036854776e+18)))
	aE = base.I32_wrap_i64(int64(uint64(R)>>52)) & 2047
	if aE != 0 {
		goto g
	}
	aF = 2048
h:
	S = R
	I = aF
f:
	T = base.I64_reinterpret_f64(l1)
	aG = base.I32_wrap_i64(int64(uint64(T) >> 52))
	aH = aG & 2047
	if aH != 0 {
		V = T
		J = aH
		goto i
	}
	U = base.I64_reinterpret_f64(base.F64_mul(l1, float64(9.223372036854776e+18)))
	aI = base.I32_wrap_i64(int64(uint64(U)>>52)) & 2047
	if aI != 0 {
		goto j
	}
	aJ = 2048
k:
	V = U
	J = aJ
i:
	W = base.I64_reinterpret_f64(l2)
	aK = base.I32_wrap_i64(int64(uint64(W) >> 52))
	aL = aK & 2047
	if aL != 0 {
		v = aL
		Y = W
		goto l
	}
	X = base.I64_reinterpret_f64(base.F64_mul(l2, float64(9.223372036854776e+18)))
	aM = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if aM != 0 {
		goto m
	}
	aN = 2048
n:
	v = aN
	Y = X
l:
	if 2046 < I {
		goto o
	}
	if J < 2047 {
		goto p
	}
o:
	return base.F64_add(base.F64_mul(l0, l1), l2)
g:
	aF = aE + -63
	goto h
j:
	aJ = aI + -63
	goto k
m:
	aN = aM + -63
	goto n
p:
	w = v + -1076
	if v < 2047 {
		goto q
	}
	if w == 971 {
		goto r
	}
	a4 = base.F64_add(base.F64_mul(l0, l1), l2)
s:
	return a4
q:
	K = 2048
	aO = aC & K
	aP = aG & K
	aQ = aK & K
	A = 1
	g = Y<<(uint(A)%64)&9007199254740990 | 9007199254740992
	Z = V << (uint(A) % 64)
	u = 32
	aa = 2097151
	ab = 2097152
	ac = int64(uint64(Z)>>(uint(u)%64))&aa | ab
	ad = S << (uint(A) % 64)
	ae = 4294967294
	af = ad & ae
	ag = Z & ae
	ah = int64(uint64(ad)>>(uint(u)%64))&aa | ab
	ai = ac*af + ag*ah
	aj = ai << (uint(u) % 64)
	h = aj + ag*af
	k = int64(uint64(ai)>>(uint(u)%64)) + ac*ah + base.I64_extend_i32_u(base.B2i32(uint64(h) < uint64(aj)))
	o = I + J + -2152
	c = w - o
	if c < 1 {
		goto t
	}
	if 63 < uint32(c) {
		goto u
	}
	b = g << (uint(base.I64_extend_i32_u(c)) % 64)
	f = o
	d = h
	i = int64(uint64(g) >> (uint(base.I64_extend_i32_u(64-c)) % 64))
	j = k
a:
	aS = aP ^ aO
	if aS != aQ {
		goto v
	}
	ap = b + d
	F = i + j + base.I64_extend_i32_u(base.B2i32(uint64(ap) < uint64(b)))
	aT = aQ
	G = ap
w:
	ar = base.I64_clz(F)
	aU = base.I32_wrap_i64(ar) + -1
	as = base.I64_extend_i32_u(aU)
	e = F<<(uint(as)%64) | int64(uint64(G)>>(uint(65-ar)%64)) | base.I64_extend_i32_u(base.B2i32(G<<(uint(as)%64) != 0))
	n = aT
	M = f + 64
	N = aU
e:
	if n != 0 {
		goto x
	}
	av = e
y:
	y = base.F64_convert_i64_s(av)
	a = M - N
	if -1085 < a {
		s = y
		goto d
	}
	if a != -1085 {
		goto z
	}
	if n != 0 {
		goto A
	}
	O = float64(9.223372036854776e+18)
B:
	if base.F64_eq(O, y) != 0 {
		goto C
	}
	if e&2047 == 0 {
		s = y
		goto d
	}
	aw = 1
	ax = e&aw | int64(uint64(e)>>(uint(aw)%64)) | 4611686018427387904
	if n != 0 {
		goto D
	}
	ay = ax
E:
	a5 = base.F64_convert_i64_s(ay)
	z = base.F64_sub(base.F64_add(a5, a5), O)
	a6 = base.F64_mul(z, float64(1.8928834978668395e-270))
	P = base.F64_add(base.F64_mul(base.F64_mul(a6, a6), base.F64_sub(z, z)), z)
	if a < 1024 {
		goto F
	}
	a7 = base.F64_mul(P, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto G
	}
	r = a7
	p = a + -1023
b:
	return base.F64_mul(r, base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023)<<52))
r:
	a4 = l2
	goto s
t:
	if w != o {
		goto H
	}
	b = g
	f = w
	d = h
	i = 0
	j = k
	goto a
u:
	L = v + -1140
	aR = c + -64
	if aR == 0 {
		b = 0
		f = L
		d = h
		i = g
		j = k
		goto a
	}
	if !(uint32(c) <= 127) {
		ak = 0
		b = ak
		f = L
		d = 1
		i = g
		j = ak
		goto a
	}
	al = 0
	am = base.I64_extend_i32_u(128 - c)
	an = base.I64_extend_i32_u(aR)
	b = al
	f = L
	d = k<<(uint(am)%64) | int64(uint64(h)>>(uint(an)%64)) | base.I64_extend_i32_u(base.B2i32(h<<(uint(am)%64) != al))
	i = g
	j = int64(uint64(k) >> (uint(an) % 64))
	goto a
H:
	if !(4294967233 <= uint32(c)) {
		b = 1
		f = o
		d = h
		i = 0
		j = k
		goto a
	}
	ao = 0
	b = int64(uint64(g)>>(uint(base.I64_extend_i32_u(0-c))%64)) | base.I64_extend_i32_u(base.B2i32(g<<(uint(base.I64_extend_i32_u(c+64))%64) != ao))
	f = o
	d = h
	i = ao
	j = k
	goto a
I:
	if l == 0 {
		goto J
	}
	at = base.I64_clz(l)
	if at != 0 {
		goto K
	}
	au = 1
	e = int64(uint64(l)>>(uint(au)%64)) | l&au
	n = x
	M = f
	N = -1
	goto e
v:
	B = d - b
	C = j - i - base.I64_extend_i32_u(base.B2i32(uint64(d) < uint64(b)))
	if C <= -1 {
		goto L
	}
	E = C
	x = aS
	l = B
M:
	if E == 0 {
		goto I
	}
	F = E
	aT = x
	G = l
	goto w
L:
	D = 0
	if B != D {
		goto N
	}
	aq = D
O:
	E = aq - C
	x = base.B2i32(aO == aP)
	l = D - B
	goto M
N:
	aq = -1
	goto O
K:
	aV = base.I32_wrap_i64(at) + -1
	e = l << (uint(base.I64_extend_i32_u(aV)) % 64)
	n = x
	M = f
	N = aV
	goto e
J:
	return base.F64_add(base.F64_mul(l0, l1), l2)
x:
	av = 0 - e
	goto y
d:
	if a < 1024 {
		goto P
	}
	a9 = base.F64_mul(s, float64(8.98846567431158e+307))
	if 2047 <= uint32(a) {
		goto Q
	}
	t = a9
	q = a + -1023
c:
	return base.F64_mul(t, base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023)<<52))
z:
	H = 0
	if e&1023 == H {
		goto R
	}
	az = 1024
S:
	aA = az | e&-1024
	if n != 0 {
		goto T
	}
	aB = aA
U:
	s = base.F64_convert_i64_s(aB)
	goto d
C:
	return base.F64_mul(base.F64_promote_f32(base.F32_demote_f64(base.F64_mul(y, float64(1.2744734909236908e-57)))), float64(1.8928834978668395e-270))
A:
	O = float64(-9.223372036854776e+18)
	goto B
D:
	ay = 0 - ax
	goto E
F:
	if -1023 < a {
		r = P
		p = a
		goto b
	}
	a8 = base.F64_mul(P, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto V
	}
	r = a8
	p = a + 969
	goto b
G:
	aW = 3069
	if uint32(a) < uint32(aW) {
		goto W
	}
	aX = aW
X:
	r = base.F64_mul(a7, float64(8.98846567431158e+307))
	p = aX + -2046
	goto b
W:
	aX = a
	goto X
V:
	aY = -2960
	if uint32(aY) < uint32(a) {
		goto Y
	}
	aZ = aY
Z:
	r = base.F64_mul(a8, float64(2.004168360008973e-292))
	p = aZ + 1938
	goto b
Y:
	aZ = a
	goto Z
R:
	az = H
	goto S
T:
	aB = H - aA
	goto U
P:
	if -1023 < a {
		t = s
		q = a
		goto c
	}
	ba = base.F64_mul(s, float64(2.004168360008973e-292))
	if uint32(a) <= 4294965304 {
		goto aa
	}
	t = ba
	q = a + 969
	goto c
Q:
	a0 = 3069
	if uint32(a) < uint32(a0) {
		goto ab
	}
	a1 = a0
ac:
	t = base.F64_mul(a9, float64(8.98846567431158e+307))
	q = a1 + -2046
	goto c
ab:
	a1 = a
	goto ac
aa:
	a2 = -2960
	if uint32(a2) < uint32(a) {
		goto ad
	}
	a3 = a2
ae:
	t = base.F64_mul(ba, float64(2.004168360008973e-292))
	q = a3 + 1938
	goto c
ad:
	a3 = a
	goto ae
}
func Fn983(m *base.Module, l0 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+432)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = k
	Fn936(m, b+432)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = V
	g = b + 408
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	Fn979(m, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	Fn979(m, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[3])) = v
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	if u < Z {
		z = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = g
	aa = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, _consts[4])) = e
	x = e
g:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn932(m, ac, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[5])) = y
	if y != 0 {
		goto k
	}
	Fn1336(m)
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
	ay = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn2647(m, b+352, b+168, 65024, 1051488)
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
	Fn1716(m, b+336, b+152, b+136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	D = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[12]))))
	o = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if uint32(ah) <= uint32(h) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = h + E
	ai = *(*int32)(unsafe.Add(a, _consts[15]))
	aj = 72
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(h)>>4)))) = uint8(aj)
	f = h
q:
	al = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	i = F + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	G = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, F+G, int32(0), int32(32))
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1118(m, b+272, b+120, b+104)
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
	Fn2481(m, b+256, b+88, b+72, b+56, b+40)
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
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = ar + -1
	*(*int32)(unsafe.Add(a, _consts[59])) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn978(m, b+208, b+24)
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
	Fn978(m, b+192, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
d:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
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
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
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
	O = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	P = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	goto r
p:
	ak = Fn2538(m, E, 72)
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
	Fn21(m, p, I)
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
func Fn1001(m *base.Module, l0 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	V = *(*int32)(unsafe.Add(a, _consts[61]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bd = *(*int32)(unsafe.Add(a, _consts[62]))
	X = bd + j<<2
q:
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, _consts[63]))
	if l == bf {
		R = q
		w = b
		x = E
		y = i
		z = r
		S = k
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, _consts[64]))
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
	bT = int64(*(*int32)(unsafe.Add(a, _consts[65])))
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
	bo = Fn2575(m, B, ai)
	a = m.M
	al = bo
z:
	if al != 0 {
		c = f
		goto a
	}
	bp = 0
	am = *(*int32)(unsafe.Add(a, _consts[66]))
	if am == bp {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, _consts[67]))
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
	bx = *(*int32)(unsafe.Add(a, _consts[68]))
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
	bP = *(*int32)(unsafe.Add(a, _consts[60]))
	bQ = *(*int32)(unsafe.Add(a, _consts[61]))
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
	be = *(*int32)(unsafe.Add(a, _consts[69]))
	X = be + (j-i)<<2
	goto q
s:
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bk = *(*int32)(unsafe.Add(a, _consts[70]))
	if bk == bj {
		goto F
	}
	bS = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bS&A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 1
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
	bV = int64(*(*int32)(unsafe.Add(a, _consts[65])))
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
	bm = *(*int32)(unsafe.Add(a, _consts[65]))
	if bm != 1 {
		c = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	goto f
A:
	I = *(*int32)(unsafe.Add(a, _consts[72]))
	g = 64
G:
	if uint32(g) < uint32(I<<1) {
		g = g << 1
		goto G
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = g
	a3 = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(a3)>>32)) != 0 {
		goto H
	}
	n = base.I32_wrap_i64(a3)
	J = Fn930(m, n+16, 4)
	a = m.M
	if J != 0 {
		goto I
	}
H:
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = 48
	h = bs
d:
	*(*int32)(unsafe.Add(a, _consts[66])) = h
	if uint32(I) < 2 {
		v = h
		N = g
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, _consts[68]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[74]))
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
	*(*int32)(unsafe.Add(a, _consts[75])) = aJ
	if aJ == bB {
		c = Q
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[68]))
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
	bE = Fn2575(m, C, aM)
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
	Fn2517(m, p, d)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a5 = b1
U:
	aQ = base.I32_wrap_i64(a5)
	if uint32(aQ) < 3 {
		goto k
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(p)))
	Fn2548(m, b2, aQ)
	a = m.M
k:
	m.G0 = p + 16
c:
	aR = *(*int32)(unsafe.Add(a, _consts[76]))
	if aR < 1 {
		goto V
	}
	bG = 0
	aS = aR + -1
	*(*int32)(unsafe.Add(a, _consts[76])) = aS
	bH = *(*int32)(unsafe.Add(a, _consts[77]))
	aT = bH + aS<<3
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Fn2550(m, bI, bJ)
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
	aU = *(*int32)(unsafe.Add(a, _consts[78]))
	if aU == bK {
		goto l
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = aU + -1
	aV = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = (aV + 1) & 15
	aW = aV << 4
	b3 = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[80])))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81])))
	Fn2551(m, b3, bM)
	a = m.M
	goto c
	goto l
}
func Fn1017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	B = 40
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[12]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 40
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1123(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1162(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1172(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1345(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 40
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn2538(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1015(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn2516(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 57576 {
		goto a
	}
	y = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1172(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1181(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn2522(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	B = 45
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[12]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 45
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1123(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1162(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1172(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1345(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 45
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn2538(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1015(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn2516(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 57640 {
		goto a
	}
	y = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1172(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1181(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn2522(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	B = 43
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[12]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 43
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1123(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1162(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1172(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1345(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 43
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn2538(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1015(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn2516(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 57648 {
		goto a
	}
	y = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1172(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1181(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn2522(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	B = 44
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[12]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 44
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1123(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1162(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1172(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1345(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 44
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn2538(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1015(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn2516(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 57688 {
		goto a
	}
	y = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1172(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1181(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn2522(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, ae, b, F, i, af, G, H, v, w, n, I, o, p, J, ag int32
	var K, L, x, q, ah, ai, aj, ak, e, N, O, r, P, al, l, Q int32
	var j, am, an, ao, R, ap, y, aq, S, T, z, ar, U, V, A, s int32
	var as, at, au, av, c, aw, W, t, X, ax, ay int32
	var Y, B, f, Z, az, aA, aB, aC, g, aD, aE, aF, aG, C, aH, aI int64
	var aJ, D, aa, d, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, ab, k, u, E, aT, h, aU, ac float64
	ad = 0
	Y = 0
	ae = m.G0
	b = ae - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = F + base.I32_trunc_sat_f64_u(aS)
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = base.F64_convert_i32_u(af)
	k = base.F64_add(ab, ab)
	if base.F64_gt(k, float64(-2.147483649e+09)) == ad {
		goto d
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto d
	}
	v = base.I32_trunc_sat_f64_s(k)
h:
	w = 0
	if w < v {
		goto i
	}
	n = w
j:
	I = 4
	if I < n {
		goto k
	}
	o = I
l:
	if 16777217 <= n {
		goto m
	}
	p = o << 3
	J = p + 16
	if uint32(J) < 8193 {
		goto n
	}
	ag = Fn2538(m, J, 72)
	a = m.M
	e = ag
e:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	r = O + e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	P = e + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	if p == N {
		goto o
	}
	base.MemoryFill(m, O+P, int32(0), p)
o:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if al == 0 {
		goto p
	}
	u = float64(0)
	l = 0
q:
	if -1 < l {
		j = l
		goto r
	}
	if base.F64_gt(u, float64(0)) != 0 {
		goto s
	}
	Q = 0
t:
	j = Q
r:
	if 2147483646 < uint32(j) {
		goto f
	}
	if base.F64_ne(u, base.F64_convert_i32_u(j)) != 0 {
		goto f
	}
	E = float64(0)
	B = 0
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(am) <= uint32(j) {
		h = E
		g = B
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(an) <= uint32(j) {
		h = E
		g = B
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(F+ao+j<<3)))
	if f == 0 {
		h = E
		g = B
		goto a
	}
	if 18444492273895866367 < uint64(f) {
		goto u
	}
	h = base.F64_reinterpret_i64(f)
	g = 1
a:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = h
	y = base.I32_wrap_i64(g)
	if y&-129 == 67 {
		goto c
	}
	if y < 6 {
		goto c
	}
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == 0) != 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	Fn1154(m, b+336, b+160, b+144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if base.I32_wrap_i64(C) != 6 {
		goto v
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	S = b + 336
	Fn2621(m, S, e, b+128)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn2621(m, S, e, b+112)
	a = m.M
	T = l + 1
	if T < l {
		goto w
	}
	z = T
x:
	ac = base.F64_convert_i32_s(z)
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(ac, base.F64_convert_i32_u(ar)) != 0 {
		u = ac
		l = z
		goto q
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4678327418186891264
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	U = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[12]))))
	A = U * 12
	s = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	if uint32(as) <= uint32(s) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13]))) = s + V
	at = *(*int32)(unsafe.Add(a, _consts[15]))
	au = 72
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(s)>>4)))) = uint8(au)
	c = s
z:
	aw = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	t = W + c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 7
	X = c + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	base.MemoryFill(m, W+X, int32(0), int32(56))
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn2613(m, c, 0, b+96)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn2613(m, c, 1, b+80)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn2613(m, c, 2, b+64)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn2613(m, c, 3, b+48)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	Fn2613(m, c, 4, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2613(m, c, 5, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn2613(m, c, 6, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 352
	return
d:
	if base.F64_lt(k, float64(0)) != 0 {
		goto A
	}
	G = 2147483647
B:
	if base.F64_ne(k, k) != 0 {
		goto C
	}
	H = G
D:
	v = H
	goto h
A:
	G = -2147483648
	goto B
C:
	H = 0
	goto D
i:
	n = v
	goto j
k:
	o = n
	goto l
m:
	Fn2606(m, base.I64_extend_i32_u(o))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+23)>>3))+uint32(_consts[86]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[12]))))
	x = K * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	if !(uint32(ah) <= uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13]))) = q + L
		ai = *(*int32)(unsafe.Add(a, _consts[15]))
		aj = 72
		*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(q)>>4)))) = uint8(aj)
		e = q
		goto e
	}
	ak = Fn2538(m, L, 72)
	a = m.M
	e = ak
	goto e
v:
	Fn2536(m, 42, 45336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2536(m, 42, 45288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Q = -1
	goto t
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+336))
	h = aT
	g = aC
	goto a
f:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = u
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	Fn1154(m, b+336, b+192, b+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto g
u:
	if f&4398046511104 != 0 {
		R = b + 336
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	h = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	g = int64(uint64(f)>>43) & 255
	goto a
b:
	return
w:
	z = 2147483647
	goto x
y:
	av = Fn2538(m, V, 72)
	a = m.M
	c = av
	goto z
}
func Fn1110(m *base.Module, l0 int32, l1 int32) {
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
	Fn1172(m, b+288, b+192, b+176, -2059810993)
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
	Fn1172(m, b+336, b+144, b+128, 1841185875)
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
	N = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2536(m, 42, 33096)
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
	Fn1015(m, b+336, b+160)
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
	Fn1015(m, b+336, b+112)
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
	aW = Fn2525(m, s)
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
	aX = Fn2525(m, c)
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
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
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
	a0 = Fn2525(m, u)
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
	a1 = Fn2525(m, d)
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
	Fn1015(m, b+320, b+64)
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
	Fn1200(m, b+208, b+48, b+32)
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
	Fn2639(m, ae, b+16, b)
	a = m.M
	q = ae
	goto l
}
func Fn1134(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2540(m)
	a = m.M
	goto g
f:
	Fn2536(m, 45, 28888)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2536(m, 45, 28888)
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
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[12]))))
	F = ah * 12
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	if uint32(bb) <= uint32(u) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13]))) = u + ai
	bc = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn1022(m, b+32, b+16)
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
	ba = Fn2510(m, a9, 33561962, g)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13]))) = t + ae
	a6 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn2559(m, aC)
	a = m.M
ab:
	if uint32(l) < 8193 {
		goto ac
	}
	a3 = Fn2560(m, l, ad)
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
	a4 = Fn2558(m, C)
	a = m.M
	if a4 == 0 {
		goto O
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[12]))))
	D = C * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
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
	Fn2540(m)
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
	bo = Fn2510(m, bn, 33561962, h)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = h + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13]))) = v + ak
	bk = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn2559(m, aL)
	a = m.M
as:
	if uint32(n) < 8193 {
		goto at
	}
	bh = Fn2560(m, n, aj)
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
	bi = Fn2558(m, G)
	a = m.M
	if bi == 0 {
		goto af
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[12]))))
	H = G * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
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
	Fn1022(m, b+32, b)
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
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, e, k, d, q, N, O, P, Q, r, R, S, s, T, U int32
	var V, W, X, Y, Z, aa, ab, l, f, t, n, ac, u, v, w, ad int32
	var ae, x, af, ag, ah, ai, aj, ak int32
	var g, y, z, A, al, am, an, ao, ap, aq, ar, h, as, B, at, C int64
	var au, av, D, aw, ax, ay, az, c, aA, aB, E, aC, F, aD, o, aE int64
	var aF, aG, aH, aI, aJ int64
	var aK, G, aL, aM, p, aN, H, I, J, aO, i, j, aP, aQ, K float64
	L = m.G0
	b = L - 192
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto e
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aK)
	if g != 7 {
		goto k
	}
	if e == 0 {
		goto e
	}
k:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = base.I32_wrap_i64(y)
	if k < 6 {
		goto f
	}
	if k&-129 == 67 {
		goto f
	}
	d = base.I32_wrap_i64(g)
	if d&-129 == 67 {
		goto b
	}
	if d < 6 {
		goto b
	}
	z = g & 4294967295
	if base.B2i32(z == 7)&base.B2i32(e == 0) != 0 {
		goto b
	}
	if d == 33 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	q = base.I32_wrap_i64(A)
	if q == 7 {
		goto g
	}
	if q != 33 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	Fn1164(m, b+160, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = ao
	p = aL
m:
	if base.I32_wrap_i64(h) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = p
	B = h
	H = p
n:
	if k != base.I32_wrap_i64(B) {
		goto o
	}
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto b
	}
o:
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	s = base.I32_wrap_i64(C)
	if s == 7 {
		goto i
	}
	if s != 33 {
		goto p
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1278(m, b+176, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(D+-1) {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+176))
	J = float64(0)
	i = base.F64_convert_i32_u(base.F64_gt(I, J) | base.F64_lt(I, J) ^ 1)
d:
	if base.F64_ne(i, float64(0)) != 0 {
		goto r
	}
s:
	Z = Fn1361(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z != 7 {
		goto t
	}
	if Z == e {
		goto u
	}
t:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	c = y
	j = G
v:
	l = base.I32_trunc_sat_f64_u(j)
	if c != 7 {
		goto w
	}
	if l == 0 {
		goto c
	}
w:
	if c != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	n = 1
y:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn1162(m, b+176, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	if base.I32_wrap_i64(E) == 7 {
		goto z
	}
	x = n
A:
	Fn1445(m, b+128, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+128))
	o = aD
	K = aQ
B:
	if o != 0 {
		c = o
		j = K
		goto v
	}
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1181(m, b+176, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	m.G0 = b + 192
	return
e:
	Fn2536(m, 42, 3408)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2536(m, 42, 3448)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2536(m, 42, 3496)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2536(m, 42, 3552)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1445(m, b+144, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+152))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+144))
	B = as
	H = aN
	goto n
g:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = Q + base.I32_trunc_sat_f64_u(aM)
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	h = ar
	p = base.F64_convert_i32_s(R)
	goto m
l:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn1162(m, b+176, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if P != 7 {
		goto h
	}
	goto g
a:
	return
i:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(aO))+4)))
	i = base.F64_convert_i32_u(Y & 1)
	goto d
p:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn1162(m, b+160, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if W != 7 {
		goto s
	}
	goto i
q:
	if base.B2i32(D == 0) != 0 {
		i = base.F64_convert_i32_u(int32(1))
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	U = Fn2522(m, b+64)
	a = m.M
	i = base.F64_convert_i32_u(base.B2i32(U == 0))
	goto d
C:
	Fn2536(m, 42, 3600)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = ab + u
	F = int64(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if F == 0 {
		x = v
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+8))
	o = F
	K = base.F64_convert_i32_s(ad)
	goto B
x:
	f = base.I32_wrap_i64(c)
	if f != d {
		goto D
	}
	if l == e {
		goto C
	}
D:
	if f == 33 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	t = 7
	if f == t {
		u = l
		v = t
		goto j
	}
	n = f
	goto y
z:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+160))
	u = base.I32_trunc_sat_f64_u(aP)
	v = n
	goto j
}
func Fn1292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, c, u, v, w, x, y, z, h, l, n, A, B, C, e int64
	var D, E, F, G, H, I, J, K, L, N, o, O, P, p, Q, R int64
	var q, S, T, r, U, V, W, X, i, Y, s int64
	var Z, b, j, aa, ab, t, ac, ad, ae, af, ag, ah, ai int32
	var aj, k, ak, f, al, am, an float64
	d = 0
	Z = m.G0
	b = Z - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == d {
		goto b
	}
	if g != 7 {
		goto h
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto b
	}
h:
	j = base.I32_wrap_i64(g)
	if uint32(j+-1) < 2 {
		goto c
	}
	if j == 195 {
		goto c
	}
	if j != 67 {
		goto i
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1398(m, b+240, b+192, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(h) != 7 {
		e = h
		f = k
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		e = h
		f = k
		goto d
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	Fn1160(m, b+320, b+144, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+320))
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	e = C
	f = ak
d:
	t = base.I32_wrap_i64(e)
	if t != 5 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = f
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1174(m, b+272, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ae != 0 {
		goto l
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto m
	}
l:
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(am, float64(0)) != 0 {
		goto n
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	p = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1172(m, b+256, b+32, b+16, 1512546099)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 352
	return
b:
	Fn2536(m, 42, 5200)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	goto j
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = f
	if t&-129 == 67 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn1015(m, b+320, b+112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
o:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto g
m:
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn1284(m, b+336, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	if i == 0 {
		goto p
	}
	if i != 7 {
		goto f
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(an) != 0 {
		goto f
	}
p:
	goto o
n:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	r = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn1172(m, b+256, b+64, b+48, -1892672149)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto g
}
func Fn1320(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1311(m, b+352, b+256)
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
	Fn1154(m, b+352, b+240, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bk != 6 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[95]))) = 2
	*(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[96]))) = 4506417125916672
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
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96]))) = 1
	if r == 0 {
		goto x
	}
	aO = r
y:
	*(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[97]))) = aO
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
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[96]))) = 2
	if s == 0 {
		goto C
	}
	aU = s
D:
	*(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[98]))) = aU
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96]))) = 2
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	aV = 4697257160126496768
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
	Fn2481(m, l0, b+176, b+160, b+144, b+128)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
E:
	m.G0 = b + 368
	return
F:
	Fn2536(m, 42, 38216)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2536(m, 42, 38216)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2536(m, 42, 38632)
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[12]))))
	B = Q * 12
	k = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	br = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	if uint32(br) <= uint32(k) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13]))) = k + R
	bs = *(*int32)(unsafe.Add(a, _consts[15]))
	bt = 37
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(k)>>4)))) = uint8(bt)
	c = k
H:
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bv+c))) = bq
	l = c + 32
	S = 0
I:
	T = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	U = bw + l
	*(*uint8)(unsafe.Add(a, uint32(U+-16))) = uint8(T)
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(U+-24))) = aX
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	V = bx + l
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(V+-8))) = aX
	W = S + 2
	if 2 != W {
		l = l + 32
		S = W
		goto I
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ad = *(*int32)(unsafe.Add(a, _consts[99]))
	ae = Fn2516(m, bJ, 6)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	af = ae + bK
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(af))) = ad + 5
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[12]))))
	C = ag * 12
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	if uint32(bL) <= uint32(o) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13]))) = o + ah
	bM = *(*int32)(unsafe.Add(a, _consts[15]))
	bN = 37
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(o)>>4)))) = uint8(bN)
	d = o
M:
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bP+d))) = 0
	p = d + 32
	ai = 0
N:
	aj = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bQ + p
	*(*uint8)(unsafe.Add(a, uint32(ak+-16))) = uint8(aj)
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(ak+-24))) = aY
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	al = bR + p
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(al+-8))) = aY
	am = ai + 2
	if 2 != am {
		p = p + 32
		ai = am
		goto N
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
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
	at = Fn2516(m, b2, 6)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1154(m, b+352, b+112, b+96)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if b5 != 6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95]))) = 2
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[96]))) = 4506417125916672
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
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[96]))) = 1
	if u == 0 {
		goto T
	}
	a7 = u
U:
	*(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[97]))) = a7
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
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[96]))) = 2
	if v == 0 {
		goto Y
	}
	bd = v
Z:
	*(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[98]))) = bd
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96]))) = 2
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	be = 4697257160126496768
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
	Fn2481(m, l0, b+48, b+32, b+16, b)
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
	G = Fn2516(m, bl, 4)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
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
	L = Fn2516(m, bn, 4)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bu = Fn2538(m, R, 37)
	a = m.M
	c = bu
	goto H
L:
	bO = Fn2538(m, ah, 37)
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
	aw = Fn2516(m, b6, 4)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aB = Fn2516(m, b8, 4)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn1332(m *base.Module, l0 float64, l1 float64) float64 {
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
	aj = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	C = base.F64_add(base.F64_mul(ai, aj), float64(-1))
	aF = 0
	ak = *(*float64)(unsafe.Add(a, _consts[101]))
	al = base.F64_mul(C, ak)
	am = base.F64_mul(C, al)
	S = 52
	an = base.F64_convert_i64_s(r >> (uint(S) % 64))
	aJ = *(*float64)(unsafe.Add(a, _consts[102]))
	aK = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[103])))
	ao = base.F64_add(base.F64_mul(an, aJ), aK)
	ap = base.F64_mul(aj, base.F64_sub(base.F64_reinterpret_i64(R), ai))
	d = base.F64_add(C, ap)
	D = base.F64_add(ao, d)
	E = base.F64_add(am, D)
	aq = base.F64_mul(ak, d)
	aL = *(*float64)(unsafe.Add(a, _consts[104]))
	aM = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	F = base.F64_mul(d, aq)
	aN = *(*float64)(unsafe.Add(a, _consts[106]))
	aO = *(*float64)(unsafe.Add(a, _consts[107]))
	aP = *(*float64)(unsafe.Add(a, _consts[108]))
	aQ = *(*float64)(unsafe.Add(a, _consts[109]))
	aR = *(*float64)(unsafe.Add(a, _consts[110]))
	aS = *(*float64)(unsafe.Add(a, _consts[111]))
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
	aH = Fn1329(m, 0, float64(3.105036184601418e+231))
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
	aI = Fn1329(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return aI
e:
	aG = 0
	aV = *(*float64)(unsafe.Add(a, _consts[112]))
	at = *(*float64)(unsafe.Add(a, _consts[113]))
	au = base.F64_add(base.F64_mul(I, aV), at)
	av = base.F64_sub(au, at)
	aW = *(*float64)(unsafe.Add(a, _consts[114]))
	aX = *(*float64)(unsafe.Add(a, _consts[115]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, ah), H), base.F64_mul(l1, base.F64_add(base.F64_add(ar, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(av, aW), base.F64_add(base.F64_mul(av, aX), I)))
	J = base.F64_mul(i, i)
	aY = *(*float64)(unsafe.Add(a, _consts[116]))
	aZ = *(*float64)(unsafe.Add(a, _consts[117]))
	a0 = *(*float64)(unsafe.Add(a, _consts[118]))
	a1 = *(*float64)(unsafe.Add(a, _consts[119]))
	s = base.I64_reinterpret_f64(au)
	ac = base.I32_wrap_i64(s) << 4 & 2032
	a2 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[120])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, aY), aZ)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a0), a1)), base.F64_add(a2, i)))
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[121])))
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
	aT = Fn1329(m, f, float64(1.2882297539194267e-231))
	a = m.M
	return aT
l:
	as = float64(-1)
	goto m
F:
	aU = Fn1329(m, f, float64(3.105036184601418e+231))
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
func Fn1376(m *base.Module) int32 {
	b := m.M
	var J, a, h, K, i, j, k, f, d, L, N, O, c, g, l, n int32
	var o, P, Q, R, S, T, U, V, W, X, Y, p int32
	var q, r, s, t, u, e, Z, v, w, x, y, aa, ab, z, A, B int64
	var C, ac, ad, D, E, ae, af, ag, ah, F, G, ai, aj, ak, al, H int64
	var I, am, an, ao, ap int64
	_ = U
	J = m.G0
	a = J - 512
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[122]))
	if h != 0 {
		p = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[12]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[13])))
	L = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[14])))
	if uint32(L) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[13]))) = d + k
	N = *(*int32)(unsafe.Add(b, _consts[15]))
	*(*uint8)(unsafe.Add(b, uint32(N+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	g = K + c
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 281474977169408
	l = c + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(b, _consts[122])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(c)
	q = 4676249341210394624
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	r = 4678922253977518080
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = u
	Z = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	Fn1552(m, a+432, a+288, a+272, a+256, a+240, 3)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = w
	x = 4678923353489145856
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	aa = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ab
	Fn1345(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = A
	B = 4678924453000773632
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	ac = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ad
	Fn1345(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = 4678921154465890304
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	ae = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = af
	ag = *(*int64)(unsafe.Add(b, _consts[123]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[124]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ah
	Fn1345(m, a+432, a+128, a+112, a+96, 2)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4625196817309499392
	T = *(*int32)(unsafe.Add(b, _consts[125]))
	if T != 0 {
		goto g
	}
	U = Fn1375(m)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = F
	G = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = G
	ai = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	Fn1345(m, a+432, a+80, a+64, a+48, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = 4674655049350119424
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = I
	*(*int64)(unsafe.Add(b, uint32(a))) = H
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	am = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = an
	ao = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ao
	ap = *(*int64)(unsafe.Add(b, _consts[127]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ap
	Fn1345(m, a+432, a+32, a+16, a, 2)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, _consts[122]))
	p = Y
b:
	m.G0 = a + 512
	return p
c:
	O = Fn2538(m, k, j)
	b = m.M
	c = O
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn1405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	B = 42
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[12]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 42
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1123(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1162(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1172(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1345(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 42
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn2538(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1015(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn2516(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 57696 {
		goto a
	}
	y = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1172(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1181(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn2522(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, L, N, O, P, Q, l, n, o, p, q, e, r, s, R, S int64
	var T, U, t, u, V, W, v, w, X, Y, Z, aa, x, ab, ac, y int64
	var z, ad, ae, af, ag, ah, ai int64
	var aj, b, ak, A, B, C, g, f, al, am, an, h, ao, ap, aq, D int32
	var ar, i, E, F, as, j, G, at, au, av, aw, ax, ay, k, H, az int32
	var I, aA, c, aB, aC, J, K, aD, aE float64
	d = 0
	aj = m.G0
	b = aj - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ak = 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	B = 47
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(ak)%32))+uint32(_consts[12]))))
	g = A * 12
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if uint32(al) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = f + C
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(f)>>4)))) = uint8(B)
	h = f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 47
	I = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = I
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao != 0 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto g
	}
	e = -2251799813685248
d:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(as+h))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != G) == G {
		goto c
	}
	r = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn1123(m, b+352, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1162(m, l0, b+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	u = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn1172(m, b+288, b+144, b+128, 1689480292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1345(m, b+352, b+112, b+96, b+80, 10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 47
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(x+-1) {
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
a:
	m.G0 = b + 368
	return
i:
	an = Fn2538(m, C, B)
	a = m.M
	h = an
	goto j
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L&4294967167 != 67 {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
m:
	c = *(*float64)(unsafe.Add(a, uint32(b)+272))
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	n = l + -1
	if 3 < uint64(n) {
		goto f
	}
	switch base.I32_wrap_i64(n) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto n
	}
	o = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(o) {
		goto o
	}
	p = o
p:
	e = p
	goto d
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	Fn1015(m, b+272, b+208)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto m
	}
b:
	return
f:
	e = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
o:
	p = 9221120237041090560
	goto p
h:
	aq = 0
	D = Fn2516(m, aq, 4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	i = D + ar
	q = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(q) < 4294967296 {
		goto s
	}
	E = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto r
s:
	E = 1
	goto t
e:
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aD) == 57704 {
		goto a
	}
	y = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1172(m, b+352, b+48, b+32, 132808088)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if k&-129 == 67 {
		goto a
	}
	if k < 6 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aE) != H) == H {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1181(m, b+320, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
k:
	if x == 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = Fn2522(m, b+64)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, aY, aZ, W, z, a0, a1, X, Y, A, Z, B, aa, ab, t, ac int64
	var ad, ae, a2, a3, a4, af, C, a5, a6, ag, ah, D, ai, E, aj, ak int64
	var u, al, am, an, a7, a8, a9, ba, d, ao, ap, F, bb, aq, bc, bd int64
	var ar, as int64
	var be, b, at, au, G, n, bf, e, o, bg, bh, bi, H, bj, v, I int32
	var f, bk, bl, bm, bn, bo, J, bp, bq, br, bs, av, w, K, g, bt int32
	var bu, bv, bw, bx, by, bz, h, p, bA, bB, bC, L, bD, x, N, i int32
	var bE, bF, bG, bH, bI, O, bJ, bK, bL, bM, q, aw, P, bN, r, c int32
	var s, bO, ax, y, bP, ay, az, bQ, bR, bS, aA, bT, Q, bU, bV, bW int32
	var R, bX, bY, aB, bZ, b0, b1, b2, aC, aD, b3, S, aE, b4, b5, b6 int32
	var b7, aF, aG, aH, aI, aJ, aK, aL, b8, aM, aN, aO, aP, aQ, b9, aR int32
	var aS, aT, aU, aV int32
	var j, ca, T, k, aW, U, aX, l float64
	_, _, _, _, _, _ = bh, bp, bs, bB, bJ, bM
	V = 0
	be = m.G0
	b = be - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto e
	}
	G = base.I32_trunc_sat_f64_s(j)
k:
	n = G << 2
	if uint32(n) < 8193 {
		goto l
	}
	bf = m.G0
	e = bf - 32
	m.G0 = e
	o = n
f:
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	if bg != 0 {
		goto m
	}
	Fn2540(m)
	a = m.M
	goto f
e:
	if base.F64_lt(j, float64(0)) != 0 {
		goto n
	}
	at = 2147483647
o:
	if base.F64_ne(j, j) != 0 {
		goto p
	}
	au = at
q:
	G = au
	goto k
n:
	at = -2147483648
	goto o
p:
	au = 0
	goto q
b:
	aw = 2147483647
	if uint32(q) < uint32(aw) {
		goto r
	}
	P = aw
s:
	bN = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == bN {
		goto t
	}
	base.MemoryFill(m, r+P, int32(0), n)
t:
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(ca)
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = P
	if c == 0 {
		goto a
	}
	bO = 0
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	if ax == bO {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = base.I32_wrap_i64(a8)
	if uint32(c) < uint32(ax) {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = int32(uint32(c) >> 5)
	az = bP + ay&134217472 + ay&224
	a9 = *(*int64)(unsafe.Add(a, uint32(az)))
	ba = *(*int64)(unsafe.Add(a, uint32(az)+16))
	if a9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ba^-1) == 0 {
		goto v
	}
u:
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ+int32(uint32(c)>>9)))) = uint8(bR)
v:
	if y < 1 {
		goto a
	}
	if uint32(y+-196) < 52 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(c)>>4)))))
	if aA == y&255 {
		goto a
	}
	if aA == 246 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[128]))
	Q = int32(uint32(c) >> 13)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+Q))))
	switch bU + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = r + b2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD < 1 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	T = float64(0)
	S = 0
z:
	d = *(*int64)(unsafe.Add(a, uint32(r+b3+S<<3)))
	if d == -1 {
		goto A
	}
	if 18444492273895866367 < uint64(d) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	b4 = Fn1409(m, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(b4)
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	aF = b7 + -1
	k = *(*float64)(unsafe.Add(a, uint32(b+128)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	aI = r + b6
	aJ = aH & aF
	aK = 2
	aL = aI + aJ<<(uint(aK)%32)
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(b8+1) < uint32(aK) {
		aR = aL
		goto F
	}
	aM = aJ
G:
	aN = 1
	aO = (aM + aN) & aF
	aP = 2
	aQ = aI + aO<<(uint(aP)%32)
	b9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(aP) <= uint32(b9+aN) {
		aM = aO
		goto G
	}
	aR = aQ
F:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	bc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn2639(m, b+128, b+16, b)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	aU = base.I32_trunc_sat_f64_s(l)
H:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU
A:
	aV = S + 1
	if aV != aD {
		T = base.F64_add(T, float64(1))
		S = aV
		goto z
	}
y:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 144
	return
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[86]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[12]))))
	K = av * 12
	g = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	bt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	if uint32(bt) <= uint32(g) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13]))) = g + w
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[15]))
	bw = 254
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(g)>>4)))) = uint8(bw)
	if w == bu {
		q = g
		goto b
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, by+g, bx, w)
	q = g
	goto b
J:
	q = J
	goto b
K:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bq
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	a2 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a2) >> 20)
	br = *(*int32)(unsafe.Add(a, _consts[89]))
	bs = Fn2510(m, br, 33561962, e)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13]))) = f + v
	bl = *(*int32)(unsafe.Add(a, _consts[15]))
	bm = -2
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(f)>>4)))) = uint8(bm)
	if v == 0 {
		J = f
		goto c
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bo+f, bn, v)
	J = f
	goto c
m:
	bh = 0
	aY = *(*int64)(unsafe.Add(a, _consts[90]))
	aZ = *(*int64)(unsafe.Add(a, _consts[91]))
	W = aY + aZ
	z = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	a0 = *(*int64)(unsafe.Add(a, _consts[93]))
	if a0 < 51 {
		B = z
		goto M
	}
	a1 = *(*int64)(unsafe.Add(a, _consts[94]))
	X = a1 << 1
	Y = 134217728
	if X < Y {
		goto N
	}
	A = Y
O:
	if z < A {
		goto P
	}
	Z = z
Q:
	B = Z
M:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ab) < uint64(aa) {
		goto R
	}
	t = 0
S:
	ac = 1048576
	if uint64(ac) < uint64(t) {
		goto T
	}
	ad = ac
U:
	if uint64(t) < uint64(B) {
		goto V
	}
	ae = B
W:
	if W < ae {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2559(m, W)
	a = m.M
X:
	if uint32(o) < 8193 {
		goto Y
	}
	bi = Fn2560(m, o, 0)
	a = m.M
	J = bi
	goto c
N:
	A = X
	goto O
P:
	Z = A
	goto Q
R:
	t = int64(uint64(aa-ab) >> 2)
	goto S
T:
	ad = t
	goto U
V:
	ae = ad
	goto W
Y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[86]))))
	bj = Fn2558(m, H)
	a = m.M
	if bj == 0 {
		goto K
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[12]))))
	I = H * 12
	f = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	bk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	if uint32(bk) <= uint32(f) {
		o = v
		goto f
	}
	goto L
I:
	bz = m.G0
	h = bz - 32
	m.G0 = h
	p = w
i:
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	if bA != 0 {
		goto Z
	}
	Fn2540(m)
	a = m.M
	goto i
aa:
	q = O
	goto b
ab:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bK
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	a7 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a7) >> 20)
	bL = *(*int32)(unsafe.Add(a, _consts[89]))
	bM = Fn2510(m, bL, 33561962, h)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[13]))) = i + x
	bF = *(*int32)(unsafe.Add(a, _consts[15]))
	bG = -2
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(i)>>4)))) = uint8(bG)
	if x == 0 {
		O = i
		goto d
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bI+i, bH, x)
	O = i
	goto d
Z:
	bB = 0
	a3 = *(*int64)(unsafe.Add(a, _consts[90]))
	a4 = *(*int64)(unsafe.Add(a, _consts[91]))
	af = a3 + a4
	C = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	a5 = *(*int64)(unsafe.Add(a, _consts[93]))
	if a5 < 51 {
		E = C
		goto ad
	}
	a6 = *(*int64)(unsafe.Add(a, _consts[94]))
	ag = a6 << 1
	ah = 134217728
	if ag < ah {
		goto ae
	}
	D = ah
af:
	if C < D {
		goto ag
	}
	ai = C
ah:
	E = ai
ad:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ak) < uint64(aj) {
		goto ai
	}
	u = 0
aj:
	al = 1048576
	if uint64(al) < uint64(u) {
		goto ak
	}
	am = al
al:
	if uint64(u) < uint64(E) {
		goto am
	}
	an = E
an:
	if af < an {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2559(m, af)
	a = m.M
ao:
	if uint32(p) < 8193 {
		goto ap
	}
	bC = Fn2560(m, p, 0)
	a = m.M
	O = bC
	goto d
ae:
	D = ag
	goto af
ag:
	ai = D
	goto ah
ai:
	u = int64(uint64(aj-ak) >> 2)
	goto aj
ak:
	am = u
	goto al
am:
	an = am
	goto an
ap:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[86]))))
	bD = Fn2558(m, L)
	a = m.M
	if bD == 0 {
		goto ab
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[12]))))
	N = L * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[13])))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	if uint32(bE) <= uint32(i) {
		p = x
		goto i
	}
	goto ac
r:
	P = q
	goto s
j:
	b1 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>4)))) = uint8(y)
	goto a
x:
	if c&8191 != 0 {
		goto a
	}
	goto j
w:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[129]))
	R = bW + Q*12
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if bX&8 == bV {
		aB = Q
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aB = bY
aq:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	b0 = base.I32_rem_u_s(c-aB<<13, bZ)
	if b0 == 0 {
		goto j
	}
	goto a
B:
	if d&4398046511104 != 0 {
		aE = b + 128
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto g
C:
	return
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aG = 0
		goto ar
	}
	aW = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aW)), k)
	if base.F64_lt(U, float64(0)) != 0 {
		goto as
	}
	aX = U
at:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
ar:
	aH = aG
	goto E
as:
	aX = base.F64_add(U, aW)
	goto at
h:
	if base.F64_lt(l, float64(0)) != 0 {
		goto au
	}
	aS = 2147483647
av:
	if base.F64_ne(l, l) != 0 {
		goto aw
	}
	aT = aS
ax:
	aU = aT
	goto H
au:
	aS = -2147483648
	goto av
aw:
	aT = 0
	goto ax
}
func Fn1539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, w, V, c, x, W, l, X, aN, Y, Z, y, z, aO int32
	var aa, A, ab, ac, B, C, n, ad, aP, ae, e, D, aQ, af, aR, ag int32
	var ah, aS, ai, o, aT, E, F, p, aj, ak, aU, q, G, r, aV, al int32
	var f, am, an, aW, ao, ap, aX, aq, H, aY, aZ, ar, I, as, at, g int32
	var au, a0, a1, J, K, L, a2, av, a3, h, a4, s, i, t, N, O int32
	var P, aw, ax, a5, a6, Q, d, u, R, S, T, ay, az, a7, a8, U int32
	var a9, ba, bb int32
	var j, aA, bc, k, bd float64
	var be, bf, v, bg, aB, aC, aD, bh, bi, bj, aE, aF, aG, aH, bk, aI int64
	var aJ, bl, bm, bn, bo, aK int64
	aL = m.G0
	b = aL - 224
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM != 72 {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(4.294967295e+09)) != 0 {
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn1540(m, b+208, b+96)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if v == 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = base.I32_trunc_sat_f64_u(aA)
	if v != 7 {
		goto m
	}
	if w == 0 {
		goto a
	}
m:
	V = 304
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+304))
	W = x + V
	if x < 4 {
		y = V
		z = 374761393
		goto n
	}
	l = 308
	X = 374761393
o:
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)))
	Y = base.I32_rotl(aN*-1028477379+X, int32(17)) * 668265263
	Z = l + 4
	if Z <= W {
		l = Z
		X = Y
		goto o
	}
	y = l + 0
	z = Y
n:
	if y == W {
		A = z
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+y)+4))
	aa = -1
	A = base.I32_rotl(aO&int32(int64(aa<<(uint(x<<3)%32))^int64(aa))*-1028477379+z, int32(17)) * 668265263
p:
	if w == 0 {
		goto a
	}
	ab = (int32(uint32(A)>>15) ^ A) * -2048144777
	ac = (int32(uint32(ab)>>13) ^ ab) * -1028477379
	B = int32(uint32(ac)>>16) ^ ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aA
	bg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn1537(m, b+208, b+80)
	a = m.M
	C = c + w
	n = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ad&8 != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = aP * 20
	if ae < 1 {
		goto a
	}
	e = n
r:
	D = c + e
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ != B {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if af == 304 {
		h = e
		goto b
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(D+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(af)
	aC = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	bh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	aR = Fn2629(m, b+16, b)
	a = m.M
	if aR != 0 {
		h = e
		goto b
	}
s:
	ag = e + 20
	if ag < ae+n {
		e = ag
		goto r
	}
a:
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(bd)
	if base.F64_gt(j, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto d
	}
	i = base.I32_trunc_sat_f64_u(j)
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	N = t + s
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) <= uint32(i) {
		Q = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(P) <= uint32(i) {
		Q = t
		goto e
	}
	if uint32(O) < uint32(P) {
		goto t
	}
	aw = P
u:
	ax = (aw - i) << 3
	if ax == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	base.MemoryFill(m, t+a5+i<<3, int32(0), ax)
v:
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = a6
e:
	*(*int32)(unsafe.Add(a, uint32(Q+s))) = i
f:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 224
	return
w:
	Fn2536(m, 42, 5152)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2536(m, 45, 5128)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	Fn1159(m, b+208, b+144, b+128, b+112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto f
b:
	if h == 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h)+16)))
	if a4&8 == 0 {
		goto w
	}
	goto a
q:
	if ad&32 == 0 {
		goto x
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	ah = b + 208
	aS = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(b+64)))
	o = ai + base.I32_trunc_sat_f64_u(bc)
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = ai + aT
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+19)))
	p = F & 31
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = int32(1) << (uint(F) % 32)
	if ak < 16 {
		q = aS
		goto g
	}
	if 15 < uint32(p) {
		goto y
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(p) % 32))
z:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto h
	}
	q = base.I32_trunc_sat_f64_s(k)
g:
	G = int32(int64(E) + int64(int32(20)<<(uint(F)%32)))
	if q == 0 {
		goto A
	}
	base.MemoryFill(m, G, int32(0), q)
A:
	if aj < 1 {
		goto B
	}
	r = 0
C:
	aV = *(*int32)(unsafe.Add(a, uint32(E+r*20)))
	al = aV
D:
	f = al & int32(int64(int32(2)<<(uint(p)%32))+int64(int32(-1)))
	if ak < 32769 {
		goto E
	}
	am = 2
	an = G + int32(uint32(f)>>(uint(am)%32))*20 + f<<(uint(am)%32)&12
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if aW != 0 {
		goto i
	}
	ao = r + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	H = ao
F:
	if H != aj {
		r = H
		goto C
	}
B:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(ah))) = aE
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aE
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aZ = aY & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(aZ)
x:
	ar = c + n
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+19)))
	as = int32(int64(ar) + int64(int32(20)<<(uint(I)%32)))
	at = B
G:
	g = at & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if int32(1)<<(uint(I)%32) < 32769 {
		goto H
	}
	au = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(as+int32(uint32(g)>>(uint(au)%32))*20+g<<(uint(au)%32)&12)))
	J = a0
I:
	if J == 0 {
		goto a
	}
	K = n + -20 + J*20
	L = c + K
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 != B {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if av == 304 {
		h = K
		goto b
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(av)
	aG = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	bk = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	a3 = Fn2629(m, b+48, b+32)
	a = m.M
	if a3 != 0 {
		h = K
		goto b
	}
J:
	at = g + 1
	goto G
h:
	aU = Fn2525(m, k)
	a = m.M
	q = aU
	goto g
y:
	k = base.F64_convert_i32_s(int32(10) << (uint(p) % 32))
	goto z
K:
	aq = r + 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(aq)
	H = aq
	goto F
i:
	al = f + 1
	goto D
E:
	ap = G + f>>3*20 + f<<1&14
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aX == 0 {
		goto K
	}
	goto i
H:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(as+g>>3*20+g<<1&14))))
	J = a1
	goto I
d:
	if base.F64_gt(j, float64(0)) != 0 {
		goto L
	}
	d = 0
M:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	R = u + s
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) <= uint32(d) {
		U = u
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(T) <= uint32(d) {
		U = u
		goto j
	}
	if uint32(S) < uint32(T) {
		goto N
	}
	ay = T
O:
	az = (ay - d) << 3
	if az == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	base.MemoryFill(m, u+a7+d<<3, int32(0), az)
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = a8
j:
	*(*int32)(unsafe.Add(a, uint32(U+s))) = d
	goto f
t:
	aw = O
	goto u
L:
	d = -1
	goto M
N:
	ay = S
	goto O
c:
	return
}
func Fn1735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, B, aB, C, D, E, v, j, aC, aD, aE, g, k int32
	var F, aF, G, aG, w, H, I, aH, aI, J, aJ, aK, K, L, N, x int32
	var l, aL, aM, aN, h, n, O, aO, P, aP, y, Q, R, aQ, aR, S int32
	var aS, aT, aU, aV, aW, T, U, aX, aY, aZ, o, a0, a1, a2, V, W int32
	var X, z, p, a3, a4, a5, i, q, Y, a6, Z, a7, A, aa, ab, a8 int32
	var a9, ac, ba int32
	var r, bb, bc, ad, ae, af, ag, ah, s, ai, aj, bd, be, bf, bg, bh int64
	var ak, al, am, an, ao, t, ap, aq, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, c, bt, bu, bv, bw, bx, by, bz, bA, ar, as, at, au int64
	var av, u, aw, ax, bB, bC, bD int64
	var d, e, bE, f float64
	_ = a1
	ay = m.G0
	b = ay - 2464
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(az-(b+368)) < 131073 {
		goto f
	}
	Fn936(m, b+368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch B + -67 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto o
	default:
	}
	if B == 195 {
		goto p
	}
n:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn2647(m, b+352, b+128, 119864, 1483640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aU == 6 {
		goto q
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	Fn1714(m, b+288, b+112, b+96, b+80)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
r:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
b:
	m.G0 = b + 2464
	return
a:
	return
p:
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	W = 72
	X = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[12]))))
	z = V * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	if uint32(a3) <= uint32(p) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13]))) = p + X
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(p)>>4)))) = uint8(W)
	i = p
t:
	q = a2 + i
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bA
	Y = b + 272
	f = *(*float64)(unsafe.Add(a, uint32(Y)))
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	as = ar + -1
	if 3 < uint64(as) {
		goto c
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	at = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(at) {
		goto v
	}
	au = at
w:
	u = au
g:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = a9 + i
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	if u == 0 {
		goto x
	}
	aw = u
y:
	*(*int64)(unsafe.Add(a, uint32(ac+a8)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(i)
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bB
	Fn1199(m, l0, b+256, b+240)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
o:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	L = 72
	N = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[12]))))
	x = K * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	if uint32(aL) <= uint32(l) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13]))) = l + N
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(l)>>4)))) = uint8(L)
	h = l
A:
	n = aK + h
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	O = b + 224
	e = *(*float64)(unsafe.Add(a, uint32(O)))
	ak = *(*int64)(unsafe.Add(a, uint32(O)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto d
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto B
	}
	am = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(am) {
		goto C
	}
	an = am
D:
	t = an
h:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aR + h
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	if t == 0 {
		goto E
	}
	ap = t
F:
	*(*int64)(unsafe.Add(a, uint32(S+aQ)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(h)
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	Fn1153(m, l0, b+208, b+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
m:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[12]))))
	v = C * 12
	j = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	if uint32(aC) <= uint32(j) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13]))) = j + E
	aD = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(j)>>4)))) = uint8(D)
	g = j
H:
	k = aB + g
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	F = b + 176
	d = *(*float64)(unsafe.Add(a, uint32(F)))
	ad = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto e
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto I
	}
	af = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(af) {
		goto J
	}
	ag = af
K:
	s = ag
i:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aI + g
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	if s == 0 {
		goto L
	}
	ai = s
M:
	*(*int64)(unsafe.Add(a, uint32(J+aH)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(g)
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	Fn1136(m, l0, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
G:
	aE = Fn2538(m, E, D)
	a = m.M
	g = aE
	goto H
e:
	s = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
I:
	if base.F64_ge(d, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
O:
	s = base.I64_extend_i32_u(I) | -2212217395085312
	goto i
J:
	ag = 9221120237041090560
	goto K
j:
	aF = 0
	G = Fn2516(m, aF, 4)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	w = G + aG
	ah = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(d, float64(0))
	if uint64(ah) < 4294967296 {
		goto P
	}
	H = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = H
	I = G
	goto O
P:
	H = 1
	goto Q
L:
	ai = -2243003720663040
	goto M
z:
	aN = Fn2538(m, N, L)
	a = m.M
	h = aN
	goto A
d:
	t = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
B:
	if base.F64_ge(e, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
R:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	R = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
S:
	t = base.I64_extend_i32_u(R) | -2212217395085312
	goto h
C:
	an = 9221120237041090560
	goto D
k:
	aO = 0
	P = Fn2516(m, aO, 4)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	y = P + aP
	ao = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(e, float64(0))
	if uint64(ao) < 4294967296 {
		goto T
	}
	Q = 2
U:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Q
	R = P
	goto S
T:
	Q = 1
	goto U
E:
	ap = -2243003720663040
	goto F
V:
	aZ = m.G0
	o = aZ - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561786
	a0 = *(*int32)(unsafe.Add(a, _consts[89]))
	a1 = Fn2510(m, a0, 33561804, o)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+352))
	T = base.I32_trunc_sat_f64_u(bE)
	U = *(*int32)(unsafe.Add(a, uint32(aW+T)))
	if 1845 <= uint32(U) {
		goto V
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	aX = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[130])))
	m.T0[aX].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+288, base.I64_extend_i32_u(T)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
s:
	a5 = Fn2538(m, X, W)
	a = m.M
	i = a5
	goto t
c:
	u = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
u:
	if base.F64_ge(f, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
W:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	ab = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
X:
	u = base.I64_extend_i32_u(ab) | -2212217395085312
	goto g
v:
	au = 9221120237041090560
	goto w
l:
	a6 = 0
	Z = Fn2516(m, a6, 4)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	A = Z + a7
	av = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(f, float64(0))
	if uint64(av) < 4294967296 {
		goto Y
	}
	aa = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	ab = Z
	goto X
Y:
	aa = 1
	goto Z
x:
	aw = -2243003720663040
	goto y
}
func Fn2535(m *base.Module) {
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
	V = *(*int64)(unsafe.Add(a, _consts[7]))
	Z = *(*float64)(unsafe.Add(a, _consts[6]))
	ad = *(*int32)(unsafe.Add(a, _consts[131]))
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
	Fn1016(m, b+32, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto n
	}
	n = d
	o = c
c:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	aA = *(*int32)(unsafe.Add(a, _consts[131]))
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
	*(*int64)(unsafe.Add(a, _consts[7])) = y
	*(*float64)(unsafe.Add(a, _consts[6])) = A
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
	aK = *(*int64)(unsafe.Add(a, _consts[7]))
	aP = *(*float64)(unsafe.Add(a, _consts[6]))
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
	*(*int32)(unsafe.Add(a, _consts[4])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	l = Fn932(m, ar, k*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[5])) = l
	if l == aq {
		goto q
	}
	L = l
	N = l
	goto f
l:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[132]))
	z = float64(0)
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, _consts[133]))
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
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	if af+base.I32_trunc_sat_f64_s(j) < e {
		y = d
		A = c
		goto b
	}
	aj = 0
	aC = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[131]))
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
	*(*int64)(unsafe.Add(a, _consts[131])) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[133])) = aF
	*(*int32)(unsafe.Add(a, _consts[3])) = e + 1
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K <= e {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn21(m, w, R)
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
func Fn2576(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[128]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[128]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[70]))
	if bj == bi {
		goto z
	}
	bW = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if bW&r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 1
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
	bw = *(*int32)(unsafe.Add(a, _consts[134]))
	if bw != 0 {
		goto F
	}
	Fn2551(m, F, ab)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a0 != 0 {
		goto I
	}
	Fn2551(m, D, P)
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
	aX = *(*int32)(unsafe.Add(a, _consts[129]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+K*12)+8))
	L = aY << 13
	goto l
u:
	aV = *(*int32)(unsafe.Add(a, _consts[129]))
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
	a6 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a6 != 0 {
		goto M
	}
	Fn2551(m, E, e)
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
	R = *(*int32)(unsafe.Add(a, _consts[79]))
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	if S == 16 {
		h = R << 4
		a3 = 0
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))) = a3
		a4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = P
		bX = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
		*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = D
		*(*int32)(unsafe.Add(a, _consts[79])) = (R + 1) & 15
		Fn2551(m, bX, a4)
		a = m.M
		goto c
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = S + 1
	T = (R + S) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135]))) = a5
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[81]))) = P
	*(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[80]))) = D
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
	U = *(*int32)(unsafe.Add(a, _consts[79]))
	V = *(*int32)(unsafe.Add(a, _consts[78]))
	if V != 16 {
		goto R
	}
	i = U << 4
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135]))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = e
	bY = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = E
	*(*int32)(unsafe.Add(a, _consts[79])) = (U + 1) & 15
	Fn2551(m, bY, a9)
	a = m.M
	goto m
g:
	goto m
R:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = V + 1
	W = (U + V) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[135]))) = ba
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[81]))) = e
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[80]))) = E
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
	bH = *(*int32)(unsafe.Add(a, _consts[134]))
	if bH != 0 {
		goto U
	}
	Fn2551(m, H, al)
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
	bg = *(*int32)(unsafe.Add(a, _consts[129]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+j*12)+8))
	X = bh << 13
	goto j
x:
	be = *(*int32)(unsafe.Add(a, _consts[129]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[15]))
	bt = 250
	*(*uint8)(unsafe.Add(a, uint32(bs+aE))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[129]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[134]))
	if bC != 0 {
		goto Z
	}
	Fn2551(m, G, f)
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
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	if ae == 16 {
		n = ad << 4
		bz = 0
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135]))) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))) = ab
		bZ = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
		*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = F
		*(*int32)(unsafe.Add(a, _consts[79])) = (ad + 1) & 15
		Fn2551(m, bZ, bA)
		a = m.M
		goto b
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = ae + 1
	af = (ad + ae) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[135]))) = bB
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[81]))) = ab
	*(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[80]))) = F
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
	ag = *(*int32)(unsafe.Add(a, _consts[79]))
	ah = *(*int32)(unsafe.Add(a, _consts[78]))
	if ah != 16 {
		goto ae
	}
	o = ag << 4
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135]))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))) = f
	b0 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))) = G
	*(*int32)(unsafe.Add(a, _consts[79])) = (ag + 1) & 15
	Fn2551(m, b0, bF)
	a = m.M
	goto o
h:
	goto o
ae:
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = ah + 1
	ai = (ag + ah) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[135]))) = bG
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[81]))) = f
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[80]))) = G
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
	bN = *(*int32)(unsafe.Add(a, _consts[134]))
	if bN != 0 {
		goto ag
	}
	Fn2551(m, I, g)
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
	an = *(*int32)(unsafe.Add(a, _consts[79]))
	ao = *(*int32)(unsafe.Add(a, _consts[78]))
	if ao == 16 {
		p = an << 4
		bK = 0
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135]))) = bK
		bL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
		*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81]))) = al
		b1 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
		*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[80]))) = H
		*(*int32)(unsafe.Add(a, _consts[79])) = (an + 1) & 15
		Fn2551(m, b1, bL)
		a = m.M
		goto d
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = ao + 1
	ap = (an + ao) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[135]))) = bM
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[81]))) = al
	*(*float64)(unsafe.Add(a, uint32(ap)+uint32(_consts[80]))) = H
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
	aq = *(*int32)(unsafe.Add(a, _consts[79]))
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	if ar != 16 {
		goto al
	}
	q = aq << 4
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81]))) = g
	b2 = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[80]))) = I
	*(*int32)(unsafe.Add(a, _consts[79])) = (aq + 1) & 15
	Fn2551(m, b2, bQ)
	a = m.M
	goto p
i:
	goto p
al:
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = ar + 1
	as = (aq + ar) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[135]))) = bR
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[81]))) = g
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[80]))) = I
	goto i
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bQ
f:
	*(*int32)(unsafe.Add(a, uint32(ai+n))) = D + g
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bW
	bX = 0
	aO = 58
	aP = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	bY = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(bY) <= uint32(G) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = G + aP
	bZ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(G)>>4)))) = uint8(aO)
	aj = G
o:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2540(m)
	a = m.M
	goto g
a:
	b = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bJ
c:
	*(*int32)(unsafe.Add(a, uint32(u+f))) = A + e
	c = u
	n = f
	goto k
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(au)+int64(int32(19))))>>3))+uint32(_consts[86]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[12]))))
	Q = aw * 12
	j = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13])))
	bp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	if uint32(bp) <= uint32(j) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13]))) = j + x
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[15]))
	bs = 254
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(j)>>4)))) = uint8(bs)
	if x == bq {
		f = j
		goto a
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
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
	bo = Fn2510(m, bn, 33561962, h)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13]))) = i + w
	bh = *(*int32)(unsafe.Add(a, _consts[15]))
	bi = -2
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(i)>>4)))) = uint8(bi)
	if w == 0 {
		P = i
		goto d
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2559(m, aQ)
	a = m.M
I:
	if uint32(s) < 8193 {
		goto J
	}
	be = Fn2560(m, s, 0)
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
	bf = Fn2558(m, N)
	a = m.M
	if bf == 0 {
		goto v
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[12]))))
	O = N * 12
	i = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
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
	Fn2540(m)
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
	bI = Fn2510(m, bH, 33561962, k)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = k + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))) = l + y
	bB = *(*int32)(unsafe.Add(a, _consts[15]))
	bC = -2
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(l)>>4)))) = uint8(bC)
	if y == 0 {
		T = l
		goto e
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2559(m, aZ)
	a = m.M
Z:
	if uint32(t) < 8193 {
		goto aa
	}
	by = Fn2560(m, t, 0)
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
	bz = Fn2558(m, R)
	a = m.M
	if bz == 0 {
		goto M
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[12]))))
	S = R * 12
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13])))
	bA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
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
	b0 = Fn2538(m, aP, aO)
	a = m.M
	aj = b0
	goto o
}
func Fn2632(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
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
	bh = Fn2631(m, l0, b+168, b+164)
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
	br = Fn2499(m, b+128, 32, 33561699, an)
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
	Fn1691(m, ar, 0)
	a = m.M
	as = 1
	Fn1694(m, e, ar, as, as)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(e)))
	bf = Fn2699(m, bN, bM)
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
	bu = Fn2499(m, b+96, 24, 33561472, ay)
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
	aE = 33562135
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	L = 16
	aF = b + L
	by = m.G0
	N = by - L
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aF
	bz = Fn2499(m, b+64, 32, 33561500, aF)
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
	Fn1691(m, aH, 0)
	a = m.M
	aI = 1
	Fn1694(m, f, aH, aI, aI)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(f)))
	b0 = Fn2699(m, bV, bU)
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
	bC = Fn2499(m, b+128, 32, 33561693, b)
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
	aE = 33561767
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
