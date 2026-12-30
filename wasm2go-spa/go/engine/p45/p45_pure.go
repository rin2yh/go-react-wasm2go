package p45

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p44"
	"math"
	"unsafe"
)

func Fn70(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, J, b, e, f, K, g, j, L, q, r, s, N, O, P, Q int32
	var R, S, k, T, t, h, U, i, l, V, u, v, w, W, X, x int32
	var Y, Z, aa, ab, ac int32
	var d, ad, ae, af, ag, y, z, ah, ai, n, o, A, aj, ak, al, B int64
	var C, D, am, an, ao, ap, aq, E, F, ar, G, c, H, as, at, au int64
	var av, aw, ax, ay, az, aA, I int64
	var aB, aC, aD, aE, aF, aG, aH, aI float64
	p = 0
	d = 0
	J = m.G0
	b = J - 528
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(l3)))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ad == 7 {
		goto e
	}
	f = p
f:
	if f == 0 {
		g = p
		goto g
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = K
g:
	if g == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[1])))
	if int32(uint32(j)>>16) != g {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	q = e + L
	r = j & 65535
	s = r << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	aC = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aC
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	Fn779(m, b+464, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if P != 7 {
		goto i
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(aD) == 0 {
		goto c
	}
i:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn783(m, b+512, l1, b+224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	Fn2612(m, b+496, b+208, 72672, 1200608)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if aj != 1 {
		goto j
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(aE, float64(9)) != 0 {
		k = b + 480
		goto k
	}
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn2612(m, b+512, b+192, 94816, 1200680)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = b + 512
k:
	B = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	C = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn2612(m, b+416, b+176, 95376, 1290248)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	if base.I32_wrap_i64(D) != 7 {
		goto l
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto c
	}
l:
	t = 0
	aG = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if an == 7 {
		goto m
	}
	h = t
n:
	if h == 0 {
		i = t
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = U
o:
	if i == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(l)>>16) != i {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	u = e + V
	v = l & 65535
	w = v << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	aH = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aH
p:
	E = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	Fn2612(m, b+384, b+144, 87840, 1290392)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = e + l1
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	aI = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aI
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = Fn2579(m, Y+136, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(Z)
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn778(m, b+512, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto q
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
r:
	m.G0 = b + 528
	return
e:
	f = base.I32_trunc_sat_f64_u(aB)
	goto f
b:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	Fn1525(m, b+512, b+256, 98544, 1290176)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto h
	}
a:
	return
m:
	h = base.I32_trunc_sat_f64_u(aG)
	goto n
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	Fn1525(m, b+512, b+160, 98544, 1290320)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
q:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto r
}
func Fn82(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, ad, ae, j, k, af, l, n, ag, ah, o, f, ai, aj, ak, al int64
	var am, p, h, q, r, an, ao, g, ap, aq, ar, as, at, au, s, t int64
	var u, v, w, av, aw, x, ax, ay, y, az, aA, aB, aC, aD, aE, z int64
	var aF, aG, d, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, A, aR, aS int64
	var aT, b, aU, aV, aW, B, aX, aY, aZ, a0, a1, c, a2, a3, a4, C int32
	var a5, D, E, a6, a7, a8, a9, ba, F, bb, G, H, bc, bd, be, I int32
	var bf, J, K, bg, bh, bi, bj, bk, L, bl, N, O, bm, bn, bo, bp int32
	var bq, P, br, Q, R, bs, bt, e, bu, bv, bw, S, bx, T, U, by int32
	var bz, bA, bB, V, bC, W, X, bD, bE, bF, bG, bH, Y, bI, Z, aa int32
	var bJ, bK, bL, bM, bN int32
	var ab, bO, ac, bP, bQ, bR, bS, bT float64
	i = 0
	aT = m.G0
	b = aT - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	Fn2612(m, b+384, b+272, 90544, 1137680)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = ab
	if j != 1 {
		goto j
	}
	if base.F64_eq(ab, float64(-1)) != 0 {
		goto k
	}
j:
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	if base.I32_wrap_i64(k) == 0 {
		goto l
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	n = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	Fn1531(m, b+384, b+256, 90544, b+240, 1137752, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aW + l1
	bO = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bO
	o = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn1682(m, b+336, b+224, b+208, b+192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
k:
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	Fn2612(m, b+336, b+176, 90520, 1137824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+336))
	p = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = ac
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if base.I32_wrap_i64(p) != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto n
	}
m:
	if h == 0 {
		goto o
	}
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn1531(m, b+400, b+160, 90520, b+144, 1137896, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn1693(m, b+336, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
n:
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	c = a1 + l1
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = 0
	Fn84(m, b+336, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(h)
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2392)) = bP
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto b
	}
	a4 = 0
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	if C == a4 {
		goto b
	}
	if uint32(l1) < uint32(C) {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	D = int32(uint32(l1) >> 5)
	E = a5 + D&134217472 + D&224
	ar = *(*int64)(unsafe.Add(a, uint32(E)))
	as = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(as^-1) == 0 {
		goto b
	}
p:
	a6 = *(*int32)(unsafe.Add(a, _consts[12]))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(l1)>>9)))) = uint8(a7)
b:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	Fn2612(m, b+336, b+96, 69792, 1139192)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Fn100(m, l0, l1, b+80, b+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = bQ
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto c
	}
	ba = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	if F == ba {
		goto c
	}
	if uint32(l1) < uint32(F) {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	G = int32(uint32(l1) >> 5)
	H = bb + G&134217472 + G&224
	av = *(*int64)(unsafe.Add(a, uint32(H)))
	aw = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aw^-1) == 0 {
		goto c
	}
q:
	bc = *(*int32)(unsafe.Add(a, _consts[12]))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(l1)>>9)))) = uint8(bd)
c:
	bR = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+2584)) = bR
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2592)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto d
	}
	be = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	if I == be {
		goto d
	}
	if uint32(l1) < uint32(I) {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, _consts[11]))
	J = int32(uint32(l1) >> 5)
	K = bf + J&134217472 + J&224
	ax = *(*int64)(unsafe.Add(a, uint32(K)))
	ay = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ay^-1) == 0 {
		goto d
	}
r:
	bg = *(*int32)(unsafe.Add(a, _consts[12]))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(l1)>>9)))) = uint8(bh)
d:
	bi = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(bi)
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = y
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = y
	bk = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	if L == bk {
		goto g
	}
	if uint32(l1) < uint32(L) {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, _consts[11]))
	N = int32(uint32(l1) >> 5)
	O = bl + N&134217472 + N&224
	az = *(*int64)(unsafe.Add(a, uint32(O)))
	aA = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if az&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aA^-1) == 0 {
		goto g
	}
s:
	bm = *(*int32)(unsafe.Add(a, _consts[12]))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(l1)>>9)))) = uint8(bn)
g:
	bo = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = 0
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	Fn71(m, b+400, b+48, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = bS
	z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto e
	}
	bq = 0
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	if P == bq {
		goto e
	}
	if uint32(l1) < uint32(P) {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = int32(uint32(l1) >> 5)
	R = br + Q&134217472 + Q&224
	aF = *(*int64)(unsafe.Add(a, uint32(R)))
	aG = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aG^-1) == 0 {
		goto e
	}
t:
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(l1)>>9)))) = uint8(bt)
e:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3536)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+3472)) = uint8(e)
	bu = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+2608)) = uint8(e)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+3528)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+3464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	bv = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3392)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(c)+3384)) = d
	bw = 0
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	if S == bw {
		goto h
	}
	if uint32(l1) < uint32(S) {
		goto u
	}
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	T = int32(uint32(l1) >> 5)
	U = bx + T&134217472 + T&224
	aH = *(*int64)(unsafe.Add(a, uint32(U)))
	aI = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aI^-1) == 0 {
		goto h
	}
u:
	by = *(*int32)(unsafe.Add(a, _consts[12]))
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(l1)>>9)))) = uint8(bz)
h:
	bA = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(c)+2104)) = 0
	bB = 0
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	if V == bB {
		goto i
	}
	if uint32(l1) < uint32(V) {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, _consts[11]))
	W = int32(uint32(l1) >> 5)
	X = bC + W&134217472 + W&224
	aJ = *(*int64)(unsafe.Add(a, uint32(X)))
	aK = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aK^-1) == 0 {
		goto i
	}
v:
	bD = *(*int32)(unsafe.Add(a, _consts[12]))
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(l1)>>9)))) = uint8(bE)
i:
	bF = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = 0
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	Fn129(m, b+336, l1, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	bT = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(c)+2616)) = bT
	A = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(c)+2624)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto f
	}
	bH = 0
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	if Y == bH {
		goto f
	}
	if uint32(l1) < uint32(Y) {
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = int32(uint32(l1) >> 5)
	aa = bI + Z&134217472 + Z&224
	aR = *(*int64)(unsafe.Add(a, uint32(aa)))
	aS = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aS^-1) == 0 {
		goto f
	}
w:
	bJ = *(*int32)(unsafe.Add(a, _consts[12]))
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(l1)>>9)))) = uint8(bK)
f:
	Fn415(m, b+336, l1)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		m.G0 = b + 416
		return
	}
a:
	return
o:
	Fn2501(m, 42, 67560)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2501(m, 42, 67560)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, S, T, U, V, W, X, n, Y, Z, aa, o, e, p, q, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, r, au, av, aw, s, f, t, u, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, v, w, aG, aH, aI, aJ, aK, aL, aM, aN, j, aO, x int64
	var aP, aQ, aR, aS, y, aT, aU, aV, aW, aX, z, A, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, B int64
	var a6, b, a7, a8, C, h, a9, ba, c, D, k, bb, bc, bd, E, be int32
	var bf, bg, bh, F, i, bi, bj, d, G, l, bk, bl, bm, H, bn, bo int32
	var bp, bq, I, J, br, bs, K, bt, bu, bv int32
	var bw, bx, L, N, by, bz, O, P, Q, R, bA float64
	g = 0
	a6 = m.G0
	b = a6 - 560
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	Fn2612(m, b+544, b+416, 97256, 1432664)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Fn2612(m, b+480, b+400, 110912, 1432736)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	C = base.I32_wrap_i64(n)
	if C != 33 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	h = b + 464
	a9 = 0
	ba = m.G0
	c = ba - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(b+384)))
	k = D + base.I32_trunc_sat_f64_u(bw)
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb == a9 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bc != 0 {
		goto j
	}
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
c:
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ab
	E = base.I32_wrap_i64(q)
	if E == 33 {
		goto k
	}
	if E != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
f:
	m.G0 = c + 48
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	be = Fn2593(m, b+368, 7560, 8)
	a = m.M
	N = base.F64_convert_i32_s(be)
m:
	if base.F64_eq(N, float64(0)) != 0 {
		goto n
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	Fn2612(m, b+512, b+352, 110912, 1432808)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	Fn1689(m, b+480, b+336, b+320, b+304, b+288)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
n:
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	Fn2612(m, b+480, b+272, 110872, 1432880)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = au
	F = base.I32_wrap_i64(r)
	if F != 33 {
		goto o
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	i = b + 448
	bi = 0
	bj = m.G0
	d = bj - 48
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(b+256)))
	l = G + base.I32_trunc_sat_f64_u(by)
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk == bi {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bl != 0 {
		goto q
	}
p:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
d:
	u = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	ax = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	H = base.I32_wrap_i64(u)
	if H == 33 {
		goto r
	}
	if H != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665034322607079424
g:
	m.G0 = d + 48
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	bn = Fn2593(m, b+240, 7560, 8)
	a = m.M
	P = base.F64_convert_i32_s(bn)
t:
	if base.F64_eq(P, float64(0)) != 0 {
		goto u
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	Fn2612(m, b+480, b+224, 110872, 1432952)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	Fn1689(m, b+480, b+208, b+192, b+176, b+160)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
u:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn2612(m, b+480, b+144, 97256, 1433024)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if j != 1 {
		goto v
	}
	if x != 1 {
		goto b
	}
	if base.F64_ne(R, Q) != 0 {
		goto b
	}
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 560
	return
a:
	return
h:
	if C == 6 {
		goto w
	}
	L = float64(0)
x:
	N = L
	goto m
j:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(D+bd)))
	if e == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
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
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto f
k:
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bx = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bx))
	goto f
w:
	L = float64(1)
	goto x
o:
	if F == 6 {
		goto y
	}
	O = float64(0)
z:
	P = O
	goto t
q:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = *(*int64)(unsafe.Add(a, uint32(G+bm)))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		Fn2482(m, d+32, f)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(i))) = 4665051914793123840
	goto g
r:
	ay = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = az
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 195
	bz = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bz))
	goto g
y:
	O = float64(1)
	goto z
b:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bs + l1
	bA = *(*float64)(unsafe.Add(a, uint32(K)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bA
	y = int64(*(*uint8)(unsafe.Add(a, uint32(K)+3312)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn2612(m, b+480, b+96, 67448, 1433096)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	Fn2612(m, b+496, b+80, 97256, 1433168)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn2439(m, b+480, b+64, b+48, b+32, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto e
v:
	I = base.I32_wrap_i64(x)
	J = base.I32_wrap_i64(j)
	if J&-129 != 67 {
		goto A
	}
	if I&-129 == 67 {
		goto B
	}
A:
	if J != I {
		goto b
	}
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(Q) {
		goto b
	}
	goto e
B:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	br = Fn2594(m, b+128, b+112)
	a = m.M
	if br != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, h, i, e, j, k, N, O, l, P, Q, R, S, T, U, V int64
	var n, W, X, o, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, p int64
	var au, b, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, d, aG, q int32
	var aH, r, s, aI, aJ, aK, aL, aM, t, aN, u, v, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, w, x float64
	c = 0
	au = m.G0
	b = au - 592
	m.G0 = b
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
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto g
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	Fn1531(m, b+480, b+384, 106888, b+368, 1321784, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	Fn2612(m, b+480, b+352, 107016, 1321856)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if ay != 7 {
		goto h
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(aY) == 0 {
		goto b
	}
h:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	Fn2612(m, b+576, b+336, 68920, 1321928)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aA != 1 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
j:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_add(aZ, float64(1))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto k
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Fn1531(m, b+480, b+304, 68920, b+288, 1322000, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	Fn986(m, b+560, b+272, b+256, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aF + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = a0
	k = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	aG = 0
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	if q == aG {
		goto c
	}
	if uint32(l1) < uint32(q) {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
	r = int32(uint32(l1) >> 5)
	s = aH + r&134217472 + r&224
	N = *(*int64)(unsafe.Add(a, uint32(s)))
	O = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if N&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(O^-1) == 0 {
		goto c
	}
l:
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(l1)>>9)))) = uint8(aJ)
c:
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn1713(m, b+480, b+224, b+208, b+192)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = 0
	aM = 0
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	if t == aM {
		goto e
	}
	if uint32(l1) < uint32(t) {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	u = int32(uint32(l1) >> 5)
	v = aN + u&134217472 + u&224
	U = *(*int64)(unsafe.Add(a, uint32(v)))
	V = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if U&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(V^-1) == 0 {
		goto e
	}
m:
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(l1)>>9)))) = uint8(aP)
e:
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a2
	if n != 6 {
		goto n
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Fn1507(m, b+400, b+112)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(o+-1) {
		goto o
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+400))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto d
	}
f:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn1693(m, b+480, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 592
	return
k:
	Fn2501(m, 42, 67560)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2501(m, 42, 67560)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	Fn989(m, b+480, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
n:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	Fn2612(m, b+496, b+176, 67040, 1478240)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	Fn1682(m, b+480, b+160, b+144, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	Fn2612(m, b+512, b+80, 67040, 1323728)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn1682(m, b+480, b+64, b+48, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
o:
	if o == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aQ = Fn2487(m, b+96)
	a = m.M
	if aQ == 0 {
		goto f
	}
	goto d
	goto d
}
func Fn145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, aa, ab, s, ac, ad, t, ae, af, ag, u, ah, ai, v, aj int64
	var ak, w, al, am, x, y, z, A, B, an, ao, ap, C int64
	var aq, b, ar, c, D, h, as, at, E, F, au, av, aw, ax, ay, az int32
	var G, H, aA, I, J, aB, aC, aD int32
	var i, j, K, L, aE, e, N, l, O, aF, aG, aH, n, o, P, Q float64
	var aI, f, R, p, S, T, aJ, g, U, q, V, W, k, X, aK, Y float64
	var Z, aL, aM, aN float64
	d = 0
	aq = m.G0
	b = aq - 320
	m.G0 = b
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
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ar + l1
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = i
	r = base.I64_extend_i32_u(h) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	j = base.F64_convert_i32_u(l1)
	if uint32(D) < uint32((h+-1)&255) {
		goto h
	}
	K = float64(0)
	if base.F64_gt(i, K)|base.F64_lt(i, K) != 1 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = i
	if uint32((h+-1)&255) < 2 {
		o = i
		goto e
	}
	if h&255 == 0 {
		goto d
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ax = Fn2487(m, b+144)
	a = m.M
	if ax == 0 {
		goto d
	}
f:
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	Q = *(*float64)(unsafe.Add(a, uint32(c)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Q
	if u == 1 {
		f = Q
		goto j
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn1001(m, b+304, b+96)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+304))
	f = aI
j:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
l:
	if H&134217727 != 0 {
		k = float64(0)
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = j
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	T = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = T
	if v == 1 {
		g = T
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	Fn1001(m, b+304, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	g = aJ
n:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
p:
	if J&134217727 != 0 {
		goto q
	}
	W = float64(1)
r:
	k = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	X = float64(0)
	if base.F64_gt(k, X)|base.F64_lt(k, X) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	aK = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.B2i32(aB == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aK) == 0))
s:
	w = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(w+-1) {
		goto t
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto b
	}
g:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 320
	return
d:
	ay = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = j
	goto f
e:
	P = float64(0)
	if base.F64_gt(o, P)|base.F64_lt(o, P) == 1 {
		goto f
	}
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	L = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = L
	if s == 1 {
		e = L
		goto u
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn1001(m, b+304, b+128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = aE
u:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	if au != 1 {
		goto x
	}
	aF = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	if base.F64_eq(aF, base.F64_convert_i32_u(F&4194048)) != 0 {
		n = float64(0)
		goto y
	}
x:
	aG = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = j
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn2612(m, b+208, b+112, 69792, 1364192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+208))
	n = base.F64_convert_i32_u(base.B2i32(aw != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0))
y:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = n
	o = n
	goto e
h:
	if h&255 == 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	as = Fn2487(m, b+160)
	a = m.M
	if as != 0 {
		goto i
	}
	goto c
a:
	return
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		E = 0
		goto z
	}
	N = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), N)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto A
	}
	O = l
B:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
z:
	F = E
	goto w
A:
	O = base.F64_add(l, N)
	goto B
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		G = 0
		goto C
	}
	R = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), R)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto D
	}
	S = p
E:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
C:
	H = G
	goto l
D:
	S = base.F64_add(p, R)
	goto E
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		I = 0
		goto F
	}
	U = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), U)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto G
	}
	V = q
H:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
F:
	J = I
	goto p
G:
	V = base.F64_add(q, U)
	goto H
q:
	W = float64(0)
	goto r
b:
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	aL = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	aM = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aL
	aN = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aN
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn143(m, b+304, l1, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
t:
	if w == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	aC = Fn2487(m, b+64)
	a = m.M
	if aC != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, W, X, q, f, r, Y, j, s, k, Z, aa, g, ab, ac int64
	var ad, ae, t, u, v, af, ag, w, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, x, l, y, z, au, av, A int64
	var aw, b, ax, c, B, ay, az, aA, h, aB, aC, aD, aE, C, aF, D int32
	var aG, E, F, aH, aI, aJ, aK, aL, G, aM, H, I, aN, aO, aP, J int32
	var K, aQ, aR, aS, aT, aU, aV int32
	var L, aW, N, n, O, P, aX, Q, o, R, S, aY, e, T, p, U float64
	var aZ, V, a0 float64
	d = 0
	aw = m.G0
	b = aw - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	c = ax + l1
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if ay != 1 {
		goto j
	}
	L = float64(0)
	aW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if base.F64_eq(aW, L) != 0 {
		n = L
		goto k
	}
j:
	Fn248(m, b+352, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = N
	if 2 <= uint64(i+-1) {
		goto l
	}
	n = N
k:
	O = float64(0)
	if base.F64_gt(n, O)|base.F64_lt(n, O) == 1 {
		goto d
	}
	h = 0
c:
	aX = *(*float64)(unsafe.Add(a, uint32(c)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aX
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn1693(m, b+320, b+176, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	Q = *(*float64)(unsafe.Add(a, uint32(c)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Q
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	if j != s {
		goto m
	}
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto n
	}
m:
	k = j
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn2612(m, b+368, b+144, 4208, 1142432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	o = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn93(m, b+256, l1, b+128, b+112)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+256))
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if t != 1 {
		goto f
	}
	if base.F64_ne(R, float64(0)) != 0 {
		goto f
	}
	if k == 0 {
		goto o
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn1531(m, b+368, b+96, 4208, b+80, 1262024, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	C = base.I32_wrap_i64(w)
	switch C {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
r:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	Fn1531(m, b+368, b+64, 4208, b+48, 1262096, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	if base.I32_wrap_i64(g) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = S
	if uint32(C) < 3 {
		goto b
	}
	aL = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	if G == aL {
		goto b
	}
	if uint32(l1) < uint32(G) {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	H = int32(uint32(l1) >> 5)
	I = aM + H&134217472 + H&224
	an = *(*int64)(unsafe.Add(a, uint32(I)))
	ao = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if an&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ao^-1) == 0 {
		goto b
	}
s:
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(l1)>>9)))) = uint8(aO)
b:
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	x = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	l = x & 4294967295
	if l != 7 {
		k = l
		goto e
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		k = l
		goto e
	}
n:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	if aR != 1 {
		goto h
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if base.F64_eq(V, float64(0))|base.F64_eq(V, float64(5)) == 0 {
		goto h
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn91(m, b+368, l1, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if aT != 1 {
		goto t
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if base.F64_eq(a0, float64(0)) != 0 {
		goto u
	}
t:
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = 0
u:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 384
	return
d:
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	P = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = P
	h = base.B2i32(q != 1) | base.F64_ne(P, float64(0))
	goto c
l:
	if i != 0 {
		goto v
	}
	h = 0
	goto c
a:
	return
v:
	W = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	aA = Fn2487(m, b+192)
	a = m.M
	if aA != 0 {
		goto d
	}
	h = 0
	goto c
o:
	Fn2501(m, 42, 67560)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	if h != 0 {
		goto w
	}
	if t == 1 {
		e = R
		goto x
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	Fn1001(m, b+368, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = aY
x:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
z:
	if K&3 == 0 {
		goto b
	}
w:
	aQ = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 4607182418800017408
	goto b
p:
	Fn2501(m, 42, 67560)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2352)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+2344)) = o
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto g
	}
	aF = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	if D == aF {
		goto i
	}
	if uint32(l1) < uint32(D) {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	E = int32(uint32(l1) >> 5)
	F = aG + E&134217472 + E&224
	ah = *(*int64)(unsafe.Add(a, uint32(F)))
	ai = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if ah&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ai^-1) == 0 {
		goto i
	}
A:
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(l1)>>9)))) = uint8(aI)
i:
	goto g
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		J = 0
		goto B
	}
	T = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), T)), e)
	if base.F64_lt(p, float64(0)) != 0 {
		goto C
	}
	U = p
D:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
B:
	K = J
	goto z
C:
	U = base.F64_add(p, T)
	goto D
}
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, ab, ac, p, ad, ae, af, q, ag, ah, r, s, t, ai, aj int64
	var ak, u, al, am, an, ao, ap, aq, ar, as, j, v, w, at, au, av int64
	var aw, g, ax, ay, x, y, z, az, aA, aB, h, A, B, C, D, aC int64
	var aD, E int64
	var aE, b, f, F, G, k, i, aF, aG, aH, aI, c, aJ, H, aK, I int32
	var aL, e, aM, J, aN, K, L, aO, aP, aQ, N, aR, aS, aT, O, aU int32
	var aV, P, l, aW, aX, aY, aZ, a0, a1, n, Q, a2, R, a3, a4, S int32
	var T, a5, a6, a7, a8 int32
	var a9, ba, U, V, bb, W, bc, bd, X, be, bf, Y, Z, aa, bg float64
	d = 0
	aE = m.G0
	b = aE - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[48]))))
	k = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	if uint32(aF) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))) = i + G
	aG = *(*int32)(unsafe.Add(a, _consts[51]))
	aH = 37
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(i)>>4)))) = uint8(aH)
	c = i
i:
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aJ+c))) = l1
	H = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aK + c + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(H)
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aL+c)+4)) = 1
	e = f + c
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a9
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto d
	}
	aM = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if J == aM {
		goto d
	}
	if uint32(c) < uint32(J) {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	K = int32(uint32(c) >> 5)
	L = aN + K&134217472 + K&224
	ab = *(*int64)(unsafe.Add(a, uint32(L)))
	ac = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if ab&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ac^-1) == 0 {
		goto d
	}
j:
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>9)))) = uint8(aP)
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	N = f + aQ
	ba = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ba
	p = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	Fn1683(m, b+352, b+304, b+288)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(q+-1) {
		goto k
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+352))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto e
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 512
	return
h:
	aI = Fn2503(m, G, 37)
	a = m.M
	c = aI
	goto i
a:
	return
f:
	Fn2501(m, 42, 68376)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	O = f + aT
	bb = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bb
	t = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1685(m, b+496, b+256, b+240, b+224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	P = f + aV
	W = *(*float64)(unsafe.Add(a, uint32(P)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = W
	l = int32(*(*uint8)(unsafe.Add(a, uint32(P)+832)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(l)
	if l == 0 {
		goto f
	}
	if l != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto f
	}
l:
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	aX = Fn2579(m, aW+691, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aX)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	Fn1700(m, b+496, b+208, b+192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	Fn2612(m, b+496, b+176, 72672, 1315016)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if aq != 1 {
		goto m
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(bc, float64(9)) != 0 {
		n = l2
		goto n
	}
m:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn2612(m, b+400, b+160, 94816, 1315088)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = b + 400
n:
	j = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	v = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	if base.I32_wrap_i64(j) != 7 {
		goto g
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Q = base.I32_trunc_sat_f64_u(bd)
	if Q != 0 {
		goto g
	}
	if Q != 0 {
		goto o
	}
	X = float64(1)
p:
	g = 2
	Y = X
q:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	if 1 < uint64(g+-1) {
		goto r
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+416))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto c
	}
	goto b
k:
	if q == 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	aS = Fn2487(m, b+272)
	a = m.M
	if aS != 0 {
		goto b
	}
	goto e
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	R = f + a2
	w = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[53]))))
	be = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	Fn1683(m, b+496, b+144, b+128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = aw
	Y = bf
	goto q
o:
	X = float64(0)
	goto p
c:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	T = f + S
	bg = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bg
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	z = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn1685(m, b+496, b+96, b+80, b+64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	A = 4680936559279603712
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	Fn279(m, b+480, a6, b+48, b+32, b+16, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
r:
	if g == 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	a4 = Fn2487(m, b+112)
	a = m.M
	if a4 != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, G, H, I, J, j, k, K, L, N, l, O, P, n, Q, R int64
	var e, o, S, p, q, T, U, V, r, W, X, s, Y, t, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, u int64
	var am, b, f, c, an, ao, g, ap, aq, ar, v, as, at, au, h, av int32
	var aw, ax, ay, az, w, aA, aB, aC, x, aD, y, aE, aF int32
	var i, z, A, aG, B, aH, aI, C, D, aJ, E, aK, F, aL, aM, aN float64
	var aO float64
	d = 0
	am = m.G0
	b = am - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l2
	an = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = d
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	Fn404(m, b+368, l2, b+224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto g
	}
	z = float64(0)
	if base.F64_gt(i, z)|base.F64_lt(i, z) != 1 {
		goto c
	}
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
i:
	m.G0 = b + 384
	return
a:
	return
c:
	A = *(*float64)(unsafe.Add(a, uint32(c)+72))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = A
	if j != 72 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(A))))
	v = 0
	B = base.F64_convert_i32_u(aq)
k:
	if v != 0 {
		goto d
	}
	if base.F64_ne(B, float64(0)) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
l:
	E = *(*float64)(unsafe.Add(a, uint32(c)+56))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = E
	if p != 72 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(E))))
	w = 0
	F = base.F64_convert_i32_u(ay)
n:
	if w != 0 {
		goto e
	}
	if base.F64_ne(F, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
o:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	t = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	if base.I32_wrap_i64(t) != 7 {
		goto p
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto b
	}
p:
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	aM = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aM
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn2612(m, b+304, b+96, 71064, 1092248)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ac == 1 {
		x = b + 304
		goto q
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn1001(m, b+368, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	x = b + 368
q:
	aN = *(*float64)(unsafe.Add(a, uint32(x)))
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if af == 1 {
		y = l5
		goto r
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn1001(m, b+352, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	y = b + 352
r:
	aO = *(*float64)(unsafe.Add(a, uint32(y)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn406(m, b+368, l2, b+48, base.F64_sub(aN, aO))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
g:
	if g&255 == 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	ap = Fn2487(m, b+208)
	a = m.M
	if ap != 0 {
		goto b
	}
	goto c
j:
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn1690(m, b+368, b+192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+376))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+368))
	v = base.B2i32(N != 1)
	B = aG
	goto k
d:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Fn1683(m, b+272, b+176, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if at != 7 {
		goto s
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto l
	}
s:
	au = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4607182418800017408
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	aI = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto t
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto b
	}
f:
	aw = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4607182418800017408
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aJ
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	Fn1693(m, b+320, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
t:
	if h&255 == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	av = Fn2487(m, b+32)
	a = m.M
	if av != 0 {
		goto b
	}
	goto f
m:
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn1690(m, b+368, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+376))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	w = base.B2i32(V != 1)
	F = aK
	goto n
e:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	W = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	Fn1683(m, b+240, b+128, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto o
h:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto i
}
func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, l, n, E, F, o, p, G, H, I, J, K, q, L, N, r int64
	var O, P, Q, R, S, f, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, s, t, aj, u, ak, al, am, v, w, h int64
	var x, an, ao, ap, y int64
	var aq, b, i, d, ar, as, at, au, av, aw, j, z, g, A, k, ax int32
	var ay, az, B, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, e, C, aL, D, aM float64
	c = 0
	aq = m.G0
	b = aq - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	aI = *(*float64)(unsafe.Add(a, uint32(d)+24))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aI
	if l == c {
		goto h
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	o = 4679447270779781120
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	Fn1531(m, b+416, b+256, 68536, b+240, 1466288, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aJ
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	aK = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	if p == 0 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn1531(m, b+448, b+224, 4392, b+208, 1466360, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = float64(0)
j:
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = C
	if q != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	at = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(C))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(at)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if O != r {
		goto m
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_lt(e, aL) != 0 {
		goto e
	}
n:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto o
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
p:
	m.G0 = b + 464
	return
h:
	Fn2501(m, 42, 67560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	Fn2501(m, 42, 67560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn1690(m, b+400, b+192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
e:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = e
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = D
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(j)
	if j != 72 {
		goto q
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto f
	}
	g = base.I32_trunc_sat_f64_u(e)
r:
	if 2147483646 < uint32(g) {
		goto g
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto g
	}
	A = base.I32_trunc_sat_f64_u(D)
	k = i + A
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ax) <= uint32(g) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ay) <= uint32(g) {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+az+g<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	if base.I32_wrap_i64(t) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(A)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn1583(m, b+336, b+48, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	aM = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aM
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn1682(m, b+448, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto j
m:
	P = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	av = Fn2606(m, b+176, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != -1 {
		goto n
	}
	goto e
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	goto c
q:
	if j&127 != 67 {
		goto u
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn1086(m, b+448, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	goto d
f:
	if base.F64_gt(e, float64(0)) != 0 {
		goto v
	}
	z = 0
w:
	g = z
	goto r
v:
	z = -1
	goto w
g:
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn1683(m, b+352, b+80, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
s:
	if f&4398046511104 != 0 {
		B = b + 448
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
u:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn1683(m, b+448, b+144, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	goto d
o:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto p
}
func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, l, n, H, I, o, p, J, K, L, N, q, O, P, r, s int64
	var Q, R, S, T, g, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, t, u, ak, v, al, am, an, w, x, e, ao int64
	var ap, y int64
	var aq, b, i, f, ar, as, at, au, av, aw, j, z, h, A, k, ax int32
	var ay, az, B, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, d, C, D, E, F, G float64
	c = 0
	aq = m.G0
	b = aq - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	aI = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aI
	if l == c {
		goto h
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	o = 4679448370291408896
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	Fn1531(m, b+384, b+256, 68536, b+240, 1466432, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	p = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	aJ = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aJ
	if p == 0 {
		goto i
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	Fn1531(m, b+432, b+224, 68584, b+208, 1466504, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	d = float64(0)
j:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	C = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	if q != 72 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(C))))
	E = base.F64_convert_i32_u(at)
l:
	if base.F64_lt(d, E) != 0 {
		goto e
	}
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto n
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
o:
	m.G0 = b + 448
	return
h:
	Fn2501(m, 42, 67560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	Fn2501(m, 42, 67560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = F
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(j)
	if j != 72 {
		goto p
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto f
	}
	h = base.I32_trunc_sat_f64_u(d)
q:
	if 2147483646 < uint32(h) {
		goto g
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto g
	}
	A = base.I32_trunc_sat_f64_u(F)
	k = i + A
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ax) <= uint32(h) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ay) <= uint32(h) {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+az+h<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	if base.I32_wrap_i64(u) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(A)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn1583(m, b+336, b+48, h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
s:
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	Fn1682(m, b+432, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	G = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l4))) = G
	d = G
	goto j
t:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	av = Fn2606(m, b+176, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != -1 {
		goto m
	}
	goto e
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn1690(m, b+432, b+192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+432))
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = D
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	if r != s {
		goto t
	}
	E = D
	goto l
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	goto c
p:
	if j&127 != 67 {
		goto u
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn1086(m, b+432, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	goto d
f:
	if base.F64_gt(d, float64(0)) != 0 {
		goto v
	}
	z = 0
w:
	h = z
	goto q
v:
	z = -1
	goto w
g:
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn1683(m, b+352, b+80, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
r:
	if g&4398046511104 != 0 {
		B = b + 432
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
u:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn1683(m, b+432, b+144, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	goto d
n:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto o
}
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, O, P, Q, R, S, k, q, g, r, s, T, U, t, u, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, v, w, e, x, af, ag, ah int64
	var ai, y, aj, z, A, ak, al, am, an, ao, ap, aq, ar, l, as, at int64
	var B, C, D, E, au, av, h, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH int64
	var aI, b, n, aJ, aK, F, aL, aM, aN, aO, G, aP, aQ, d, H, o int32
	var aR, aS, aT, aU, aV, aW, I, aX, aY, aZ, J, K, p, i, a0, a1 int32
	var a2, a3, f, L, a4, j, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, N float64
	_, _ = aP, aU
	c = 0
	aI = m.G0
	b = aI - 656
	m.G0 = b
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
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	n = base.I32_wrap_i64(O)
	if uint32(n+-80) < 12 {
		g = c
		goto c
	}
	if n == 72 {
		g = 0
		goto c
	}
	if n == 195 {
		g = 0
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	Fn1512(m, b+640, b+368)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	Fn2582(m, b+352)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+640))
	F = base.I32_trunc_sat_f64_u(bd)
	k = *(*int64)(unsafe.Add(a, uint32(b)+648))
	q = k & 4294967295
	if q != 0 {
		goto d
	}
	if F != 0 {
		goto d
	}
	g = k
c:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	Fn1683(m, b+608, b+304, b+288)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn1683(m, b+592, b+272, b+256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	G = 0
	v = g
f:
	if v != 0 {
		goto g
	}
	if G == 0 {
		goto h
	}
g:
	aP = 0
	aQ = m.G0
	d = aQ - 16
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, _consts[54]))
	o = H + base.I32_trunc_sat_f64_u(be)
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aR) < 5 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 4 < uint32(aS) {
		goto j
	}
i:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = w
b:
	aU = 0
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[55])) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[54])) = ag
	m.G0 = d + 16
	ah = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	Fn983(m, b+448, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aW + l1
	bf = *(*float64)(unsafe.Add(a, uint32(I)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bf
	y = int64(*(*uint8)(unsafe.Add(a, uint32(I)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn2612(m, b+544, b+224, 70472, 1317968)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	Fn1682(m, b+576, b+208, b+192, b+176)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 2
	J = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[48]))))
	p = J * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	if uint32(a0) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = i + K
	a1 = *(*int32)(unsafe.Add(a, _consts[51]))
	a2 = 72
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(i)>>4)))) = uint8(a2)
	f = i
l:
	L = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	j = a4 + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	ao = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn2575(m, f, 0, b+160)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn2612(m, b+448, b+144, 69792, 1318040)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	N = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = N
	if l == 0 {
		goto m
	}
	if l != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto e
	}
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	B = 4678165789977608192
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn1378(m, b+528, b+128, b+112, b+96)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn1682(m, b+512, b+80, b+64, b+48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if a9 == 0 {
		goto n
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	Fn1531(m, b+496, b+32, 69792, b+16, 1318112, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
e:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	Fn2578(m, f, 1, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = b + 656
	return
d:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	Fn1088(m, b+608, b+336)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	Fn1088(m, b+592, b+320)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		G = base.B2i32(q == 0) | base.B2i32(F != 0)
		v = k
		goto f
	}
a:
	return
j:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(H+aT)+32))
	if e == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(d))) = x
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, d, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
k:
	a3 = Fn2503(m, K, 72)
	a = m.M
	f = a3
	goto l
n:
	Fn2501(m, 42, 67560)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, S, T, U, V, W, X, o, p, Y, Z, aa, ab, ac, q, ad int64
	var ae, af, ag, ah, r, ai, aj, s, ak, al, am, an, ao, t, u, ap int64
	var aq, ar, as, at, v, au, av, aw, ax, ay, w, x, az, aA, aB, aC int64
	var aD, y, aE, aF, aG, aH, aI int64
	var aJ, b, aK, aL, aM, z, i, aN, aO, aP, A, B, C, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, D, E, F, aY, g, aZ, a0, G, H, I, a1 int32
	var h int32
	var j, J, d, K, k, L, N, a2, a3, a4, e, O, l, P, f, Q float64
	var n, R float64
	c = 0
	aJ = m.G0
	b = aJ - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK == 0 {
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	Fn1531(m, b+512, b+336, 30856, b+320, 1129616, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aM + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	j = *(*float64)(unsafe.Add(a, uint32(z)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto h
	}
	J = float64(0)
	if base.F64_gt(j, J)|base.F64_lt(j, J) != 1 {
		goto b
	}
i:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	Fn2612(m, b+512, b+288, 87824, 1129760)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+512))
	r = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l4))) = N
	if base.I32_wrap_i64(r) != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto k
	}
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	Fn2612(m, b+512, b+272, 30856, 1129832)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	s = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l4))) = a2
	if s != 1 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ak != 1 {
		goto c
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_lt(a3, a4) != 0 {
		goto d
	}
	g = l4
e:
	ax = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	h = b + 496
f:
	aH = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	m.G0 = b + 528
	return
g:
	Fn2501(m, 42, 67560)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	p = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn1139(m, b+480, b+64, b+48, -1554927784)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aa == 1 {
		A = b + 480
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn1001(m, b+512, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	A = b + 512
l:
	d = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
n:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(C | 1048576)
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1531(m, b+496, b+16, 32800, b, 1129688, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = l3
	goto f
h:
	if i&255 == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	aN = Fn2487(m, b+304)
	a = m.M
	if aN != 0 {
		goto i
	}
	goto b
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		B = 0
		goto o
	}
	K = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), K)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto p
	}
	L = k
q:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
o:
	C = B
	goto n
p:
	L = base.F64_add(k, K)
	goto q
k:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	x = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn1139(m, b+464, b+144, b+128, -1554927784)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aB == 1 {
		G = b + 464
		goto r
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	Fn1001(m, b+352, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	G = b + 352
r:
	f = *(*float64)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
t:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(I | 134217730)
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	Fn1531(m, b+512, b+96, 32800, b+80, 1129976, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	h = l3
	goto f
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	Fn1139(m, b+464, b+224, b+208, -1554927784)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if ar == 1 {
		D = b + 464
		goto u
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	Fn1001(m, b+512, b+192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	D = b + 512
u:
	e = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
w:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(F | 2)
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1531(m, b+480, b+176, 32800, b+160, 1129904, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = l3
	goto e
c:
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	aU = Fn2606(m, b+256, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != -1 {
		g = l4
		goto e
	}
	goto d
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		E = 0
		goto x
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto y
	}
	P = l
z:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
x:
	F = E
	goto w
y:
	P = base.F64_add(l, O)
	goto z
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		H = 0
		goto A
	}
	Q = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Q)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto B
	}
	R = n
C:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
A:
	I = H
	goto t
B:
	R = base.F64_add(n, Q)
	goto C
}
func Fn555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, s, ab, e, v, ac, ad, ae, f, af, ag, ah, ai, aj, ak, w int64
	var al, x, am, an, y, ao, ap, aq, ar, z, as, at, au, A, av, aw int64
	var ax, g, B, C, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, h int64
	var aJ, aK, aL, aM, aN int64
	var aO, b, D, i, aP, aQ, E, aR, F, G, t, j, aS, aT, aU, aV int32
	var k, aW, aX, l, H, I, J, aY, n, o, aZ, a0, a1, a2, K, a3 int32
	var L, N, u, p, a4, a5, a6, a7, q, a8, a9, r, O, P, Q, d int32
	var R, S, ba, bb, bc, bd, be int32
	var T, bf, bg, bh, bi, U, bj, V, W, X, Y, Z, aa, bk, bl float64
	c = 0
	aO = m.G0
	b = aO - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s == c {
		goto d
	}
	if s != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto d
	}
g:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	i = D + l1
	bf = *(*float64)(unsafe.Add(a, uint32(i)+72))
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(i)+80)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	bg = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bg
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bf
	v = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	Fn1682(m, b+464, b+320, b+304, b+288)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	af = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	Fn1682(m, b+416, b+272, b+256, b+240)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+416))
	n = D
	U = bh
	w = aj
h:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l4))) = U
	o = n + l1
	al = int64(*(*uint8)(unsafe.Add(a, uint32(o)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	bj = *(*float64)(unsafe.Add(a, uint32(o)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bj
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(x+-1) {
		goto i
	}
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto c
	}
b:
	au = int64(*(*uint8)(unsafe.Add(a, uint32(o)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	bk = *(*float64)(unsafe.Add(a, uint32(o)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	K = b + 448
	a3 = 2
	L = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[48]))))
	u = L * 12
	p = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	if uint32(a4) <= uint32(p) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49]))) = p + N
	a5 = *(*int32)(unsafe.Add(a, _consts[51]))
	a6 = 7
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(p)>>4)))) = uint8(a6)
	q = p
k:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(q)
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = a9 + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(a3)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(a8)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	O = q + 16
	P = 2147483647
	if uint32(O) < uint32(P) {
		goto l
	}
	Q = P
m:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	bl = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = n + base.I32_trunc_sat_f64_u(bl)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(s)
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = T
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	if S != 0 {
		goto n
	}
	ba = Fn2581(m, 106408)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ba)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	Fn1456(m, b+416, b+160, 1069208, b+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
o:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	B = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn2439(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
p:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn1689(m, l0, b+48, b+32, b+16, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.G0 = b + 528
	return
d:
	E = b + 480
	aR = 2
	F = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[48]))))
	t = F * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	if uint32(aS) <= uint32(j) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49]))) = j + G
	aT = *(*int32)(unsafe.Add(a, _consts[51]))
	aU = 7
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(j)>>4)))) = uint8(aU)
	k = j
r:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(k)
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aX + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aR)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aW)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	H = k + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto s
	}
	J = I
t:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	ak = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aY
	U = bi
	w = ak
	goto h
a:
	return
q:
	aV = Fn2503(m, G, 7)
	a = m.M
	k = aV
	goto r
s:
	J = H
	goto t
e:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	goto p
c:
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(y+-1) {
		goto u
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto f
	}
	goto b
i:
	if x == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	aZ = Fn2487(m, b+224)
	a = m.M
	if aZ != 0 {
		goto b
	}
	goto c
f:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	Fn2612(m, b+496, b+192, 106392, 1317104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(z+-1) {
		goto v
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto b
	}
	goto e
u:
	if y == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	a0 = Fn2487(m, b+208)
	a = m.M
	if a0 == 0 {
		goto b
	}
	goto f
v:
	if z == 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	a2 = Fn2487(m, b+176)
	a = m.M
	if a2 != 0 {
		goto e
	}
	goto b
j:
	a7 = Fn2503(m, N, 7)
	a = m.M
	q = a7
	goto k
l:
	Q = O
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(S)
	goto o
}
func Fn601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var A, aa, ab, ac, B, ad, f, ae, s, C, af, ag, k, ah, ai, aj float64
	var ak, al float64
	var l, D, j, am, E, F, an, e, ao, t, G, ap, aq, d, H, ar int64
	var as, at, au, I, av, aw, J, ax, ay, K, L, az, aA, aB, aC, aD int64
	var aE, aF, N, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, b, g, u, h, aS, aT, aU, O, aV, aW, aX, aY, aZ, P, a0 int32
	var i, a1, Q, R, n, S, a2, a3, v, a4, a5, a6, o, T, a7, U int32
	var V, w, p, a8, a9, ba, bb, q, bc, bd, r, W, X, Y, c, be int32
	var Z, bf, bg, bh, bi, x, y, z int32
	A = float64(0)
	l = 0
	aR = m.G0
	b = aR - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	D = 7
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l7)))
	u = base.I32_trunc_sat_f64_u(aa)
	h = g + u
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 4 <= uint32(aS) {
		goto k
	}
	d = D
	f = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = f
	i = g + l1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	ae = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	Q = 7
	if d == 0 {
		k = A
		o = Q
		goto e
	}
	R = base.I32_trunc_sat_f64_u(f)
	if d != 7 {
		goto l
	}
	if R == 0 {
		k = A
		o = Q
		goto e
	}
l:
	s = *(*float64)(unsafe.Add(a, uint32(i)+40))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = s
	C = *(*float64)(unsafe.Add(a, uint32(b)+304))
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if H != 1 {
		goto m
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(C, s) != 0 {
		goto b
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	af = *(*float64)(unsafe.Add(a, uint32(i)+40))
	k = af
	o = a3
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	ah = *(*float64)(unsafe.Add(a, uint32(l6)))
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = b + 272
	a7 = 5
	U = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[48]))))
	w = U * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	if uint32(a8) <= uint32(p) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49]))) = p + V
	a9 = *(*int32)(unsafe.Add(a, _consts[51]))
	ba = 7
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(p)>>4)))) = uint8(ba)
	q = p
o:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(q)
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bd + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(a7)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bc)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	W = q + 16
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto p
	}
	Y = X
q:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	aj = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = g + base.I32_trunc_sat_f64_u(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aE)
	ak = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ak
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ah
	be = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(be)
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	if Z != 0 {
		goto r
	}
	bf = Fn2581(m, 72736)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(bf)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn1456(m, b+320, b+48, 1055024, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
s:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto t
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	x = b + 16
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto i
	}
	if y&2147483519 == 67 {
		goto i
	}
	al = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(al) != 0) != 0 {
		z = x
		goto u
	}
i:
	z = b
u:
	aN = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
v:
	m.G0 = b + 336
	return
k:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aT) < 4 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+aU)+24))
	if j == 0 {
		goto j
	}
	if uint64(j) <= 18444492273895866367 {
		goto f
	}
	if j&4398046511104 == 0 {
		goto w
	}
	O = b + 320
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+328)))
	E = am
x:
	if E != 0 {
		goto f
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(u)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn1583(m, b+320, b+176, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aW != 0 {
		goto f
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		d = D
		f = float64(0)
		goto c
	}
f:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aX) < 4 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aY) < 4 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+aZ)+24))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto y
	}
	d = 1
	f = base.F64_reinterpret_i64(e)
	goto c
w:
	E = int64(uint64(j)>>43) & 255
	goto x
a:
	return
d:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(u)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn1583(m, b+320, b+160, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+320))
	d = aq
	f = ad
	goto c
y:
	if e&4398046511104 == 0 {
		goto z
	}
	P = b + 320
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+320))
	t = ao
	B = ac
A:
	if base.I32_wrap_i64(t) != 0 {
		d = t
		f = B
		goto c
	}
	goto d
z:
	t = int64(uint64(e)>>43) & 255
	B = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto A
b:
	v = base.I32_wrap_i64(d)
	if v < 6 {
		goto g
	}
	if base.B2i32(v == 7)&base.B2i32(R == 0) != 0 {
		goto g
	}
	if v|128 == 195 {
		goto g
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	J = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn1127(m, b+288, b+112, b+96)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
B:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	Fn1168(m, b+320, b+80, b+64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+328)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+320))
	k = ag
	o = a6
	goto e
m:
	S = base.I32_wrap_i64(H)
	if S&-129 != 67 {
		goto C
	}
	if n&127 == 67 {
		goto D
	}
C:
	if S != n {
		goto b
	}
	if base.I32_trunc_sat_f64_u(C) == base.I32_trunc_sat_f64_u(s) {
		goto h
	}
	goto b
D:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	a2 = Fn2594(m, b+144, b+128)
	a = m.M
	if a2 == 0 {
		goto b
	}
	goto h
g:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	goto B
n:
	bb = Fn2503(m, V, 7)
	a = m.M
	q = bb
	goto o
p:
	Y = W
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(Z)
	goto s
t:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto v
}
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, C, D, o, h, p, q, d, r, s, t, E, c, F, G, H int64
	var I, J, K, L, N, O, P, l, u, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, v int64
	var ao, b, ap, i, aq, ar, w, x, y, n, j, as, at, au, f, k int32
	var z, av, aw, ax, ay, az, aA, A, aB, aC, aD, aE, aF, aG, aH, aI int32
	var g, aJ, B, aK float64
	_ = aq
	e = 0
	ao = m.G0
	b = ao - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	Fn2612(m, b+544, b+320, 87784, 1217816)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+544))
	o = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if o == 1 {
		goto f
	}
	i = base.I32_trunc_sat_f64_u(g)
	h = o & 4294967295
	if h != 1 {
		goto g
	}
	if base.B2i32(i == 31)|base.B2i32(i == 13) != 0 {
		goto b
	}
g:
	aq = base.B2i32(h != 1)
	if h != 1 {
		goto h
	}
	if i == 19 {
		goto e
	}
h:
	if h != 1 {
		goto c
	}
	if i != 22 {
		goto c
	}
i:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn2612(m, b+528, b+80, 87856, 1218176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	Fn2612(m, b+496, b+64, 98408, 1218248)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aF != 7 {
		goto j
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto k
	}
j:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn1701(m, b+480, b+48, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
k:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn40(m, b+480, l1, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI == 0 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
m:
	m.G0 = b + 576
	return
a:
	return
e:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	Fn2612(m, b+528, b+256, 87856, 1218104)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	goto d
b:
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	Fn2612(m, b+528, b+304, 87856, 1217888)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn2612(m, b+480, b+288, 87936, 1217960)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	u = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	if base.I32_wrap_i64(l) == 7 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	Fn2612(m, b+496, b+272, 96528, 1218032)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	goto d
c:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	w = 72
	x = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[48]))))
	n = x * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	if uint32(as) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49]))) = j + y
	at = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(j)>>4)))) = uint8(w)
	f = j
q:
	k = ar + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	z = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	p = 4644231562609557504
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	Fn2574(m, f, z, b+240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	r = 4644231562609557504
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(f)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	E = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	Fn776(m, b+528, b+224, b+208, b+192, b+176)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	F = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn984(m, b+384, b+160, b+144, b+128, b+112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn2499(m, b+96)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.F64_eq(g, float64(31)) != 0 {
		goto b
	}
	if base.F64_eq(g, float64(13)) != 0 {
		goto b
	}
	if base.F64_eq(g, float64(19)) != 0 {
		goto e
	}
	if base.F64_eq(g, float64(22)) != 0 {
		goto i
	}
	goto c
p:
	au = Fn2503(m, y, w)
	a = m.M
	f = au
	goto q
n:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	A = base.I32_trunc_sat_f64_u(aJ)
	if A != 0 {
		goto r
	}
	B = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = B
	if A == 0 {
		goto d
	}
	goto o
r:
	B = float64(1)
	goto s
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto m
}
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, b, q, Q, r, s, o, f, R, S, T, U, g, V, W, h int32
	var t, u, v, e, c, X, Y, w, Z, aa, ab, i, ac, x, ad, y int32
	var z, p, j, ae, af, ag, ah, k, ai, aj, l, A, B, C, d, ak int32
	var D, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, E, aK, aL, aM, F, aN, G, aO int64
	var n, H, aP, aQ, aR, aS, aT, I, aU, aV, aW, aX, aY, aZ, J, K int64
	var a0, a1, L, N, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, O float64
	P = m.G0
	b = P - 416
	m.G0 = b
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	bq = *(*float64)(unsafe.Add(a, uint32(l3)))
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = b + 336
	Q = 5
	r = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[48]))))
	o = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	R = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	if uint32(R) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49]))) = f + s
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(f)>>4)))) = uint8(T)
	g = f
f:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(g)
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	h = W + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	t = g + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto g
	}
	v = u
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = e + base.I32_trunc_sat_f64_u(bs)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = br
	bt = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bt
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aI)
	bu = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bu
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aJ)
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	Y = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	if w != 0 {
		goto i
	}
	Z = Fn2581(m, 88920)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(Z)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	Fn1456(m, b+400, b+288, 1058768, b+272)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	i = e + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2736)))
	bv = *(*float64)(unsafe.Add(a, uint32(i)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	aN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	Fn2612(m, b+352, b+256, 87960, 1135088)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = G
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aO
	if base.I32_wrap_i64(G) != 7 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bw) != 0 {
		goto b
	}
	x = b + 304
	ad = 4
	y = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[48]))))
	p = y * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	if uint32(ae) <= uint32(j) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = j + z
	af = *(*int32)(unsafe.Add(a, _consts[51]))
	ag = 7
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(j)>>4)))) = uint8(ag)
	k = j
l:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(k)
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aj + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ad)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	A = k + 16
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto m
	}
	C = B
n:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	bx = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = e + base.I32_trunc_sat_f64_u(bx)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 117901063
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = n
	ak = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ak)
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	if D != 0 {
		goto o
	}
	al = Fn2581(m, 89040)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(al)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	aP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	Fn1456(m, b+384, b+240, 1058840, b+224)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
p:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	I = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	by = *(*float64)(unsafe.Add(a, uint32(i)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = by
	if I == 0 {
		goto q
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	Fn1531(m, b+400, b+208, 87960, b+192, 1135160, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	Fn2612(m, b+400, b+176, 88976, 1135232)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+400))
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(l4))) = O
	K = J & 4294967295
	if K != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn1531(m, b+400, b+48, 4208, b+32, 1058912, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	ar = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if ar == 0 {
		goto r
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn1531(m, b+400, b+16, 88976, b, 1135304, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	m.G0 = b + 416
	return
e:
	U = Fn2503(m, s, 7)
	a = m.M
	g = U
	goto f
g:
	v = t
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(w)
	goto j
a:
	return
s:
	Fn2501(m, 42, 67560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2501(m, 42, 67560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 67560)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 42, 67560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ah = Fn2503(m, z, 7)
	a = m.M
	k = ah
	goto l
m:
	C = A
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(D)
	goto p
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	Fn2612(m, b+368, b+160, 4208, 1135376)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if K == 0 {
		goto t
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	Fn1531(m, b+400, b+144, 4208, b+128, 1135448, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	Fn1531(m, b+400, b+112, 4208, b+96, 1058984, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw == 0 {
		goto s
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	Fn1531(m, b+400, b+80, 88976, b+64, 1135520, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, q, e, r, s, T, t, U, u, V, v, f, w, x, W, y int64
	var X, Y, Z, n, aa, ab, ac, z, A, ad, ae, B, C, d, D, E int64
	var F, af, G, H, c, ag, ah, ai, aj, ak, al, I, am int64
	var an, b, i, o, h, ao, ap, aq, J, ar, as, at, au, K, av, aw int32
	var L, N, O, p, k, ax, ay, az, g, l, P, aA, aB, aC, aD, aE int32
	var aF, aG, Q, aH int32
	var aI, aJ, R, S, aK float64
	j = 0
	an = m.G0
	b = an - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l5)))
	o = base.I32_trunc_sat_f64_u(aI)
	h = i + o
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ao) < 2 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 < uint32(ap) {
		goto f
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = q
c:
	s = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	if base.I32_wrap_i64(s) != 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(o)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	Fn1583(m, b+496, b+272, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	if base.I32_wrap_i64(u) != 0 {
		goto h
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto b
	}
h:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(as) < 2 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 < uint32(at) {
		goto j
	}
i:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
d:
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	if base.I32_wrap_i64(x) != 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(o)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Fn1583(m, b+464, b+256, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
k:
	n = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	if 1 < uint64(n+-1) {
		goto l
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+496))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4681402202453966848
m:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	L = 72
	N = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[48]))))
	p = N * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	if uint32(ax) <= uint32(k) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = k + O
	ay = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(k)>>4)))) = uint8(L)
	g = k
o:
	l = i + g
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	z = 4646061149958176768
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	Fn2574(m, g, P, b+224)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	Fn2575(m, g, 1, b+208)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	Fn2574(m, g, 2, b+192)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	D = 4646061149958176768
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(g)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn776(m, b+464, b+176, b+160, b+144, b+128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	Fn984(m, b+528, b+112, b+96, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn227(m, b+512, l1, b+48, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	Fn683(m, b+464, l1, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	Q = i + l1
	aK = *(*float64)(unsafe.Add(a, uint32(Q)+1944))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aK
	I = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+1952)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn2499(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+aq)+8))
	if e == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = r
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		J = b + 512
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
j:
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+au)+8))
	if f == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		K = b + 464
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4680646837965684736
	goto m
l:
	if n == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	aw = Fn2487(m, b+240)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto e
n:
	az = Fn2503(m, O, L)
	a = m.M
	g = az
	goto o
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, l, J, K, L, N, g, O, P, Q, R, S, n, o, T, U int64
	var h, V, p, W, X, Y, Z, q, aa, ab, ac, ad, r, ae, af, ag int64
	var ah, ai, d, s, aj, ak, al, am, an, ao, t, u, ap, aq, ar, as int64
	var v, at int64
	var au, b, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, i, w, x int32
	var aG, aH, aI int32
	var y, z, A, B, j, C, D, E, F, G, H, k, aJ, e, I, f float64
	c = 0
	au = m.G0
	b = au - 384
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(l+-1) {
		goto m
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
n:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	Fn2612(m, b+336, b+256, 94248, 1165040)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	if 1 < uint64(g+-1) {
		goto o
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+336))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto d
	}
p:
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	Fn2612(m, b+368, b+224, 94272, 1165112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	T = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn1693(m, b+320, b+208, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	if 1 < uint64(h+-1) {
		goto q
	}
	j = float64(0)
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(C, j)|base.F64_lt(C, j) == 1 {
		goto h
	}
	d = 195
	e = j
e:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l2))) = e
	s = *(*int64)(unsafe.Add(a, uint32(b)+328))
	I = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if d != 1 {
		goto r
	}
	if s != 1 {
		goto b
	}
	if base.F64_ne(e, I) != 0 {
		goto b
	}
	f = float64(0)
f:
	v = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = f
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
i:
	m.G0 = b + 384
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
m:
	if l == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	av = Fn2487(m, b+272)
	a = m.M
	if av != 0 {
		goto n
	}
	goto c
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto i
o:
	if g == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	ax = Fn2487(m, b+240)
	a = m.M
	if ax != 0 {
		goto p
	}
	goto d
h:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn727(m, b+368, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(q+-1) {
		goto s
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+368))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto j
	}
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn2612(m, b+304, b+96, 4392, 1165400)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = b + 304
t:
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*float64)(unsafe.Add(a, uint32(i)))
	d = ai
	e = aJ
	goto e
q:
	D = float64(0)
	p = 195
	if h == 0 {
		d = p
		e = D
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	aA = Fn2487(m, b+176)
	a = m.M
	if aA == 0 {
		d = p
		e = D
		goto e
	}
	goto h
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn2612(m, b+304, b+128, 94136, 1165328)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(r+-1) {
		goto u
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+304))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto g
	}
	k = float64(2608)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = k
	i = b + 288
	goto t
s:
	if q == 0 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	aC = Fn2487(m, b+144)
	a = m.M
	if aC == 0 {
		goto k
	}
	goto j
g:
	k = float64(2616)
	goto l
u:
	if r == 0 {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	aE = Fn2487(m, b+112)
	a = m.M
	if aE == 0 {
		goto g
	}
	k = float64(2608)
	goto l
b:
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn2612(m, b+368, b+48, 94320, 1165472)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn1682(m, b+368, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = float64(1)
	goto f
r:
	w = base.I32_wrap_i64(s)
	x = base.I32_wrap_i64(d)
	if x&-129 != 67 {
		goto v
	}
	if w&-129 == 67 {
		goto w
	}
v:
	if x != w {
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(I) {
		goto b
	}
	f = float64(0)
	goto f
w:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	aG = Fn2594(m, b+80, b+64)
	a = m.M
	if aG == 0 {
		goto b
	}
	f = float64(0)
	goto f
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, X, b, Y, g, Z, v, aa, w, x, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, j, h, am, d, y, z, an, n, ao, ap, aq int32
	var ar, as, at, k, i, au, e, A, B, av, o, aw, ax, l, ay, f int32
	var C, D, az, p, aA, aB, E, aC, F, G, aD, aE int32
	var c, aF, aG, aH, aI, aJ, aK, q, aL, aM, aN, aO, r, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, s, H, aX, aY, I, aZ, a0, a1, a2, a3, a4 int64
	var a5, J, K, a6, a7, a8, a9, L, ba, bb, bc, bd, t, N, be, bf int64
	var O, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, P, bq, br, bs, bt int64
	var Q, bu, bv, bw, bx, by, bz, bA int64
	var u, R, bB, S, bC, bD, bE, bF, bG, bH, T, U, bI, bJ, bK, bL float64
	var bM, V, bN, bO, bP, bQ float64
	_ = ah
	W = 0
	c = 0
	X = m.G0
	b = X - 464
	m.G0 = b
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
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = u
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Y + l1
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = uint8(Z)
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	if v == W {
		goto g
	}
	if uint32(l1) < uint32(v) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	w = int32(uint32(l1) >> 5)
	x = aa + w&134217472 + w&224
	aF = *(*int64)(unsafe.Add(a, uint32(x)))
	aG = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aG^-1) == 0 {
		goto g
	}
o:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l1)>>9)))) = uint8(ac)
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn361(m, b+336, l1, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aK
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if q != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto h
	}
p:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	Fn719(m, b+432, b+272)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if af != 7 {
		goto q
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		goto b
	}
q:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	Fn2612(m, b+448, b+256, 87784, 1158272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+448))
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	ah = base.B2i32(r != 1)
	if r != 1 {
		goto i
	}
	if base.F64_ne(S, float64(13)) != 0 {
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	Fn720(m, l2, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj != 7 {
		goto r
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bC) == 0 {
		goto b
	}
r:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
c:
	m.G0 = b + 464
	return
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
k:
	aB = 0
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	if E == aB {
		goto l
	}
	if uint32(l1) < uint32(E) {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	F = int32(uint32(l1) >> 5)
	G = aC + F&134217472 + F&224
	bz = *(*int64)(unsafe.Add(a, uint32(G)))
	bA = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bA^-1) == 0 {
		goto l
	}
s:
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(l1)>>9)))) = uint8(aE)
l:
	goto j
h:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = R
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto j
	}
	goto k
b:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = u
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = 0
	goto k
i:
	if r != 1 {
		goto m
	}
	if base.F64_ne(S, float64(31)) != 0 {
		goto m
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	Fn721(m, l2, b+224)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al != 7 {
		goto t
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		goto b
	}
t:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto c
m:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	H = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	j = b + 208
	h = b + 192
	am = m.G0
	d = am - 32
	m.G0 = d
	I = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if I != s {
		goto u
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(j)))
	bF = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(aZ == 1) & base.F64_eq(bE, bF)
d:
	m.G0 = d + 32
	if n == 0 {
		goto v
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	Fn2612(m, b+336, b+176, 87856, 1159064)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn2612(m, b+416, b+160, 69792, 1159136)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	Fn2612(m, b+400, b+144, 87936, 1159208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	Fn2612(m, b+384, b+128, 94072, 1159280)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(L+-1) {
		goto w
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+384))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto n
	}
	goto b
v:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	l = b + 16
	ay = m.G0
	f = ay - 32
	m.G0 = f
	Q = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if Q != 1 {
		goto x
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bN = *(*float64)(unsafe.Add(a, uint32(l)))
	bO = *(*float64)(unsafe.Add(a, uint32(b)))
	p = base.B2i32(bu == 1) & base.F64_eq(bN, bO)
e:
	m.G0 = f + 32
	if p != 0 {
		goto h
	}
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = base.I32_wrap_i64(I)
	if z&-129 != 67 {
		goto y
	}
	if y&-129 == 67 {
		a0 = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = a0
		a1 = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = a1
		a2 = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(d))) = a2
		a3 = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = a3
		an = Fn2594(m, d+16, d)
		a = m.M
		n = an
		goto d
	}
y:
	if z != y {
		n = 0
		goto d
	}
	bG = *(*float64)(unsafe.Add(a, uint32(j)))
	bH = *(*float64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(base.I32_trunc_sat_f64_u(bG) == base.I32_trunc_sat_f64_u(bH))
	goto d
n:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	Fn2612(m, b+368, b+96, 87784, 1159352)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	N = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	be = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	k = b + 80
	i = b + 64
	au = m.G0
	e = au - 32
	m.G0 = e
	O = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if O != t {
		goto z
	}
	bg = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bI = *(*float64)(unsafe.Add(a, uint32(k)))
	bJ = *(*float64)(unsafe.Add(a, uint32(i)))
	o = base.B2i32(bg == 1) & base.F64_eq(bI, bJ)
f:
	m.G0 = e + 32
	if o != 0 {
		goto A
	}
	V = float64(0)
	P = 7
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	goto c
w:
	if L == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	as = Fn2487(m, b+112)
	a = m.M
	if as == 0 {
		goto b
	}
	goto n
A:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	Fn2612(m, b+352, b+48, 87856, 1159424)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn2612(m, b+336, b+32, 72688, 1159496)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+344))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+336))
	V = bM
	P = bp
	goto B
z:
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = base.I32_wrap_i64(O)
	if B&-129 != 67 {
		goto C
	}
	if A&-129 == 67 {
		bh = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = bh
		bi = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = bi
		bj = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(e))) = bj
		bk = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bk
		av = Fn2594(m, e+16, e)
		a = m.M
		o = av
		goto f
	}
C:
	if B != A {
		o = 0
		goto f
	}
	bK = *(*float64)(unsafe.Add(a, uint32(k)))
	bL = *(*float64)(unsafe.Add(a, uint32(i)))
	o = base.B2i32(base.I32_trunc_sat_f64_u(bK) == base.I32_trunc_sat_f64_u(bL))
	goto f
x:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = base.I32_wrap_i64(Q)
	if D&-129 != 67 {
		goto D
	}
	if C&-129 == 67 {
		bv = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = bv
		bw = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = bw
		bx = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(f))) = bx
		by = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = by
		az = Fn2594(m, f+16, f)
		a = m.M
		p = az
		goto e
	}
D:
	if D != C {
		p = 0
		goto e
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l)))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)))
	p = base.B2i32(base.I32_trunc_sat_f64_u(bP) == base.I32_trunc_sat_f64_u(bQ))
	goto e
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, u, P, Q, v, R, S, T, w, U, V, W, X, h, Y, Z int64
	var aa, ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak, al, x, y, e int64
	var z, A, B, am, c, an, ao, ap, aq, ar, j, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, b, n, o, aG, C, aH, D, E, aI, aJ, aK, aL, aM, aN, aO int32
	var F, G, H, p, k, aP, aQ, aR, g, l, I, aS, aT, aU, aV, aW int32
	var aX, q, r, s int32
	var J, aY, f, K, t, L, aZ, N, O, a0 float64
	d = 0
	aF = m.G0
	b = aF - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + l1
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	C = n + aG
	J = *(*float64)(unsafe.Add(a, uint32(C)+2536))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(C)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = J
	if u == 1 {
		f = J
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	Fn1001(m, b+672, b+448)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+672))
	f = aY
e:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
g:
	if E&2 != 0 {
		goto h
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aZ
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	Fn2612(m, b+752, b+272, 90816, 1279592)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aJ != 6 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn1507(m, b+512, b+176)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(w+-1) {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+512))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto b
	}
c:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn1565(m, b+720, b+64, b+48, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
l:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto m
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto d
	}
	if r&2147483519 == 67 {
		goto d
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0) != 0 {
		s = q
		goto n
	}
d:
	s = b
n:
	aB = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
o:
	m.G0 = b + 784
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		D = 0
		goto p
	}
	K = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), K)), f)
	if base.F64_lt(t, float64(0)) != 0 {
		goto q
	}
	L = t
r:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
p:
	E = D
	goto g
q:
	L = base.F64_add(t, K)
	goto r
h:
	F = 72
	G = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[48]))))
	p = G * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	if uint32(aP) <= uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = k + H
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(k)>>4)))) = uint8(F)
	g = k
t:
	l = n + g
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	x = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	Fn2574(m, g, I, b+432)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	z = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(g)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	am = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	Fn776(m, b+736, b+416, b+400, b+384, b+368)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	an = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	Fn984(m, b+576, b+352, b+336, b+320, b+304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn2499(m, b+288)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	Fn2612(m, b+688, b+256, 7544, 1476944)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	Fn1689(m, b+736, b+240, b+224, b+208, b+192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto l
b:
	W = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn2612(m, b+704, b+144, 7544, 1279664)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	Fn1689(m, b+720, b+128, b+112, b+96, b+80)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
j:
	if w == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	aK = Fn2487(m, b+160)
	a = m.M
	if aK == 0 {
		goto c
	}
	goto b
s:
	aR = Fn2503(m, H, F)
	a = m.M
	g = aR
	goto t
m:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto o
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, u, P, Q, v, R, S, T, w, U, V, W, X, h, Y, Z int64
	var aa, ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak, al, x, y, e int64
	var z, A, B, am, c, an, ao, ap, aq, ar, j, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, b, n, o, aG, C, aH, D, E, aI, aJ, aK, aL, aM, aN, aO int32
	var F, G, H, p, k, aP, aQ, aR, g, l, I, aS, aT, aU, aV, aW int32
	var aX, q, r, s int32
	var J, aY, f, K, t, L, aZ, N, O, a0 float64
	d = 0
	aF = m.G0
	b = aF - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + l1
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	C = n + aG
	J = *(*float64)(unsafe.Add(a, uint32(C)+2536))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(C)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = J
	if u == 1 {
		f = J
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	Fn1001(m, b+672, b+448)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+672))
	f = aY
e:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
g:
	if E&2 != 0 {
		goto h
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aZ
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	Fn2612(m, b+752, b+272, 90816, 1271960)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aJ != 6 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn1507(m, b+512, b+176)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(w+-1) {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+512))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto b
	}
c:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn1565(m, b+720, b+64, b+48, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
l:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto m
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto d
	}
	if r&2147483519 == 67 {
		goto d
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0) != 0 {
		s = q
		goto n
	}
d:
	s = b
n:
	aB = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
o:
	m.G0 = b + 784
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		D = 0
		goto p
	}
	K = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), K)), f)
	if base.F64_lt(t, float64(0)) != 0 {
		goto q
	}
	L = t
r:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
p:
	E = D
	goto g
q:
	L = base.F64_add(t, K)
	goto r
h:
	F = 72
	G = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[48]))))
	p = G * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	if uint32(aP) <= uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = k + H
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(k)>>4)))) = uint8(F)
	g = k
t:
	l = n + g
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	x = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	Fn2574(m, g, I, b+432)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	z = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(g)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	am = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	Fn776(m, b+736, b+416, b+400, b+384, b+368)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	an = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	Fn984(m, b+576, b+352, b+336, b+320, b+304)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn2499(m, b+288)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	Fn2612(m, b+688, b+256, 7544, 1476512)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	Fn1689(m, b+736, b+240, b+224, b+208, b+192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto l
b:
	W = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn2612(m, b+704, b+144, 7544, 1272032)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	Fn1689(m, b+720, b+128, b+112, b+96, b+80)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
j:
	if w == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	aK = Fn2487(m, b+160)
	a = m.M
	if aK == 0 {
		goto c
	}
	goto b
s:
	aR = Fn2503(m, H, F)
	a = m.M
	g = aR
	goto t
m:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto o
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, T, b, d, u, v, r, k, U, V, W, X, i, Y, w, l int32
	var x, j, y, n, Z, o, s, aa, z, A, B, ab, ac, p, ad, ae int32
	var af, ag, ah, C, e, ai, aj, ak, D, al, am, an, ao, ap int32
	var h, aq, ar, as, at, E, F, au, c, G, H, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, f, aE, aF, aG, aH, I, J, aI, K, aJ, aK, aL int64
	var aM, q, aN, aO, aP, aQ, aR, L, aS, aT, aU, aV, N int64
	var O, aW, aX, aY, P, g, aZ, Q, R, S float64
	_ = ae
	t = 0
	h = 0
	T = m.G0
	b = T - 560
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[48]))))
	r = u * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	U = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	if uint32(U) <= uint32(k) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))) = k + v
	V = *(*int32)(unsafe.Add(a, _consts[51]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(k)>>4)))) = uint8(W)
	i = k
i:
	Y = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	l = w + i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	x = i + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	base.MemoryFill(m, w+x, int32(0), int32(32))
	j = d + i
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	O = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = O
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 7 {
		goto j
	}
	n = y
k:
	if n == 0 {
		o = t
		goto l
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = Z
l:
	if o == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[67])))
	if int32(uint32(s)>>16) != o {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	z = d + aa
	A = s & 65535
	B = A << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	aX = *(*float64)(unsafe.Add(a, uint32(z+B+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aX
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	Fn2612(m, b+512, b+272, 87840, 1289888)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	p = d + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	aY = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aY
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = Fn2579(m, ad+136, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	Fn778(m, b+352, b+256, l1, b+240, b+224, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	P = base.F64_add(base.F64_convert_i32_u(ah), float64(-1))
	if base.F64_ge(P, float64(0)) == 0 {
		goto b
	}
	g = P
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	aZ = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = g
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto o
	}
	e = base.I32_trunc_sat_f64_u(g)
p:
	if 2147483646 < uint32(e) {
		goto g
	}
	if base.F64_ne(g, base.F64_convert_i32_u(e)) != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ai) <= uint32(e) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(aj) <= uint32(e) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+ak+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	if base.I32_wrap_i64(J) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = O
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	Fn1583(m, b+464, b+80, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
r:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
s:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	Fn1689(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(L+-1) {
		goto t
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto e
	}
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto u
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
v:
	m.G0 = b + 560
	return
h:
	X = Fn2503(m, v, 72)
	a = m.M
	i = X
	goto i
j:
	n = base.I32_trunc_sat_f64_u(aW)
	goto k
f:
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	Fn1525(m, b+480, b+288, 98544, 1289816)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto m
	}
a:
	return
o:
	if base.F64_gt(g, float64(0)) != 0 {
		goto w
	}
	C = 0
x:
	e = C
	goto p
w:
	C = -1
	goto x
c:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	goto d
g:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn1121(m, b+480, b+112, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto s
q:
	if f&4398046511104 != 0 {
		D = b + 352
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
e:
	S = base.F64_add(g, float64(-1))
	if base.F64_ge(S, float64(0)) != 0 {
		g = S
		goto n
	}
	goto b
t:
	if L == 0 {
		goto e
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	ao = Fn2487(m, b)
	a = m.M
	if ao != 0 {
		goto b
	}
	goto e
u:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto v
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, j, E, F, G, H, I, J, K, L, N, O, k, e, l, n int64
	var P, Q, R, o, S, T, p, q, U, V, r, s, W, X, t, u int64
	var Y, Z, v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, w int64
	var aw, b, ax, ay, x, g, az, aA, c, y, i, aB, aC, aD, z, h int32
	var aE, d, aF, aG, aH, A, aI, aJ, aK, B, aL, aM, aN, C, aO, aP int32
	var aQ, D, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ float64
	f = 0
	aw = m.G0
	b = aw - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if j != 7 {
		goto f
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aW) != 0 {
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn2612(m, b+448, b+48, 93352, 1154600)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn1682(m, b+416, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 480
	return
f:
	x = base.I32_wrap_i64(j)
	switch x {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 33:
		goto p
	case 67:
		goto h
	default:
	}
	if x == 195 {
		goto h
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4665051914793123840
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if h|128 != 195 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	d = aE + base.I32_trunc_sat_f64_u(aZ)
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aF + -6 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
a:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn2612(m, b+448, b+128, 86200, 1154744)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn1689(m, b+416, b+112, b+96, b+80, b+64)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		goto g
	}
c:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4642648265865560064
	goto b
p:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	g = b + 464
	az = 0
	aA = m.G0
	c = aA - 48
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b+336)))
	i = y + base.I32_trunc_sat_f64_u(aX)
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB == az {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aC != 0 {
		goto v
	}
u:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
d:
	n = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	z = base.I32_wrap_i64(n)
	if z == 33 {
		goto w
	}
	if z != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
i:
	m.G0 = c + 48
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4679407688361181184
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4665034322607079424
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4657900691166068736
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4679406588849553408
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4658340495817179136
	goto b
v:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(y+aD)))
	if e == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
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
x:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto i
w:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	aY = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aY))
	goto i
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	Fn2612(m, b+432, b+192, 93352, 1154672)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn1682(m, b+416, b+176, b+160, b+144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	goto g
r:
	if h != 195 {
		goto y
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = aP
z:
	if D != 98 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	v = 4679406588849553408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	aR = Fn2594(m, b+320, b+304)
	a = m.M
	if aR == 0 {
		goto a
	}
	goto e
q:
	if h != 195 {
		goto A
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = aM
B:
	if C != 115 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	t = 4679407688361181184
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	aO = Fn2594(m, b+288, b+272)
	a = m.M
	if aO != 0 {
		goto e
	}
	goto a
s:
	if h != 195 {
		goto C
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = aJ
D:
	if B != 102 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	r = 4665034322607079424
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	aL = Fn2594(m, b+256, b+240)
	a = m.M
	if aL == 0 {
		goto a
	}
	goto e
t:
	if h != 195 {
		goto E
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = aG
F:
	if A != 117 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	p = 4657900691166068736
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	aI = Fn2594(m, b+224, b+208)
	a = m.M
	if aI == 0 {
		goto a
	}
	goto e
E:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = aH
	goto F
C:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = aK
	goto D
A:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = aN
	goto B
y:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = aQ
	goto z
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, j, E, F, G, H, I, J, K, L, N, O, k, e, l, n int64
	var P, Q, R, o, S, T, p, q, U, V, r, s, W, X, t, u int64
	var Y, Z, v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, w int64
	var ay, b, az, aA, x, g, aB, aC, c, y, i, aD, aE, aF, z, h int32
	var aG, d, aH, aI, aJ, A, aK, aL, aM, B, aN, aO, aP, C, aQ, aR int32
	var aS, D, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1 float64
	f = 0
	ay = m.G0
	b = ay - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if j != 7 {
		goto f
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aY) != 0 {
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn2612(m, b+464, b+48, 93352, 1183688)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn1682(m, b+432, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 496
	return
f:
	x = base.I32_wrap_i64(j)
	switch x {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 33:
		goto p
	case 67:
		goto h
	default:
	}
	if x == 195 {
		goto h
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4665051914793123840
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if h|128 != 195 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	d = aG + base.I32_trunc_sat_f64_u(a1)
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aH + -6 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
a:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn2612(m, b+464, b+144, 96680, 1183832)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn2439(m, b+432, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		goto g
	}
c:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4642648265865560064
	goto b
p:
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	g = b + 480
	aB = 0
	aC = m.G0
	c = aC - 48
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b+352)))
	i = y + base.I32_trunc_sat_f64_u(aZ)
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD == aB {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aE != 0 {
		goto v
	}
u:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
d:
	n = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	z = base.I32_wrap_i64(n)
	if z == 33 {
		goto w
	}
	if z != 6 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
i:
	m.G0 = c + 48
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4679407688361181184
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4665034322607079424
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4657900691166068736
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4679406588849553408
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4658340495817179136
	goto b
v:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(y+aF)))
	if e == 0 {
		l = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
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
x:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto i
w:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a0))
	goto i
e:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn2612(m, b+448, b+208, 93352, 1183760)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	Fn1682(m, b+432, b+192, b+176, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	goto g
r:
	if h != 195 {
		goto y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = aR
z:
	if D != 98 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	v = 4679406588849553408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	aT = Fn2594(m, b+336, b+320)
	a = m.M
	if aT == 0 {
		goto a
	}
	goto e
q:
	if h != 195 {
		goto A
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = aO
B:
	if C != 115 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	t = 4679407688361181184
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	aQ = Fn2594(m, b+304, b+288)
	a = m.M
	if aQ != 0 {
		goto e
	}
	goto a
s:
	if h != 195 {
		goto C
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = aL
D:
	if B != 102 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	r = 4665034322607079424
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	aN = Fn2594(m, b+272, b+256)
	a = m.M
	if aN == 0 {
		goto a
	}
	goto e
t:
	if h != 195 {
		goto E
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = aI
F:
	if A != 117 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	S = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	p = 4657900691166068736
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	aK = Fn2594(m, b+240, b+224)
	a = m.M
	if aK == 0 {
		goto a
	}
	goto e
E:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = aJ
	goto F
C:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = aM
	goto D
A:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = aP
	goto B
y:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = aS
	goto z
}
func Fn983(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, ac, o, ad, ae, C, D, s, g, p, af, t, q, ag, ah int64
	var E, h, ai, d, F, G, aj, H, I, ak, al, J, u, am, an, ao int64
	var ap, v, w, e, aq, i, K, L, ar, N int64
	var as, b, j, O, c, at, au, av, P, aw, ax, ay, az, aA, Q, aB int32
	var aC, aD, aE, aF, R, S, T, aG, U, aH, aI, aJ, aK, aL, V, aM int32
	var aN, W, aO, aP int32
	var aQ, aR, x, y, X, z, r, aS, Y, A, aT, k, Z, aa, B, aU float64
	var ab, l float64
	_ = aB
	n = 0
	as = m.G0
	b = as - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = base.I32_trunc_sat_f64_u(aQ)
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
	Fn2501(m, 42, 4616)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2501(m, 42, 4504)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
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
	Fn2578(m, O, 2, b+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	z = float64(0)
	s = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		p = s
		r = z
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az == 0 {
		p = s
		r = z
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aA)))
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
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(aD) {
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
	S = Fn2607(m, b+112, b+96)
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
	aG = *(*int32)(unsafe.Add(a, uint32(j+T)))
	U = base.B2i32(aG == 0)
o:
	if U != 0 {
		goto a
	}
h:
	H = 4661656622886551552
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn1139(m, b+288, b+80, b+64, 1607383141)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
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
	Fn1693(m, b+288, b+48, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	v = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+288))
	B = float64(0)
	w = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aJ) < 4 {
		i = w
		l = B
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aK) < 4 {
		i = w
		l = B
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aL)+24))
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
	aM = Fn2607(m, b+16, b)
	a = m.M
	switch aM {
	case 0, 2:
		goto r
	default:
	}
	if v != 32 {
		goto a
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(aa))+34)) = uint8(aN)
	goto a
s:
	if o == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	aw = Fn2487(m, b+176)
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
	aR = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = aR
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
c:
	return
l:
	if g&4398046511104 == 0 {
		goto v
	}
	Q = b + 288
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+288))
	t = af
	Y = aS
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
	aB = Fn2442(m, b+144, b+128, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	goto a
v:
	t = int64(uint64(g)>>43) & 255
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto w
n:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(4 <= uint32(aE)) {
		d = 0
		k = A
		goto d
	}
	E = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aF)+24))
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
		aT = *(*float64)(unsafe.Add(a, uint32(b)+288))
		d = ai
		k = aT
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
		aU = *(*float64)(unsafe.Add(a, uint32(b)+288))
		i = aq
		l = aU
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
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, r, S, T, f, g, U, e, s, h, t, V, W, i, u int32
	var X, Y, Z, j, aa, k, v, w, x, ab, l, y, ac, ad, ae, z int32
	var n, af, ag, o, A, ah, c, ai, aj int32
	var p, q, d, ak, al, am, an, ao, ap, B, C, aq, ar, D, E, as int64
	var at, au, av, aw, ax, F, G, ay, az, H, aA, aB, aC, aD, I, aE int64
	var aF, J, K, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, L, N, aS, O, P, Q, aT float64
	R = m.G0
	b = R - 368
	m.G0 = b
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto n
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.I32_trunc_sat_f64_u(aO)
	if p != 7 {
		goto f
	}
	if r != 0 {
		goto f
	}
n:
	S = Fn1360(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(S)
g:
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aQ)
	if base.B2i32(B != 6)|base.B2i32(e != 57592) != 1 {
		goto h
	}
	s = 0
	if base.B2i32(B != 0)|base.B2i32(e != s) == s {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h&-129 == 67 {
		goto c
	}
	if h < 6 {
		goto c
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aR) != t) == t {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(C+-1) {
		goto o
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		c = l2
		goto a
	}
	if e != 57592 {
		goto i
	}
	c = l2
a:
	aM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 368
	return
h:
	Fn2501(m, 42, 41096)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2501(m, 42, 5200)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = base.I32_wrap_i64(p)
	if f < 6 {
		goto k
	}
	if base.B2i32(r == 0)&base.B2i32(f == 7) != 0 {
		goto k
	}
	if f|128 != 195 {
		goto g
	}
k:
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto j
	}
	if q != 7 {
		goto p
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto j
	}
p:
	g = base.I32_wrap_i64(q)
	if uint32(g+-1) < 2 {
		goto l
	}
	if g == 195 {
		goto l
	}
	if g != 67 {
		goto q
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	Fn1365(m, b+320, b+256, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
r:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ap
	goto g
b:
	return
q:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	goto r
c:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	j = Fn2481(m, Z, 7)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	k = Y + j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 281474976841728
	v = j + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto s
	}
	x = w
t:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(j)
	F = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	Fn1139(m, b+352, b+208, b+192, 132808088)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	O = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = O
	l = base.I32_wrap_i64(H)
	if l&-129 == 67 {
		goto m
	}
	if l < 6 {
		goto m
	}
	y = 0
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(O) == y) == y {
		goto u
	}
m:
	ac = Fn1321(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(ac)
u:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	Fn1148(m, b+352, b+176, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(I+-1) {
		goto v
	}
	z = b + 304
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		c = z
		goto a
	}
	if e != 57592 {
		goto d
	}
	c = z
	goto a
i:
	D = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn1139(m, b+352, b+48, b+32, 132808088)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if i&-129 == 67 {
		c = l2
		goto a
	}
	if i < 6 {
		c = l2
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+352))
	u = 0
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aS) != u) == u {
		c = l2
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn1148(m, b+320, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	c = l2
	goto a
o:
	if C == 0 {
		c = l2
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	V = Fn2487(m, b+64)
	a = m.M
	if V == 0 {
		c = l2
		goto a
	}
	if e == 57592 {
		c = l2
		goto a
	}
	goto i
s:
	x = v
	goto t
d:
	J = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	Fn1139(m, b+352, b+128, b+112, 132808088)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if o&-129 == 67 {
		goto e
	}
	if o < 6 {
		goto e
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	A = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aT) != A) == A {
		goto e
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	Fn1148(m, b+320, b+96, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
e:
	c = b + 304
	goto a
v:
	n = b + 304
	if I == 0 {
		c = n
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	af = Fn2487(m, b+144)
	a = m.M
	if af == 0 {
		c = n
		goto a
	}
	if e == 57592 {
		c = n
		goto a
	}
	goto d
	goto d
}
func Fn1016(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, C, ax, v, k, D, ay, d, h, E, F, G, w, l, az int32
	var aA, aB, aC, e, aD, H, n, I, J, aE, K, aF, aG, aH, L, x int32
	var N, aI, aJ, y, O, aK, aL, P, Q, R, S, aM, T, U, i, aN int32
	var aO, aP, aQ, aR, aS, aT, V, W, o, aU, j, X, Y, Z, aV, aa int32
	var aW, aX, ab, ac, aY, aZ, ad, ae, af, ag, ah, ai, aj, a0, a1 int32
	var z, ak, A, al, am, a2, a3, a4, f, p, an, a5, ao, ap, q, g float64
	var a6, a7, r, aq, ar, s, a8, c float64
	var B, as, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, at, t int64
	var bl, bm, bn, au, u, bo, bp, bq, av, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD int64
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[48]))))
	w = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	if uint32(az) <= uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49]))) = l + G
	aA = *(*int32)(unsafe.Add(a, _consts[51]))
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
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = d + base.I32_trunc_sat_f64_u(a4)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if aK == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	Fn1193(m, b+336, b+272, b+256, 2, O)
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
	aN = *(*int32)(unsafe.Add(a, _consts[72]))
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
	bl = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	Fn1562(m, b+288, b+160, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	br = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	Fn2586(m, b+336, e, b+112)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[72]))
	if i != aR {
		goto c
	}
	if i < aE {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
p:
	aS = *(*int32)(unsafe.Add(a, uint32(d+e)))
	if aS != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 352
	return
b:
	Fn2501(m, 42, 37392)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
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
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	Fn1014(m, l0, b+16, b, 0, aj)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
f:
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = L + base.I32_trunc_sat_f64_u(a3)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if aI == 0 {
		goto u
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn1193(m, l0, b+48, b+32, 0, N)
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
	Fn1412(m, b+336, 9)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if k != aG {
		goto b
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if v != base.I32_trunc_sat_f64_u(a2) {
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
	aC = Fn2503(m, G, 72)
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
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn1014(m, b+336, b+240, b+224, 2, S)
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
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	V = aT & 144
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
	bo = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	bp = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	Fn1111(m, b+288, b+208, b+192, b+176)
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
	bs = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	W = b + 288
	o = b + 96
	aU = m.G0
	j = aU - 16
	m.G0 = j
	q = *(*float64)(unsafe.Add(a, uint32(b+80)))
	g = base.F64_add(q, float64(1))
	a6 = *(*float64)(unsafe.Add(a, uint32(b+64)))
	if base.F64_eq(a6, float64(0)) != 0 {
		s = g
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, uint32(o)))
	Y = base.I32_trunc_sat_f64_u(a7)
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	if Z != -1 {
		aa = Z
		goto T
	}
	by = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bz
	aV = Fn1067(m, j)
	a = m.M
	aa = aV
T:
	if base.F64_ge(g, base.F64_convert_i32_s(aa)) != 0 {
		s = g
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aW != 67 {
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
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+6)))
	if uint32((aY+8192)&65535) < 64512 {
		goto V
	}
	aq = base.F64_add(q, float64(2))
W:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+4)))
	if aZ&64512 != 55296 {
		goto X
	}
	ar = aq
Y:
	s = ar
e:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(W))) = s
	m.G0 = j + 16
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = a8
	goto M
h:
	aX = Fn2490(m, r)
	a = m.M
	ab = aX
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
func Fn1037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, b, c, E, r, aq, g, ar, as, at, s, au, h, av, aw, ax int32
	var ay, i, az, e, j, F, t, G, H, k, u, aA, I, J, K, L int32
	var v, N, w, aB, x, O, y, P, Q, R, l, z, aC, S, T, U int32
	var V, W, A, X, aD, B, Y, C, Z, aE, aF int32
	var f, aG, aH, aI, aJ, n, aa, aK, aL, aM, o, ab, aN, aO, aP int64
	var p, ac, ad, ae, af, ag, aQ, ah, ai, aj, d, ak, al, am, an, D float64
	var q, aR, ao float64
	_, _ = aD, aF
	ap = m.G0
	b = ap - 224
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	r = Fn2481(m, E, 195)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = c + r
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	ac = base.F64_add(base.F64_floor(base.F64_div(p, float64(8.64e+07))), float64(4))
	ad = float64(7)
	ae = base.F64_add(base.F64_mul(base.F64_sub(ac, base.F64_mul(base.F64_floor(base.F64_div(ac, ad)), ad)), float64(3)), float64(30360))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ae))+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(ar)
	af = float64(1)
	ag = base.F64_add(ae, af)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ag))+4)))
	*(*uint8)(unsafe.Add(a, uint32(g+5))) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(ag, af)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(g+6))) = uint8(at)
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	Fn1118(m, b+208, b+112)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+208))
	s = Fn2481(m, E, 195)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = c + s
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	ah = base.F64_add(base.F64_mul(aQ, float64(3)), float64(30392))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ah))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(av)
	ai = float64(1)
	aj = base.F64_add(ah, ai)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aj))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(aj, ai)))+4)))
	*(*uint8)(unsafe.Add(a, uint32(h+6))) = uint8(ax)
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn1115(m, b+208, b+96)
	a = m.M
	d = base.F64_add(base.F64_floor(base.F64_div(p, float64(3.1556952e+10))), float64(1970))
	ak = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(d, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(d, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(d, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(d, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(ak, p) == 0 {
		goto d
	}
	q = base.F64_add(d, float64(-1))
b:
	aR = *(*float64)(unsafe.Add(a, uint32(b)+208))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	i = Fn2481(m, ay, 195)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = c + i
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	ao = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ao
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j < 1 {
		goto e
	}
	F = 2147483647
	if uint32(r) < uint32(F) {
		goto f
	}
	t = F
g:
	G = 2147483647
	if uint32(i) < uint32(G) {
		goto h
	}
	H = G
i:
	k = H
	u = t
j:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+u))))
	*(*uint8)(unsafe.Add(a, uint32(c+k)+4)) = uint8(aA)
	I = k + 1
	if I < k {
		goto k
	}
	J = I
l:
	K = u + 1
	if K < j+t {
		k = J
		u = K
		goto j
	}
e:
	L = 0
	if L < j {
		goto m
	}
	v = L
n:
	N = 1
	w = v + N
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	aB = 32
	*(*uint8)(unsafe.Add(a, uint32(e+v)+4)) = uint8(aB)
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x < N {
		goto o
	}
	O = 2147483647
	if uint32(s) < uint32(O) {
		goto p
	}
	y = O
q:
	P = w + i
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto r
	}
	R = Q
s:
	l = R
	z = y
t:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+z))))
	*(*uint8)(unsafe.Add(a, uint32(c+l)+4)) = uint8(aC)
	S = l + 1
	if S < l {
		goto u
	}
	T = S
v:
	U = z + 1
	if U < x+y {
		l = T
		z = U
		goto t
	}
o:
	V = x + w
	W = 0
	if W < V {
		goto w
	}
	A = W
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	X = 32
	*(*uint8)(unsafe.Add(a, uint32(e+A)+4)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aR
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	aa = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aD = Fn1087(m, b+80, b+64, b+48)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(e+B)+4)) = uint8(X)
	Y = -1
	if Y < B {
		goto y
	}
	C = Y
z:
	Z = C + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if base.F64_lt(q, float64(0)) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 2
	aE = 45
	*(*uint8)(unsafe.Add(a, uint32(e+Z)+4)) = uint8(aE)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_abs(q)
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	ab = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	aP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aF = Fn1087(m, b+32, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = b + 224
	return
a:
	return
d:
	al = float64(366)
	am = float64(400)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, am)), am)), float64(0)) != 0 {
		D = al
		goto c
	}
	an = float64(100)
	if base.F64_eq(base.F64_sub(d, base.F64_mul(base.F64_floor(base.F64_div(d, an)), an)), float64(0)) != 0 {
		goto B
	}
	if base.F64_eq(base.F64_add(d, base.F64_mul(base.F64_floor(base.F64_mul(d, float64(0.25))), float64(-4))), float64(0)) != 0 {
		D = al
		goto c
	}
B:
	D = float64(365)
c:
	if base.F64_le(base.F64_add(base.F64_mul(D, float64(8.64e+07)), ak), p) == 0 {
		q = d
		goto b
	}
	q = base.F64_add(d, float64(1))
	goto b
f:
	t = r
	goto g
h:
	H = i
	goto i
k:
	J = 2147483647
	goto l
m:
	v = j
	goto n
p:
	y = s
	goto q
r:
	R = P
	goto s
u:
	T = 2147483647
	goto v
w:
	A = V
	goto x
y:
	C = B
	goto z
}
func Fn1060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, n, ae, af, ag, ah, o, ai, aj, ak, al, p, am, an, ao, ap int64
	var aq, ar, as, at, au, av, A, j, aw, ax int64
	var ay, b, q, az, aA, B, aB, aC, C, D, aD, aE, E, aF, aG, aH int32
	var aI, aJ, aK, aL int32
	var r, aM, aN, F, G, H, s, aO, aP, I, J, K, t, aQ, aR, L float64
	var N, O, P, aS, aT, c, u, Q, R, f, aU, aV, d, v, S, T float64
	var g, aW, aX, e, w, U, V, k, W, X, l, Y, x, Z, h, aa float64
	var ab, ac, y, ad, aY, z float64
	i = 0
	ay = m.G0
	b = ay - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	q = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != q {
		B = q
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	if n != 1 {
		goto g
	}
	F = r
	G = r
h:
	H = base.F64_sub(G, F)
	B = base.F64_ne(H, H)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		C = q
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	if o != 1 {
		goto j
	}
	I = s
	J = s
k:
	K = base.F64_sub(J, I)
	C = base.F64_ne(K, K)
i:
	D = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != D {
		E = D
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	if p != 1 {
		goto m
	}
	L = t
	N = t
n:
	O = base.F64_sub(N, L)
	E = base.F64_ne(O, O)
l:
	P = math.Float64frombits(uint64(0x7ff8000000000000))
	if C|B|E != 0 {
		z = P
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF != 1 {
		goto o
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aS
p:
	u = float64(0)
	if base.F64_gt(c, u)|base.F64_lt(c, u) != 1 {
		f = u
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto q
	}
	f = c
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH != 1 {
		goto r
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aU
s:
	v = float64(0)
	if base.F64_gt(d, v)|base.F64_lt(d, v) != 1 {
		g = v
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	g = d
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ != 1 {
		goto u
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = aW
v:
	w = float64(0)
	if base.F64_gt(e, w)|base.F64_lt(e, w) != 1 {
		k = w
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	k = e
d:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	W = base.F64_div(g, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	X = base.F64_floor(W)
	l = base.F64_add(f, X)
	Y = base.F64_sub(l, l)
	if base.F64_ne(Y, Y) != 0 {
		z = P
		goto e
	}
	x = base.F64_add(g, base.F64_mul(X, float64(-12)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	if base.F64_gt(x, float64(1)) != 0 {
		goto x
	}
	Z = float64(10)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Z
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn2604(m, b+240, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	if base.F64_le(x, float64(1)) != 0 {
		goto z
	}
	h = l
A:
	if base.F64_ge(h, float64(0)) != 0 {
		goto B
	}
	aa = base.F64_add(h, float64(-399))
C:
	ab = float64(400)
	ac = base.F64_trunc(base.F64_div(aa, ab))
	y = base.F64_sub(h, base.F64_mul(ac, ab))
	ad = base.F64_mul(y, float64(0.25))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ad
	aY = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = base.F64_add(base.F64_add(k, base.F64_add(base.F64_add(base.F64_mul(ac, float64(146097)), base.F64_add(base.F64_trunc(base.F64_div(base.F64_add(base.F64_mul(aY, float64(153)), float64(2)), float64(5))), base.F64_sub(base.F64_add(base.F64_mul(y, float64(365)), base.F64_trunc(ad)), base.F64_trunc(base.F64_div(y, float64(100)))))), float64(-719468))), float64(-1))
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 256
	return
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn1001(m, b+240, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	aM = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn1001(m, b+224, b+144)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		aN = *(*float64)(unsafe.Add(a, uint32(b)+224))
		F = aN
		G = aM
		goto h
	}
a:
	return
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn1001(m, b+240, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	aO = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn1001(m, b+224, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+224))
	I = aP
	J = aO
	goto k
m:
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn1001(m, b+240, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn1001(m, b+224, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+224))
	L = aR
	N = aQ
	goto n
o:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn989(m, b+240, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = aT
	goto p
q:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		f = Q
		goto b
	}
	f = R
	goto b
r:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn989(m, b+240, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = aV
	goto s
t:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		g = S
		goto c
	}
	g = T
	goto c
u:
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn989(m, b+240, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aX
	goto v
w:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		k = U
		goto d
	}
	k = V
	goto d
x:
	Z = float64(-2)
	goto y
z:
	h = base.F64_add(l, float64(-1))
	goto A
B:
	aa = h
	goto C
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, b, O, aL, P, p, x, aM, y, aN, aO, z, aP, Q, aQ, R int32
	var S, A, B, C, n, D, E, F, T, G, e, U, V, aR, aS, W int32
	var X, H, aT, aU, aV, Y, I, aW, aX, J, aY, Z, aZ, aa, a0, ab int32
	var K, j, a1, a2, ac, ad, ae, af, ag, ah, ai, aj, a3, ak, al, am int32
	var an, q, r, a4, s, t, a5, ao, a6, ap, L, aq, ar, as, a7, at int32
	var d, au, av, a8, aw, ax, ay, az, aA int32
	var a9, ba, u, bb, aB, aC, bc, bd, aD, be, bf, bg, N, bh, bi, k int64
	var aE, aF, bj, v, h, aG, aH, bk int64
	var i, c, aI, aJ, o, f, w, l, g float64
	_, _, _ = aP, aU, a4
	aK = m.G0
	b = aK - 192
	m.G0 = b
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	O = Fn1534(m, b+144)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = 195
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = base.B2i32(base.I32_wrap_i64(u) == P) & base.B2i32(base.I32_wrap_i64(bb) == P)
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = base.I32_trunc_sat_f64_u(i)
	aM = *(*int32)(unsafe.Add(a, _consts[74]))
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(c)
	if aM != y {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, _consts[75]))
	if aN != x {
		goto c
	}
	aO = 0
	z = *(*int32)(unsafe.Add(a, _consts[76]))
	if z == aO {
		goto c
	}
	aP = 0
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	aB = *(*int64)(unsafe.Add(a, _consts[78]))
	aI = *(*float64)(unsafe.Add(a, _consts[79]))
	if p != 0 {
		q = z
		r = Q
		v = aB
		w = aI
		goto d
	}
	s = z
	t = Q
	h = aB
	l = aI
e:
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	ao = Fn2481(m, a5, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ap = 2147483647
	if uint32(ao) < uint32(ap) {
		goto r
	}
	L = ap
s:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	as = base.I32_trunc_sat_f64_s(c)
t:
	a7 = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	d = at + L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	bk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	au = Fn2607(m, b+16, b)
	a = m.M
	if au != 2 {
		aw = au
		goto i
	}
	if base.I32_wrap_i64(h) == 2 {
		goto f
	}
	if h&4294967167 != 67 {
		goto f
	}
	av = base.I32_trunc_sat_f64_u(l)
	if av != 0 {
		goto u
	}
	g = float64(0)
j:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto k
	}
	az = base.I32_trunc_sat_f64_s(g)
v:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(L)
	m.G0 = b + 192
	return
a:
	return
d:
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = x
	*(*int32)(unsafe.Add(a, _consts[74])) = y
	*(*int32)(unsafe.Add(a, _consts[76])) = q
	*(*int64)(unsafe.Add(a, _consts[78])) = v
	*(*float64)(unsafe.Add(a, _consts[79])) = w
	*(*int32)(unsafe.Add(a, _consts[77])) = r
	s = q
	t = r
	h = v
	l = w
	goto e
c:
	if p == 0 {
		goto b
	}
	aQ = 0
	R = *(*int32)(unsafe.Add(a, _consts[80]))
	if R == aQ {
		goto b
	}
	S = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	C = S
	D = R
	F = S
	B = C
	n = D
	E = F
w:
	T = B + 1
	if T < B {
		goto x
	}
	G = T
y:
	if G != 512 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A+n))) = 0
z:
	e = A + n
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V != y {
		goto A
	}
	if U == x {
		goto B
	}
A:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(V)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	bc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	aR = Fn2594(m, b+128, b+112)
	a = m.M
	if aR == 0 {
		goto l
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(U)
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aS = Fn2594(m, b+96, b+80)
	a = m.M
	if aS == 0 {
		goto l
	}
B:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E == 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A+E))) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	*(*int32)(unsafe.Add(a, _consts[80])) = n
C:
	if H == 0 {
		goto b
	}
	if W != 0 {
		goto D
	}
	N = 1
E:
	aJ = base.F64_convert_i32_s(W)
	if p != 0 {
		q = H
		r = X
		v = N
		w = aJ
		goto d
	}
	s = H
	t = X
	h = N
	l = aJ
	goto e
b:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	I = Fn1011(m, b+64, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	J = *(*int32)(unsafe.Add(a, _consts[81]))
	k = *(*int64)(unsafe.Add(a, _consts[82]))
	o = *(*float64)(unsafe.Add(a, _consts[83]))
	if p == aX {
		s = I
		t = J
		h = k
		l = o
		goto e
	}
	aY = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	aa = Fn2481(m, aZ, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = 2147483647
	if uint32(aa) < uint32(ab) {
		goto F
	}
	K = ab
G:
	j = Z + K
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if base.F64_gt(c, float64(-2.147483649e+09)) == a1 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ae = base.I32_trunc_sat_f64_s(c)
H:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ae
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto n
	}
	ah = base.I32_trunc_sat_f64_s(i)
I:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	bj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	ai = Fn2607(m, b+48, b+32)
	a = m.M
	if ai != 2 {
		ak = ai
		goto o
	}
	if base.I32_wrap_i64(k) == 2 {
		goto g
	}
	if k&4294967167 != 67 {
		goto g
	}
	aj = base.I32_trunc_sat_f64_u(o)
	if aj != 0 {
		goto J
	}
	f = float64(0)
p:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto q
	}
	an = base.I32_trunc_sat_f64_s(f)
K:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = an
	*(*uint16)(unsafe.Add(a, uint32(j)+20)) = uint16(J)
	*(*int32)(unsafe.Add(a, _consts[80])) = K
	q = I
	r = J
	v = k
	w = o
	goto d
x:
	G = 2147483647
	goto y
l:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y != 0 {
		C = G
		D = Y
		F = n
		B = C
		n = D
		E = F
		goto w
	}
	goto b
D:
	N = 72
	goto E
F:
	K = aa
	goto G
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto L
	}
	ac = 2147483647
M:
	if base.F64_ne(c, c) != 0 {
		goto N
	}
	ad = ac
O:
	ae = ad
	goto H
L:
	ac = -2147483648
	goto M
N:
	ad = 0
	goto O
n:
	if base.F64_lt(i, float64(0)) != 0 {
		goto P
	}
	af = 2147483647
Q:
	if base.F64_ne(i, i) != 0 {
		goto R
	}
	ag = af
S:
	ah = ag
	goto I
P:
	af = -2147483648
	goto Q
R:
	ag = 0
	goto S
g:
	f = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(o))
	goto p
o:
	if ak != 0 {
		f = float64(0)
		goto p
	}
	goto g
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(Z+aj)))
	ak = base.B2i32(a3 == 0)
	goto o
q:
	if base.F64_lt(f, float64(0)) != 0 {
		goto T
	}
	al = 2147483647
U:
	if base.F64_ne(f, f) != 0 {
		goto V
	}
	am = al
W:
	an = am
	goto K
T:
	al = -2147483648
	goto U
V:
	am = 0
	goto W
r:
	L = ao
	goto s
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto X
	}
	aq = 2147483647
Y:
	if base.F64_ne(c, c) != 0 {
		goto Z
	}
	ar = aq
aa:
	as = ar
	goto t
X:
	aq = -2147483648
	goto Y
Z:
	ar = 0
	goto aa
f:
	g = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(l))
	goto j
i:
	if aw != 0 {
		g = float64(0)
		goto j
	}
	goto f
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(at+av)))
	aw = base.B2i32(a8 == 0)
	goto i
k:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ab
	}
	ax = 2147483647
ac:
	if base.F64_ne(g, g) != 0 {
		goto ad
	}
	ay = ax
ae:
	az = ay
	goto v
ab:
	ax = -2147483648
	goto ac
ad:
	ay = 0
	goto ae
}
func Fn1202(m *base.Module) int32 {
	a := m.M
	var ak, al, b, am, p, C, an, ao, ap, aq, ar, as, g, at, au, u int32
	var av, aw, ax, ay, az, aA, v, i, D, aB, aC, aD, k, aE, aF, E int32
	var aG, aH, aI, F, aJ, d, G, aK, aL, H, j, aM, f, e, w, I int32
	var J, aN, K, L, aO, aP, aQ, aR, aS, aT, aU, aV, aW, N, q, l int32
	var aX, x, aY, aZ, a0, a1, a2, a3, a4, a5, O, P, Q, a6, r, R int32
	var a7, s, a8, a9, y, n, t, ba, bb, z, S, bc, T, bd, U, be int32
	var bf, bg, bh, bi, bj, h, bk, bl, A, bm, bn, bo, bp, bq, br, B int32
	var o, bs, bt, bu, c, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL float64
	var V, bM, bN, bO, bP, bQ, bR, bS float64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ak, an, aq, av, ay, aB, aD, aF, aI, aM, aR, aU, a0, a3, a7, bd
	_, _, _, _, _ = be, bh, bm, bp, bs
	ak = 0
	al = m.G0
	b = al - 240
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, _consts[84]))
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	C = *(*int32)(unsafe.Add(a, _consts[86]))
	if C <= p {
		g = -1
		goto e
	}
	bw = *(*float64)(unsafe.Add(a, _consts[87]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto k
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, _consts[88]))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(bx)+p<<1)+4)))
	g = ap
e:
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	if g&-1024 != 55296 {
		i = g
		goto c
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[84]))
	if au&144 == at {
		i = g
		goto c
	}
	u = p + 1
	if C <= u {
		i = g
		goto c
	}
	bz = *(*float64)(unsafe.Add(a, _consts[87]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto l
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, _consts[88]))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(bA)+u<<1)+4)))
	v = ax
m:
	if v&64512 != 56320 {
		i = g
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 2
	i = g<<10 + v + -56613888
c:
	D = *(*int32)(unsafe.Add(a, _consts[85]))
	if i == 92 {
		goto n
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aC + D
	c = i
a:
	m.G0 = b + 240
	return c
k:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, _consts[88]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(by)+p)+4)))
	g = as
	goto e
l:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, _consts[88]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+base.I32_trunc_sat_f64_u(bB)+u)+4)))
	v = aA
	goto m
o:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = 4673713867396743168
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn1174(m, w, b+32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aD = 0
	k = D + 1
	*(*int32)(unsafe.Add(a, _consts[85])) = k
	aE = *(*int32)(unsafe.Add(a, _consts[86]))
	if aE <= k {
		goto p
	}
	bC = *(*float64)(unsafe.Add(a, _consts[87]))
	if base.F64_eq(bC, float64(0)) != 0 {
		goto q
	}
	aF = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*float64)(unsafe.Add(a, _consts[88]))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(bD)+k<<1)+4)))
	d = aG
	G = E
r:
	aK = Fn1600(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK <= -1 {
		goto s
	}
	c = -2
	goto a
q:
	aI = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, _consts[88]))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(bE)+k)+4)))
	d = aJ
	G = F
	goto r
p:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = 4665412554607034368
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn1174(m, k, b+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
s:
	H = 1
	j = int32(uint32(am)>>4) & H
	aM = 0
	f = *(*int32)(unsafe.Add(a, _consts[85]))
	e = f + H
	*(*int32)(unsafe.Add(a, _consts[85])) = e
	w = 8
	switch d + -98 {
	case 0:
		c = w
		goto a
	case 1:
		goto t
	default:
	case 4:
		goto u
	case 12:
		goto v
	case 16:
		goto w
	case 18:
		goto x
	case 19:
		goto y
	case 20:
		goto z
	case 22:
		goto A
	}
	if d&65528 != 48 {
		goto B
	}
	if j == 0 {
		goto C
	}
	if d != 48 {
		Q = w
		goto D
	}
	x = 0
	aY = *(*int32)(unsafe.Add(a, _consts[86]))
	if aY <= e {
		c = x
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[86]))
	if aZ <= e {
		O = -1
		goto f
	}
	bI = *(*float64)(unsafe.Add(a, _consts[87]))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto E
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, _consts[88]))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(bJ)+e<<1)+4)))
	P = a2
F:
	if uint32(P+-58) < 4294967286 {
		c = x
		goto a
	}
	Q = x
D:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = 4673815022466498560
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn1174(m, Q, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aP = *(*int32)(unsafe.Add(a, _consts[86]))
	if aP <= e {
		l = -1
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[86]))
	if aQ <= e {
		N = -1
		goto h
	}
	bF = *(*float64)(unsafe.Add(a, _consts[87]))
	if base.F64_eq(bF, float64(0)) != 0 {
		goto G
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, _consts[88]))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(bG)+e<<1)+4)))
	q = aT
H:
	if uint32(q&-33+-91) < 4294967270 {
		l = q
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = f + 2
	c = q & 31
	goto a
y:
	K = Fn1597(m, 117)
	a = m.M
	if -1 < K {
		c = K
		goto a
	}
	L = 117
	if j == 0 {
		c = L
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = 4673691877164187648
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn1174(m, L, b+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	I = Fn1597(m, 120)
	a = m.M
	if -1 < I {
		c = I
		goto a
	}
	J = 120
	if j == 0 {
		c = J
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = 4673680882047909888
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn1174(m, J, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c = 12
	goto a
z:
	c = 11
	goto a
x:
	c = 9
	goto a
w:
	c = 13
	goto a
v:
	c = 10
	goto a
g:
	if j != 0 {
		goto I
	}
	if l == 95 {
		goto J
	}
	if uint32(l+-58) < 4294967286 {
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, _consts[85])) = f + 2
	c = l & 31
	goto a
h:
	q = N
	goto H
G:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, _consts[88]))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+base.I32_trunc_sat_f64_u(bH)+e)+4)))
	N = aW
	goto h
K:
	*(*int32)(unsafe.Add(a, _consts[85])) = f
	c = 92
	goto a
I:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = 4673702872280465408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn1174(m, l, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if d&65534 != 56 {
		goto L
	}
	if j == 0 {
		c = d
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = 4673815022466498560
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	Fn1174(m, d, b+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	r = d + -48
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	if R <= e {
		c = r
		goto a
	}
	a7 = 0
	bL = *(*float64)(unsafe.Add(a, _consts[88]))
	s = G + base.I32_trunc_sat_f64_u(bL)
	V = *(*float64)(unsafe.Add(a, _consts[87]))
	if base.F64_eq(V, float64(0)) != 0 {
		goto M
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(s+e<<1)+4)))
	y = a8
N:
	if uint32(y+-56) < 4294967288 {
		c = r
		goto a
	}
	n = y + r<<3 + -48
	if 255 < uint32(n) {
		c = r
		goto a
	}
	t = f + 2
	*(*int32)(unsafe.Add(a, _consts[85])) = t
	if t < R {
		goto O
	}
	c = n
	goto a
f:
	P = O
	goto F
E:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, _consts[88]))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+base.I32_trunc_sat_f64_u(bK)+e)+4)))
	O = a5
	goto f
M:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s+e)+4)))
	y = a9
	goto N
O:
	if base.F64_ne(V, float64(0)) != 0 {
		goto P
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(s+t)+4)))
	z = ba
Q:
	if 4294967288 <= uint32(z+-56) {
		goto R
	}
	c = n
	goto a
P:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(s+t<<1)+4)))
	z = bb
	goto Q
R:
	S = z + n<<3 + -48
	if 255 < uint32(S) {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = f + 3
	c = S
	goto a
L:
	if j == 0 {
		goto i
	}
	T = b + 128
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u((base.B2i32(uint32(d+-123) < 3) | (base.B2i32(d == 93) | (base.B2i32(d == 91) | (base.B2i32(d&-2 == 40) | (base.B2i32(d == 63) | (base.B2i32(d == 43) | (base.B2i32(d&-5 == 42) | (base.B2i32(d == 36) | base.B2i32(d&-3 == 92))))))))) & 1)
	if d&65533 == 45 {
		goto i
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto o
	}
i:
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = f
	U = *(*int32)(unsafe.Add(a, _consts[86]))
	if U <= f {
		h = -1
		goto j
	}
	bN = *(*float64)(unsafe.Add(a, _consts[87]))
	if base.F64_eq(bN, float64(0)) != 0 {
		goto S
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, _consts[88]))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf+base.I32_trunc_sat_f64_u(bO)+f<<1)+4)))
	h = bg
j:
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	if h&-1024 != 55296 {
		o = h
		goto d
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[84]))
	if bl&144 == bk {
		o = h
		goto d
	}
	A = f + 1
	if U <= A {
		o = h
		goto d
	}
	bQ = *(*float64)(unsafe.Add(a, _consts[87]))
	if base.F64_eq(bQ, float64(0)) != 0 {
		goto T
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, _consts[88]))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(bR)+A<<1)+4)))
	B = bo
U:
	if B&64512 != 56320 {
		o = h
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 2
	o = h<<10 + B + -56613888
d:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[89]))
	bu = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = bt + bu
	c = o
	goto a
S:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, _consts[88]))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(bP)+f)+4)))
	h = bj
	goto j
T:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, _consts[88]))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+base.I32_trunc_sat_f64_u(bS)+A)+4)))
	B = br
	goto U
}
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, g, c, I, J, K, L, N, O, n, o, P, Q, R, S, p int64
	var q, T, U, V, W, r, s, t, u, X, Y, v, w, x, y, Z int64
	var aa, h, z, A, ab, ac, ad, e, ae, af, ag, ah, B, C, ai, aj int64
	var ak, al, D int64
	var am, b, i, an, ao, ap, aq, ar, j, as, k, E, F, G, at, au int32
	var av, aw, ax, H, ay, az, aA, aB int32
	var aC, aD, aE, l, aF, f float64
	d = 0
	am = m.G0
	b = am - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == d {
		goto c
	}
	if g != 7 {
		goto f
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto c
	}
f:
	i = base.I32_wrap_i64(g)
	if uint32(i+-1) < 2 {
		goto d
	}
	if i == 195 {
		goto d
	}
	if i != 67 {
		goto g
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	Fn1365(m, b+432, b+320, b+304, b+288)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao == 6 {
		goto i
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(aD, float64(0)) != 0 {
		goto j
	}
	Fn2501(m, 42, 41528)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2501(m, 42, 41496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 5200)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	goto h
a:
	return
i:
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	j = Fn2481(m, ar, 7)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = aq + j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 281474976841728
	E = j + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto k
	}
	G = F
l:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(j)
	aE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(aE, float64(0)) != 0 {
		goto m
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	o = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn1142(m, b+512, b+224, b+208, b+192, 1512546099)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
n:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn1142(m, b+512, b+176, b+160, b+144, -2091850227)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	v = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn1142(m, b+512, b+128, b+112, b+96, 378559351)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(h) != 7 {
		e = h
		f = l
		goto e
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		e = h
		f = l
		goto e
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	A = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn1127(m, b+496, b+80, b+64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	e = ad
	f = aF
e:
	H = base.I32_wrap_i64(e)
	if H != 5 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = f
b:
	B = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn1140(m, b+512, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 528
	return
k:
	G = E
	goto l
m:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	q = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	Fn1142(m, b+512, b+272, b+256, b+240, -1892672149)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = f
	if H&-129 == 67 {
		ae = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn982(m, b+496, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1339(m *base.Module) int32 {
	b := m.M
	var R, a, f, S, T, c, U, e, g, h, i, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, j int32
	var k, l, n, o, p, d, ai, q, r, s, t, aj, ak, u, v, w int64
	var x, al, am, y, z, A, B, an, ao, C, D, E, F, ap, aq, G int64
	var H, I, J, ar, as, K, L, at, au, av, aw, N, O, ax, ay, az int64
	var aA, P, Q, aB, aC, aD, aE int64
	_ = ad
	R = m.G0
	a = R - 752
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[90]))
	if f != 0 {
		j = f
		goto b
	}
	S = *(*int32)(unsafe.Add(b, _consts[0]))
	T = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	c = Fn2481(m, T, 7)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = S + c
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 281474978283520
	g = c + 16
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(b, _consts[90])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(c)
	k = 4676224052442955776
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = k
	l = 4678895865698451456
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	ai = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	Fn1519(m, a+672, a+432, a+416, a+400, a+384, 3)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 4675406015791890432
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = r
	s = 4678894766186823680
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = t
	aj = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ak
	Fn1312(m, a+672, a+368, a+352, a+336, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = 4674863956559396864
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = v
	w = 4678891467651940352
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = x
	al = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = am
	Fn1312(m, a+672, a+320, a+304, a+288, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 4676225151954583552
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = z
	A = 4678892567163568128
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = B
	an = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ao
	Fn1312(m, a+672, a+272, a+256, a+240, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = 4676156982233661440
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = D
	E = 4678893666675195904
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = F
	ap = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aq
	Fn1312(m, a+672, a+224, a+208, a+192, 10)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = H
	I = 4678896965210079232
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = J
	ar = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = as
	Fn1312(m, a+672, a+176, a+160, a+144, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	K = 4678890368140312576
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = L
	at = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = au
	av = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = av
	aw = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aw
	Fn1312(m, a+672, a+128, a+112, a+96, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = 4625196817309499392
	ac = *(*int32)(unsafe.Add(b, _consts[94]))
	if ac != 0 {
		goto e
	}
	ad = Fn1338(m)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	N = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = N
	O = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = O
	ax = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = N
	Fn1312(m, a+672, a+80, a+64, a+48, 10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	P = 4674611068885008384
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = Q
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	aB = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aC
	aD = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aD
	aE = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aE
	Fn1312(m, a+672, a+32, a+16, a, 2)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, _consts[90]))
	j = ah
b:
	m.G0 = a + 752
	return j
a:
	return 0
c:
	i = g
	goto d
}
func Fn1379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, z, ao, ap, A, B, aq, C, D, ar, as, at, au, g, av, aw int64
	var h, E, F, ax, ay, az, G, i, H, aA, aB, aC, aD, I, aE, aF int64
	var J, K, aG, aH, L, aI, aJ, N, O, aK, aL, aM, aN, aO, aP int64
	var aQ, b, aR, P, Q, q, l, aS, aT, aU, aV, j, aW, R, n, S int32
	var aX, d, aY, T, U, V, W, k, o, aZ, X, Y, a0, Z, aa, a1 int32
	var a2, a3, ab, a4, a5, r, a6, a7, a8, s, a9, ba, ac, bb, bc, bd int32
	var ad, be, bf, t, u, v, e, ae, bg, bh, af, bi, bj, bk, bl, ag int32
	var bm, bn, bo, c, ah, w, bp, bq, br, bs, bt, p, bu, bv, bw, bx int32
	var x, ai, by int32
	var y, aj, bz, bA, bB, ak, al, bC, am, an, bD, bE float64
	_, _ = bn, bs
	f = 0
	aQ = m.G0
	b = aQ - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR == 0 {
		goto n
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[48]))))
	q = P * 12
	l = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	if uint32(aS) <= uint32(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))) = l + Q
	aT = *(*int32)(unsafe.Add(a, _consts[51]))
	aU = 72
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(l)>>4)))) = uint8(aU)
	j = l
p:
	aW = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	n = R + j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	S = j + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, R+S, int32(0), int32(32))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	d = Fn2481(m, aX, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if -1 < j {
		V = j
		goto q
	}
	y = base.F64_convert_i32_u(j)
	if base.F64_lt(y, float64(0)) != 0 {
		goto r
	}
	T = 2147483647
s:
	if base.F64_ne(y, y) != 0 {
		goto t
	}
	U = T
u:
	V = U
q:
	W = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	o = k + d
	z = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 30
	aj = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aj
	if d == W {
		goto b
	}
	aZ = 0
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	if X == aZ {
		goto b
	}
	Y = int32(uint32(d) >> 4)
	if uint32(d) < uint32(X) {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = int32(uint32(d) >> 5)
	aa = a0 + Z&134217472 + Z&224
	ao = *(*int64)(unsafe.Add(a, uint32(aa)))
	ap = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if ao&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(ap^-1) == 0 {
		goto w
	}
v:
	a1 = *(*int32)(unsafe.Add(a, _consts[12]))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(d)>>9)))) = uint8(a2)
w:
	a3 = *(*int32)(unsafe.Add(a, _consts[51]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a3+Y))))
	if ab == 30 {
		goto b
	}
	if ab == 246 {
		goto b
	}
	a4 = 30
	a5 = *(*int32)(unsafe.Add(a, _consts[97]))
	r = int32(uint32(d) >> 13)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+r))))
	switch a6 + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if A == 0 {
		goto d
	}
	if A != 7 {
		goto z
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		goto d
	}
z:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	ad = 0
	D = B & 4294967295
	if D == 72 {
		t = ad
		goto A
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	Fn1512(m, b+240, b+176)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn2582(m, b+160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+240))
	t = base.I32_trunc_sat_f64_u(bA)
A:
	u = k + t
	bB = *(*float64)(unsafe.Add(a, uint32(l0)))
	v = k + base.I32_trunc_sat_f64_u(bB)
	e = ad
B:
	if D != 72 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if ae <= e {
		goto f
	}
	if uint32(ae) <= uint32(e) {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bg) <= uint32(e) {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(k+bh+e<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
h:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	p = e + 1
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	Fn1380(m, b+304, b+96, b+80)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = p
	goto B
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 30
	*(*float64)(unsafe.Add(a, uint32(l0))) = aj
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto E
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto j
	}
c:
	m.G0 = b + 320
	return
n:
	Fn2501(m, 42, 38600)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aV = Fn2503(m, Q, 72)
	a = m.M
	j = aV
	goto p
a:
	return
r:
	T = -2147483648
	goto s
t:
	U = 0
	goto u
m:
	bd = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(d)>>4)))) = uint8(a4)
	goto b
y:
	if d&8191 != 0 {
		goto b
	}
	goto m
x:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[98]))
	s = a8 + r*12
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if a9&8 == a7 {
		ac = r
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ac = ba
F:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	bc = base.I32_rem_u_s(d-ac<<13, bb)
	if bc == 0 {
		goto m
	}
	goto b
g:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	goto h
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if az != 0 {
		goto G
	}
	if t == 0 {
		goto d
	}
G:
	bn = 0
	bo = m.G0
	c = bo - 16
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, _consts[54]))
	w = ah + base.I32_trunc_sat_f64_u(bC)
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bp) < 5 {
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 4 < uint32(bq) {
		goto I
	}
H:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = G
e:
	bs = 0
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[55])) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[54])) = aB
	m.G0 = c + 16
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	Fn983(m, b+304, b+112)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto d
C:
	av = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn1088(m, b+208, b+144)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bj) < 3 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(bk) <= 2 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(k+bl)+16))
	if h == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(h) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
l:
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(F+-1) {
		goto K
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+192))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		p = e
		goto i
	}
	goto f
D:
	if g&4398046511104 != 0 {
		af = b + 304
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
k:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	goto l
J:
	if h&4398046511104 != 0 {
		ag = b + 192
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto l
K:
	if F == 0 {
		p = e
		goto i
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	bm = Fn2487(m, b+128)
	a = m.M
	if bm == 0 {
		p = e
		goto i
	}
	goto f
I:
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(ah+br)+32))
	if i == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
		*(*int64)(unsafe.Add(a, uint32(c))) = H
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		goto e
	}
	if i&4398046511104 != 0 {
		Fn2482(m, c, i)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
j:
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bD) == 57728 {
		goto c
	}
	N = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1139(m, b+304, b+48, b+32, 132808088)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if x&-129 == 67 {
		goto c
	}
	if x < 6 {
		goto c
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ai = 0
	if base.B2i32(x != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bE) != ai) == ai {
		goto c
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn1148(m, b+272, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto c
E:
	if L == 0 {
		goto c
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	bw = Fn2487(m, b+64)
	a = m.M
	if bw == 0 {
		goto c
	}
	goto j
	goto j
}
func Fn1510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, f, G, av, H, aw, ax, ay, az, I, J, aA, aB, o, K, aC int64
	var aD, L, aE, aF, aG, N, aH, aI, aJ, aK, aL, O, P, aM, aN, Q int64
	var c, R, S, aO, aP, aQ, aR int64
	var aS, b, u, aT, d, v, aU, w, g, T, U, V, W, p, X, aV int32
	var aW, Y, Z, h, x, aX, aa, aY, ab, ac, aZ, ad, q, a0, y, z int32
	var r, ae, af, a1, s, A, t, a2, ag, i, ah, ai, a3, aj, ak, a4 int32
	var al, B, a5, a6, am, C, an, ao, j, ap, a7, a8, D, E, F, a9 int32
	var aq, ba, e, ar, as, at, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var k, bk, l, au, bl float64
	n = 0
	aS = m.G0
	b = aS - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	u = Fn1360(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(u)
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	Fn1504(m, b+448, b+272)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	v = d + u
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aU * 20
	g = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = w + g
	if base.I32_wrap_i64(f) != 5 {
		goto h
	}
	if w < 1 {
		goto b
	}
	U = base.I32_trunc_sat_f64_u(k)
	V = 2147483647
	if uint32(U) < uint32(V) {
		goto i
	}
	W = V
j:
	p = g
k:
	X = d + p
	aV = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if aV != W {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(X+18))))
	if aW&255 == 5 {
		e = p
		goto c
	}
l:
	Y = p + 20
	if Y < T {
		p = Y
		goto k
	}
b:
	bb = Fn1360(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(bb)
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	Fn1090(m, b+448, b+160, b+144)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(bl, float64(0)) != 0 {
		goto m
	}
	be = Fn1360(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(be)
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn1121(m, b+384, b+128, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
d:
	m.G0 = b + 464
	return
m:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	P = 4674463734326886400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn1168(m, b+384, b+96, b+80)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	S = 4678155894372958208
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn992(m, b+336, b+64, b+48, b+32, b+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn2499(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if e == 0 {
		goto b
	}
	ar = d + e
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+16)))
	if as&1 != 0 {
		goto b
	}
	at = int32(uint32(as) >> 8)
	o = base.I64_extend_i32_u(at)
	au = *(*float64)(unsafe.Add(a, uint32(ar)+8))
	if at != 58 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	Fn2591(m, b+448, b+176)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto d
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if Z&8 != 0 {
		goto o
	}
	if w < 1 {
		goto b
	}
	h = g
p:
	x = d + h
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if aX != l2 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if aa == base.I32_trunc_sat_f64_u(k) {
		e = h
		goto c
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	aY = Fn2594(m, b+208, b+192)
	a = m.M
	if aY != 0 {
		e = h
		goto c
	}
q:
	ab = h + 20
	if ab < T {
		h = ab
		goto p
	}
	goto b
i:
	W = U
	goto j
o:
	if Z&32 == 0 {
		goto r
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	ac = b + 448
	aZ = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(b+256)))
	q = ad + base.I32_trunc_sat_f64_u(bk)
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	y = ad + a0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	r = z & 31
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = int32(1) << (uint(z) % 32)
	if af < 16 {
		s = aZ
		goto e
	}
	if 15 < uint32(r) {
		goto s
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(r) % 32))
t:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto f
	}
	s = base.I32_trunc_sat_f64_s(l)
e:
	A = int32(int64(y) + int64(int32(20)<<(uint(z)%32)))
	if s == 0 {
		goto u
	}
	base.MemoryFill(m, A, int32(0), s)
u:
	if ae < 1 {
		goto v
	}
	t = 0
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(y+t*20)))
	ag = a2
x:
	i = ag & int32(int64(int32(2)<<(uint(r)%32))+int64(int32(-1)))
	if af < 32769 {
		goto y
	}
	ah = 2
	ai = A + int32(uint32(i)>>(uint(ah)%32))*20 + i<<(uint(ah)%32)&12
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a3 != 0 {
		goto g
	}
	aj = t + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	B = aj
z:
	if B != ae {
		t = B
		goto w
	}
v:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = I
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	a6 = a5 & 223
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(a6)
r:
	am = d + g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	an = int32(int64(am) + int64(int32(20)<<(uint(C)%32)))
	ao = l2
A:
	j = ao & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if int32(1)<<(uint(C)%32) < 32769 {
		goto B
	}
	ap = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(an+int32(uint32(j)>>(uint(ap)%32))*20+j<<(uint(ap)%32)&12)))
	D = a7
C:
	if D == 0 {
		goto b
	}
	E = g + -20 + D*20
	F = d + E
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a9 != l2 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aq == base.I32_trunc_sat_f64_u(k) {
		e = E
		goto c
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	ba = Fn2594(m, b+240, b+224)
	a = m.M
	if ba != 0 {
		e = E
		goto c
	}
D:
	ao = j + 1
	goto A
f:
	a1 = Fn2490(m, l)
	a = m.M
	s = a1
	goto e
s:
	l = base.F64_convert_i32_s(int32(10) << (uint(r) % 32))
	goto t
E:
	al = t + 1
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(al)
	B = al
	goto z
g:
	ag = i + 1
	goto x
y:
	ak = A + i>>3*20 + i<<1&14
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if a4 == 0 {
		goto E
	}
	goto g
B:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(an+j>>3*20+j<<1&14))))
	D = a8
	goto C
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = au
	goto d
}
func Fn1513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, d, j, k, l, R, S, n, T, o, p, i, e, U, V int32
	var W, X, f, Y, Z, g, q, r, s, aa, ab, ac, ad, ae, af, t int32
	var h, ag, ah, ai, aj, ak, al, am int32
	var an, u, v, ao, ap, aq, c float64
	var w, x, ar, as, at, au, y, av, aw, ax, ay, z, A, B, az, aA int64
	var aB, C, D, E, F, aC, aD, G, H, I, J, aE, aF, K, L, N int64
	var O, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, P int64
	Q = m.G0
	b = Q - 608
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(an)
	if base.B2i32(d == 7)&base.B2i32(j == 0) != 0 {
		goto d
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != 1 {
		goto i
	}
	if w != 1 {
		goto c
	}
	if base.F64_eq(u, v) != 0 {
		goto e
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto f
	}
	if y != 7 {
		goto j
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto f
	}
j:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	Fn1153(m, b+592, b+416, b+400)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(ap, float64(0)) != 0 {
		goto k
	}
	n = b + 576
	T = 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[48]))))
	i = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	if uint32(U) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))) = e + p
	V = *(*int32)(unsafe.Add(a, _consts[51]))
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(e)>>4)))) = uint8(W)
	f = e
m:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(f)
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Z + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	q = f + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto n
	}
	s = r
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	aq = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aq))
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	Fn1142(m, b+576, b+224, b+208, b+192, 344506837)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	F = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn1142(m, b+576, b+176, b+160, b+144, 1217607948)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	G = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = I
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	Fn1142(m, b+576, b+128, b+112, b+96, -2091850227)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	K = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn1142(m, b+576, b+80, b+64, b+48, 378559351)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn1140(m, b+576, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 608
	return
e:
	Fn2501(m, 42, 43840)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 43880)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2501(m, 42, 43808)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = base.I32_wrap_i64(w)
	l = base.I32_wrap_i64(x)
	if l&-129 != 67 {
		goto p
	}
	if k&-129 == 67 {
		goto q
	}
p:
	if l != k {
		goto c
	}
	if base.I32_trunc_sat_f64_u(u) != base.I32_trunc_sat_f64_u(v) {
		goto c
	}
	goto e
q:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	R = Fn2594(m, b+448, b+432)
	a = m.M
	if R != 0 {
		goto e
	}
	goto c
a:
	return
k:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 1 {
		goto r
	}
	if d != 72 {
		goto s
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	h = base.I32_trunc_sat_f64_u(c)
t:
	if 2147483646 < uint32(h) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	Fn2578(m, j, h, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	X = Fn2503(m, p, 7)
	a = m.M
	f = X
	goto m
n:
	s = q
	goto o
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	Fn1126(m, b+592, b+384, b+368, b+352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	Fn1126(m, b+592, b+336, b+320, b+304)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto u
	}
	t = 0
v:
	h = t
	goto t
u:
	t = -1
	goto v
h:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	Fn1126(m, b+592, b+288, b+272, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ck, cl, l, f, c, b, A, cm, ae, aT, n, B, aU, P, cn, o int32
	var C, co, cp, cq, af, cr, Q, ag, p, cs, ct, cu, cv, cw, ah, cx int32
	var cy, cz, cA, aV, R, ai, q, cB, cC, cD, cE, cF, r, D, cG, cH int32
	var cI, aj, cJ, S, ak, s, cK, cL, cM, cN, cO, al, cP, cQ, cR, cS int32
	var E, aW, d, aX, aY, aZ, a0, a1, F, G, a2, a3, cT, a4, cU, a5 int32
	var a6, cV, a7, a8, cW, cX, cY, a9, g, am, an, cZ, ao, ba, ap, h int32
	var t, c0, c1, aq, c2, bb, bc, ar, bd, H, be, bf, bg, bh, bi, c3 int32
	var bj, bk, I, bl, bm, as, at, c4, u, J, c5, c6, c7, au, c8, T int32
	var av, v, c9, da, db, dc, dd, aw, de, df, dg, dh, bn, U, ax, w int32
	var di, dj, dk, dl, dm, x, K, dn, do, dp, ay, dq, V, az, y, dr int32
	var ds, dt, du, dv, aA, dw, dx, dy, dz, L, bo, e, bp, dA, bq, dB int32
	var dC, dD, dE, br, bs, dF, bt, W, dG, aB, aC, X, bu, bv, dH, Y int32
	var aD, Z, dI, bw, N, bx, by, dJ, bz, bA, dK, bB, aE, dL, dM, dN int32
	var bC, bD, dO, bE, bF, dP, dQ, dR, bG, bH, dS, dT, aF, dU, dV, dW int32
	var aG, dX, dY, bI, dZ, d0, d1, i, z int32
	var d2, d3, j, k, d4, O float64
	var d5, d6, bJ, aH, d7, d8, bK, bL, aI, bM, aJ, bN, bO, aa, bP, bQ int64
	var bR, d9, ea, eb, bS, aK, ec, ed, bT, bU, aL, bV, aM, bW, bX, ab int64
	var bY, bZ, b0, ee, ef, eg, eh, ei, ej, ek, b1, aN, el, em, b2, b3 int64
	var aO, b4, aP, b5, b6, ac, b7, b8, b9, en, eo, ep, ca, aQ, eq, er int64
	var cb, cc, aR, cd, aS, ce, cf, ad, cg, ch, ci, es, et, eu, cj, ev int64
	var ew int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cp, cx, cA, cH, cP, cS, c6, de, dh, do, dw, dz
	ck = 0
	cl = m.G0
	l = cl - 32
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.I32_trunc_sat_f64_u(d2)
	b = f + c
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if cm == ck {
		goto v
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if l1 <= ae {
		z = A
		goto b
	}
	if ae != 0 {
		goto w
	}
	aT = 1
x:
	n = aT
y:
	if n < l1 {
		n = n << 1
		goto y
	}
	if 8 < uint32(n) {
		goto z
	}
	B = n
A:
	aU = 9
	if uint32(B) < uint32(aU) {
		goto B
	}
	P = B * aU
C:
	if uint32(P) < 8193 {
		goto D
	}
	cn = m.G0
	o = cn - 32
	m.G0 = o
	C = P
j:
	co = *(*int32)(unsafe.Add(a, _consts[10]))
	if co != 0 {
		goto E
	}
	Fn2505(m)
	a = m.M
	goto j
b:
	m.G0 = l + 32
	return z
a:
	z = i
	goto b
k:
	dS = 7
	dT = *(*int32)(unsafe.Add(a, _consts[97]))
	aF = int32(uint32(c) >> 13)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aF))))
	switch dU + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
c:
	i = bH
	goto a
v:
	g = f + A
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	if l1 <= int32(1)<<(uint(am)%32) {
		z = A
		goto b
	}
	an = am & 31
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -1 < cZ {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao < 1 {
		H = 0
		goto I
	}
	ba = 0
	ap = ba
	h = g
	t = ba
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if c0 != 0 {
		goto K
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+18))))
	if c1&255 == 5 {
		ar = t
		goto L
	}
K:
	if ap == t {
		goto M
	}
	eh = *(*int64)(unsafe.Add(a, uint32(h)))
	ei = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aq = g + t*20
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = c2
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(aq))) = eh
M:
	bb = t + 1
	if bb < t {
		goto N
	}
	bc = bb
O:
	ar = bc
L:
	bd = ap + 1
	if ao != bd {
		ap = bd
		h = h + 20
		t = ar
		goto J
	}
	H = ar
I:
	be = (ao - H) * 20
	if be == 0 {
		goto P
	}
	base.MemoryFill(m, g+H*20, int32(0), be)
P:
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bg = bf & 127
	if bf&8 != 0 {
		goto Q
	}
	j = base.F64_convert_i32_u(bg)
R:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto l
	}
	bj = base.I32_trunc_sat_f64_s(j)
	bk = H
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bj)
	if bk<<2 <= int32(3)<<(uint(an)%32) {
		z = A
		goto b
	}
H:
	I = int32(2) << (uint(an) % 32)
	if I < 16 {
		as = 0
		goto m
	}
	if 32768 < uint32(I) {
		goto T
	}
	k = base.F64_convert_i32_u(I * 5)
U:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto n
	}
	as = base.I32_trunc_sat_f64_s(k)
m:
	at = int32(int64(as) + int64(int32(40)<<(uint(an)%32)))
	if uint32(at) < 8193 {
		goto V
	}
	c4 = m.G0
	u = c4 - 32
	m.G0 = u
	J = at
o:
	c5 = *(*int32)(unsafe.Add(a, _consts[10]))
	if c5 != 0 {
		goto W
	}
	Fn2505(m)
	a = m.M
	goto o
w:
	aT = ae
	goto x
d:
	aW = 2147483647
	if uint32(E) < uint32(aW) {
		goto X
	}
	d = aW
Y:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aX == 0 {
		goto Z
	}
	aY = f + A
	aZ = 8
	a0 = f + d
	a1 = 0
	F = a1
	G = a1
aa:
	a2 = G & -8
	d3 = *(*float64)(unsafe.Add(a, uint32(aY+aZ+a2+F)))
	*(*float64)(unsafe.Add(a, uint32(a0+aZ+a2+F))) = d3
	a3 = F & -64
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aY+a3+G))))
	*(*uint8)(unsafe.Add(a, uint32(a0+a3+G))) = uint8(cT)
	a4 = F + 8
	if aX<<3 != a4 {
		F = a4
		G = G + 1
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(B)
	if c == 0 {
		i = d
		goto a
	}
	cU = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a5 == cU {
		i = d
		goto a
	}
	a6 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(a5) {
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, _consts[11]))
	a7 = int32(uint32(c) >> 5)
	a8 = cV + a7&134217472 + a7&224
	ef = *(*int64)(unsafe.Add(a, uint32(a8)))
	eg = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	if ef&(int64(1)<<(uint(base.I64_extend_i32_u(a6))%64))&(eg^-1) == 0 {
		goto ac
	}
ab:
	cW = *(*int32)(unsafe.Add(a, _consts[12]))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(c)>>9)))) = uint8(cX)
ac:
	cY = *(*int32)(unsafe.Add(a, _consts[51]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cY+a6))))
	if a9 == 7 {
		i = d
		goto a
	}
	if a9 != 246 {
		bH = d
		goto k
	}
	z = d
	goto b
D:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[99]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[48]))))
	ai = aV * 12
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[49])))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[50])))
	if uint32(cB) <= uint32(q) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[49]))) = q + R
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[51]))
	cE = 254
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(q)>>4)))) = uint8(cE)
	if R == cC {
		E = q
		goto d
	}
	base.MemoryFill(m, f+q, int32(0), R)
	E = q
	goto d
z:
	B = (n + 7) & 2147483640
	goto A
B:
	P = B<<3 + 8
	goto C
ae:
	E = ah
	goto d
af:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	d9 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(d9) >> 20)
	cz = *(*int32)(unsafe.Add(a, _consts[102]))
	cA = Fn2475(m, cz, 16784746, o)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = o + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[49]))) = p + Q
	ct = *(*int32)(unsafe.Add(a, _consts[51]))
	cu = -2
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(p)>>4)))) = uint8(cu)
	if Q == 0 {
		ah = p
		goto f
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cw+p, cv, Q)
	ah = p
	goto f
E:
	cp = 0
	d5 = *(*int64)(unsafe.Add(a, _consts[103]))
	d6 = *(*int64)(unsafe.Add(a, _consts[104]))
	bJ = d5 + d6
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	d7 = *(*int64)(unsafe.Add(a, _consts[106]))
	if d7 < 51 {
		aJ = aH
		goto ah
	}
	d8 = *(*int64)(unsafe.Add(a, _consts[107]))
	bK = d8 << 1
	bL = 134217728
	if bK < bL {
		goto ai
	}
	aI = bL
aj:
	if aH < aI {
		goto ak
	}
	bM = aH
al:
	aJ = bM
ah:
	bN = 134217728
	bO = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(bO) < uint64(bN) {
		goto am
	}
	aa = 0
an:
	bP = 1048576
	if uint64(bP) < uint64(aa) {
		goto ao
	}
	bQ = bP
ap:
	if uint64(aa) < uint64(aJ) {
		goto aq
	}
	bR = aJ
ar:
	if bJ < bR {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, bJ)
	a = m.M
as:
	if uint32(C) < 8193 {
		goto at
	}
	cq = Fn2525(m, C, 0)
	a = m.M
	ah = cq
	goto f
ai:
	aI = bK
	goto aj
ak:
	bM = aI
	goto al
am:
	aa = int64(uint64(bN-bO) >> 2)
	goto an
ao:
	bQ = aa
	goto ap
aq:
	bR = bQ
	goto ar
at:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[99]))))
	cr = Fn2523(m, af)
	a = m.M
	if cr == 0 {
		goto af
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[48]))))
	ag = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[49])))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	if uint32(cs) <= uint32(p) {
		C = Q
		goto j
	}
	goto ag
ad:
	cF = m.G0
	r = cF - 32
	m.G0 = r
	D = R
p:
	cG = *(*int32)(unsafe.Add(a, _consts[10]))
	if cG != 0 {
		goto au
	}
	Fn2505(m)
	a = m.M
	goto p
av:
	E = al
	goto d
aw:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	ee = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ee) >> 20)
	cR = *(*int32)(unsafe.Add(a, _consts[102]))
	cS = Fn2475(m, cR, 16784746, r)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = r + 32
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[49]))) = s + S
	cL = *(*int32)(unsafe.Add(a, _consts[51]))
	cM = -2
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(s)>>4)))) = uint8(cM)
	if S == 0 {
		al = s
		goto g
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cO+s, cN, S)
	al = s
	goto g
au:
	cH = 0
	ea = *(*int64)(unsafe.Add(a, _consts[103]))
	eb = *(*int64)(unsafe.Add(a, _consts[104]))
	bS = ea + eb
	aK = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	ec = *(*int64)(unsafe.Add(a, _consts[106]))
	if ec < 51 {
		aM = aK
		goto ay
	}
	ed = *(*int64)(unsafe.Add(a, _consts[107]))
	bT = ed << 1
	bU = 134217728
	if bT < bU {
		goto az
	}
	aL = bU
aA:
	if aK < aL {
		goto aB
	}
	bV = aK
aC:
	aM = bV
ay:
	bW = 134217728
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(bX) < uint64(bW) {
		goto aD
	}
	ab = 0
aE:
	bY = 1048576
	if uint64(bY) < uint64(ab) {
		goto aF
	}
	bZ = bY
aG:
	if uint64(ab) < uint64(aM) {
		goto aH
	}
	b0 = aM
aI:
	if bS < b0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, bS)
	a = m.M
aJ:
	if uint32(D) < 8193 {
		goto aK
	}
	cI = Fn2525(m, D, 0)
	a = m.M
	al = cI
	goto g
az:
	aL = bT
	goto aA
aB:
	bV = aL
	goto aC
aD:
	ab = int64(uint64(bW-bX) >> 2)
	goto aE
aF:
	bZ = ab
	goto aG
aH:
	b0 = bZ
	goto aI
aK:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[99]))))
	cJ = Fn2523(m, aj)
	a = m.M
	if cJ == 0 {
		goto aw
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[48]))))
	ak = aj * 12
	s = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[49])))
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[50])))
	if uint32(cK) <= uint32(s) {
		D = S
		goto p
	}
	goto ax
X:
	d = E
	goto Y
N:
	bc = 2147483647
	goto O
l:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aL
	}
	bh = 2147483647
aM:
	if base.F64_ne(j, j) != 0 {
		goto aN
	}
	bi = bh
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = bi
	bk = c3
	goto S
Q:
	j = base.F64_convert_i32_u(bg | 32)
	goto R
aL:
	bh = -2147483648
	goto aM
aN:
	bi = 0
	goto aO
n:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aP
	}
	bl = 2147483647
aQ:
	if base.F64_ne(k, k) != 0 {
		goto aR
	}
	bm = bl
aS:
	as = bm
	goto m
T:
	k = base.F64_convert_i32_s(I * 10)
	goto U
aP:
	bl = -2147483648
	goto aQ
aR:
	bm = 0
	goto aS
e:
	bo = 2147483647
	if uint32(L) < uint32(bo) {
		goto aT
	}
	e = bo
aU:
	bp = f + e
	dA = *(*int32)(unsafe.Add(a, uint32(b)))
	bq = dA * 20
	if bq == 0 {
		goto aV
	}
	base.MemoryCopy(m, bp, g, bq)
aV:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	dC = dB + 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+19)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if I < 16 {
		goto aW
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dE = dD | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dE)
	et = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eu
	br = 16
	bs = l + br
	dF = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = *(*float64)(unsafe.Add(a, uint32(l)))
	W = bt + base.I32_trunc_sat_f64_u(d4)
	dG = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aB = bt + dG
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+19)))
	X = aC & 31
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	bv = int32(1) << (uint(aC) % 32)
	if bv < br {
		Y = dF
		goto q
	}
	if 15 < uint32(X) {
		goto aX
	}
	O = base.F64_convert_i32_u(int32(5) << (uint(X) % 32))
aY:
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto r
	}
	Y = base.I32_trunc_sat_f64_s(O)
q:
	aD = int32(int64(aB) + int64(int32(20)<<(uint(aC)%32)))
	if Y == 0 {
		goto aZ
	}
	base.MemoryFill(m, aD, int32(0), Y)
aZ:
	if bu < 1 {
		goto a0
	}
	Z = 0
a1:
	dI = *(*int32)(unsafe.Add(a, uint32(aB+Z*20)))
	bw = dI
a2:
	N = bw & int32(int64(int32(2)<<(uint(X)%32))+int64(int32(-1)))
	if bv < 32769 {
		goto a3
	}
	bx = 2
	by = aD + int32(uint32(N)>>(uint(bx)%32))*20 + N<<(uint(bx)%32)&12
	dJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if dJ != 0 {
		goto s
	}
	bz = Z + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	aE = bz
a4:
	if aE != bu {
		Z = aE
		goto a1
	}
a0:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(bs))) = cj
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = cj
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	dM = dL & 223
	*(*uint8)(unsafe.Add(a, uint32(W)+4)) = uint8(dM)
aW:
	if c == 0 {
		i = e
		goto a
	}
	dN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	if bC == dN {
		i = e
		goto a
	}
	bD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(bC) {
		goto a5
	}
	dO = *(*int32)(unsafe.Add(a, _consts[11]))
	bE = int32(uint32(c) >> 5)
	bF = dO + bE&134217472 + bE&224
	ev = *(*int64)(unsafe.Add(a, uint32(bF)))
	ew = *(*int64)(unsafe.Add(a, uint32(bF)+16))
	if ev&(int64(1)<<(uint(base.I64_extend_i32_u(bD))%64))&(ew^-1) == 0 {
		goto a6
	}
a5:
	dP = *(*int32)(unsafe.Add(a, _consts[12]))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(c)>>9)))) = uint8(dQ)
a6:
	dR = *(*int32)(unsafe.Add(a, _consts[51]))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dR+bD))))
	if bG == 7 {
		i = e
		goto a
	}
	if bG == 246 {
		z = e
		goto b
	}
	bH = e
	goto k
V:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[99]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[48]))))
	ax = bn * 12
	w = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	di = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[50])))
	if uint32(di) <= uint32(w) {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49]))) = w + U
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[51]))
	dl = 254
	*(*uint8)(unsafe.Add(a, uint32(dk+int32(uint32(w)>>4)))) = uint8(dl)
	if U == dj {
		L = w
		goto e
	}
	base.MemoryFill(m, f+w, int32(0), U)
	L = w
	goto e
a8:
	L = aw
	goto e
a9:
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = df
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	en = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(en) >> 20)
	dg = *(*int32)(unsafe.Add(a, _consts[102]))
	dh = Fn2475(m, dg, 16784746, u)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = u + 32
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[49]))) = v + T
	da = *(*int32)(unsafe.Add(a, _consts[51]))
	db = -2
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(v)>>4)))) = uint8(db)
	if T == 0 {
		aw = v
		goto h
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dd+v, dc, T)
	aw = v
	goto h
W:
	c6 = 0
	ej = *(*int64)(unsafe.Add(a, _consts[103]))
	ek = *(*int64)(unsafe.Add(a, _consts[104]))
	b1 = ej + ek
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	el = *(*int64)(unsafe.Add(a, _consts[106]))
	if el < 51 {
		aP = aN
		goto bb
	}
	em = *(*int64)(unsafe.Add(a, _consts[107]))
	b2 = em << 1
	b3 = 134217728
	if b2 < b3 {
		goto bc
	}
	aO = b3
bd:
	if aN < aO {
		goto be
	}
	b4 = aN
bf:
	aP = b4
bb:
	b5 = 134217728
	b6 = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(b6) < uint64(b5) {
		goto bg
	}
	ac = 0
bh:
	b7 = 1048576
	if uint64(b7) < uint64(ac) {
		goto bi
	}
	b8 = b7
bj:
	if uint64(ac) < uint64(aP) {
		goto bk
	}
	b9 = aP
bl:
	if b1 < b9 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, b1)
	a = m.M
bm:
	if uint32(J) < 8193 {
		goto bn
	}
	c7 = Fn2525(m, J, 0)
	a = m.M
	aw = c7
	goto h
bc:
	aO = b2
	goto bd
be:
	b4 = aO
	goto bf
bg:
	ac = int64(uint64(b5-b6) >> 2)
	goto bh
bi:
	b8 = ac
	goto bj
bk:
	b9 = b8
	goto bl
bn:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[99]))))
	c8 = Fn2523(m, au)
	a = m.M
	if c8 == 0 {
		goto a9
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[48]))))
	av = au * 12
	v = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[49])))
	c9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[50])))
	if uint32(c9) <= uint32(v) {
		J = T
		goto o
	}
	goto ba
a7:
	dm = m.G0
	x = dm - 32
	m.G0 = x
	K = U
t:
	dn = *(*int32)(unsafe.Add(a, _consts[10]))
	if dn != 0 {
		goto bo
	}
	Fn2505(m)
	a = m.M
	goto t
bp:
	L = aA
	goto e
bq:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = dx
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	es = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(es) >> 20)
	dy = *(*int32)(unsafe.Add(a, _consts[102]))
	dz = Fn2475(m, dy, 16784746, x)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = x + 32
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[49]))) = y + V
	ds = *(*int32)(unsafe.Add(a, _consts[51]))
	dt = -2
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(y)>>4)))) = uint8(dt)
	if V == 0 {
		aA = y
		goto i
	}
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dv+y, du, V)
	aA = y
	goto i
bo:
	do = 0
	eo = *(*int64)(unsafe.Add(a, _consts[103]))
	ep = *(*int64)(unsafe.Add(a, _consts[104]))
	ca = eo + ep
	aQ = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	eq = *(*int64)(unsafe.Add(a, _consts[106]))
	if eq < 51 {
		aS = aQ
		goto bs
	}
	er = *(*int64)(unsafe.Add(a, _consts[107]))
	cb = er << 1
	cc = 134217728
	if cb < cc {
		goto bt
	}
	aR = cc
bu:
	if aQ < aR {
		goto bv
	}
	cd = aQ
bw:
	aS = cd
bs:
	ce = 134217728
	cf = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(cf) < uint64(ce) {
		goto bx
	}
	ad = 0
by:
	cg = 1048576
	if uint64(cg) < uint64(ad) {
		goto bz
	}
	ch = cg
bA:
	if uint64(ad) < uint64(aS) {
		goto bB
	}
	ci = aS
bC:
	if ca < ci {
		goto bD
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, ca)
	a = m.M
bD:
	if uint32(K) < 8193 {
		goto bE
	}
	dp = Fn2525(m, K, 0)
	a = m.M
	aA = dp
	goto i
bt:
	aR = cb
	goto bu
bv:
	cd = aR
	goto bw
bx:
	ad = int64(uint64(ce-cf) >> 2)
	goto by
bz:
	ch = ad
	goto bA
bB:
	ci = ch
	goto bC
bE:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[99]))))
	dq = Fn2523(m, ay)
	a = m.M
	if dq == 0 {
		goto bq
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[48]))))
	az = ay * 12
	y = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[49])))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[50])))
	if uint32(dr) <= uint32(y) {
		K = V
		goto t
	}
	goto br
aT:
	e = L
	goto aU
r:
	dH = Fn2490(m, O)
	a = m.M
	Y = dH
	goto q
aX:
	O = base.F64_convert_i32_s(int32(10) << (uint(X) % 32))
	goto aY
bF:
	bB = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(bA))) = uint16(bB)
	aE = bB
	goto a4
s:
	bw = N + 1
	goto a2
a3:
	bA = aD + N>>3*20 + N<<1&14
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if dK == 0 {
		goto bF
	}
	goto s
u:
	d1 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(c)>>4)))) = uint8(dS)
	goto c
G:
	if c&8191 != 0 {
		goto c
	}
	goto u
F:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[98]))
	aG = dW + aF*12
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	if dX&8 == dV {
		bI = aF
		goto bG
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	bI = dY
bG:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	d0 = base.I32_rem_u_s(c-bI<<13, dZ)
	if d0 == 0 {
		goto u
	}
	goto c
	goto c
}
func Fn1603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, bE, b float64
	var an, o, w, x, f, ao, ap, p, h, q, i, aq, j, c, r, y int32
	var z, ar, A, as, B, at, au, av, aw, ax, C, D, ay, E, az, aA int32
	var aB, F, G, aC, H, aD, aE, aF, aG, aH, aI, s, g, I, J, aJ int32
	var K, aK, L, aL, aM, aN, aO, aP, N, O, aQ, P, aR, aS, aT, Q int32
	var R, aU, S, aV, aW, aX, aY, aZ, a0, a1, t, a2, k, l, a3, n int32
	var d, u, T, U, a4, V, a5, W, a6, a7, a8, a9, ba, X, Y, bb int32
	var Z, bc, bd, be, aa, ab, bf, ac, bg, bh, bi, bj, bk, bl, v, ad int32
	var ae, bm, af, bn, ag, bo, bp, bq, br, bs, ah, bt, ai, aj, bu, bv int32
	var bw, ak, al, bx, am, by, bz, bA, bB, bC, bD int32
	e = float64(0)
	an = l2 + -1
	if an < 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.I32_trunc_sat_f64_u(bE)
	x = *(*int32)(unsafe.Add(a, uint32(o+w)))
	f = o + 34388
	ao = 2147483647
	if uint32(w) < uint32(ao) {
		goto g
	}
	ap = ao
h:
	p = o + ap
	h = an
i:
	q = h + -1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(p+h<<1)+4)))
	if h != 0 {
		goto j
	}
	j = q
	c = i
c:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = r
	y = r
	z = r
	ar = r
k:
	A = y + 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(f+y))))
	B = int32(int64(as&127<<(uint(z)%32)) | int64(ar))
	if as < 0 {
		y = A
		z = z + 7
		ar = B
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = A
	if B < 1 {
		goto e
	}
	at = 0
	au = A
	av = at
	aw = at
l:
	ax = 0
	C = au
	D = ax
	ay = ax
m:
	E = C + 1
	az = int32(*(*int8)(unsafe.Add(a, uint32(f+C))))
	aA = int32(int64(az&127<<(uint(D)%32)) | int64(ay))
	if az < 0 {
		C = E
		D = D + 7
		ay = aA
		goto m
	}
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = E
	F = E
	G = aB
	aC = aB
n:
	H = F + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	aE = int32(int64(aD&127<<(uint(G)%32)) | int64(aC))
	if aD < 0 {
		F = H
		G = G + 7
		aC = aE
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = H
	aF = aA + aw
	if c < aF {
		goto e
	}
	aG = aE + aF
	if c <= aG {
		goto o
	}
	aH = 1
	aI = av + aH
	if aI != B {
		au = H
		av = aI
		aw = aG + aH
		goto l
	}
e:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = s
	g = o + 34028
	I = s
	J = s
	aJ = s
p:
	K = I + 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g+I))))
	L = int32(int64(aK&127<<(uint(J)%32)) | int64(aJ))
	if aK < 0 {
		I = K
		J = J + 7
		aJ = L
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = K
	if L < 1 {
		b = e
		goto a
	}
	aL = 0
	aM = K
	aN = aL
	aO = aL
q:
	aP = 0
	N = aM
	O = aP
	aQ = aP
r:
	P = N + 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g+N))))
	aS = int32(int64(aR&127<<(uint(O)%32)) | int64(aQ))
	if aR < 0 {
		N = P
		O = O + 7
		aQ = aS
		goto r
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = P
	Q = P
	R = aT
	aU = aT
s:
	S = Q + 1
	aV = int32(*(*int8)(unsafe.Add(a, uint32(g+Q))))
	aW = int32(int64(aV&127<<(uint(R)%32)) | int64(aU))
	if aV < 0 {
		Q = S
		R = R + 7
		aU = aW
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = S
	aX = aS + aO
	if c < aX {
		b = e
		goto a
	}
	aY = aW + aX
	if c <= aY {
		goto t
	}
	aZ = 1
	a0 = aN + aZ
	if a0 != L {
		aM = S
		aN = a0
		aO = aY + aZ
		goto q
	}
	b = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	return
g:
	ap = w
	goto h
u:
	b = e
	goto a
j:
	if i&64512 != 56320 {
		j = q
		c = i
		goto c
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+q<<1)+4)))
	if aq&64512 != 55296 {
		j = q
		c = i
		goto c
	}
	j = h + -2
	c = i + aq<<10 + -56613888
	goto c
o:
	if 0 <= j {
		h = j
		goto i
	}
	goto u
t:
	a1 = l2 + 1
	if x <= a1 {
		goto b
	}
	t = a1
v:
	a2 = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(p+t<<(uint(a2)%32))+4)))
	l = t + a2
	if l < x {
		goto w
	}
	n = l
	d = k
d:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = u
	T = u
	U = u
	a4 = u
x:
	V = T + 1
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+T))))
	W = int32(int64(a5&127<<(uint(U)%32)) | int64(a4))
	if a5 < 0 {
		T = V
		U = U + 7
		a4 = W
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = V
	if W < 1 {
		goto f
	}
	a6 = 0
	a7 = V
	a8 = a6
	a9 = a6
y:
	ba = 0
	X = a7
	Y = ba
	bb = ba
z:
	Z = X + 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(f+X))))
	bd = int32(int64(bc&127<<(uint(Y)%32)) | int64(bb))
	if bc < 0 {
		X = Z
		Y = Y + 7
		bb = bd
		goto z
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = Z
	aa = Z
	ab = be
	bf = be
A:
	ac = aa + 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(f+aa))))
	bh = int32(int64(bg&127<<(uint(ab)%32)) | int64(bf))
	if bg < 0 {
		aa = ac
		ab = ab + 7
		bf = bh
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = ac
	bi = bd + a9
	if d < bi {
		goto f
	}
	bj = bh + bi
	if d <= bj {
		goto B
	}
	bk = 1
	bl = a8 + bk
	if bl != W {
		a7 = ac
		a8 = bl
		a9 = bj + bk
		goto y
	}
f:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	ad = v
	ae = v
	bm = v
C:
	af = ad + 1
	bn = int32(*(*int8)(unsafe.Add(a, uint32(g+ad))))
	ag = int32(int64(bn&127<<(uint(ae)%32)) | int64(bm))
	if bn < 0 {
		ad = af
		ae = ae + 7
		bm = ag
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = af
	if ag < 1 {
		goto b
	}
	bo = 0
	bp = af
	bq = bo
	br = bo
D:
	bs = 0
	ah = bp
	bt = bs
	ai = bs
E:
	aj = ah + 1
	bu = int32(*(*int8)(unsafe.Add(a, uint32(g+ah))))
	bv = int32(int64(bu&127<<(uint(ai)%32)) | int64(bt))
	if bu < 0 {
		ah = aj
		bt = bv
		ai = ai + 7
		goto E
	}
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = aj
	ak = aj
	al = bw
	bx = bw
F:
	am = ak + 1
	by = int32(*(*int8)(unsafe.Add(a, uint32(g+ak))))
	bz = int32(int64(by&127<<(uint(al)%32)) | int64(bx))
	if by < 0 {
		ak = am
		al = al + 7
		bx = bz
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = am
	bA = bv + br
	if d < bA {
		goto b
	}
	bB = bz + bA
	if d <= bB {
		b = e
		goto a
	}
	bC = 1
	bD = bq + bC
	if bD != ag {
		bp = am
		bq = bD
		br = bB + bC
		goto D
	}
b:
	b = float64(1)
	goto a
w:
	if k&64512 != 55296 {
		n = l
		d = k
		goto d
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p+l<<1)+4)))
	if a3&64512 != 56320 {
		n = l
		d = k
		goto d
	}
	n = t + 2
	d = k<<10 + a3 + -56613888
	goto d
B:
	if n < x {
		t = n
		goto v
	}
	goto b
	goto b
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, k, aa, ab, z, ac, ad, A, l, ae, af, B, ag, ah, C int32
	var ai, aj, ak, al, am, an, ao, ap int32
	var n, aq, ar, as, at, o, au, av, aw, ax, p, ay, az, aA, aB, q int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var r, aO, aP, D, E, F, s, aQ, aR, G, H, I, t, aS, aT, J float64
	var K, L, u, aU, aV, N, O, P, aW, aX, c, v, Q, R, g, aY float64
	var aZ, d, w, S, T, h, a0, a1, e, x, U, V, i, a2, a3, f float64
	var y, W, X, j, Y float64
	Z = m.G0
	b = Z - 240
	m.G0 = b
	k = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != k {
		z = k
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	if n != 1 {
		goto g
	}
	D = r
	E = r
h:
	F = base.F64_sub(E, D)
	z = base.F64_ne(F, F)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		A = k
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	if o != 1 {
		goto j
	}
	G = s
	H = s
k:
	I = base.F64_sub(H, G)
	A = base.F64_ne(I, I)
i:
	l = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != l {
		B = l
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	if p != 1 {
		goto m
	}
	J = t
	K = t
n:
	L = base.F64_sub(K, J)
	B = base.F64_ne(L, L)
l:
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(q) != 1 {
		C = l
		goto o
	}
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	if q != 1 {
		goto p
	}
	N = u
	O = u
q:
	P = base.F64_sub(O, N)
	C = base.F64_ne(P, P)
o:
	if A|z|B|C != 0 {
		Y = math.Float64frombits(uint64(0x7ff8000000000000))
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != 1 {
		goto s
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aW
t:
	v = float64(0)
	if base.F64_gt(c, v)|base.F64_lt(c, v) != 1 {
		g = v
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	g = c
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak != 1 {
		goto v
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aY
w:
	w = float64(0)
	if base.F64_gt(d, w)|base.F64_lt(d, w) != 1 {
		h = w
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto x
	}
	h = d
c:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am != 1 {
		goto y
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = a0
z:
	x = float64(0)
	if base.F64_gt(e, x)|base.F64_lt(e, x) != 1 {
		i = x
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	i = e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ao != 1 {
		goto B
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	f = a2
C:
	y = float64(0)
	if base.F64_gt(f, y)|base.F64_lt(f, y) != 1 {
		j = y
		goto e
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto D
	}
	j = f
e:
	Y = base.F64_add(base.F64_add(base.F64_mul(i, float64(1000)), base.F64_add(base.F64_mul(h, float64(60000)), base.F64_mul(g, float64(3.6e+06)))), j)
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 240
	return
g:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn1001(m, b+224, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1001(m, b+208, b+160)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		aP = *(*float64)(unsafe.Add(a, uint32(b)+208))
		D = aP
		E = aO
		goto h
	}
a:
	return
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn1001(m, b+224, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1001(m, b+208, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+208))
	G = aR
	H = aQ
	goto k
m:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn1001(m, b+224, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aS = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1001(m, b+208, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+208))
	J = aT
	K = aS
	goto n
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn1001(m, b+224, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	Fn1001(m, b+208, b+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+208))
	N = aV
	O = aU
	goto q
s:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn989(m, b+224, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+224))
	c = aX
	goto t
u:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		g = Q
		goto b
	}
	g = R
	goto b
v:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn989(m, b+224, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = aZ
	goto w
x:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto c
	}
	h = T
	goto c
y:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	Fn989(m, b+224, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	e = a1
	goto z
A:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		i = U
		goto d
	}
	i = V
	goto d
B:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn989(m, b+224, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = a3
	goto C
D:
	W = float64(0)
	X = base.F64_trunc(f)
	if base.F64_eq(X, W) != 0 {
		j = W
		goto e
	}
	j = X
	goto e
}
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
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
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[109]))))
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
	*(*int32)(unsafe.Add(a, _consts[110])) = 68
	f = l3 + -1
	goto b
a:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))))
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
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[109]))))
	if uint32(et) < uint32(c) {
		goto H
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = 68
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
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[109]))))
	if uint32(bQ) < uint32(b) {
		goto N
	}
	c = b
	d = h
	e = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[110])) = 28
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
	Q = Fn1656(m, l0)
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
	W = Fn1656(m, l0)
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
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[109]))))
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
	*(*int32)(unsafe.Add(a, _consts[110])) = 28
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
	ab = Fn1656(m, l0)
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
	ag = Fn1656(m, l0)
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
	aq = Fn1656(m, l0)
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
	ay = Fn1656(m, l0)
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[109]))))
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
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[109]))))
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[109]))))
	if !(uint32(bR) < uint32(b)) {
		c = b
		d = h
		e = 0
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[111]))))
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[109]))))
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
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[109]))))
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
	aE = Fn1656(m, l0)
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
	aJ = Fn1656(m, l0)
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
	aO = Fn1656(m, l0)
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
	aU = Fn1656(m, l0)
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
	aZ = Fn1656(m, l0)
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
	*(*int32)(unsafe.Add(a, _consts[110])) = 68
	f = l3
	goto b
}
func Fn2504(m *base.Module, l0 int32) {
	b := m.M
	var g, a, d, e, h, i, f, c, j int32
	_ = j
	g = m.G0
	a = g - 16
	m.G0 = a
	if l0 != 0 {
		d = l0
	} else {
		d = 16784919
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	if l0 != 0 {
		e = 16784570
	} else {
		e = 16784919
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	h = *(*int32)(unsafe.Add(b, _consts[102]))
	i = m.G0
	f = 16
	c = i - f
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = a
	j = Fn2460(m, h, 16784588, a)
	b = m.M
	m.G0 = c + f
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bx, by, z, c, l, av, e, d, A, aw, bz, bA, ax, bB, ay, R int32
	var bC, bD, bE, r, bF, bG, bH, az, s, bI, bJ, bK, aA, t, bL, bM int32
	var bN, aB, u, bO, bP, bQ, aC, v, bR, bS, bT, aD, w, bU, bV, bW int32
	var aE, aF, g, f, aG, S, bX, T, B, U, V, b, aH, aI, aJ, bY int32
	var n, x, bZ, b0, b1, W, b2, C, X, h, b3, b4, b5, aK, aL, aM int32
	var b6, b7, D, b8, b9, ca, cb, aN, aO, Y, E, cc, cd, ce, o, y int32
	var cf, cg, ch, Z, ci, F, aa, i, cj, ck, cl, aP, aQ, aR, cm, cn int32
	var G, co, cp, cq, cr, j, p, aS, ab, aT, ac, H, I, J, cs, aU int32
	var ct, aV, cu, cv, ad, ae, aW, af, ag, aX, cw, aY, aZ, a0, cx, cy int32
	var ah, a1, a2, q, k, a3, a4, a5, ai, a6, aj, K, L, N, cz, a7 int32
	var cA, a8, cB, cC, ak, al, a9, ba, am, an, bb, cD, bc, cE int32
	var cF, cG float64
	var cH, cI, ao, bd, O, cJ, cK, be, ap, cL, cM, bf, bg, aq, bh, ar int64
	var bi, bj, P, bk, bl, bm, cN, cO, cP, bn, as, cQ, cR, bo, bp, at int64
	var bq, au, br, bs, Q, bt, bu, bv, cS, bw int64
	_, _, _, _, _, _, _ = b0, b8, cb, cg, co, cr, cx
	bx = 0
	by = m.G0
	z = by - 16
	m.G0 = z
	cF = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(cF)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.I32_trunc_sat_f64_u(cG)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(av+l)))
	if e != 0 {
		goto p
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
q:
	m.G0 = z + 16
	return
p:
	d = *(*int32)(unsafe.Add(a, uint32(av+c)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = 67
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = base.B2i32(ao == bd) | base.B2i32(O == bd)
	aw = 0
	bz = *(*int32)(unsafe.Add(a, _consts[112]))
	if bz == aw {
		ay = bx
		R = aw
		goto r
	}
	bA = 0
	ax = 8
	bB = *(*int32)(unsafe.Add(a, _consts[113]))
	if bB == c {
		g = ax
		f = bA
		goto a
	}
	ay = 1
	R = ax
r:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[114]))
	if bD == bC {
		r = ay
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, _consts[115]))
	if bE == c {
		goto t
	}
	r = R
s:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[116]))
	if bG == bF {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, _consts[117]))
	if bH == c {
		goto v
	}
	s = r
w:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[118]))
	if bJ == bI {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, _consts[119]))
	if bK != c {
		t = s
		goto h
	}
	g = s
	f = 3
a:
	aG = 0
	S = e + d
	bX = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[112])))
	if uint32(bX) < uint32(S) {
		T = S
		B = g
		U = f
		V = aG
		goto f
	}
	if base.B2i32(ao == 195)&base.B2i32(O == 67) != 0 {
		T = S
		B = g
		U = f
		V = aG
		goto f
	}
	q = c
y:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = k + q + 4
	if A != 0 {
		goto z
	}
	if e == 0 {
		goto A
	}
	base.MemoryCopy(m, a3+d, k+l+4, e)
A:
	bw = 195
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cE+q))) = e + d
	goto q
f:
	if A != 0 {
		goto C
	}
	b = 195
D:
	aH = T<<1 + 16
	aI = aH << (uint(A) % 32)
	aJ = int32(int64(aI) + int64(int32(4)))
	if uint32(aJ) < 8193 {
		goto E
	}
	bY = m.G0
	n = bY - 32
	m.G0 = n
	x = aJ
i:
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
	if bZ != 0 {
		goto F
	}
	Fn2505(m)
	a = m.M
	goto i
t:
	g = R
	f = 1
	goto a
u:
	if r == 8 {
		goto G
	}
	az = r
H:
	s = az
	goto w
v:
	g = r
	f = 2
	goto a
G:
	az = 2
	goto H
h:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[120]))
	if bM == bL {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[121]))
	if bN != c {
		u = t
		goto j
	}
	g = t
	f = 4
	goto a
x:
	if s == 8 {
		goto J
	}
	aA = s
K:
	t = aA
	goto h
J:
	aA = 3
	goto K
j:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[122]))
	if bP == bO {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[123]))
	if bQ != c {
		v = u
		goto k
	}
	g = u
	f = 5
	goto a
I:
	if t == 8 {
		goto M
	}
	aB = t
N:
	u = aB
	goto j
M:
	aB = 4
	goto N
k:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[124]))
	if bS == bR {
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, _consts[125]))
	if bT != c {
		w = v
		goto l
	}
	g = v
	f = 6
	goto a
L:
	if u == 8 {
		goto P
	}
	aC = u
Q:
	v = aC
	goto k
P:
	aC = 5
	goto Q
l:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[126]))
	if bV == bU {
		goto R
	}
	bW = *(*int32)(unsafe.Add(a, _consts[127]))
	if bW != c {
		aF = w
		goto m
	}
	g = w
	f = 7
	goto a
O:
	if v == 8 {
		goto S
	}
	aD = v
T:
	w = aD
	goto l
S:
	aD = 6
	goto T
m:
	T = e + d
	B = aF
	U = 8
	V = 1
	goto f
R:
	if w == 8 {
		goto U
	}
	aE = w
V:
	aF = aE
	goto m
U:
	aE = 7
	goto V
C:
	b = 67
	goto D
g:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if ao != 195 {
		goto n
	}
	if O != 67 {
		goto n
	}
	if d == 0 {
		goto b
	}
	aS = d & 3
	if uint32(d) < 4 {
		ae = 0
		goto W
	}
	ab = j
	aT = 0
	ac = c
X:
	H = p + ab
	I = 4
	J = p + ac
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	*(*uint16)(unsafe.Add(a, uint32(H+I))) = uint16(cs)
	aU = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint16)(unsafe.Add(a, uint32(H+aU))) = uint16(ct)
	aV = 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J+aU))))
	*(*uint16)(unsafe.Add(a, uint32(H+aV))) = uint16(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J+7))))
	*(*uint16)(unsafe.Add(a, uint32(H+10))) = uint16(cv)
	ad = aT + I
	if d&-4 != ad {
		ab = ab + aV
		aT = ad
		ac = ac + I
		goto X
	}
	if aS == 0 {
		goto b
	}
	ae = ad
W:
	aW = 4
	af = ae + c + p + aW
	ag = j + ae<<1 + p + aW
	aX = aS
Y:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cw)
	aY = aX + -1
	if aY != 0 {
		af = af + 1
		ag = ag + 2
		aX = aY
		goto Y
	}
b:
	if V == 0 {
		a1 = U
		goto Z
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[128]))
	if B == 8 {
		goto aa
	}
	ah = B
ab:
	*(*int32)(unsafe.Add(a, _consts[128])) = ah
	a1 = ah
Z:
	a2 = a1 << 2
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[112]))) = aH
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[113]))) = j
	q = j
	goto y
E:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aI)+int64(int32(11))))>>3))+uint32(_consts[99]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[48]))))
	Y = aN * 12
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50])))
	if uint32(cc) <= uint32(E) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49]))) = E + aO
	cd = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(E)>>4)))) = uint8(b)
	j = E
	goto g
ad:
	j = D
	goto g
ae:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = b9
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	cN = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cN) >> 20)
	ca = *(*int32)(unsafe.Add(a, _consts[102]))
	cb = Fn2475(m, ca, 16784746, n)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = n + 32
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49]))) = h + C
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b == 250 {
		goto ag
	}
	aK = b4
ah:
	if uint32(b) < 196 {
		goto ai
	}
	aL = aK
aj:
	if b != 0 {
		goto ak
	}
	aM = -2
al:
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(h)>>4)))) = uint8(aM)
	if b != 0 {
		D = h
		goto c
	}
	if C == 0 {
		D = h
		goto c
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b7+h, b6, C)
	D = h
	goto c
F:
	b0 = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[103]))
	cK = *(*int64)(unsafe.Add(a, _consts[104]))
	be = cJ + cK
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	cL = *(*int64)(unsafe.Add(a, _consts[106]))
	if cL < 51 {
		ar = ap
		goto am
	}
	cM = *(*int64)(unsafe.Add(a, _consts[107]))
	bf = cM << 1
	bg = 134217728
	if bf < bg {
		goto an
	}
	aq = bg
ao:
	if ap < aq {
		goto ap
	}
	bh = ap
aq:
	ar = bh
am:
	bi = 134217728
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(bj) < uint64(bi) {
		goto ar
	}
	P = 0
as:
	bk = 1048576
	if uint64(bk) < uint64(P) {
		goto at
	}
	bl = bk
au:
	if uint64(P) < uint64(ar) {
		goto av
	}
	bm = ar
aw:
	if be < bm {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, be)
	a = m.M
ax:
	if uint32(x) < 8193 {
		goto ay
	}
	b1 = Fn2525(m, x, b)
	a = m.M
	D = b1
	goto c
an:
	aq = bf
	goto ao
ap:
	bh = aq
	goto aq
ar:
	P = int64(uint64(bi-bj) >> 2)
	goto as
at:
	bl = P
	goto au
av:
	bm = bl
	goto aw
ay:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[99]))))
	b2 = Fn2523(m, W)
	a = m.M
	if b2 == 0 {
		goto ae
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[48]))))
	X = W * 12
	h = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[50])))
	if uint32(b3) <= uint32(h) {
		x = C
		goto i
	}
	goto af
ag:
	aK = b
	goto ah
ai:
	aL = b
	goto aj
ak:
	aM = aL
	goto al
ac:
	ce = m.G0
	o = ce - 32
	m.G0 = o
	y = aO
o:
	cf = *(*int32)(unsafe.Add(a, _consts[10]))
	if cf != 0 {
		goto az
	}
	Fn2505(m)
	a = m.M
	goto o
aA:
	j = G
	goto g
aB:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	cS = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cS) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[102]))
	cr = Fn2475(m, cq, 16784746, o)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = o + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49]))) = i + F
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[51]))
	if b == 250 {
		goto aD
	}
	aP = ck
aE:
	if uint32(b) < 196 {
		goto aF
	}
	aQ = aP
aG:
	if b != 0 {
		goto aH
	}
	aR = -2
aI:
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(i)>>4)))) = uint8(aR)
	if b != 0 {
		G = i
		goto d
	}
	if F == 0 {
		G = i
		goto d
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cn+i, cm, F)
	G = i
	goto d
az:
	cg = 0
	cO = *(*int64)(unsafe.Add(a, _consts[103]))
	cP = *(*int64)(unsafe.Add(a, _consts[104]))
	bn = cO + cP
	as = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	cQ = *(*int64)(unsafe.Add(a, _consts[106]))
	if cQ < 51 {
		au = as
		goto aJ
	}
	cR = *(*int64)(unsafe.Add(a, _consts[107]))
	bo = cR << 1
	bp = 134217728
	if bo < bp {
		goto aK
	}
	at = bp
aL:
	if as < at {
		goto aM
	}
	bq = as
aN:
	au = bq
aJ:
	br = 134217728
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(bs) < uint64(br) {
		goto aO
	}
	Q = 0
aP:
	bt = 1048576
	if uint64(bt) < uint64(Q) {
		goto aQ
	}
	bu = bt
aR:
	if uint64(Q) < uint64(au) {
		goto aS
	}
	bv = au
aT:
	if bn < bv {
		goto aU
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, bn)
	a = m.M
aU:
	if uint32(y) < 8193 {
		goto aV
	}
	ch = Fn2525(m, y, b)
	a = m.M
	G = ch
	goto d
aK:
	at = bo
	goto aL
aM:
	bq = at
	goto aN
aO:
	Q = int64(uint64(br-bs) >> 2)
	goto aP
aQ:
	bu = Q
	goto aR
aS:
	bv = bu
	goto aT
aV:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[99]))))
	ci = Fn2523(m, Z)
	a = m.M
	if ci == 0 {
		goto aB
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[48]))))
	aa = Z * 12
	i = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[50])))
	if uint32(cj) <= uint32(i) {
		y = F
		goto o
	}
	goto aC
aD:
	aP = b
	goto aE
aF:
	aQ = b
	goto aG
aH:
	aR = aQ
	goto aI
n:
	aZ = d << (uint(A) % 32)
	if aZ == 0 {
		goto b
	}
	a0 = 4
	base.MemoryCopy(m, p+j+a0, p+c+a0, aZ)
	goto b
aa:
	ah = cy
	goto ab
z:
	if O != 67 {
		goto aW
	}
	a4 = e << 1
	if a4 == 0 {
		goto e
	}
	base.MemoryCopy(m, a3+d<<1, k+l+4, a4)
e:
	bw = 67
	goto B
aW:
	a5 = e & 3
	if uint32(e) < 4 {
		al = 0
		goto aX
	}
	ai = q + d<<1
	a6 = 0
	aj = l
aY:
	K = k + ai
	L = 4
	N = k + aj
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(N+L))))
	*(*uint16)(unsafe.Add(a, uint32(K+L))) = uint16(cz)
	a7 = 6
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(N+5))))
	*(*uint16)(unsafe.Add(a, uint32(K+a7))) = uint16(cA)
	a8 = 8
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(N+a7))))
	*(*uint16)(unsafe.Add(a, uint32(K+a8))) = uint16(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N+7))))
	*(*uint16)(unsafe.Add(a, uint32(K+10))) = uint16(cC)
	ak = a6 + L
	if e&-4 != ak {
		ai = ai + a8
		a6 = ak
		aj = aj + L
		goto aY
	}
	if a5 == 0 {
		goto e
	}
	al = ak
aX:
	a9 = 1
	ba = 4
	am = q + al<<(uint(a9)%32) + d<<(uint(a9)%32) + k + ba
	an = al + l + k + ba
	bb = a5
aZ:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cD)
	bc = bb + -1
	if bc != 0 {
		am = am + 2
		an = an + 1
		bb = bc
		goto aZ
	}
	goto e
	goto e
}
func Fn2604(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, P, Q, bX, g, aC, bY, h, aD, e, c, n, aE, aF, bZ int32
	var i, o, b0, b1, b2, R, b3, aG, S, x, b4, b5, aH, b6, b7, b8 int32
	var b9, aI, aJ, T, y, ca, cb, cc, aK, cd, j, p, ce, cf, cg, U int32
	var ch, aL, V, z, ci, cj, aM, ck, cl, cm, cn, q, co, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, cp, k, r, cq, cr, cs, W, ct, aV, X, A int32
	var cu, cv, aW, cw, cx, cy, cz, aX, aY, Y, B, cA, cB, cC, aZ, cD int32
	var l, s, cE, cF, cG, Z, cH, a0, aa, C, cI, cJ, a1, cK, cL, cM int32
	var cN, d, f, a2, a3, a4, a5, ab, ac, D, E, F, cO, a6, cP, a7 int32
	var cQ, cR, ad, ae, a8, af, ag, a9, cS, ba, bb, bc, cT, bd, ah, ai int32
	var G, aj, H, cU, be, cV, bf, cW, cX, ak, al, bg, bh, am, an, bi int32
	var cY, bj, bk, cZ, t int32
	var u, v, c0, c1, ao, c2, c3, bl, c4, c5, bm, ap, c6, c7, bn, bo int64
	var aq, bp, ar, bq, br, I, bs, bt, bu, c8, c9, da, bv, as, db, dc int64
	var bw, bx, at, by, au, bz, bA, J, bB, bC, bD, dd, de, df, bE, av int64
	var dg, dh, bF, bG, aw, bH, ax, bI, bJ, K, bK, bL, bM, di, dj, dk int64
	var bN, ay, dl, dm, bO, bP, az, bQ, aA, bR, bS, L, bT, bU, bV, dn int64
	var aB, w int64
	var do, dp, dq, dr, ds, dt, du, N, dv, dw, dx, O, dy, dz float64
	_, _, _, _, _, _, _, _, _, _, _, _ = b1, b6, b9, cf, ck, cn, cr, cw, cz, cF, cK, cN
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
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(do, dp)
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
		goto v
	default:
	}
	if P != 72 {
		goto d
	}
a:
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c1
	Fn2602(m, b+56, b+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto k
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+56))
	g = base.I32_trunc_sat_f64_u(dy)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto w
	}
	aC = g
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	Fn2602(m, b+32, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto k
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	h = base.I32_trunc_sat_f64_u(dz)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(aD+h)))
	c = *(*int32)(unsafe.Add(a, uint32(aD+g)))
	n = e + c
	if ao != 195 {
		goto l
	}
	if bl != 195 {
		goto l
	}
	aE = n + 4
	if uint32(aE) < 8193 {
		goto y
	}
	aF = 195
	bZ = m.G0
	i = bZ - 32
	m.G0 = i
	o = aE
m:
	b0 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b0 != 0 {
		goto z
	}
	Fn2505(m)
	a = m.M
	goto m
d:
	if u == 1 {
		goto n
	}
	Q = base.I32_wrap_i64(u)
	if Q&-129 == 67 {
		goto a
	}
	switch Q + -6 {
	case 0:
		goto a
	case 1:
		goto A
	default:
	}
	if Q == 72 {
		goto a
	}
n:
	if v != 1 {
		goto B
	}
	ds = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = ds
e:
	if u != 1 {
		goto C
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = dv
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(N, O)
	goto j
v:
	dq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dq) != 0 {
		goto a
	}
	goto d
A:
	dr = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dr) == 0 {
		goto n
	}
	goto a
B:
	switch base.I32_wrap_i64(v) + -2 {
	case 0:
		goto D
	default:
	case 5:
		goto E
	}
F:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto e
E:
	du = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(du) != 0 {
		goto F
	}
	N = float64(0)
	goto e
D:
	dt = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dt))
	goto e
C:
	switch base.I32_wrap_i64(u) + -2 {
	case 0:
		goto G
	default:
	case 5:
		goto H
	}
I:
	O = math.Float64frombits(uint64(0x7ff8000000000000))
	goto f
H:
	dx = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dx) != 0 {
		goto I
	}
	O = float64(0)
	goto f
G:
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dw))
	goto f
k:
	return
w:
	aC = 0
	goto x
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	goto j
l:
	aS = n << 1
	aT = aS + 4
	if uint32(aT) < 8193 {
		goto J
	}
	aU = 67
	cp = m.G0
	k = cp - 32
	m.G0 = k
	r = aT
o:
	cq = *(*int32)(unsafe.Add(a, _consts[10]))
	if cq != 0 {
		goto K
	}
	Fn2505(m)
	a = m.M
	goto o
g:
	co = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = aN + q
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	if c == co {
		goto L
	}
	aP = 4
	base.MemoryCopy(m, aO+aP, aN+g+aP, c)
L:
	if e == 0 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = 4
	base.MemoryCopy(m, aQ+q+c+aR, aQ+h+aR, e)
M:
	w = 195
	t = q
	goto b
y:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+11)>>3))+uint32(_consts[99]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[48]))))
	T = aI * 12
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[49])))
	ca = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[50])))
	if uint32(ca) <= uint32(y) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[49]))) = y + aJ
	cb = *(*int32)(unsafe.Add(a, _consts[51]))
	cc = 195
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(y)>>4)))) = uint8(cc)
	q = y
	goto g
O:
	q = aH
	goto g
P:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b7
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c8 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c8) >> 20)
	b8 = *(*int32)(unsafe.Add(a, _consts[102]))
	b9 = Fn2475(m, b8, 16784746, i)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = i + 32
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[49]))) = x + aG
	b5 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(x)>>4)))) = uint8(aF)
	aH = x
	goto p
z:
	b1 = 0
	c4 = *(*int64)(unsafe.Add(a, _consts[103]))
	c5 = *(*int64)(unsafe.Add(a, _consts[104]))
	bm = c4 + c5
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	c6 = *(*int64)(unsafe.Add(a, _consts[106]))
	if c6 < 51 {
		ar = ap
		goto R
	}
	c7 = *(*int64)(unsafe.Add(a, _consts[107]))
	bn = c7 << 1
	bo = 134217728
	if bn < bo {
		goto S
	}
	aq = bo
T:
	if ap < aq {
		goto U
	}
	bp = ap
V:
	ar = bp
R:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(br) < uint64(bq) {
		goto W
	}
	I = 0
X:
	bs = 1048576
	if uint64(bs) < uint64(I) {
		goto Y
	}
	bt = bs
Z:
	if uint64(I) < uint64(ar) {
		goto aa
	}
	bu = ar
ab:
	if bm < bu {
		goto ac
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, bm)
	a = m.M
ac:
	if uint32(o) < 8193 {
		goto ad
	}
	b2 = Fn2525(m, o, aF)
	a = m.M
	aH = b2
	goto p
S:
	aq = bn
	goto T
U:
	bp = aq
	goto V
W:
	I = int64(uint64(bq-br) >> 2)
	goto X
Y:
	bt = I
	goto Z
aa:
	bu = bt
	goto ab
ad:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[99]))))
	b3 = Fn2523(m, R)
	a = m.M
	if b3 == 0 {
		goto P
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[48]))))
	S = R * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[49])))
	b4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[50])))
	if uint32(b4) <= uint32(x) {
		o = aG
		goto m
	}
	goto Q
N:
	aK = 195
	cd = m.G0
	j = cd - 32
	m.G0 = j
	p = aJ
q:
	ce = *(*int32)(unsafe.Add(a, _consts[10]))
	if ce != 0 {
		goto ae
	}
	Fn2505(m)
	a = m.M
	goto q
af:
	q = aM
	goto g
ag:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cl
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	dd = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dd) >> 20)
	cm = *(*int32)(unsafe.Add(a, _consts[102]))
	cn = Fn2475(m, cm, 16784746, j)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = j + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49]))) = z + aL
	cj = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(z)>>4)))) = uint8(aK)
	aM = z
	goto r
ae:
	cf = 0
	c9 = *(*int64)(unsafe.Add(a, _consts[103]))
	da = *(*int64)(unsafe.Add(a, _consts[104]))
	bv = c9 + da
	as = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	db = *(*int64)(unsafe.Add(a, _consts[106]))
	if db < 51 {
		au = as
		goto ai
	}
	dc = *(*int64)(unsafe.Add(a, _consts[107]))
	bw = dc << 1
	bx = 134217728
	if bw < bx {
		goto aj
	}
	at = bx
ak:
	if as < at {
		goto al
	}
	by = as
am:
	au = by
ai:
	bz = 134217728
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(bA) < uint64(bz) {
		goto an
	}
	J = 0
ao:
	bB = 1048576
	if uint64(bB) < uint64(J) {
		goto ap
	}
	bC = bB
aq:
	if uint64(J) < uint64(au) {
		goto ar
	}
	bD = au
as:
	if bv < bD {
		goto at
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, bv)
	a = m.M
at:
	if uint32(p) < 8193 {
		goto au
	}
	cg = Fn2525(m, p, aK)
	a = m.M
	aM = cg
	goto r
aj:
	at = bw
	goto ak
al:
	by = at
	goto am
an:
	J = int64(uint64(bz-bA) >> 2)
	goto ao
ap:
	bC = J
	goto aq
ar:
	bD = bC
	goto as
au:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[99]))))
	ch = Fn2523(m, U)
	a = m.M
	if ch == 0 {
		goto ag
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[48]))))
	V = U * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	ci = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[50])))
	if uint32(ci) <= uint32(z) {
		p = aL
		goto q
	}
	goto ah
h:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = f + d
	*(*int32)(unsafe.Add(a, uint32(a2))) = n
	a3 = a2 + 4
	if ao != 195 {
		goto av
	}
	if c == 0 {
		goto c
	}
	a4 = c & 3
	if uint32(c) < 4 {
		ae = 0
		goto aw
	}
	a5 = 0
	ab = d
	ac = g
ax:
	D = f + ab
	E = 4
	F = f + ac
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cO)
	a6 = 6
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a6))) = uint16(cP)
	a7 = 8
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(F+a6))))
	*(*uint16)(unsafe.Add(a, uint32(D+a7))) = uint16(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cR)
	ad = a5 + E
	if c&-4 != ad {
		a5 = ad
		ab = ab + a7
		ac = ac + E
		goto ax
	}
	if a4 == 0 {
		goto c
	}
	ae = ad
aw:
	a8 = 4
	af = ae + g + f + a8
	ag = d + ae<<1 + f + a8
	a9 = a4
ay:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cS)
	ba = a9 + -1
	if ba != 0 {
		af = af + 1
		ag = ag + 2
		a9 = ba
		goto ay
	}
c:
	if bl != 195 {
		goto az
	}
	aB = 67
	if e == 0 {
		w = aB
		t = d
		goto b
	}
	bc = e & 3
	cT = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e) < 4 {
		al = cT
		goto aA
	}
	ah = 0
	ai = f + c<<1
aB:
	G = ai + d
	aj = 4
	H = bd + h + ah
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(H+aj))))
	*(*uint16)(unsafe.Add(a, uint32(G+aj))) = uint16(cU)
	be = 6
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	*(*uint16)(unsafe.Add(a, uint32(G+be))) = uint16(cV)
	bf = 8
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(H+be))))
	*(*uint16)(unsafe.Add(a, uint32(G+bf))) = uint16(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	*(*uint16)(unsafe.Add(a, uint32(G+10))) = uint16(cX)
	ak = ah + aj
	if e&-4 != ak {
		ah = ak
		ai = ai + bf
		goto aB
	}
	if bc == 0 {
		w = aB
		t = d
		goto b
	}
	al = ak
aA:
	bg = 1
	bh = 4
	am = d + al<<(uint(bg)%32) + c<<(uint(bg)%32) + f + bh
	an = al + h + bd + bh
	bi = bc
aC:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cY)
	bj = bi + -1
	if bj != 0 {
		am = am + 2
		an = an + 1
		bi = bj
		goto aC
	}
	w = aB
	t = d
	goto b
J:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS+11)>>3))+uint32(_consts[99]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[48]))))
	Y = aX * 12
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50])))
	if uint32(cA) <= uint32(B) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[49]))) = B + aY
	cB = *(*int32)(unsafe.Add(a, _consts[51]))
	cC = 67
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(B)>>4)))) = uint8(cC)
	d = B
	goto h
aE:
	d = aW
	goto h
aF:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cx
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	di = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(di) >> 20)
	cy = *(*int32)(unsafe.Add(a, _consts[102]))
	cz = Fn2475(m, cy, 16784746, k)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = k + 32
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49]))) = A + aV
	cv = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(A)>>4)))) = uint8(aU)
	aW = A
	goto s
K:
	cr = 0
	de = *(*int64)(unsafe.Add(a, _consts[103]))
	df = *(*int64)(unsafe.Add(a, _consts[104]))
	bE = de + df
	av = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	dg = *(*int64)(unsafe.Add(a, _consts[106]))
	if dg < 51 {
		ax = av
		goto aH
	}
	dh = *(*int64)(unsafe.Add(a, _consts[107]))
	bF = dh << 1
	bG = 134217728
	if bF < bG {
		goto aI
	}
	aw = bG
aJ:
	if av < aw {
		goto aK
	}
	bH = av
aL:
	ax = bH
aH:
	bI = 134217728
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(bJ) < uint64(bI) {
		goto aM
	}
	K = 0
aN:
	bK = 1048576
	if uint64(bK) < uint64(K) {
		goto aO
	}
	bL = bK
aP:
	if uint64(K) < uint64(ax) {
		goto aQ
	}
	bM = ax
aR:
	if bE < bM {
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, bE)
	a = m.M
aS:
	if uint32(r) < 8193 {
		goto aT
	}
	cs = Fn2525(m, r, aU)
	a = m.M
	aW = cs
	goto s
aI:
	aw = bF
	goto aJ
aK:
	bH = aw
	goto aL
aM:
	K = int64(uint64(bI-bJ) >> 2)
	goto aN
aO:
	bL = K
	goto aP
aQ:
	bM = bL
	goto aR
aT:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[99]))))
	ct = Fn2523(m, W)
	a = m.M
	if ct == 0 {
		goto aF
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[48]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[50])))
	if uint32(cu) <= uint32(A) {
		r = aV
		goto o
	}
	goto aG
aD:
	aZ = 67
	cD = m.G0
	l = cD - 32
	m.G0 = l
	s = aY
t:
	cE = *(*int32)(unsafe.Add(a, _consts[10]))
	if cE != 0 {
		goto aU
	}
	Fn2505(m)
	a = m.M
	goto t
aV:
	d = a1
	goto h
aW:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cL
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	dn = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dn) >> 20)
	cM = *(*int32)(unsafe.Add(a, _consts[102]))
	cN = Fn2475(m, cM, 16784746, l)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = l + 32
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49]))) = C + a0
	cJ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(C)>>4)))) = uint8(aZ)
	a1 = C
	goto u
aU:
	cF = 0
	dj = *(*int64)(unsafe.Add(a, _consts[103]))
	dk = *(*int64)(unsafe.Add(a, _consts[104]))
	bN = dj + dk
	ay = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	dl = *(*int64)(unsafe.Add(a, _consts[106]))
	if dl < 51 {
		aA = ay
		goto aY
	}
	dm = *(*int64)(unsafe.Add(a, _consts[107]))
	bO = dm << 1
	bP = 134217728
	if bO < bP {
		goto aZ
	}
	az = bP
a0:
	if ay < az {
		goto a1
	}
	bQ = ay
a2:
	aA = bQ
aY:
	bR = 134217728
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(bS) < uint64(bR) {
		goto a3
	}
	L = 0
a4:
	bT = 1048576
	if uint64(bT) < uint64(L) {
		goto a5
	}
	bU = bT
a6:
	if uint64(L) < uint64(aA) {
		goto a7
	}
	bV = aA
a8:
	if bN < bV {
		goto a9
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn2524(m, bN)
	a = m.M
a9:
	if uint32(s) < 8193 {
		goto ba
	}
	cG = Fn2525(m, s, aZ)
	a = m.M
	a1 = cG
	goto u
aZ:
	az = bO
	goto a0
a1:
	bQ = az
	goto a2
a3:
	L = int64(uint64(bR-bS) >> 2)
	goto a4
a5:
	bU = L
	goto a6
a7:
	bV = bU
	goto a8
ba:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[99]))))
	cH = Fn2523(m, Z)
	a = m.M
	if cH == 0 {
		goto aW
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[48]))))
	aa = Z * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[49])))
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[50])))
	if uint32(cI) <= uint32(C) {
		s = a0
		goto t
	}
	goto aX
av:
	bb = c << 1
	if bb == 0 {
		goto c
	}
	base.MemoryCopy(m, a3, f+g+4, bb)
	goto c
az:
	bk = e << 1
	if bk == 0 {
		goto bb
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a3+c<<1, cZ+h+4, bk)
bb:
	w = 67
	t = d
	goto b
}
