package p73

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p72"
	"math"
	"unsafe"
)

func Fn69(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, L, N, O, P, q, h, Q, R, S, T, U int32
	var V, W, X, r, Y, Z, aa, ab, ac, ad, s, i, ae, af, ag, ah int32
	var ai, aj, ak, al, t, am int32
	var c, an, ao, ap, aq, ar, as, at, au, av, aw, d, ax, ay, j, az int64
	var aA, u, v, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, w, x, aR, aS, e, aT, aU, k, aV, aW, y, z, A int64
	var B, aX, aY, aZ, a0, a1, a2, C int64
	var a3, a4, l, D, f, E, n, a5, a6, o, F, g, G, p float64
	H = m.G0
	b = H - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+480)) < 131073 {
		goto h
	}
	Fn1428(m, b+480)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	Fn3808(m, b+2528, b+368, 119456, 1257200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if L != 0 {
		goto k
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto b
	}
k:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	Fn3808(m, b+2528, b+352, 119712, 1257272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if O != 0 {
		goto l
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto b
	}
l:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	q = P + l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1504)))
	l = *(*float64)(unsafe.Add(a, uint32(q)+1496))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto m
	}
	D = float64(0)
	if base.F64_gt(l, D)|base.F64_lt(l, D) != 1 {
		goto e
	}
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn3808(m, b+2528, b+176, 3152, 1257848)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if aa != 0 {
		goto n
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto c
	}
n:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn3808(m, b+2528, b+160, 101232, 1257920)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if ac != 0 {
		goto o
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto c
	}
o:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	s = ad + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1520)))
	o = *(*float64)(unsafe.Add(a, uint32(s)+1512))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto p
	}
	F = float64(0)
	if base.F64_gt(o, F)|base.F64_lt(o, F) != 1 {
		goto f
	}
c:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2544
	return
a:
	return
e:
	at = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	Fn3808(m, b+464, b+320, 84800, 1257344)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	Fn3808(m, b+448, b+304, 84816, 1257416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn67(m, b+2528, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = f
	if 1 < uint64(d+-1) {
		goto q
	}
	E = float64(0)
	if base.F64_gt(f, E)|base.F64_lt(f, E) != 1 {
		goto g
	}
	n = f
	j = d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = n
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	Fn3808(m, b+416, b+272, 87728, 1257776)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	v = 4684991558162841600
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	Fn3635(m, b+2528, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	r = X + l1
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+1504)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(r)+1496)) = 4607182418800017408
	goto b
m:
	if h&255 == 0 {
		goto e
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	Q = Fn3682(m, b+336)
	a = m.M
	if Q != 0 {
		goto b
	}
	goto e
g:
	n = float64(167760)
	j = 195
	goto i
q:
	if d == 0 {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	U = Fn3682(m, b+288)
	a = m.M
	if U != 0 {
		n = f
		j = d
		goto i
	}
	goto g
f:
	aP = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	Fn3808(m, b+2528, b+128, 84800, 1257992)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	Fn3808(m, b+2528, b+112, 84816, 1258064)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	Fn67(m, b+2528, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = g
	if 1 < uint64(e+-1) {
		goto r
	}
	G = float64(0)
	if base.F64_gt(g, G)|base.F64_lt(g, G) != 1 {
		goto d
	}
	p = g
	k = e
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn3808(m, b+2528, b+80, 87728, 1258136)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	A = 4685004752302374912
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn3635(m, b+2528, b+64, b+48, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	t = al + l1
	am = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+1520)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(t)+1512)) = 4607182418800017408
	goto c
p:
	if i&255 == 0 {
		goto f
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	ae = Fn3682(m, b+144)
	a = m.M
	if ae != 0 {
		goto c
	}
	goto f
d:
	p = float64(167760)
	k = 195
	goto j
r:
	if e == 0 {
		goto d
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	ai = Fn3682(m, b+96)
	a = m.M
	if ai != 0 {
		p = g
		k = e
		goto j
	}
	goto d
	goto d
}
func Fn109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, ae, b, w, c, x, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, y, o, e, ar, as, at, z, A, au, av, B, p, q, h int32
	var C, aw, ax, D, ay, E, az, F, G, f, H, aA, aB, aC, aD, aE int32
	var aF, aG, aH, d, aI, I, J, r, i, aJ, aK, aL, aM, g, K, aN int32
	var j, aO, aP, aQ, aR, L, N, s, O, P, aS, t, aT, aU int32
	var k, aV, aW, aX, aY, aZ, a0, a1, a2, Q, R, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, S, bb, bc, T, U, bd, be, l, bf, bg, bh, bi, V int64
	var W, n, bj, bk, X, Y, Z, aa, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, ab, ac, u, ad float64
	_, _, _, _, _ = at, av, aw, aB, aE
	v = 0
	ae = m.G0
	b = ae - 2688
	m.G0 = b
	w = -1
	c = v
	x = v
l:
	if w == 1 {
		f = c
		H = x
		goto d
	}
	if 33030144 <= uint32(b+608) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+608)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	Fn1428(m, b+608)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	Fn909(m, b+592, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai != 0 {
		goto f
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bC) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 0
m:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	Fn3808(m, b+576, b+328, 148144, 1407176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak != 7 {
		goto n
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		goto b
	}
n:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	Fn2472(m, b+544, b+312, b+296)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	Fn1134(m, b+496, l1, b+280, b+264)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(S+-1) {
		goto o
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto g
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	Fn2476(m, b+560, b+200, b+184)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aq + l1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))))
	u = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = base.I64_extend_i32_u(o) & 255
	e = b + 584
	if 1 < uint32((o+-1)&255) {
		goto p
	}
	ad = float64(0)
	if base.F64_gt(u, ad)|base.F64_lt(u, ad) == 1 {
		goto h
	}
	d = e
c:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	aI = 2
	I = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[7]))))
	r = I * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(aJ) <= uint32(i) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = i + J
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = 72
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(i)>>4)))) = uint8(aL)
	g = i
r:
	K = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aN + g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	Fn3770(m, g, 0, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	Fn3770(m, g, 1, b+40)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(g)
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	Fn3696(m, 42, 84208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 2688
	return
u:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	goto i
a:
	aR = int32(m.ExcTag)
	bz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aR == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
s:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = d
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	Fn1560(m, b+352, b+24, 148144, b+8, 1407248, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto u
d:
	if H != 0 {
		goto x
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	Fn2476(m, b+400, b+104, b+88)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aC + -1
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn1332(m, b+368, l1, b+72)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = f
	goto c
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	goto m
g:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	bd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn2472(m, l0, b+232, b+216)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto i
o:
	if S == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	an = Fn3682(m, b+248)
	a = m.M
	if an == 0 {
		goto b
	}
	goto g
h:
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn1332(m, b+432, l1, b+152)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = A
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	if z < au {
		E = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = e
	av = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	if B <= p {
		C = p
		goto y
	}
	q = p
z:
	if q != 0 {
		goto A
	}
	h = 8
B:
	if h < B {
		q = h
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = h
	C = h
y:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	D = Fn1424(m, ax, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = D
	if D != 0 {
		goto C
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if o&255 == 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	ar = Fn3682(m, b+168)
	a = m.M
	if ar == 0 {
		d = e
		goto c
	}
	goto h
j:
	az = *(*int32)(unsafe.Add(a, _consts[13]))
	F = az + E*164 + -164
	G = b + 348
	if G == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	f = e
	H = 0
	goto d
C:
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	E = ay
	goto j
A:
	h = q << 1
	goto B
D:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aF + -1
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	bl = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	Fn1332(m, b+368, l1, b+136)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	Fn3694(m, b+120)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto t
q:
	aM = Fn3698(m, J, 72)
	a = m.M
	g = aM
	goto r
v:
	L = int32(bz)
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	O = b + 348
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if P == 0 {
		goto k
	}
	if O == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if aS == O {
		goto E
	}
	t = 0
F:
	if t != 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(b)+2684))
		w = t
		c = aT
		x = N
		goto l
	}
	Fn21(m, s, N)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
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
	t = P
	goto F
}
func Fn168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var o, Y, b, w, x, d, e, f, y, Z, aa, ab, ac, c, ad, ae int32
	var af, ag, ah, ai, aj, j, k, l, ak, al, am, an, z, A, ao, ap int32
	var B, p, q, n, C, aq, ar, D, as, E, at, F, G, g, h, i int32
	var H, au, av, aw, ax, I, ay, az, aA, aB, aC, r, s, t, aD, J int32
	var K, u, L, N, aE, v, aF, aG, aH, aI int32
	var O, aJ, aK, aL, aM, P, Q, aN, aO, aP, aQ, R, aR, aS, S, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, T, U, V, a6 int64
	var a7, a8, a9, ba, bb, W, bc, bd, be, bf, bg, bh, bi, bj, bk, X int64
	var bl, bm int64
	var bn, bo, bp, bq, br, bs float64
	_, _, _ = ap, aq, aw
	o = 0
	Y = m.G0
	b = Y - 4608
	m.G0 = b
	w = 33030144
	x = -1
	d = o
	e = o
	f = o
	y = o
j:
	if x == 1 {
		g = d
		h = e
		i = f
		H = y
		goto c
	}
	if uint32(w) <= uint32(b+432) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+432)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f
	Fn1428(m, b+432)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ab
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ac + l1
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = 4681264213744680960
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f
	Fn3725(m, l1)
	a = m.M
	if uint32(w) <= uint32(b+2544) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+2544)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f
	Fn1428(m, b+2544)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f
	aJ = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	Fn3808(m, b+2528, b+240, 84800, 1416752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn3808(m, b+2512, b+224, 84816, 1416824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = P
	Q = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Fn2465(m, b+2480, b+208, b+192, b+176)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f
	Fn93(m, b+344, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	bn = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bn
	j = b + 408
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	k = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k
	l = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	Fn3808(m, b+328, b+160, 86896, 1417112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+328))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	bp = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bo
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	bq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bq
	if S != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	Fn3696(m, 42, 84208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 4608
	return
l:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	goto b
m:
	if W == 0 {
		goto n
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto b
a:
	aD = int32(m.ExcTag)
	bi = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if H != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = i
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	Fn1338(m, b+296, l1, b+112, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 2
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	I = av
r:
	*(*int32)(unsafe.Add(a, _consts[11])) = I + -1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	br = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = br
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = i
	Fn3696(m, 42, 84208)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	aU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	Fn1560(m, b+312, b+144, 86896, b+128, 1417184, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	if z < ao {
		E = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l
	ap = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	if B <= p {
		C = p
		goto t
	}
	q = p
u:
	if q != 0 {
		goto v
	}
	n = 8
w:
	if n < B {
		q = n
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = n
	C = n
t:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	D = Fn1424(m, ar, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = D
	if D != 0 {
		goto x
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	F = at + E*164 + -164
	G = b + 260
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	g = k
	h = j
	i = l
	H = 0
	goto c
x:
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	E = as
	goto g
v:
	n = q << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 1
	I = ax
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = i
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn1560(m, b+264, b+64, 86896, b+48, 1417256, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if aA != 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = i
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	Fn3694(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
z:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+380))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aC != 2 {
		goto m
	}
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = i
	bc = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	r = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto h
	}
	if s&2147483519 == 67 {
		goto h
	}
	bs = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bs) != 0) != 0 {
		t = r
		goto A
	}
h:
	t = b + 16
A:
	bg = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto b
o:
	J = int32(bi)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 260
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		goto i
	}
	if L == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE == L {
		goto B
	}
	v = 0
C:
	if v != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		x = v
		d = aG
		e = aH
		f = aF
		y = K
		goto j
	}
	Fn21(m, u, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	v = N
	goto C
n:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto b
}
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aC, b, aD, aE, i, u, I, J, K, L, v, N, aF, O, aG, j int32
	var aH, P, Q, w, k, aI, aJ, aK, aL, e, aM, R, l, S, T, U int32
	var V, x, n, aN, aO, aP, aQ, o, aR, W, p, X, y, Y, Z, aS int32
	var aa, aT, f, ab, ac, z, q, aU, aV, aW, aX, g, aY, ad, r, ae int32
	var af, d, aZ, a0, ag, a1, a2, a3, a4, a5, a6, a7 int32
	var c, A, a8, B, ah, ai, aj, a9, ba, ak, bb, bc, bd, be, C, bf int64
	var bg, bh, bi, al, bj, bk, bl, bm, am, bn, bo, bp, bq, br, an, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, s, ao, ap, aq, ar, bD int64
	var bE, bF, bG int64
	var D, E, as, F, at, au, G, av, aw, ax, ay, H, t, bH, az, aA float64
	var aB, h, bI, bJ, bK float64
	aC = m.G0
	b = aC - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aD-(b+448)) < 131073 {
		goto e
	}
	Fn1428(m, b+448)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = base.I32_trunc_sat_f64_u(E)
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = base.I32_wrap_i64(A)
	K = -129
	L = 67
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(B)
	N = v & K
	F = float64(0)
	ah = c
	ai = c
	at = F
	au = F
	G = F
k:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(aj+-1) {
		goto l
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = at
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if a4 != 7 {
		goto m
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto n
	}
m:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	Fn230(m, b+400, l1, b+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	ao = 4684375831651287040
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	ap = 4684375281895473152
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn1802(m, b+384, b+64, b+48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	bD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	Fn2500(m, l0, b+32, b+16, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
o:
	m.G0 = b + 2496
	return
a:
	return
f:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if ak != 1 {
		goto p
	}
	j = base.B2i32(B == 1) & base.F64_eq(ax, E)
h:
	if j != 0 {
		goto q
	}
	C = 2
	H = base.F64_convert_i32_u(j)
	t = G
i:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bg
	aH = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if aH != 7 {
		goto r
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto s
	}
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[7]))))
	w = P * 12
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	if uint32(aI) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))) = k + Q
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = 72
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(k)>>4)))) = uint8(aK)
	e = k
u:
	aM = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	l = R + e
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	S = e + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, R+S, int32(0), int32(32))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	Fn3770(m, e, 0, b+208)
	a = m.M
	y = e
	Y = 1
v:
	*(*int32)(unsafe.Add(a, uint32(i+y))) = Y
	az = base.F64_convert_i32_u(y)
	aA = *(*float64)(unsafe.Add(a, uint32(b)+432))
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if al != 1 {
		goto w
	}
	if A != 1 {
		goto b
	}
	if base.F64_ne(aA, as) != 0 {
		goto b
	}
	h = D
	f = u
d:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[7]))))
	z = ab * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(aU) <= uint32(q) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = q + ac
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = 72
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(q)>>4)))) = uint8(aW)
	g = q
y:
	aY = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	r = ad + g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	ae = g + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	base.MemoryFill(m, ad+ae, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+g))) = 0
	af = 5
	Fn1512(m, b+368, af)
	a = m.M
	bI = *(*float64)(unsafe.Add(a, uint32(b)+368))
	d = i + base.I32_trunc_sat_f64_u(bI)
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bJ
	br = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(br)
	aZ = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(f)
	a0 = 328
	*(*uint16)(unsafe.Add(a, uint32(d)+19)) = uint16(a0)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = az
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = t
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if ag != 0 {
		goto z
	}
	a1 = Fn3776(m, 149096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(a1)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	bs = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	Fn2021(m, b+320, b+128, 1064024, b+112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
A:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	Fn3808(m, b+352, b+96, 5712, 1170872)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	ah = 72
	ai = C
	at = az
	au = H
	G = base.F64_add(t, float64(1))
	goto k
l:
	if aj == 0 {
		goto g
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	aF = Fn3682(m, b+256)
	a = m.M
	if aF == 0 {
		goto g
	}
	goto f
p:
	O = base.I32_wrap_i64(ak)
	if O&-129 != 67 {
		goto B
	}
	if N == L {
		bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
		bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
		bd = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
		be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
		aG = Fn3789(m, b+240, b+224)
		a = m.M
		j = aG
		goto h
	}
B:
	if O != v {
		C = 2
		H = float64(0)
		t = G
		goto i
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(ax) == I)
	goto h
q:
	ay = float64(0)
	C = 1
	H = ay
	t = ay
	goto i
s:
	T = 0
	U = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[7]))))
	x = U * 12
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aN) <= uint32(n) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = n + V
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	aP = 72
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(n)>>4)))) = uint8(aP)
	o = n
D:
	aR = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	p = W + o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	X = o + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	base.MemoryFill(m, W+X, int32(0), int32(32))
	y = o
	Y = T
	goto v
t:
	aL = Fn3698(m, Q, 72)
	a = m.M
	e = aL
	goto u
C:
	aQ = Fn3698(m, V, 72)
	a = m.M
	o = aQ
	goto D
b:
	aB = *(*float64)(unsafe.Add(a, uint32(b)+432))
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if am != 1 {
		goto E
	}
	if B != 1 {
		goto c
	}
	if base.F64_ne(aB, E) != 0 {
		goto c
	}
j:
	h = float64(0)
	f = 7
	goto d
w:
	Z = base.I32_wrap_i64(al)
	if Z&-129 != 67 {
		goto F
	}
	if J&K == L {
		goto G
	}
F:
	if Z != J {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aA) != base.I32_trunc_sat_f64_u(as) {
		goto b
	}
	h = D
	f = u
	goto d
G:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	aS = Fn3789(m, b+192, b+176)
	a = m.M
	if aS != 0 {
		h = D
		f = u
		goto d
	}
	goto b
c:
	h = float64(0)
	f = 0
	goto d
E:
	aa = base.I32_wrap_i64(am)
	if aa&-129 != 67 {
		goto H
	}
	if N == 67 {
		goto I
	}
H:
	if aa != v {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aB) == I {
		goto j
	}
	goto c
I:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	aT = Fn3789(m, b+160, b+144)
	a = m.M
	if aT != 0 {
		goto j
	}
	goto c
x:
	aX = Fn3698(m, ac, 72)
	a = m.M
	g = aX
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ag)
	goto A
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto o
}
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, b, R, S, k, n, g, T, U, V, q, W, X, Y, Z, r int32
	var aa, h, ab, ac, ad, ae, o, af, ag, ah, ai, aj, ak, al int32
	var c, s, t, e, u, v, am, w, x, an, ao, y, z, f, A, B int64
	var ap, C, aq, ar, D, i, E, as, at, au, av, l, F, aw, G, ax int64
	var H, ay, az, I, aA, aB, J, aC, aD, K, aE, aF, aG, aH, aI, aJ int64
	var d, aK, aL, aM, aN, aO, aP, aQ, aR, L, aS int64
	var N, aT, aU, aV, j, O, P, p, aW, aX, aY, aZ float64
	Q = m.G0
	b = Q - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+608)) < 131073 {
		goto f
	}
	Fn1428(m, b+608)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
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
	s = 2
	N = float64(0)
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*float64)(unsafe.Add(a, uint32(l5)))
	n = base.I32_trunc_sat_f64_u(aT)
	g = k + n
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(T) < 2 {
		i = s
		j = N
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 < uint32(U) {
		goto k
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = t
b:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	am = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	w = v & 4294967295
	if w != 0 {
		y = w
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(n)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	Fn2158(m, b+592, b+304, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(b)+600)))
	y = ao
l:
	if base.I32_wrap_i64(y) != 0 {
		goto m
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		i = s
		j = N
		goto g
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(X) < 2 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 < uint32(Y) {
		goto o
	}
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = z
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ap
	if base.I32_wrap_i64(B) != 0 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(n)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn2158(m, b+576, b+288, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ar
	D = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	aV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	i = D
	j = aV
g:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	h = k + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3616)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	O = *(*float64)(unsafe.Add(a, uint32(h)+3608))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = O
	if E != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	ab = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+3616)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(h)+3608)) = 0
	Fn3725(m, l1)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	Fn230(m, b+560, l1, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
r:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = i
	if 1 < uint64(i+-1) {
		goto s
	}
	P = float64(0)
	if base.F64_gt(j, P)|base.F64_lt(j, P) != 1 {
		goto d
	}
	p = float64(138096)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = p
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	F = 4685710913645314048
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	aw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	Fn1711(m, b+2656, b+240, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	o = base.I32_wrap_i64(G)
	if o < 6 {
		goto e
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aW) == 0) != 0 {
		goto e
	}
	if o|128 == 195 {
		goto e
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	I = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn1766(m, b+528, b+208, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
t:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	K = 4685712837790662656
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn1711(m, b+512, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aE != 1 {
		goto i
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aF != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	aX = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_add(aX, aY)
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	Fn1510(m, b+480, b+112, b+96, b+80, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn235(m, b+464, l1, b+48, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	Fn237(m, b+2656, l1, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(h)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aZ
	L = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	Fn3694(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+V)+8))
	if e == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2664)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+2656)) = u
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2656)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		q = b + 2656
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+Z)+8))
	if f == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2664)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+2656)) = A
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2656)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		r = b + 2656
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
d:
	p = float64(160640)
	goto h
s:
	if i == 0 {
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	ad = Fn3682(m, b+256)
	a = m.M
	if ad == 0 {
		goto d
	}
	p = float64(138096)
	goto h
e:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aB
	goto t
i:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn1975(m, b+496, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, D, E, i, F, G, H, I, J, K, L, N, O int32
	var P, j, Q, f, R, k, S, T, U, l, d, V, n, W, X, Y int32
	var Z, aa, ab, ac, ad int32
	var c, ae, af, o, ag, ah, e, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, p, q, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, r, s, aM, aN, aO, aP, aQ, aR, t int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, u, a1, a2, v, a3, a4, w int64
	var x, g, a5, a6, a7, a8, h, y, a9, ba, z float64
	_ = F
	A = m.G0
	b = A - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+608)) < 131073 {
		goto e
	}
	Fn1428(m, b+608)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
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
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	Fn3808(m, b+472, b+408, 5712, 1403000)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	x = *(*float64)(unsafe.Add(a, uint32(b)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = x
	if base.I32_wrap_i64(o) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto g
	}
c:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	Fn3808(m, b+472, b+392, 87488, 1403072)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+472))
	e = *(*int64)(unsafe.Add(a, uint32(b)+480))
	if e != 1 {
		goto h
	}
	if base.F64_eq(g, float64(24)) != 0 {
		goto b
	}
	if base.F64_eq(g, float64(3)) != 0 {
		goto b
	}
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	Fn3808(m, b+472, b+376, 5712, 1403792)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	z = *(*float64)(unsafe.Add(a, uint32(b)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = z
	if base.I32_wrap_i64(v) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		goto c
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto i
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
d:
	m.G0 = b + 2656
	return
a:
	return
b:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	Fn299(m, b+576, l1, b+360)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	Fn293(m, b+560, l1, b+344)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	Fn294(m, b+544, l1, b+328, b+312, b+296)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if J == 7 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
k:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	q = 4685773860686004224
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	Fn596(m, b+472, l1, b+280, b+264, b+248)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn300(m, b+472, l1, b+232, b+216, b+200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	Fn295(m, b+472, l1, b+184, b+168, b+152)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
l:
	Fn290(m, l4, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if P == 7 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
n:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	a7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	f = base.B2i32(Q|base.I32_trunc_sat_f64_u(a7) != 0)
o:
	if f == 0 {
		k = f
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+552))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	k = base.B2i32(R != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a8) != 0)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 2
	h = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = h
	y = float64(0)
	if base.F64_gt(h, y)|base.F64_lt(h, y) != 1 {
		goto q
	}
	aI = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn3808(m, b+504, b+136, 84800, 1403576)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn3808(m, b+488, b+120, 84816, 1403648)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	s = 4685775784831352832
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn2465(m, b+472, b+104, b+88, b+72)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
q:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	a9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn1512(m, b+520, 2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+520))
	d = l + base.I32_trunc_sat_f64_u(ba)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a9
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(V)
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	if n != 0 {
		goto r
	}
	W = Fn3776(m, 190288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = base.F64_convert_i32_u(W)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	Fn2021(m, b+472, b+56, 1073600, b+40)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if Y == 0 {
		goto t
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	Fn1560(m, b+472, b+24, 146016, b+8, 1403720, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto u
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto d
h:
	i = base.I32_trunc_sat_f64_u(g)
	F = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto v
	}
	if i == 24 {
		goto b
	}
v:
	if base.I32_wrap_i64(e) != 1 {
		goto f
	}
	if i != 3 {
		goto f
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto l
	}
	goto k
m:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	a6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	j = base.I32_trunc_sat_f64_u(a6)
	if j != 0 {
		goto n
	}
	f = base.B2i32(j != 0)
	goto o
r:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto s
t:
	Fn3696(m, 42, 84208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto d
i:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto d
}
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var R, b, S, T, n, o, p, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, q, r, af, f, s, ag, ah, ai, aj, ak, al, am, an int32
	var j, t, k, u, g, v, ao, ap, aq, w, ar, as, at, au, x, y int64
	var av, aw, ax, ay, z, A, az, aA, aB, aC, aD, aE, B, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, h, C, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, D, c, E, F, a1, a2, d, G, H, a3, a4 int64
	var a5, a6, a7, a8, I, J, K, L, a9, i, N, O, e, P, l, Q float64
	R = m.G0
	b = R - 2768
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+688)) < 131073 {
		goto c
	}
	Fn1428(m, b+688)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if t == j {
		goto m
	}
	if t != 7 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto d
	}
m:
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if k == 0 {
		goto e
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	n = base.I32_trunc_sat_f64_u(a6)
	if k != 7 {
		goto n
	}
	if n == 0 {
		goto e
	}
n:
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if u == 0 {
		goto o
	}
	if u != 7 {
		goto f
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto f
	}
o:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + l1
	a8 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a8
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	v = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	Fn2465(m, b+576, b+368, b+352, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(w+-1) {
		goto p
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+576))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto g
	}
b:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aE
e:
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if B == 0 {
		goto q
	}
	if B != 7 {
		goto h
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto h
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
h:
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aG
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn436(m, l4, b, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto r
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	Fn1560(m, b+2752, b+128, 101232, b+112, 1261016, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	Fn3808(m, b+2752, b+96, 148600, 1261088)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l5))) = i
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	N = *(*float64)(unsafe.Add(a, uint32(l4)))
	if h != 1 {
		goto s
	}
	f = base.B2i32(C == 1) & base.F64_eq(i, N)
i:
	if f != 0 {
		goto t
	}
	e = base.F64_convert_i32_u(f)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = e
	P = float64(0)
	if base.F64_gt(e, P)|base.F64_lt(e, P) != 1 {
		l = e
		goto u
	}
	l = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(h) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(i) != 0))
u:
	Q = float64(0)
	if base.F64_gt(l, Q)|base.F64_lt(l, Q) != 1 {
		goto v
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	Fn1560(m, b+2752, b+32, 3152, b+16, 1261160, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
v:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn440(m, b+2752, l1, b)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		m.G0 = b + 2768
		return
	}
a:
	return
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	G = 4685058353494228992
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	Fn1510(m, b+544, b+224, b+208, b+192, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn3694(m, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3696(m, 42, 84208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	E = 4685055879593066496
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	Fn1510(m, b+656, b+448, b+432, b+416, b+400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	Fn3694(m, b+384)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.I32_wrap_i64(k) != 72 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(o+n)))
	L = base.F64_convert_i32_u(W)
x:
	if base.F64_gt(L, float64(1)) == 0 {
		goto l
	}
	goto k
p:
	if w == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	V = Fn3682(m, b+320)
	a = m.M
	if V == 0 {
		goto b
	}
	goto g
l:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	Fn2472(m, b+2752, b+256, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aC
	goto b
y:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	Y = Fn3802(m, b+288, b+272)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto k
	}
	goto l
w:
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	Fn2466(m, b+2752, b+304)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = K
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = y
	if x != y {
		goto y
	}
	L = K
	goto x
s:
	q = base.I32_wrap_i64(C)
	r = base.I32_wrap_i64(h)
	if r&-129 != 67 {
		goto z
	}
	if q&-129 == 67 {
		aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
		aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
		aR = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
		aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
		af = Fn3789(m, b+80, b+64)
		a = m.M
		f = af
		goto i
	}
z:
	if r != q {
		e = float64(0)
		goto j
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(i) == base.I32_trunc_sat_f64_u(N))
	goto i
t:
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	s = 0
	ag = Fn3788(m, b+48, s, s)
	a = m.M
	if ag != 0 {
		goto A
	}
	O = float64(1)
B:
	e = O
	goto j
A:
	O = float64(0)
	goto B
}
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, o, ad, ae, af, h, i, j, ag, ah, k, l int32
	var n int32
	var f, p, e, ai, aj, ak, al, am, an, ao, ap, q, aq, g, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, r, aD, aE, aF, aG, s int64
	var aH, aI, aJ, aK, aL, aM, aN, t, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, c, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, u int64
	var v, ba, bb, w, x, bc, bd, be, bf, d, bg, bh, y, z, A, bi int64
	var bj, bk, bl int64
	var bm, B, bn, bo, bp, C, D, bq, br, E, bs, bt, F, G, bu, H float64
	var bv float64
	I = m.G0
	b = I - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+672)) < 131073 {
		goto h
	}
	Fn1428(m, b+672)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if L != 7 {
		goto o
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto i
	}
o:
	N = *(*int32)(unsafe.Add(a, _consts[26]))
	p = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l6)))
	e = 0
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	Fn3808(m, b+608, b+480, 87488, 1301192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if ak != 1 {
		goto p
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(bn, float64(5)) != 0 {
		goto k
	}
p:
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	Fn3808(m, b+656, b+464, 87488, 1301264)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if an != 1 {
		goto q
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(bo, float64(27)) != 0 {
		goto k
	}
q:
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	Fn3808(m, b+608, b+448, 87488, 1301336)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aq
	if q != 1 {
		goto c
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_ne(bp, float64(6)) != 0 {
		goto c
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	ar = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	Fn2508(m, b+592, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(r+-1) {
		goto r
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+592))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
d:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af == 0 {
		goto s
	}
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	h = b + 64
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto l
	}
	if i&2147483519 == 67 {
		goto l
	}
	bu = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bu) != 0) != 0 {
		j = h
		goto t
	}
l:
	j = b + 48
t:
	be = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
e:
	m.G0 = b + 2720
	return
a:
	return
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah == 0 {
		goto u
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	k = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto m
	}
	if l&2147483519 == 67 {
		goto m
	}
	bv = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bv) != 0) != 0 {
		n = k
		goto v
	}
m:
	n = b
v:
	bk = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto e
b:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	Fn3808(m, b+608, b+32, 148128, 1301768)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+608))
	y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l5))) = H
	if base.I32_wrap_i64(y) != 7 {
		e = d
		goto j
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		e = d
		goto j
	}
	goto i
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	Fn3808(m, b+608, b+320, 87488, 1301408)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aH
	if s != 1 {
		goto n
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_ne(bq, float64(22)) != 0 {
		goto n
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	Fn3808(m, b+640, b+304, 148144, 1301480)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if V != 7 {
		d = e
		goto b
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(br) != 0 {
		d = e
		goto b
	}
n:
	if 1 < uint64(p+-1) {
		goto w
	}
	E = float64(0)
	if base.F64_gt(B, E)|base.F64_lt(B, E) != 1 {
		goto f
	}
g:
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	Fn3808(m, b+608, b+240, 145080, 1301696)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aV
	if e != 6 {
		aa = 0
		ab = Fn3676(m, aa, 6)
		a = m.M
		ac = *(*int32)(unsafe.Add(a, _consts[1]))
		o = ab + ac
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(o))) = N + 198
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	aY = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	Fn508(m, b+560, b+224, l2, b+208, b+192, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(u+-1) {
		goto x
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+560))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto d
	}
	d = 6
	goto b
r:
	if r == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	S = Fn3682(m, b+336)
	a = m.M
	if S != 0 {
		goto d
	}
	goto c
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	Fn3808(m, b+608, b+272, 87488, 1301552)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	if t != 1 {
		goto y
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(bs, float64(5)) != 0 {
		d = e
		goto b
	}
y:
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	Fn3808(m, b+608, b+256, 87488, 1301624)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if aR != 1 {
		goto g
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(bt, float64(27)) != 0 {
		d = e
		goto b
	}
	goto g
w:
	if p == 0 {
		goto f
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	W = Fn3682(m, b+288)
	a = m.M
	if W != 0 {
		goto g
	}
	goto f
x:
	v = 6
	if u == 0 {
		d = v
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	ae = Fn3682(m, b+80)
	a = m.M
	if ae == 0 {
		d = v
		goto b
	}
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, d, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var e, ao, ap, f, g, h, i, aq, ar, c, as, at, au, av, j, k int64
	var aw, ax, l, n, ay, az, o, p, aA, aB, aC, aD, aE, aF, aG, q int64
	var aH, aI, aJ, r, s, aK, aL, t, u, aM, aN, v, w, aO, aP, x int64
	var y, aQ, aR, z, A, aS, aT, B, C, aU, aV, D, E, aW, aX, F int64
	var G, aY, aZ, H, I, a0, a1, a2, a3, J int64
	var K, a4, a5 float64
	L = m.G0
	b = L - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+848)) < 131073 {
		goto c
	}
	Fn1428(m, b+848)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	Fn3808(m, b+816, b+528, 146928, 1318688)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	K = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = K
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if base.I32_wrap_i64(f) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto e
	}
d:
	if g == 0 {
		goto f
	}
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	Fn1560(m, b+816, b+512, 146928, b+496, 1318760, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	T = Fn3676(m, R, 6)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	d = T + U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 784
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	as = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	Fn581(m, b+736, b+480, l2, b+464, b+448, b+432)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	if g == 0 {
		goto g
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	Fn1560(m, b+736, b+416, 145080, b+400, 1318832, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	Fn1560(m, b+736, b+384, 147904, b+368, 1318904, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	Fn1560(m, b+736, b+352, 148128, b+336, 1318976, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	Fn3808(m, b+736, b+320, 87488, 1319048)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aE != 1 {
		goto b
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_ne(a4, float64(5)) != 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	Fn3808(m, b+800, b+304, 146200, 1319120)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	aH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aH
	if base.I32_wrap_i64(q) != 7 {
		goto h
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto b
	}
h:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	Fn560(m, b+736, l2, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Fn1560(m, b+736, b+272, 146200, b+256, 1319192, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	Fn1560(m, b+736, b+240, 144488, b+224, 1319264, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	Fn1560(m, b+736, b+208, 5712, b+192, 1319336, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	Fn1560(m, b+736, b+176, 158640, b+160, 1319408, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	Fn1560(m, b+736, b+144, 158616, b+128, 1319480, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn1560(m, b+736, b+112, 148144, b+96, 1319552, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn1560(m, b+736, b+80, 149184, b+64, 1319624, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	Fn1560(m, b+736, b+48, 146200, b+32, 1319696, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn1560(m, b+736, b+16, 146216, b, 1319768, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al == 0 {
		goto i
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
j:
	m.G0 = b + 2896
	return
a:
	return
g:
	Fn3696(m, 42, 84208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3696(m, 42, 84208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto j
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, e, H, d, I, J, K, g, L, N, O, h, P int32
	var Q, R, i, S, T, U, j, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var c, k, l, ao, ap, n, o, aq, ar, p, q, as, at, r, s, au int64
	var av, aw, ax, t, u, v, ay, az, aA, aB, w, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, f int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, x int64
	var bb, y, z, A, B, C, D float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+592)) < 131073 {
		goto e
	}
	Fn1428(m, b+592)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
e:
	c = 0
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
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if e|128 != 195 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*float64)(unsafe.Add(a, uint32(l4)))
	d = H + base.I32_trunc_sat_f64_u(bb)
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	switch I + -3 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 5:
		goto l
	}
a:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am == 0 {
		goto m
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
n:
	m.G0 = b + 2640
	return
b:
	return
o:
	Fn3696(m, 42, 84208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	Fn3808(m, b+560, b+272, 120872, 1305152)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	if 1 < uint64(f+-1) {
		goto p
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+560))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto f
	}
	goto a
g:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	Fn3808(m, b+544, b+320, 120832, 1305008)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ae == 0 {
		goto q
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	Fn1560(m, b+528, b+304, 120832, b+288, 1305080, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
r:
	if t == 0 {
		goto d
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	ac = Fn3682(m, b+336)
	a = m.M
	if ac == 0 {
		goto d
	}
	goto g
c:
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn3808(m, b+576, b+64, 119328, 1304792)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(w+-1) {
		goto s
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+576))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto h
	}
	goto a
t:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	v = 4681655090128355328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	X = Fn3789(m, b+96, b+80)
	a = m.M
	if X == 0 {
		goto a
	}
	goto c
i:
	if e != 195 {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = T
v:
	if j != 105 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	s = 4684958297936101376
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	V = Fn3789(m, b+384, b+368)
	a = m.M
	if V == 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	Fn3808(m, b+576, b+352, 120832, 1304936)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(t+-1) {
		goto r
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+576))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto g
	}
	goto d
l:
	if e != 195 {
		goto w
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	i = Q
x:
	if i != 116 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	q = 4684386826767564800
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	S = Fn3789(m, b+192, b+176)
	a = m.M
	if S != 0 {
		goto c
	}
	goto a
j:
	if e != 195 {
		goto y
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h = N
z:
	if h != 105 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	o = 4676659459047555072
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	P = Fn3789(m, b+160, b+144)
	a = m.M
	if P != 0 {
		goto c
	}
	goto a
k:
	if e != 195 {
		goto A
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	g = J
B:
	switch g&65535 + -98 {
	case 0:
		goto t
	default:
		goto a
	case 17:
		goto C
	}
A:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = K
	goto B
C:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	l = 4684358789221056512
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	L = Fn3789(m, b+128, b+112)
	a = m.M
	if L != 0 {
		goto c
	}
	goto a
y:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	h = O
	goto z
w:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = R
	goto x
u:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = U
	goto v
h:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	Fn3808(m, b+560, b+32, 153656, 1304864)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn2476(m, b+400, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
s:
	if w == 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	Z = Fn3682(m, b+48)
	a = m.M
	if Z == 0 {
		goto a
	}
	goto h
q:
	Fn3696(m, 42, 84208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	Fn3808(m, b+512, b+240, 120872, 1305224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ak == 0 {
		goto o
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	Fn1560(m, b+496, b+224, 124912, b+208, 1305296, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a8
	goto a
p:
	if f == 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	ai = Fn3682(m, b+256)
	a = m.M
	if ai == 0 {
		goto a
	}
	goto f
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var H, b, I, J, K, e, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, g, h, i, ah int32
	var c, k, ai, aj, ak, al, am, an, l, ao, ap, aq, ar, n, o, p int64
	var as, q, r, s, t, u, at, d, v, w, x, y, z, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, A, aS, aT, aU, aV, aW, aX, B, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var j, ba, C, D, E, F, G, bb, bc, bd, be float64
	H = m.G0
	b = H - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+784)) < 131073 {
		goto b
	}
	Fn1428(m, b+784)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = j
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	e = K + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	ba = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	Fn3808(m, b+736, b+432, 87088, 1465784)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if N != 1 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
e:
	an = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	l = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	C = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(C, float64(1))
	if base.I32_wrap_i64(l) == 0 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	Fn1560(m, b+688, b+400, 87088, b+384, 1465856, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_lt(C, float64(10000)) == 0 {
		goto g
	}
	D = float64(73720)
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	if Q != 0 {
		E = D
		goto h
	}
	R = Fn1811(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = base.F64_convert_i32_u(R)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = E
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	o = 4681095438709817344
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	as = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	Fn1778(m, b+672, b+368, b+352, -1177073701)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	if U != 0 {
		F = D
		goto i
	}
	V = Fn1811(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	F = base.F64_convert_i32_u(V)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = F
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	r = 4681095438709817344
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	t = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	at = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	Fn1781(m, b+608, b+336, b+320, b+304, -1177073701)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	v = 4680735348651720704
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	Fn1510(m, b+656, b+288, b+272, b+256, b+240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	if Z != 0 {
		G = float64(73720)
		goto j
	}
	aa = Fn1811(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	G = base.F64_convert_i32_u(aa)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = G
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	y = 4681095438709817344
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	Fn1781(m, b+608, b+224, b+208, b+192, -1177073701)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = j
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	bb = *(*float64)(unsafe.Add(a, uint32(e)+392))
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bb
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn715(m, b+624, l1, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn2465(m, b+704, b+160, b+144, b+128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
k:
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn723(m, b+688, l1, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto l
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto c
	}
	if h&2147483519 == 67 {
		goto c
	}
	be = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(be) != 0) != 0 {
		i = g
		goto m
	}
c:
	i = b
m:
	a6 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
n:
	m.G0 = b + 2832
	return
a:
	return
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	Fn1515(m, b+608, b+416)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
f:
	Fn3696(m, 42, 84208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	bc = *(*float64)(unsafe.Add(a, uint32(e)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bc
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aQ
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+416)))
	bd = *(*float64)(unsafe.Add(a, uint32(e)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aR
	goto k
l:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto n
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var H, b, I, J, K, e, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, g, h, i, ah int32
	var c, k, ai, aj, ak, al, am, an, l, ao, ap, aq, ar, n, o, p int64
	var as, q, r, s, t, u, at, d, v, w, x, y, z, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, A, aS, aT, aU, aV, aW, aX, B, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var j, ba, C, D, E, F, G, bb, bc, bd, be float64
	H = m.G0
	b = H - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+784)) < 131073 {
		goto b
	}
	Fn1428(m, b+784)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = j
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	e = K + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	ba = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	Fn3808(m, b+736, b+432, 87088, 1469528)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if N != 1 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
e:
	an = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	l = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	C = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(C, float64(1))
	if base.I32_wrap_i64(l) == 0 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	Fn1560(m, b+688, b+400, 87088, b+384, 1469600, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.F64_lt(C, float64(10000)) == 0 {
		goto g
	}
	D = float64(73720)
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	if Q != 0 {
		E = D
		goto h
	}
	R = Fn1811(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = base.F64_convert_i32_u(R)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = E
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	o = 4681095438709817344
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	as = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	Fn1778(m, b+672, b+368, b+352, -1177073701)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	if U != 0 {
		F = D
		goto i
	}
	V = Fn1811(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	F = base.F64_convert_i32_u(V)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = F
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	r = 4681095438709817344
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	t = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	at = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	Fn1781(m, b+608, b+336, b+320, b+304, -1177073701)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	v = 4680735348651720704
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	Fn1510(m, b+656, b+288, b+272, b+256, b+240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	if Z != 0 {
		G = float64(73720)
		goto j
	}
	aa = Fn1811(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	G = base.F64_convert_i32_u(aa)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = G
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	y = 4681095438709817344
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	au = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	Fn1781(m, b+608, b+224, b+208, b+192, -1177073701)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = j
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	bb = *(*float64)(unsafe.Add(a, uint32(e)+392))
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bb
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn715(m, b+624, l1, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	Fn2465(m, b+704, b+160, b+144, b+128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
k:
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	aS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn723(m, b+688, l1, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto l
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto c
	}
	if h&2147483519 == 67 {
		goto c
	}
	be = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(be) != 0) != 0 {
		i = g
		goto m
	}
c:
	i = b
m:
	a6 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
n:
	m.G0 = b + 2832
	return
a:
	return
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	Fn1515(m, b+608, b+416)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
f:
	Fn3696(m, 42, 84208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	bc = *(*float64)(unsafe.Add(a, uint32(e)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bc
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aQ
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+416)))
	bd = *(*float64)(unsafe.Add(a, uint32(e)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aR
	goto k
l:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto n
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, S, T, U, x, V, W, X, Y, Z, aa, p, q int32
	var r, ab, ac, ad, ae, y, z, A, s, i, af, ag, ah, d, j, B int32
	var ai, aj, ak, al, am, an, C, ao, ap, aq, k, ar, t, u, v int32
	var c, as, at, D, au, av, aw, ax, ay, az, aA, aB, aC, e, aD, aE int64
	var aF, aG, aH, l, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, E int64
	var F, aT, aU, G, aV, aW, aX, H, aY, aZ, a0, a1, a2, a3, a4, I int64
	var J, a5, a6, a7, a8, a9, ba, bb, f, bc, bd, n, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn int64
	var K, L, bo, g, N, bp, w, bq, br, bs, h, O, o, bt float64
	P = m.G0
	b = P - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+528)) < 131073 {
		goto f
	}
	Fn1428(m, b+528)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	c = 0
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
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	Fn3808(m, b+512, b+384, 88760, 1139264)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(D+-1) {
		goto o
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+512))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
b:
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	Fn3808(m, b+2576, b+224, 87728, 1139480)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	ac = Fn3788(m, b+208, 136896, 8)
	a = m.M
	if ac == 0 {
		goto p
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	Fn739(m, b+2576, b+192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = G
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aV
	if G != 1 {
		goto h
	}
	br = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(br, float64(13)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4683912387500179456
	k = b + 464
i:
	be = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto q
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	t = b + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto j
	}
	if u&2147483519 == 67 {
		goto j
	}
	bt = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bt) != 0) != 0 {
		v = t
		goto r
	}
j:
	v = b
r:
	bk = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
c:
	m.G0 = b + 2592
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	x = U + l1
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[28]))))
	bo = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	Fn3808(m, b+448, b+352, 88760, 1139336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	Fn2472(m, b+2576, b+336, b+320)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = g
	if 1 < uint64(e+-1) {
		goto s
	}
	N = float64(0)
	if base.F64_gt(g, N)|base.F64_lt(g, N) != 1 {
		goto d
	}
	l = e
	w = g
k:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	Z = Fn3788(m, b+272, 135680, 12)
	a = m.M
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto t
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	p = b + 256
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto l
	}
	if q&2147483519 == 67 {
		goto l
	}
	bq = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bq) != 0) != 0 {
		r = p
		goto u
	}
l:
	r = b + 240
u:
	aN = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto c
o:
	if D == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	T = Fn3682(m, b+368)
	a = m.M
	if T == 0 {
		goto b
	}
	goto g
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	Fn3808(m, b+432, b+288, 88760, 1139408)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	bp = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = aH
	w = bp
	goto k
s:
	if e == 0 {
		goto d
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	X = Fn3682(m, b+304)
	a = m.M
	if X != 0 {
		l = e
		w = g
		goto k
	}
	goto d
t:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto c
p:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	Fn3808(m, b+464, b+144, 87728, 1139696)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	ak = Fn3788(m, b+128, 136944, 7)
	a = m.M
	if ak != 0 {
		goto m
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn3808(m, b+2576, b+112, 87728, 1139768)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	am = Fn3788(m, b+96, 136960, 5)
	a = m.M
	if am != 0 {
		goto m
	}
	n = 195
	o = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = o
	k = b + 448
	goto i
h:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	z = 72
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	s = y * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	af = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(af) <= uint32(i) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = i + A
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(i)>>4)))) = uint8(z)
	d = i
w:
	j = ae + d
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn3770(m, d, B, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(d)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn2215(m, b+464, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = b + 464
	goto i
v:
	ah = Fn3698(m, A, z)
	a = m.M
	d = ah
	goto w
m:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	C = an + l1
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	bs = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bs
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn3808(m, b+416, b+80, 136912, 1139840)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	Fn2472(m, b+2576, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = h
	if 1 < uint64(f+-1) {
		goto x
	}
	O = float64(0)
	if base.F64_gt(h, O)|base.F64_lt(h, O) == 1 {
		n = f
		o = h
		goto e
	}
n:
	n = 195
	o = float64(135680)
	goto e
x:
	if f == 0 {
		goto n
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	aq = Fn3682(m, b+32)
	a = m.M
	if aq != 0 {
		n = f
		o = h
		goto e
	}
	goto n
q:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto c
}
func Fn773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, g, am, an, ao, h, ap, aq int32
	var c, i, j, k, ar, l, n, o, d, as, at, au, av, aw, p, q int64
	var r, ax, ay, az, s, t, aA, aB, e, aC, aD, aE, u, v, aF, aG int64
	var aH, aI, w, x, aJ, aK, aL, f, y, aM, aN, z, aO, aP, aQ, aR int64
	var aS, aT, A, B, aU, aV, aW, C, D, E, aX, aY, aZ, a0, F, a1 int64
	var G, H, a2, a3, a4, a5, I, a6, a7 int64
	var J, K, L, N, O, P, Q, a8, a9 float64
	R = m.G0
	b = R - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+688)) < 131073 {
		goto c
	}
	Fn1428(m, b+688)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	J = float64(73720)
	U = *(*int32)(unsafe.Add(a, _consts[27]))
	if U != 0 {
		K = J
		goto f
	}
	V = Fn1811(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	K = base.F64_convert_i32_u(V)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = K
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	j = 4684205132471074816
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	Fn1778(m, b+672, b+432, b+416, 597382131)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[27]))
	if Y != 0 {
		L = J
		goto g
	}
	Z = Fn1811(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = base.F64_convert_i32_u(Z)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = L
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	n = 4684205132471074816
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	as = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	Fn1781(m, b+576, b+400, b+384, b+368, 597382131)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	Fn3808(m, b+656, b+352, 144384, 1152944)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aw
	ad = *(*int32)(unsafe.Add(a, _consts[27]))
	if ad != 0 {
		N = float64(73720)
		goto h
	}
	ae = Fn1811(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	N = base.F64_convert_i32_u(ae)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = N
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	q = 4684205132471074816
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	Fn1781(m, b+576, b+336, b+320, b+304, 597382131)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = 4684205957104795648
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	Fn2483(m, b+576, b+288, b+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aC
	if 1 < uint64(e+-1) {
		goto i
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+656))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto d
	}
b:
	w = 4684204307837353984
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	Fn2473(m, b+576, b+208, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	f = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	al = base.B2i32(f != 1)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+672))
	g = al | base.F64_ne(Q, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(g)
	if g != 1 {
		goto j
	}
	if f != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_add(Q, float64(1))
l:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	Fn2471(m, b+576, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aT
j:
	A = 4680730950605209600
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	Fn2473(m, b+576, b+112, b+96)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aW
	C = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	h = base.B2i32(C != 1) | base.F64_ne(a8, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(h)
	if h != 1 {
		goto e
	}
	D = 4684204307837353984
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn2496(m, b+576, b+80, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a1
	if F != 1 {
		goto m
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_eq(a9, float64(-1)) != 0 {
		goto e
	}
m:
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	Fn2468(m, b+576, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = I
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
n:
	m.G0 = b + 2736
	return
a:
	return
d:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	v = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	Fn2471(m, b+576, b+240, b+224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aI
	goto b
i:
	if e == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	ai = Fn3682(m, b+256)
	a = m.M
	if ai == 0 {
		goto b
	}
	goto d
k:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	aM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	Fn1975(m, b+640, b+176, b+160)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto l
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto n
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, l, c, S, T, U, V, W, t, u, n, X, Y int32
	var h, v, Z, w, i, aa, ab, ac, ad, ae, af, x, e, ag, ah, ai int32
	var y, aj, ak, al, am, an int32
	var g, z, ao, ap, aq, ar, A, B, as, at, au, av, C, D, E, aw int64
	var ax, o, ay, az, F, G, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, f, aQ, p, H, aR, aS, q, aT, aU, aV int64
	var aW, j, aX, aY, aZ, a0, I int64
	var a1, a2, J, k, K, a3, r, L, d, N, a4, O, a5, s float64
	P = m.G0
	b = P - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+368)) < 131073 {
		goto e
	}
	Fn1428(m, b+368)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = a1
	if z != 1 {
		goto l
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ap
m:
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = uint8(T)
	J = base.F64_add(a2, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = J
	if base.F64_ne(J, float64(0)) != 0 {
		goto b
	}
	k = base.F64_convert_i32_u(l1)
	K = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = K
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = B
	if A != B {
		goto n
	}
	if base.F64_gt(K, float64(-1)) == 0 {
		goto f
	}
g:
	t = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = 0
	Fn3725(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = k
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	if u != t {
		goto o
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto b
	}
o:
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	C = base.I64_extend_i32_u(n)
	if n != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(r) == 0 {
		h = u
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = r
r:
	D = 4680902474419142656
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn1560(m, b+2432, b+208, 89712, b+192, 1144592, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	h = Y
q:
	v = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(v)
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(h) & 255
	Fn3725(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = o
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = o
	Fn3725(m, l1)
	a = m.M
	w = base.I32_trunc_sat_f64_u(L)
	i = l + w
	d = float64(0)
s:
	if h&255 == 72 {
		goto t
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	Fn2466(m, b+2432, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	F = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = N
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = G
	if F != G {
		goto u
	}
	if base.F64_lt(d, N) != 0 {
		goto h
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto v
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
w:
	m.G0 = b + 2448
	return
a:
	return
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn1515(m, b+2416, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
f:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = k
	goto g
n:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	U = Fn3802(m, b+240, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto g
	}
	goto f
x:
	Fn3696(m, 42, 84208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = r
	if n == 0 {
		goto x
	}
	goto r
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn2476(m, b+2432, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(d, base.F64_convert_i32_u(af)) == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	e = base.I32_trunc_sat_f64_u(d)
y:
	if 2147483646 < uint32(e) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ag) <= uint32(e) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ah) <= uint32(e) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+ai+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto z
	}
	q = 1
	s = base.F64_reinterpret_i64(f)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = s
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = d
	if h&127 != 67 {
		goto A
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn1680(m, b+2432, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	goto c
u:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	ab = Fn3802(m, b+160, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto b
	}
	goto h
A:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Fn2472(m, b+2432, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	goto c
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto B
	}
	x = 0
C:
	e = x
	goto y
B:
	x = -1
	goto C
j:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn2472(m, b+336, b+64, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(w)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	Fn2158(m, b+2432, b+32, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	q = aS
	s = a5
	goto k
z:
	if f&4398046511104 == 0 {
		goto D
	}
	y = b + 2432
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	p = aQ
	O = a4
E:
	if base.I32_wrap_i64(p) != 0 {
		q = p
		s = O
		goto k
	}
	goto d
D:
	p = int64(uint64(f)>>43) & 255
	O = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto E
v:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto w
}
func Fn815(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var R, a, S, T, U, n, z, d, o, V, W, X, q, i, Y, Z int32
	var A, e, aa, ab, ac, B, ad, ae, af, ag, ah, C, f, ai, aj, ak int32
	var D, al, am, an, ao, ap int32
	var j, r, aq, ar, as, at, au, g, av, s, E, aw, ax, t, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var F, h, aQ, u, G, aR, aS, v, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, p, k int64
	var H, I, J, bb, K, L, c, bc, N, bd, w, be, bf, O, bg, x float64
	var y, P, Q, l float64
	_, _ = Y, Z
	R = m.G0
	a = R - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto h
	}
	S = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(S-(a+416)) < 131073 {
		goto h
	}
	Fn1428(m, a+416)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 37
	U = 0
	n = *(*int32)(unsafe.Add(b, _consts[1]))
	z = n + l1
	H = *(*float64)(unsafe.Add(b, uint32(z)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = H
	d = int32(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = base.I64_extend_i32_u(d)
	r = 7
	I = float64(0)
	if d == U {
		k = r
		l = I
		goto b
	}
	o = base.I32_trunc_sat_f64_u(H)
	if d != 7 {
		goto p
	}
	if o == 0 {
		k = r
		l = I
		goto b
	}
p:
	if d != 72 {
		goto q
	}
	V = *(*int32)(unsafe.Add(b, uint32(n+o)))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(V)
	q = a + 384
i:
	J = float64(0)
	bb = *(*float64)(unsafe.Add(b, uint32(q)))
	K = base.F64_add(bb, float64(-1))
	if base.F64_ge(K, J) == 0 {
		k = r
		l = J
		goto b
	}
	i = n + o
	L = base.F64_convert_i32_u(o)
	Y = base.B2i32(d != 72)
	Z = base.B2i32(d&127 != 67)
	c = K
r:
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = c
	if d != 72 {
		goto s
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_u(c)
t:
	if 2147483646 < uint32(e) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(aa) <= uint32(e) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(ab) <= uint32(e) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(b, uint32(i)+4))
	g = *(*int64)(unsafe.Add(b, uint32(n+ac+e<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	t = 1
	w = base.F64_reinterpret_i64(g)
l:
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = w
e:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aP
	Fn3808(m, a+320, a+128, 368, 1378016)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if F == 0 {
		goto f
	}
	if F != 7 {
		goto v
	}
	be = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto f
	}
v:
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = c
	if d != 72 {
		goto w
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(c)
x:
	if 2147483646 < uint32(f) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(ai) <= uint32(f) {
		goto d
	}
	aj = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(aj) <= uint32(f) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(b, uint32(i)+4))
	h = *(*int64)(unsafe.Add(b, uint32(n+ak+f<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	v = 1
	x = base.F64_reinterpret_i64(h)
o:
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = x
g:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a))) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ba
	Fn3808(m, a+320, a, 93840, 1378088)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if p == 0 {
		goto f
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if p != 7 {
		k = p
		l = y
		goto b
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		k = p
		l = y
		goto b
	}
f:
	P = float64(0)
	Q = base.F64_add(c, float64(-1))
	if base.F64_ge(Q, P) != 0 {
		c = Q
		goto r
	}
	k = 7
	l = P
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(b, uint32(l0))) = l
	m.G0 = a + 2464
	return
a:
	return
q:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ar
	Fn2466(m, a+384, a+272)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if as == 1 {
		q = a + 384
		goto i
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = au
	Fn1524(m, a+320, a+256)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = a + 320
	goto i
s:
	if d&127 != 67 {
		goto z
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aF
	Fn1680(m, a+320, a+208, a+192)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aH
	goto e
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto A
	}
	A = 0
B:
	e = A
	goto t
A:
	A = -1
	goto B
k:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aB
	Fn2472(m, a+368, a+176, a+160)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = L
	E = 72
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = E
	aw = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aw
	Fn2158(m, a+320, a+144, e)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+328))
	bd = *(*float64)(unsafe.Add(b, uint32(a)+320))
	t = ax
	w = bd
	goto l
u:
	if g&4398046511104 == 0 {
		goto C
	}
	B = a + 320
	*(*int64)(unsafe.Add(b, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	av = *(*int64)(unsafe.Add(b, uint32(a)+328))
	bc = *(*float64)(unsafe.Add(b, uint32(a)+320))
	s = av
	N = bc
D:
	if base.I32_wrap_i64(s) != 0 {
		t = s
		w = N
		goto l
	}
	goto c
C:
	s = int64(uint64(g)>>43) & 255
	N = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto D
z:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aL
	Fn2472(m, a+320, a+240, a+224)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aN
	goto e
w:
	if d&127 != 67 {
		goto E
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a0
	Fn1680(m, a+320, a+80, a+64)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a2
	goto g
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto F
	}
	C = 0
G:
	f = C
	goto x
F:
	C = -1
	goto G
n:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aW
	Fn2472(m, a+336, a+48, a+32)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
d:
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = L
	G = 72
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = G
	aR = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aR
	Fn2158(m, a+320, a+16, f)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+328))
	bg = *(*float64)(unsafe.Add(b, uint32(a)+320))
	v = aS
	x = bg
	goto o
y:
	if h&4398046511104 == 0 {
		goto H
	}
	D = a + 320
	*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+328))
	bf = *(*float64)(unsafe.Add(b, uint32(a)+320))
	u = aQ
	O = bf
I:
	if base.I32_wrap_i64(u) != 0 {
		v = u
		x = O
		goto o
	}
	goto d
H:
	u = int64(uint64(h)>>43) & 255
	O = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto I
E:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a6
	Fn2472(m, a+320, a+112, a+96)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a8
	goto g
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, q, c, f, V, g, l, W, r, s, t, X int32
	var Y, u, h, Z, i, n, aa, v, w, x, ab, ac, ad, ae, af, ag int32
	var ah, ai, y, aj, ak, z, A, o, B, e, al, j, p, am, C, D int32
	var E, F, an, ao, ap int32
	var d, aq, ar, as, at, au, av, aw, ax, ay, k, az, aA, aB, aC, aD int64
	var G, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, H int64
	var I, aS, aT, J, aU, aV, aW, aX, aY, aZ, a0, K int64
	var a1, a2, a3, L, N, O, P, Q, a4 float64
	R = m.G0
	b = R - 2416
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+336)) < 131073 {
		goto f
	}
	Fn1428(m, b+336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4607182418800017408
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 7 {
		goto n
	}
	f = q
o:
	if f == 0 {
		g = q
		goto p
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = V
p:
	if g == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[48])))
	if int32(uint32(l)>>16) != g {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + W
	s = l & 65535
	t = s << 3
	*(*int64)(unsafe.Add(a, uint32(r+t+l&65528)+8)) = 4607182418800017408
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))) = uint8(X)
q:
	u = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if av == 7 {
		goto r
	}
	h = u
s:
	if h == 0 {
		i = u
		goto t
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = Z
t:
	if i == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[49])))
	if int32(uint32(n)>>16) != i {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	v = c + aa
	w = n & 65535
	x = w << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aw
	a3 = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = a3
u:
	k = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	az = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	if 1 < uint64(k+-1) {
		goto v
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+320))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto i
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto w
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
x:
	m.G0 = b + 2416
	return
a:
	return
y:
	Fn3696(m, 42, 84208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 37
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(l1)
	z = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(z)
	A = c + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2288)))
	Q = *(*float64)(unsafe.Add(a, uint32(A)+2280))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(o) & 255
	B = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aU == 7 {
		goto z
	}
	e = B
A:
	if e == 0 {
		j = B
		goto B
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	j = al
B:
	if j == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[50])))
	if int32(uint32(p)>>16) != j {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	C = c + am
	D = p & 65535
	E = 3
	F = D << (uint(E) % 32)
	*(*float64)(unsafe.Add(a, uint32(C+F+p&65528)+8)) = Q
	*(*uint8)(unsafe.Add(a, uint32(C+D+F&524224))) = uint8(o)
	if uint32(o&255) < uint32(E) {
		goto c
	}
	Fn3725(m, e)
	a = m.M
	goto c
e:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	Fn3808(m, b+288, b+96, 134584, 1137320)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+296))
	switch y {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 33:
		goto I
	case 67:
		goto k
	default:
	}
	if y == 195 {
		goto k
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4673071752606121984
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aj = Fn3788(m, b+64, 134648, 7)
	a = m.M
	if aj != 0 {
		goto d
	}
	if base.I32_wrap_i64(k) == 0 {
		goto y
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn1560(m, b+2400, b+48, 134584, b+32, 1137392, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
m:
	Fn3696(m, 42, 84208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f = base.I32_trunc_sat_f64_u(a1)
	goto o
g:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn1560(m, b+2400, b+240, 134384, b+224, 1137032, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	h = base.I32_trunc_sat_f64_u(a2)
	goto s
h:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	Fn1555(m, b+2400, b+208, 134520, 1137104)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto u
i:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	Fn3808(m, b+304, b+176, 134624, 1137176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(G+-1) {
		goto J
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto l
	}
	goto e
v:
	if k == 0 {
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	ac = Fn3682(m, b+192)
	a = m.M
	if ac == 0 {
		goto c
	}
	goto i
l:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	Fn3808(m, b+288, b+144, 134624, 1137248)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn2476(m, b+2400, b+128, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
J:
	if G == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	ae = Fn3682(m, b+160)
	a = m.M
	if ae == 0 {
		goto e
	}
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4658498825491578880
	goto b
I:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	Fn1897(m, b+272, b+80)
	a = m.M
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4680518744861048832
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4673067354559610880
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4647925921678884864
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4680517645349421056
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4641803840935428096
	goto b
z:
	e = base.I32_trunc_sat_f64_u(a4)
	goto A
j:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn1560(m, b+2400, b+16, 134560, b, 1137464, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
w:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto x
}
func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var w, a, x, y, z, A, B, c, C, D, d, E, F, G, H, I int32
	var J, K, L, N, O, P, Q int32
	var e, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, f, g, ad int64
	var ae, af, ag, ah, ai, h, i, aj, ak, al, am, j, k, an, ao, ap int64
	var aq, ar, as, l, n, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, o, p, aH, aI, aJ, aK, aL, aM, q, r, aN, aO, aP int64
	var aQ, s, t, aR, aS, aT, aU, aV, aW, u, v, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg float64
	w = m.G0
	a = w - 2800
	m.G0 = a
	if 33030144 <= uint32(a+752) {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(x-(a+752)) < 131073 {
		goto f
	}
	Fn1428(m, a+752)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = e
	Fn1512(m, a+736, 2)
	b = m.M
	R = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(l0))) = S
	T = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = U
	Fn2481(m, a+720, a+512)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = W
	Fn2481(m, a+704, a+496)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ac
	Fn1765(m, a+688, a+480, a+464, a+448)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c < 6 {
		goto b
	}
	bd = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bd) == 0) != 0 {
		goto b
	}
	if c|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = g
	ad = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ad
	Fn1766(m, a+656, a+432, a+416)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ag
h:
	h = 4683992376971100160
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = i
	aj = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ak
	Fn1711(m, a+656, a+400, a+384)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = am
	d = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d < 6 {
		goto c
	}
	be = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(be) == 0) != 0 {
		goto c
	}
	if d|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = j
	k = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = k
	an = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = an
	Fn1766(m, a+656, a+368, a+352)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aq
i:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = l
	n = 4683992926726914048
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	at = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = au
	Fn1711(m, a+672, a+336, a+320)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(a)+712))
	if G != 1 {
		goto j
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aA
	Fn1765(m, a+656, a+256, a+240, a+224)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
k:
	if c < 6 {
		goto d
	}
	bf = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bf) == 0) != 0 {
		goto d
	}
	if c|128 == 195 {
		goto d
	}
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = o
	p = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = p
	aH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	aI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aH
	Fn1766(m, a+656, a+208, a+192)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aK
l:
	q = 4683993476482727936
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = r
	aN = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aO
	Fn1711(m, a+656, a+176, a+160)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aQ
	if d < 6 {
		goto e
	}
	bg = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bg) == 0) != 0 {
		goto e
	}
	if d|128 == 195 {
		goto e
	}
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s
	t = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = t
	aR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aR
	Fn1766(m, a+656, a+144, a+128)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aU
m:
	u = 4683993751360634880
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = v
	aX = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aY
	Fn1711(m, a+656, a+112, a+96)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a0
	O = *(*int32)(unsafe.Add(b, uint32(a)+712))
	if O != 1 {
		goto n
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a))) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a6
	Fn1765(m, a+656, a+32, a+16, a)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	m.G0 = a + 2800
	return
a:
	return
b:
	ah = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ai
	goto h
c:
	ar = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = as
	goto i
j:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aG
	Fn1765(m, a+656, a+304, a+288, a+272)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto k
d:
	aL = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aM
	goto l
e:
	aV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aW
	goto m
n:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bc
	Fn1765(m, a+656, a+80, a+64, a+48)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, e, c, i, j, d, G, H, I, k, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, f int32
	var g, h int32
	var l, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq float64
	var ar float64
	var n, o, as, at, au, p, av, aw, ax, q, ay, az, aA, r, aB, aC int64
	var aD, s, aE, aF, aG, t, aH, aI, aJ, u, aK, aL, aM, v, aN, aO int64
	var aP, w, aQ, aR, aS, x, aT, aU, aV, y, aW, aX, aY, z, aZ, a0 int64
	var a1, A, a2, a3, a4, B, a5, a6, a7, C, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk int64
	D = m.G0
	b = D - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+608)) < 131073 {
		goto b
	}
	Fn1428(m, b+608)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_extend_i32_u(i) & 255
	j = 5
	Fn1512(m, b+560, j)
	a = m.M
	ac = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = e + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(i)
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(G)
	H = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(H)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(I)
	n = 4681271910326075392
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4686138898546425856
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = n
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if k != 0 {
		goto d
	}
	J = Fn3776(m, 200888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(J)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	as = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	Fn2021(m, b+528, b+512, 1076912, b+496)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ad
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	Fn1560(m, b+528, b+480, 200944, b+464, 1076984, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ae
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	Fn1560(m, b+528, b+448, 200968, b+432, 1077056, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = af
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	Fn1560(m, b+528, b+416, 201000, b+400, 1077128, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ag
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	Fn1560(m, b+528, b+384, 201032, b+368, 1077200, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ah
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	Fn1560(m, b+528, b+352, 201056, b+336, 1077272, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ai
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	aM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	Fn1560(m, b+528, b+320, 201088, b+304, 1077344, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aj
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	Fn1560(m, b+528, b+288, 201120, b+272, 1077416, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ak
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn1560(m, b+528, b+256, 201144, b+240, 1077488, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = al
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	Fn1560(m, b+528, b+224, 201168, b+208, 1077560, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = am
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn1560(m, b+528, b+192, 201192, b+176, 1077632, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = an
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	Fn1560(m, b+528, b+160, 201216, b+144, 1077704, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ao
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	Fn1560(m, b+528, b+128, 201344, b+112, 1077776, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ap
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	Fn1560(m, b+528, b+96, 201360, b+80, 1077848, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aq
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	Fn1560(m, b+528, b+64, 201384, b+48, 1077920, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn967(m, b+592, l1, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto c
	}
	if g&2147483519 == 67 {
		goto c
	}
	ar = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ar) != 0) != 0 {
		h = f
		goto g
	}
c:
	h = b
g:
	bh = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
h:
	m.G0 = b + 2656
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto e
f:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto h
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, T, U, V, p, e, d, W, f, i, X, q, r, s int32
	var t, Y, j, Z, aa, k, ab, ac, ad, l, ae, af, ag, ah, g, n int32
	var ai, u, v, w, x, aj, ak int32
	var c, h, y, z, al, am, A, an, ao, ap, aq, ar, as, B, C, at int64
	var au, av, aw, ax, ay, D, E, az, aA, F, aB, G, aC, aD, H, aE int64
	var aF, I, aG, aH, J, aI, aJ, aK, aL, aM, aN, K, aO, aP, L, aQ int64
	var aR, N, aS, aT, O, P, aU, aV, aW, aX, aY, aZ, Q int64
	var o, a0, a1, a2, a3, a4, a5, a6 float64
	R = m.G0
	b = R - 2624
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+544)) < 131073 {
		goto e
	}
	Fn1428(m, b+544)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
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
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = 4683852464116465664
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	Fn1979(m, b+528, b+304, -1925467671)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	Fn3808(m, b+512, b+288, 161056, 1300184)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = o
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == 7 {
		goto l
	}
	d = p
m:
	if d == 0 {
		f = p
		goto n
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	f = W
n:
	if f == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+f<<2&28)+uint32(_consts[80])))
	if int32(uint32(i)>>16) != f {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	X = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	q = e + X
	r = i & 65535
	s = 3
	t = r << (uint(s) % 32)
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(q+t+i&65528)+8)) = a0
	*(*uint8)(unsafe.Add(a, uint32(q+r+t&524224))) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < uint32(s) {
		goto g
	}
	Fn3725(m, d)
	a = m.M
g:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = as
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a1) == 0) != 0 {
		goto b
	}
	if j|128 == 195 {
		goto b
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	C = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	Fn1766(m, b+2608, b+240, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aw
o:
	D = 4685202664395374592
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	Fn1711(m, b+2608, b+208, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aB
	k = base.I32_wrap_i64(F)
	if k < 6 {
		goto c
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a2) == 0) != 0 {
		goto c
	}
	if k|128 == 195 {
		goto c
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	H = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn1766(m, b+496, b+176, b+160)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
p:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	J = 4684782101197750272
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn1711(m, b+480, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aI != 1 {
		goto h
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aJ != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(a3, a4)
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
q:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	O = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn1711(m, b+432, b+48, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = o
	if d != 0 {
		goto r
	}
	g = 0
s:
	if g == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[81])))
	if int32(uint32(n)>>16) != g {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	ai = *(*int32)(unsafe.Add(a, uint32(e+d)+12))
	u = e + ai
	v = n & 65535
	w = 3
	x = v << (uint(w) % 32)
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(u+x+n&65528)+8)) = a6
	*(*uint8)(unsafe.Add(a, uint32(u+v+x&524224))) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < uint32(w) {
		goto j
	}
	Fn3725(m, d)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak == 0 {
		goto t
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
u:
	m.G0 = b + 2624
	return
a:
	return
k:
	Fn3696(m, 42, 84208)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d = base.I32_trunc_sat_f64_u(o)
	goto m
f:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn1560(m, b+2608, b+272, 173504, b+256, 1300256, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
b:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	goto o
c:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	goto p
h:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn1975(m, b+464, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if l < 6 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a5) == 0) != 0 {
		goto d
	}
	if l|128 == 195 {
		goto d
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	L = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	Fn1766(m, b+448, b+80, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto q
r:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(e+d)+6)))
	g = ah
	goto s
i:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	Fn1560(m, b+2608, b+16, 173520, b, 1300328, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto j
t:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto u
}
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, f, d, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al int32
	var c, am, an, ao, ap, aq, ar, as, at, au, av, g, aw, ax, ay, az int64
	var aA, aB, aC, h, i, aD, aE, aF, aG, j, k, aH, aI, aJ, aK, l int64
	var aL, n, o, aM, aN, p, q, aO, aP, aQ, aR, r, aS, aT, aU, aV int64
	var aW, aX, aY, s, t, u, aZ, a0, v, w, a1, a2, x int64
	var e, y, z, a3, a4, a5, A, B, a6, C, a7, a8, a9 float64
	D = m.G0
	b = D - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+512)) < 131073 {
		goto g
	}
	Fn1428(m, b+512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	f = G + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3600)))
	e = *(*float64)(unsafe.Add(a, uint32(f)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto j
	}
	y = float64(0)
	if base.F64_gt(e, y)|base.F64_lt(e, y) != 1 {
		goto c
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2576
	return
a:
	return
k:
	Fn3696(m, 42, 84208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3696(m, 42, 84208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3696(m, 42, 84208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	Fn3808(m, b+496, b+336, 216104, 1561256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	J = Fn3788(m, b+320, 206536, 7)
	a = m.M
	if J != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	K = Fn3788(m, b+304, 216120, 9)
	a = m.M
	if K == 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn3808(m, b+448, b+288, 211768, 1561328)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	g = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = z
	if base.I32_wrap_i64(g) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto o
	}
d:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	Fn3808(m, b+448, b+272, 146928, 1561400)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if O != 7 {
		goto p
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto q
	}
p:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = az
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	Fn3808(m, b+464, b+256, 148128, 1561472)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aC
	h = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_wrap_i64(h) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto d
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	switch Q {
	case 0:
		goto r
	default:
	case 7:
		goto s
	}
t:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Fn1560(m, b+448, b+128, 148128, b+112, 1561832, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
j:
	if d&255 == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	H = Fn3682(m, b+352)
	a = m.M
	if H != 0 {
		goto b
	}
	goto c
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn3808(m, b+2560, b+96, 211768, 1561904)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l3))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
	if base.I32_wrap_i64(r) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto u
	}
e:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	Fn3808(m, b+2560, b+80, 146928, 1561976)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+2568))
	if ac != 7 {
		goto v
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto w
	}
v:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
w:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	Fn3808(m, b+464, b+64, 148128, 1562048)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aY
	s = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = s
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_wrap_i64(s) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto e
	}
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+488))
	switch ae {
	case 0:
		goto x
	default:
	case 7:
		goto y
	}
z:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn1560(m, b+2560, b+16, 148128, b, 1562192, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
r:
	Fn3696(m, 42, 84208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto t
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(i+-1) {
		goto A
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto f
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto m
	}
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn1560(m, b+448, b+160, 211768, b+144, 1561616, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	Fn3808(m, b+448, b+208, 211768, 1561688)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	if base.I32_wrap_i64(l) == 0 {
		goto l
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	Fn1560(m, b+448, b+192, 148128, b+176, 1561760, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn3808(m, b+448, b+224, 211768, 1561544)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if T != 7 {
		goto i
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto i
	}
	goto h
A:
	if i == 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	R = Fn3682(m, b+240)
	a = m.M
	if R != 0 {
		goto h
	}
	goto f
x:
	Fn3696(m, 42, 84208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto k
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	Fn1560(m, b+2560, b+48, 211768, b+32, 1562120, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, h, c, S, T, U, V, l, p, f, q, n, W int32
	var X, Y, r, Z, aa, ab, ac, ad, ae, af, i, s, ag, ah, ai, aj int32
	var ak, al int32
	var d, t, am, an, u, v, ao, ap, aq, ar, g, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, w, x, aI, y, aJ int64
	var aK, aL, aM, aN, z, A, aO, aP, B, aQ, C, aR, aS, aT, aU, D int64
	var E, F, aV, aW, aX, aY, j, G, aZ, k, H, a0, a1, a2, I int64
	var e, J, K, L, N, a3, o, O, a4, a5, a6 float64
	P = m.G0
	b = P - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+512)) < 131073 {
		goto g
	}
	Fn1428(m, b+512)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	e = float64(0)
k:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	J = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = J
	if t != 72 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(J))))
	L = base.F64_convert_i32_u(S)
m:
	if base.F64_lt(e, L) != 0 {
		goto h
	}
n:
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	Fn3808(m, b+480, b+288, 208008, 1497536)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+136))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = o
	O = *(*float64)(unsafe.Add(a, uint32(b)+480))
	C = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if C != 1 {
		goto o
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(O, o) != 0 {
		goto c
	}
b:
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a5
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	Fn2476(m, b+2576, b+208, b+192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a6
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	Fn2476(m, b+2576, b+176, b+160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto p
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
q:
	m.G0 = b + 2592
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	N = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = N
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(l)
	if l != 72 {
		goto r
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(e)
s:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	q = base.I32_trunc_sat_f64_u(N)
	n = h + q
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(W) <= uint32(f) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(X) <= uint32(f) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+Y+f<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = g
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	if base.I32_wrap_i64(x) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(q)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	Fn2158(m, b+416, b+48, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
u:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
f:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn3808(m, b+2576, b+32, 153496, 1497464)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn2476(m, b+2576, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto k
v:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	U = Fn3802(m, b+320, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != -1 {
		goto n
	}
	goto h
l:
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	Fn2466(m, b+2576, b+336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = K
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = v
	if u != v {
		goto v
	}
	L = K
	goto m
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = w
	goto e
r:
	if l&127 != 67 {
		goto w
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	Fn1680(m, b+2576, b+112, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	goto f
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto x
	}
	p = 0
y:
	f = p
	goto s
x:
	p = -1
	goto y
j:
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn2472(m, b+432, b+80, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
t:
	if g&4398046511104 != 0 {
		r = b + 2576
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
w:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	Fn2472(m, b+2576, b+144, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	goto f
z:
	Fn3696(m, 42, 84208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a4
	if D == 0 {
		goto z
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	Fn1560(m, b+2576, b+240, 208008, b+224, 1497608, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	goto b
o:
	s = base.I32_wrap_i64(C)
	if s&-129 != 67 {
		goto A
	}
	if i&127 == 67 {
		goto B
	}
A:
	if s != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(O) == base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	goto b
B:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	ag = Fn3789(m, b+272, b+256)
	a = m.M
	if ag == 0 {
		goto b
	}
	goto c
p:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto q
}
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, H, I, J, i, j, h, K, k, l, f, L, N int32
	var O, n, P, Q, R, S, T, U, V, W, X, Y, o, Z, aa, ab int32
	var p, ac, q, ad, r, ae, af, ag int32
	var e, ah, ai, aj, ak, g, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, s, t, aB, u, aC, aD, aE, v, w, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, x, y, z, A, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, B, c, aY, aZ, a0, a1, a2, C int64
	var a3, d, a4, a5, D float64
	E = m.G0
	b = E - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+656)) < 131073 {
		goto f
	}
	Fn1428(m, b+656)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	Fn3808(m, b+624, b+416, 86232, 1355336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	Fn2041(m, b+640, b+400)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	j = base.I32_trunc_sat_f64_u(a3)
	h = i + j
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == J {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+648))
	d = float64(0)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	if k != 72 {
		goto m
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	f = base.I32_trunc_sat_f64_u(d)
n:
	if 2147483646 < uint32(f) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(L) <= uint32(f) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(N) <= uint32(f) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+O+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aB
	if base.I32_wrap_i64(t) != 0 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(j)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn2158(m, b+560, b+288, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
p:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	T = Fn3788(m, b+272, 91744, 8)
	a = m.M
	if T != 0 {
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	U = Fn3788(m, b+256, 88760, 3)
	a = m.M
	if U != 0 {
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	V = Fn3788(m, b+240, 89024, 3)
	a = m.M
	if V != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = d
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 7 {
		goto j
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn3808(m, b+528, b+224, 122232, 1364840)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	Fn1283(m, l3, l1, b+208, b+192, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = i + l1
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	a5 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a5
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z == 0 {
		goto q
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	Fn1560(m, b+528, b+160, 89392, b+144, 1364912, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	Fn1560(m, b+528, b+128, 5712, b+112, 1364984, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	p = 0
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
	q = Fn3676(m, p, 6)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q + ad
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 511
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(q)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn467(m, b+528, l1, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2704
	return
a:
	return
q:
	Fn3696(m, 42, 84208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto g
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	goto c
m:
	if k&-129 != 67 {
		goto r
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	Fn1680(m, b+528, b+352, b+336)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	goto d
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto s
	}
	l = 0
t:
	f = l
	goto n
s:
	l = -1
	goto t
i:
	al = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	Fn2472(m, b+576, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
o:
	if g&4398046511104 != 0 {
		n = b + 528
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ay
	Fn2472(m, b+528, b+384, b+368)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
	goto d
e:
	D = base.F64_add(d, float64(1))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(D, base.F64_convert_i32_u(af)) != 0 {
		d = D
		goto l
	}
	goto k
	goto k
}
func Fn1343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, aa, b, v, i, w, ab, ac, ad, d, x, ae, af, ag, y, l int32
	var ah, ai, aj, z, A, ak, al, B, n, o, h, C, am, an, D, ao int32
	var E, ap, F, G, f, H, aq, ar, as, at, au, av, aw, ax, c, ay int32
	var az, aA, aB, aC, p, I, aD, J, e, aE, aF, K, aG, aH, aI, aJ int32
	var aK, L, N, q, O, P, aL, r, aM, aN int32
	var g, aO, aP, aQ, aR, aS, aT, j, aU, aV, aW, aX, aY, aZ, Q, R int64
	var k, a0, a1, S, T, U, V, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, s, W, bh, bi, bj, bk, bl, bm, bn, bo int64
	var X, Y, t, Z, bp, bq, br float64
	_, _, _, _, _ = aj, al, am, ar, au
	u = 0
	aa = m.G0
	b = aa - 2672
	m.G0 = b
	v = -1
	i = u
	w = u
i:
	if v == 1 {
		f = i
		H = w
		goto d
	}
	if 33030144 <= uint32(b+592) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+592)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = i
	Fn1428(m, b+592)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	Fn1335(m, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l2 + 8
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 33 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	Fn1897(m, b+512, b+296)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	ae = Fn3788(m, b+280, 26696, 8)
	a = m.M
	Y = base.F64_convert_i32_s(ae)
k:
	if base.F64_eq(Y, float64(0)) != 0 {
		c = d
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aT
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	Fn2476(m, b+496, b+264, b+248)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ag + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))))
	t = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto l
	}
	Z = float64(0)
	if base.F64_gt(t, Z)|base.F64_lt(t, Z) == 1 {
		goto f
	}
	c = d
b:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ay != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	Fn3696(m, 42, 84208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 2672
	return
a:
	aK = int32(m.ExcTag)
	bo = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
d:
	if H != 0 {
		goto q
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = f
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	Fn2476(m, b+416, b+168, b+152)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = as + -1
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn1332(m, b+384, l1, b+136)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = f
	goto b
j:
	if x == 6 {
		goto r
	}
	X = float64(0)
s:
	Y = X
	goto k
r:
	X = float64(1)
	goto s
f:
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	Fn1332(m, b+448, l1, b+216)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = A
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	if z < ak {
		E = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	al = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	if B <= n {
		C = n
		goto t
	}
	o = n
u:
	if o != 0 {
		goto v
	}
	h = 8
w:
	if h < B {
		o = h
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = h
	C = h
t:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	D = Fn1424(m, an, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = D
	if D != 0 {
		goto x
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l&255 == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = d
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	ah = Fn3682(m, b+232)
	a = m.M
	if ah == 0 {
		c = d
		goto b
	}
	goto f
g:
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	F = ap + E*164 + -164
	G = b + 316
	if G == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	f = d
	H = 0
	goto d
x:
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	E = ao
	goto g
v:
	h = o << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = av + -1
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	a2 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn1332(m, b+384, l1, b+200)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = f
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	Fn3694(m, b+184)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn1560(m, b+560, b+120, 157224, b+104, 1392344, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if a6 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	Fn3696(m, 42, 84208)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	Fn1560(m, b+368, b+88, 148144, b+72, 1392416, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	I = p + l1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[82]))))
	bp = *(*float64)(unsafe.Add(a, uint32(I)+uint32(_consts[83])))
	bq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	bg = *(*int64)(unsafe.Add(a, uint32(c)))
	J = 5
	Fn1512(m, b+528, J)
	a = m.M
	br = *(*float64)(unsafe.Add(a, uint32(b)+528))
	e = p + base.I32_trunc_sat_f64_u(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aD)
	aE = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aE)
	aF = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(aF)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bg)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = s
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bp
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bq
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	if K != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	aG = Fn3776(m, 187544)
	a = m.M
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn2021(m, b+336, b+56, 1071584, b+40)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
B:
	if bf != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	Fn3696(m, 42, 84208)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
A:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(K)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = c
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	Fn1560(m, b+320, b+24, 157256, b+8, 1392488, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto n
o:
	L = int32(bo)
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	O = b + 316
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if P == 0 {
		goto h
	}
	if O == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if aL == O {
		goto D
	}
	r = 0
E:
	if r != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+2668))
		v = r
		i = aM
		w = N
		goto i
	}
	Fn21(m, q, N)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	r = P
	goto E
}
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, h, d, ag, ah, w, x, y, ai, aj, ak, al, z int32
	var A, q, j, am, an, ao, ap, e, aq, B, k, C, D, ar, as, at int32
	var E, F, G, r, l, au, av, aw, ax, f, ay, H, n, I, J, az int32
	var aA, aB, aC, aD, K, L, N, s, o, aE, aF, aG, i, p, O, aH int32
	var aI, aJ, aK, aL, aM, aN int32
	var c, P, Q, aO, aP, R, aQ, aR, aS, S, aT, aU, aV, T, aW, t int64
	var U, V, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, W, bd, be, bf, bg, bh, bi, bj, bk, X, Y, bl, bm, bn int64
	var bo, bp, bq, br, bs, Z, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, aa int64
	var bE, g, ab, u, ac, bF, bG, bH, v float64
	ad = m.G0
	b = ad - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+608)) < 131073 {
		goto c
	}
	Fn1428(m, b+608)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	c = 0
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	d = h + l1
	bE = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bE
	if P == c {
		goto f
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	R = 4676909048187060224
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	Fn1778(m, b+544, b+400, b+384, -1554927784)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aQ == 1 {
		w = b + 544
		goto g
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	Fn1524(m, b+432, b+368)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = b + 432
g:
	g = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
i:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(y | 4)
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	Fn1560(m, b+576, b+352, 48576, b+336, 1413440, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	bF = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	Fn3808(m, b+432, b+320, 146216, 1413512)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	if base.I32_wrap_i64(t) != 7 {
		goto d
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bG) != 0 {
		goto d
	}
	Fn1336(m, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	bH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bH
	if V == 0 {
		goto j
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn1560(m, b+432, b+64, 146216, b+48, 1413584, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	z = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[7]))))
	q = z * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(am) <= uint32(j) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = j + A
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(j)>>4)))) = uint8(ao)
	e = j
l:
	aq = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	k = B + e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	C = e + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, B+C, int32(0), int32(32))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	D = 0
	Fn3770(m, e, D, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+e))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(e)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ar == D {
		goto m
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn1560(m, b+512, b+16, 147864, b, 1413656, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 2656
	return
a:
	return
n:
	Fn3696(m, 42, 84208)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3696(m, 42, 84208)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3696(m, 42, 84208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3696(m, 42, 84208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		x = 0
		goto o
	}
	ab = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ab)), g)
	if base.F64_lt(u, float64(0)) != 0 {
		goto p
	}
	ac = u
q:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
o:
	y = x
	goto i
p:
	ac = base.F64_add(u, ab)
	goto q
d:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	Fn3808(m, b+432, b+304, 147864, 1413728)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	v = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = v
	E = base.I32_wrap_i64(W)
	if E == 72 {
		goto r
	}
	if E != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = be
	F = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[7]))))
	r = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if uint32(au) <= uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8]))) = l + G
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(l)>>4)))) = uint8(aw)
	f = l
t:
	ay = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	n = H + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	I = f + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, H+I, int32(0), int32(32))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	J = 0
	Fn3770(m, f, J, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(f)
	az = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if az == J {
		goto n
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	Fn1560(m, b+432, b+160, 147864, b+144, 1413800, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
k:
	ap = Fn3698(m, A, 72)
	a = m.M
	e = ap
	goto l
e:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	Fn3808(m, b+480, b+128, 84400, 1690928)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	Fn2465(m, b+592, b+112, b+96, b+80)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
r:
	aB = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(v))+12))
	if aB == 0 {
		goto u
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Fn3808(m, b+528, b+288, 84400, 1413872)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	Fn2465(m, b+432, b+272, b+256, b+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
s:
	ax = Fn3698(m, G, 72)
	a = m.M
	f = ax
	goto t
u:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	L = 72
	N = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[7]))))
	s = K * 12
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(aE) <= uint32(o) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = o + N
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(o)>>4)))) = uint8(L)
	i = o
w:
	p = h + i
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i + 16
	O = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	Fn3770(m, i, O, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(i)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	bt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	Fn1775(m, b+432, b+208, b+192)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
v:
	aG = Fn3698(m, N, L)
	a = m.M
	i = aG
	goto w
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bW, c, bX, d, E, aJ, bY, aK, F, bZ, G, H, aL, v, aM, aN int32
	var w, ab, b0, ac, ad, b1, aO, i, aP, I, o, J, ae, af, ag, ah int32
	var aQ, x, ai, b2, aR, j, f, aS, aT, aU, aV, aW, b3, p, y, b4 int32
	var b5, b6, aj, b7, aX, ak, K, b8, b9, aY, ca, cb, cc, cd, aZ, a0 int32
	var al, L, ce, cf, cg, a1, ch, q, z, ci, cj, ck, am, cl, a2, an int32
	var N, cm, cn, a3, co, cp, cq, cr, r, a4, s, a5, ao, a6, ap, O int32
	var P, Q, cs, a7, ct, a8, cu, cv, aq, ar, a9, as, at, ba, cw, bb int32
	var bc, bd, e, g, h, cx, cy, be, bf, b, bg, au, bh, bi, k, cz int32
	var cA, cB, cC, R, cD, cE, cF, cG, bj, bk, av, bl, bm, aw, bn, bo int32
	var ax, cH, cI, bp, bq, A, S, t, T, u, U, V, ay, cJ, cK, cL int32
	var br, az, cM, bs, cN, cO, bt, aA, cP, bu, cQ, cR, bv, aB, cS, bw int32
	var cT, cU, W, B, C, bx, aC, by, bz, bA, bB, bC int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, D, c5, c6, bD, aD, c7 int64
	var c8, bE, bF, aE, bG, aF, bH, bI, X, bJ, bK, bL, c9, da, db, bM int64
	var aG, dc, dd, bN, bO, aH, bP, aI, bQ, bR, Y, bS, bT, bU, de int64
	var df, Z, dg, aa, l, bV, n float64
	_, _, _, _, _, _ = b5, ca, cd, cj, co, cr
	bW = m.G0
	c = bW - 48
	m.G0 = c
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cV&4294967167 != 67 {
		goto x
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cX
y:
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = base.I32_trunc_sat_f64_u(df)
	aJ = *(*int32)(unsafe.Add(a, uint32(d+E)))
	if aJ != -1 {
		i = aJ
		goto z
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c3
	Z = float64(0)
	bY = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = *(*float64)(unsafe.Add(a, uint32(c)))
	F = aK + base.I32_trunc_sat_f64_u(dg)
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(aK+(bZ-G)+-4)))
	if H < bY {
		l = Z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < aL {
		ad = aL
		goto i
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = base.I32_wrap_i64(c4)
	if 83 <= v {
		goto A
	}
	w = 1
d:
	ab = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < ab {
		goto B
	}
	if H < G {
		l = Z
		goto b
	}
	aa = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(w)))
	if base.F64_gt(aa, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(aa, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ac = base.I32_trunc_sat_f64_s(aa)
C:
	if ac < 0 {
		l = Z
		goto b
	}
	ad = ac
i:
	l = base.F64_convert_i32_u(ad)
b:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aO = base.I32_trunc_sat_f64_s(l)
D:
	i = aO
z:
	aP = 2147483647
	if uint32(E) < uint32(aP) {
		goto E
	}
	I = aP
F:
	o = d + I
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if D != 67 {
		goto G
	}
	if 1 <= i {
		goto H
	}
	f = 0
l:
	bV = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_ne(bV, float64(0)) != 0 {
		goto I
	}
	aS = 9
J:
	if D != 67 {
		goto K
	}
	aT = aS
L:
	aU = f + aT*(i-f)
	aV = aU + 6
	if uint32(aV) < 8193 {
		goto M
	}
	aW = 195
	b3 = m.G0
	p = b3 - 32
	m.G0 = p
	y = aV
m:
	b4 = *(*int32)(unsafe.Add(a, _consts[87]))
	if b4 != 0 {
		goto N
	}
	Fn3700(m)
	a = m.M
	goto m
x:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cZ
	Fn1507(m, c+32, c+16)
	a = m.M
	bX = m.ExcPending
	if bX == 0 {
		goto y
	}
n:
	return
A:
	if !(85 <= uint32(v)) {
		w = 2
		goto d
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto d
	}
	if v == 90 {
		goto O
	}
	aM = 8
P:
	if v == 89 {
		goto Q
	}
	aN = aM
R:
	w = aN
	goto d
O:
	aM = 4
	goto P
Q:
	aN = 2
	goto R
j:
	b0 = Fn3685(m, aa)
	a = m.M
	ac = b0
	goto C
B:
	if ab*w+G <= H {
		ad = ab
		goto i
	}
	l = Z
	goto b
k:
	b1 = Fn3685(m, l)
	a = m.M
	aO = b1
	goto D
E:
	I = E
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bC)
	m.G0 = c + 48
	return
a:
	if D == 67 {
		f = j
		goto l
	}
	if j == i {
		bC = E
		goto o
	}
	f = j
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	if i < 1 {
		j = aQ
		goto a
	}
	x = 0
S:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o+4+x))))
	if ai < 0 {
		j = x
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+32+int32(uint32(ai)>>3)&536870908)))
	if int32(uint32(b2)>>(uint(ai)%32))&1 == 0 {
		j = x
		goto a
	}
	aR = x + 1
	if i != aR {
		x = aR
		goto S
	}
	j = i
	goto a
H:
	J = 0
	ae = o + 4
T:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if uint32((af+-128)&65535) < 65440 {
		j = J
		goto a
	}
	switch int32(uint32(af+-32)>>5) + -1 {
	case 0:
		ag = l3
		goto p
	case 1:
		goto U
	default:
	}
	ag = l2
p:
	if int32(uint32(ag)>>(uint(af)%32))&1 == 0 {
		j = J
		goto a
	}
	ah = J + 1
	if ah < i {
		J = ah
		ae = ae + 2
		goto T
	}
	j = ah
	goto a
U:
	ag = l4
	goto p
e:
	a4 = 2147483647
	if uint32(r) < uint32(a4) {
		goto V
	}
	s = a4
W:
	if D != 67 {
		goto X
	}
	if f < 1 {
		goto c
	}
	a5 = f & 3
	if uint32(f) < 4 {
		ar = 0
		goto Y
	}
	ao = s
	a6 = 0
	ap = I
Z:
	O = d + ao
	P = 4
	Q = d + ap
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Q+P))))
	*(*uint8)(unsafe.Add(a, uint32(O+P))) = uint8(cs)
	a7 = 6
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Q+a7))))
	*(*uint8)(unsafe.Add(a, uint32(O+5))) = uint8(ct)
	a8 = 8
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Q+a8))))
	*(*uint8)(unsafe.Add(a, uint32(O+a7))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Q+10))))
	*(*uint8)(unsafe.Add(a, uint32(O+7))) = uint8(cv)
	aq = a6 + P
	if f&2147483644 != aq {
		ao = ao + P
		a6 = aq
		ap = ap + a8
		goto Z
	}
	if a5 == 0 {
		goto c
	}
	ar = aq
Y:
	a9 = 4
	as = ar + s + d + a9
	at = I + ar<<1 + d + a9
	ba = a5
aa:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cw)
	bb = ba + -1
	if bb != 0 {
		as = as + 1
		at = at + 2
		ba = bb
		goto aa
	}
c:
	bd = s + f
	if i <= f {
		by = bd
		goto ab
	}
	e = d + 56560
	g = f
	h = bd
ac:
	if D != 67 {
		goto ad
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(o+g<<1)+4)))
	n = base.F64_convert_i32_u(cx)
ae:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto q
	}
	b = base.I32_trunc_sat_f64_s(n)
af:
	bg = b + -32
	if 95 < uint32(bg) {
		goto r
	}
	switch int32(uint32(bg)>>5) + -1 {
	case 0:
		au = l3
		goto s
	case 1:
		goto ag
	default:
	}
	au = l2
s:
	if int32(uint32(au)>>(uint(b)%32))&1 == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(d+h)+4)) = uint8(b)
	bh = h + 1
	if bh < h {
		goto ah
	}
	bi = bh
ai:
	B = g
	C = bi
f:
	bx = B + 1
	if bx < B {
		goto aj
	}
	aC = bx
ak:
	if aC < i {
		g = aC
		h = C
		goto ac
	}
	by = C
ab:
	bz = by - s
	bA = 0
	if bA < bz {
		goto al
	}
	bB = bA
am:
	*(*int32)(unsafe.Add(a, uint32(d+r))) = bB
	bC = r
	goto o
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aU+13)>>3))+uint32(_consts[88]))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[7]))))
	al = aZ * 12
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	ce = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9])))
	if uint32(ce) <= uint32(L) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8]))) = L + a0
	cf = *(*int32)(unsafe.Add(a, _consts[10]))
	cg = 195
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(L)>>4)))) = uint8(cg)
	r = L
	goto e
I:
	aS = 6
	goto J
K:
	aT = 3
	goto L
ao:
	r = aY
	goto e
ap:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = cb
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	c9 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(c9) >> 20)
	cc = *(*int32)(unsafe.Add(a, _consts[91]))
	cd = Fn3670(m, cc, 33562026, p)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8]))) = K + aX
	b9 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(K)>>4)))) = uint8(aW)
	aY = K
	goto t
N:
	b5 = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[92]))
	c6 = *(*int64)(unsafe.Add(a, _consts[93]))
	bD = c5 + c6
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	c7 = *(*int64)(unsafe.Add(a, _consts[95]))
	if c7 < 51 {
		aF = aD
		goto ar
	}
	c8 = *(*int64)(unsafe.Add(a, _consts[96]))
	bE = c8 << 1
	bF = 134217728
	if bE < bF {
		goto as
	}
	aE = bF
at:
	if aD < aE {
		goto au
	}
	bG = aD
av:
	aF = bG
ar:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(bI) < uint64(bH) {
		goto aw
	}
	X = 0
ax:
	bJ = 1048576
	if uint64(bJ) < uint64(X) {
		goto ay
	}
	bK = bJ
az:
	if uint64(X) < uint64(aF) {
		goto aA
	}
	bL = aF
aB:
	if bD < bL {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn3719(m, bD)
	a = m.M
aC:
	if uint32(y) < 8193 {
		goto aD
	}
	b6 = Fn3720(m, y, aW)
	a = m.M
	aY = b6
	goto t
as:
	aE = bE
	goto at
au:
	bG = aE
	goto av
aw:
	X = int64(uint64(bH-bI) >> 2)
	goto ax
ay:
	bK = X
	goto az
aA:
	bL = bK
	goto aB
aD:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[88]))))
	b7 = Fn3718(m, aj)
	a = m.M
	if b7 == 0 {
		goto ap
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[7]))))
	ak = aj * 12
	K = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	if uint32(b8) <= uint32(K) {
		y = aX
		goto m
	}
	goto aq
an:
	a1 = 195
	ch = m.G0
	q = ch - 32
	m.G0 = q
	z = a0
u:
	ci = *(*int32)(unsafe.Add(a, _consts[87]))
	if ci != 0 {
		goto aE
	}
	Fn3700(m)
	a = m.M
	goto u
aF:
	r = a3
	goto e
aG:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	de = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(de) >> 20)
	cq = *(*int32)(unsafe.Add(a, _consts[91]))
	cr = Fn3670(m, cq, 33562026, q)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8]))) = N + a2
	cn = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(N)>>4)))) = uint8(a1)
	a3 = N
	goto v
aE:
	cj = 0
	da = *(*int64)(unsafe.Add(a, _consts[92]))
	db = *(*int64)(unsafe.Add(a, _consts[93]))
	bM = da + db
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	dc = *(*int64)(unsafe.Add(a, _consts[95]))
	if dc < 51 {
		aI = aG
		goto aI
	}
	dd = *(*int64)(unsafe.Add(a, _consts[96]))
	bN = dd << 1
	bO = 134217728
	if bN < bO {
		goto aJ
	}
	aH = bO
aK:
	if aG < aH {
		goto aL
	}
	bP = aG
aM:
	aI = bP
aI:
	bQ = 134217728
	bR = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(bR) < uint64(bQ) {
		goto aN
	}
	Y = 0
aO:
	bS = 1048576
	if uint64(bS) < uint64(Y) {
		goto aP
	}
	bT = bS
aQ:
	if uint64(Y) < uint64(aI) {
		goto aR
	}
	bU = aI
aS:
	if bM < bU {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn3719(m, bM)
	a = m.M
aT:
	if uint32(z) < 8193 {
		goto aU
	}
	ck = Fn3720(m, z, a1)
	a = m.M
	a3 = ck
	goto v
aJ:
	aH = bN
	goto aK
aL:
	bP = aH
	goto aM
aN:
	Y = int64(uint64(bQ-bR) >> 2)
	goto aO
aP:
	bT = Y
	goto aQ
aR:
	bU = bT
	goto aS
aU:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[88]))))
	cl = Fn3718(m, am)
	a = m.M
	if cl == 0 {
		goto aG
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[7]))))
	an = am * 12
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	cm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	if uint32(cm) <= uint32(N) {
		z = a2
		goto u
	}
	goto aH
V:
	s = r
	goto W
X:
	if f == 0 {
		goto c
	}
	bc = 4
	base.MemoryCopy(m, d+s+bc, o+bc, f)
	goto c
ad:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(o+g)+4)))
	n = base.F64_convert_i32_u(cy)
	goto ae
q:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aV
	}
	be = 2147483647
aW:
	if base.F64_ne(n, n) != 0 {
		goto aX
	}
	bf = be
aY:
	b = bf
	goto af
aV:
	be = -2147483648
	goto aW
aX:
	bf = 0
	goto aY
r:
	if base.F64_eq(bV, float64(0)) != 0 {
		goto aZ
	}
	k = d + h
	cz = 37
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(cz)
	if 255 < b {
		goto a0
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e+b>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(cB)
	B = g
	C = h + 3
	goto f
ag:
	au = l4
	goto s
ah:
	bi = 2147483647
	goto ai
aZ:
	if b&-2048 != 55296 {
		goto a1
	}
	if 56319 < uint32(b) {
		goto w
	}
	bj = g + 1
	if bj == i {
		goto w
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(o+g<<1+6))))
	if uint32((bk+8192)&65535) <= 64511 {
		goto a2
	}
	aw = b<<10 + bk + -56613888
	bn = bj
a3:
	bo = 18
	ax = 1
	A = int32(uint32(aw)>>(uint(bo)%32)) | 240
	S = ax
	t = aw
	T = bn
	u = bo
	U = ax
	V = ax
g:
	ay = d + h
	cJ = 37
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e+A>>4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+5)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e+A&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+6)) = uint8(cL)
	br = h + 3
	if U != 0 {
		goto a4
	}
	W = br
h:
	B = T
	C = W
	goto f
a0:
	cC = 117
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(cC)
	R = 15
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>12)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>8)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(b)>>4)&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e+b&R)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(cG)
	B = g
	C = h + 6
	goto f
a5:
	bp = 12
	bq = 1
	A = int32(uint32(b)>>(uint(bp)%32)) | 224
	S = bq
	t = b
	T = g
	u = bp
	U = bq
	V = 0
	goto g
a2:
	Fn3696(m, 47, 56584)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn3696(m, 47, 56584)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if !(128 <= b) {
		av = 0
		A = b
		S = av
		t = b
		T = g
		u = av
		U = 0
		V = av
		goto g
	}
	if !(2047 < uint32(b)) {
		bl = 6
		bm = 0
		A = int32(uint32(b)>>(uint(bl)%32)) | 192
		S = bm
		t = b
		T = g
		u = bl
		U = 1
		V = bm
		goto g
	}
	if uint32(b) <= 65535 {
		goto a5
	}
	aw = b
	bn = g
	goto a3
a4:
	az = d + br
	cM = 37
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(cM)
	bs = int32(uint32(t) >> (uint(u+-6) % 32))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bs)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(az)+5)) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e+bs&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(az)+6)) = uint8(cO)
	bt = h + 6
	if S == 0 {
		W = bt
		goto h
	}
	aA = d + bt
	cP = 37
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(cP)
	bu = int32(uint32(t) >> (uint(u+-12) % 32))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bu)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+5)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e+bu&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+6)) = uint8(cR)
	bv = h + 9
	if V == 0 {
		W = bv
		goto h
	}
	aB = d + bv
	cS = 37
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(cS)
	bw = int32(uint32(t) >> (uint(u+-18) % 32))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(bw)>>4)&3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+5)) = uint8(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(e+bw&15)+4)))
	*(*uint8)(unsafe.Add(a, uint32(aB)+6)) = uint8(cU)
	W = h + 12
	goto h
aj:
	aC = 2147483647
	goto ak
al:
	bB = bz
	goto am
}
func Fn1729(m *base.Module) int32 {
	a := m.M
	var bb, bc, b, c, f, Z, bd, aa, n, D, o, be, bf, E, v, ab int32
	var F, p, i, G, ac, ad, bg, bh, bi, bj, bk, bl, q, g, ae, H int32
	var h, j, I, af, bm, bn, ag, ah, J, bo, bp, ai, bq, br, K, aj int32
	var d, bs, bt, bu, ak, bv, bw, al, am, w, r, x, an, bx, by, ao int32
	var ap, e, aq, ar, L, N, y, bz, s, bA, O, P, bB, as, at, au int32
	var av, aw, z, ax, Q, A, t, bC, bD, ay, bE, bF, bG, az, aA, aB int32
	var aC, bH, bI, aD, u, k, aE, bJ, bK, bL, aF, aG, aH, aI, bM, bN int32
	var aJ, R, bO, l, bP, bQ, bR, aK, S, aL, bS, bT, bU, T int32
	var aM, aN, aO, aP, aQ, aR, bV, aS, aT, aU, aV, aW, aX, B, aY, bW int64
	var aZ, a0, C, a1, bX, a2, a3, a4, a5, a6, a7 int64
	var bY, bZ, a8, U, b0, b1, a9, V, W, X, b2, b3, b4, b5, ba, Y float64
	_, _, _, _, _, _, _, _, _ = bb, bd, bp, bA, bB, bF, bH, bJ, bM
	bb = 0
	aM = 0
	bc = m.G0
	b = bc - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	Z = *(*int32)(unsafe.Add(a, _consts[98]))
	if Z <= f {
		p = f
		i = -1
		goto e
	}
	bd = 0
	bY = *(*float64)(unsafe.Add(a, _consts[99]))
	bZ = *(*float64)(unsafe.Add(a, _consts[100]))
	aa = base.I32_trunc_sat_f64_u(bZ) + c + 4
	n = -1
	D = f << 1
	o = f
t:
	if base.F64_eq(bY, float64(0)) != 0 {
		goto u
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aa+D))))
	E = be
v:
	if E != 125 {
		goto w
	}
	p = o
	i = n
e:
	if i == -1 {
		goto x
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = 4673183902792155136
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	G = Fn1989(m, f, i, b+192)
	a = m.M
	if G == -1 {
		goto y
	}
	ac = i + 1
	if G == 0 {
		q = ac
		goto f
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	aQ = 4679197131884462080
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	ad = Fn1989(m, ac, p, b+176)
	a = m.M
	if ad == -1 {
		goto z
	}
	if G == 2 {
		goto A
	}
	a8 = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a8
	aR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	bV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bV
	bg = Fn2171(m, ad, b+160)
	a = m.M
	T = bg
g:
	m.G0 = b + 352
	return T
C:
	p = v
	i = F
	goto e
u:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aa+o))))
	E = bf
	goto v
w:
	v = o + 1
	*(*int32)(unsafe.Add(a, _consts[97])) = v
	if n == -1 {
		goto D
	}
	ab = n
E:
	if E == 61 {
		goto F
	}
	F = n
G:
	if v < Z {
		n = F
		D = D + 2
		o = v
		goto t
	}
	goto C
D:
	ab = o
	goto E
F:
	F = ab
	goto G
y:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = 4673199295954944000
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	Fn1719(m, b, b+128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = 4673265266652610560
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn1719(m, b, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if g < 1 {
		goto b
	}
	ae = c + 27472
	H = p - q
	h = 0
I:
	if H < 1 {
		goto J
	}
	j = 0
	I = q<<1 + c + 4
K:
	af = h + j
	if af < 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if bm <= af {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+h+j)+uint32(_consts[102]))))
	J = bn
L:
	switch J + -59 {
	case 0, 2:
		goto c
	default:
	}
	bo = *(*int32)(unsafe.Add(a, _consts[98]))
	if bo <= q+j {
		K = -1
		goto i
	}
	bp = 0
	b0 = *(*float64)(unsafe.Add(a, _consts[100]))
	ai = base.I32_trunc_sat_f64_u(b0)
	b1 = *(*float64)(unsafe.Add(a, _consts[99]))
	if base.F64_eq(b1, float64(0)) != 0 {
		goto M
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(I+ai))))
	K = bq
i:
	if J != K {
		goto c
	}
	aj = j + 1
	if aj < H {
		j = aj
		I = I + 2
		goto K
	}
J:
	a9 = math.Float64frombits(uint64(0x7ff8000000000000))
	d = h + H
	if d < 0 {
		V = a9
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if bs <= d {
		V = a9
		goto j
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ae+d)+4)))
	V = base.F64_convert_i32_u(bt)
j:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	aY = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	bW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	bu = Fn3803(m, b+64, b+48)
	a = m.M
	switch bu {
	case 0, 2:
		goto c
	default:
	}
	if d < -1 {
		goto k
	}
	ak = d + 1
	aZ = base.I64_extend_i32_u(ak)
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))))
	if a0 <= aZ {
		goto N
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae+ak)+4)))
	w = bv
l:
	if g <= d+2 {
		y = 0
		goto m
	}
	r = d
	x = 0
O:
	an = r + 2
	if an < 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if bx <= an {
		goto n
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+27478+r))))
	e = by
P:
	if e == 59 {
		y = x
		goto m
	}
	if w != 103 {
		goto Q
	}
	aq = e + -48
	if uint32(aq) < 10 {
		L = aq
		goto o
	}
	if 5 < uint32(e+-97) {
		goto R
	}
	L = e + -87
o:
	N = L + x<<4
S:
	if r+3 < g {
		r = r + 1
		x = N
		goto O
	}
	y = N
m:
	if w != 103 {
		goto T
	}
	bz = m.G0
	s = bz - 16
	m.G0 = s
	b2 = *(*float64)(unsafe.Add(a, _consts[103]))
	if base.F64_ne(b2, float64(0)) != 0 {
		goto U
	}
	Fn1616(m, s)
	a = m.M
U:
	bA = 0
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	P = *(*int32)(unsafe.Add(a, _consts[105]))
	if P < 1 {
		R = O
		goto p
	}
	bB = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*float64)(unsafe.Add(a, _consts[103]))
	at = base.I32_trunc_sat_f64_u(b3)
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto V
	}
	av = au
W:
	aw = as + av
	z = O
	ax = P
	Q = aw + P<<2
	A = aw
	t = -1
X:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if int32(uint32(y)>>(uint(bC)%32))&1 == 0 {
		goto Y
	}
	if t == -1 {
		goto Z
	}
	u = z
	k = t
d:
	aE = ax + -1
	if aE != 0 {
		z = u
		ax = aE
		Q = Q + 1
		A = A + 4
		t = k
		goto X
	}
	if k == -1 {
		R = u
		goto p
	}
	Fn1610(m, s, 1)
	a = m.M
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = *(*int32)(unsafe.Add(a, _consts[104]))
	b5 = *(*float64)(unsafe.Add(a, _consts[106]))
	aF = bL<<3 + base.I32_trunc_sat_f64_u(b5)
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto aa
	}
	aH = aG
ab:
	aI = bK + aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(aI))) = k
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[104]))
	aJ = bN + 1
	*(*int32)(unsafe.Add(a, _consts[104])) = aJ
	R = aJ
p:
	m.G0 = s + 16
	T = R - O
	goto g
x:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	aV = 4673223485210755072
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	bi = Fn1989(m, f, p, b+112)
	a = m.M
	if bi == -1 {
		q = f
		goto f
	}
	bj = 0
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if bk&128 == bj {
		goto H
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = 4673212490094477312
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	Fn1719(m, b, b+96)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = 4673212490094477312
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn1719(m, b, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a8 = float64(1)
	goto B
a:
	return 0
b:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = 4673212490094477312
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn1719(m, b, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	goto b
c:
	if g <= h {
		S = h
		goto q
	}
	l = h
ad:
	ba = math.Float64frombits(uint64(0x7ff8000000000000))
	if l < 0 {
		Y = ba
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if bP <= l {
		Y = ba
		goto r
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+27476+l))))
	Y = base.F64_convert_i32_u(bQ)
r:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	a1 = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	bX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	bR = Fn3803(m, b+32, b+16)
	a = m.M
	switch bR {
	case 0, 2:
		goto ae
	default:
		S = l
	}
q:
	aL = S + 1
	if aL < g {
		h = aL
		goto I
	}
	goto ac
h:
	U = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(U, float64(0)) != 0 {
		goto af
	}
	ag = 2147483647
ag:
	if base.F64_ne(U, U) != 0 {
		goto ah
	}
	ah = ag
ai:
	J = ah
	goto L
af:
	ag = -2147483648
	goto ag
ah:
	ah = 0
	goto ai
M:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+q+(j+ai)+4))))
	K = br
	goto i
k:
	W = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(W, float64(0)) != 0 {
		goto aj
	}
	al = 2147483647
ak:
	if base.F64_ne(W, W) != 0 {
		goto al
	}
	am = al
am:
	w = am
	goto l
N:
	if a0 <= aZ {
		goto k
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+d)+uint32(_consts[108]))))
	w = bw
	goto l
aj:
	al = -2147483648
	goto ak
al:
	am = 0
	goto am
n:
	X = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(X, float64(0)) != 0 {
		goto an
	}
	ao = 2147483647
ao:
	if base.F64_ne(X, X) != 0 {
		goto ap
	}
	ap = ao
aq:
	e = ap
	goto P
an:
	ao = -2147483648
	goto ao
ap:
	ap = 0
	goto aq
Q:
	N = x*10 + e + -48
	goto S
R:
	if uint32(e+-65) < 6 {
		goto ar
	}
	ar = -1
as:
	L = ar
	goto o
ar:
	ar = e + -55
	goto as
T:
	if i != -1 {
		goto b
	}
	bO = Fn2170(m, y)
	a = m.M
	T = bO
	goto g
V:
	av = at
	goto W
Y:
	ay = -1
	if t == ay {
		u = z
		k = ay
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn1610(m, s, 1)
	a = m.M
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[104]))
	b4 = *(*float64)(unsafe.Add(a, _consts[106]))
	az = bG<<3 + base.I32_trunc_sat_f64_u(b4)
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto at
	}
	aB = aA
au:
	aC = as + aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = t
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[104]))
	aD = bI + 1
	*(*int32)(unsafe.Add(a, _consts[104])) = aD
	u = aD
	k = -1
	goto d
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	u = z
	k = bD
	goto d
at:
	aB = az
	goto au
aa:
	aH = aF
	goto ab
s:
	S = g
	goto q
ae:
	aK = l + 1
	if g != aK {
		l = aK
		goto ad
	}
	goto s
	goto s
}
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, R, S, T, U, V, W, i, X, Y, Z, aa, ab, ac, p, q int64
	var r, f, ad, ae, s, t, af, ag, u, ah, ai, aj, ak, v, w, al int64
	var am, x, an, ao, ap, aq, y, ar, as, at, au, c, z, A, av, aw int64
	var B, C, ax, ay, j, az, aA, aB, aC, aD, D, E, aE, aF, k, aG int64
	var aH, aI, aJ, aK, d, F int64
	var aL, b, g, G, aM, aN, l, H, aO, aP, aQ, I, aR, aS, aT, aU int32
	var aV, aW, aX, J, K, aY, aZ, a0, L, a1, a2, a3, a4, N, a5 int32
	var a6, a7, O, h, P, a8, a9, n, Q, ba, bb, o float64
	e = 0
	aL = m.G0
	b = aL - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 == 67 {
		goto i
	}
	if g < 6 {
		goto i
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = 0
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a6) == G) == G {
		goto m
	}
i:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
b:
	m.G0 = b + 544
	return
m:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	V = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	W = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	Fn1760(m, b+512, b+416, b+400)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if i == 0 {
		goto j
	}
	if i != 7 {
		goto n
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto j
	}
n:
	if base.I32_wrap_i64(i) != 6 {
		goto o
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	Fn2465(m, b+528, b+384, b+368, b+352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+528))
	p = *(*int64)(unsafe.Add(a, uint32(b)+536))
	l = base.I32_wrap_i64(p)
	if l&-129 == 67 {
		goto k
	}
	if l < 6 {
		goto k
	}
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(O) != 0) != 0 {
		goto p
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	goto b
a:
	return
c:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	K = Fn3803(m, b+144, b+128)
	a = m.M
	if K != 2 {
		L = K
		goto q
	}
	if 1 < uint64(f+-1) {
		goto g
	}
	if f == 2 {
		goto r
	}
	Q = h
s:
	if base.F64_ne(Q, float64(0)) != 0 {
		goto g
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+2856))
	L = base.B2i32(a0 == aY)
q:
	if L == 0 {
		goto g
	}
	B = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn1778(m, b+528, b+112, b+96, -1308455042)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	if j == 0 {
		goto d
	}
	if j != 7 {
		goto t
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto d
	}
t:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn2476(m, b+528, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
u:
	d = *(*int64)(unsafe.Add(a, uint32(b)+536))
	o = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto e
	}
v:
	N = base.I32_wrap_i64(d)
	if N < 6 {
		goto w
	}
	if N&-129 != 67 {
		goto e
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto b
l:
	c = *(*int64)(unsafe.Add(a, uint32(b)+536))
	n = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	if c == 0 {
		goto c
	}
	if c != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
x:
	J = base.I32_wrap_i64(c)
	if J < 6 {
		goto y
	}
	if J&-129 != 67 {
		goto c
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto b
p:
	Fn3696(m, 42, 2808)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3696(m, 42, 2768)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if 2 < uint32(g+-34) {
		goto z
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	r = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	H = Fn3803(m, b+304, b+288)
	a = m.M
	if H != 2 {
		I = H
		goto A
	}
	if 1 < uint64(f+-1) {
		goto h
	}
	if f == 2 {
		goto B
	}
	P = h
C:
	if base.F64_ne(P, float64(0)) != 0 {
		goto h
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+2856))
	I = base.B2i32(aQ == aO)
A:
	if I == 0 {
		goto h
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Fn1778(m, b+496, b+272, b+256, 1769632442)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if u == 0 {
		goto f
	}
	if u != 7 {
		goto D
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(a8) == 0 {
		goto f
	}
D:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn2476(m, b+528, b+240, b+224)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
z:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn2235(m, l0, b+336, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	goto c
h:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn1778(m, b+496, b+208, b+192, -1308455042)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if x == 0 {
		goto f
	}
	if x != 7 {
		goto E
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		goto f
	}
E:
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn2476(m, b+528, b+176, b+160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto l
B:
	P = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
	goto C
e:
	Fn3696(m, 42, 2808)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	goto e
g:
	D = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn1778(m, b+528, b+48, b+32, 1769632442)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	if k == 0 {
		goto d
	}
	if k != 7 {
		goto F
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto d
	}
F:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn2476(m, b+528, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto u
r:
	Q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(h))
	goto s
}
func Fn1767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, Q, i, p, e, q, R, S, r, s, T, U, j, t, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var k, am, an, u, v, ao, ap, w, x, aq, ar, y, z, as, at, A int64
	var B, au, av, C, D, aw, ax, ay, az, aA, aB, E, F, aC, aD int64
	var aE, b, l, f, aF, aG, aH, G, aI, aJ, aK, H, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, I, J, K, aT, L, N, O, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3 int32
	var a4, a5, n, P, o, a6, a7, g, h, a8, a9, ba float64
	c = 0
	aE = m.G0
	b = aE - 640
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = l + base.I32_trunc_sat_f64_u(a4)
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aF) < 2 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aG) < 2 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+aH)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ != 0 {
		goto k
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	r = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	T = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	Fn1888(m, b+624, b+400, b+384)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+624))
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	t = j & 4294967295
	if t != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1983(m, l0, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	m.G0 = b + 640
	return
f:
	Fn3696(m, 42, 61816)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3696(m, 42, 61656)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3696(m, 42, 26296)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+aK)))
	if e != 0 {
		goto o
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	goto d
i:
	if d&4398046511104 == 0 {
		goto p
	}
	G = b + 624
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = Q
	n = a5
q:
	if i == 0 {
		goto c
	}
	if i != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto c
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = n
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI == 0 {
		goto l
	}
	goto j
p:
	i = int64(uint64(d)>>43) & 255
	n = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto q
o:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		H = b + 624
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
e:
	if t != 6 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	Fn3635(m, b+624, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	k = *(*int64)(unsafe.Add(a, uint32(b)+632))
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn1780(m, b+512, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if aP != 0 {
		goto s
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto b
	}
s:
	u = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Fn1778(m, b+624, b+256, b+240, 378559351)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aR != 2 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto b
	}
	w = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	Fn1879(m, b+624, b+224, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_s(g)
t:
	y = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn1879(m, b+592, b+192, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto h
	}
	O = base.I32_trunc_sat_f64_s(h)
u:
	if O|K == 0 {
		goto v
	}
	A = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn1778(m, b+624, b+160, b+144, 1217607948)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aV != 2 {
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = o
	C = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn1778(m, b+496, b+128, b+112, 344506837)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn1676(m, b+624, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ne(a9, float64(0)) != 0 {
		goto b
	}
	Fn3696(m, 42, 61728)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto m
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto w
	}
	I = 2147483647
x:
	if base.F64_ne(g, g) != 0 {
		goto y
	}
	J = I
z:
	K = J
	goto t
w:
	I = -2147483648
	goto x
y:
	J = 0
	goto z
h:
	if base.F64_lt(h, float64(0)) != 0 {
		goto A
	}
	L = 2147483647
B:
	if base.F64_ne(h, h) != 0 {
		goto C
	}
	N = L
D:
	O = N
	goto u
A:
	L = -2147483648
	goto B
C:
	N = 0
	goto D
v:
	E = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn1778(m, b+624, b+64, b+48, -1892672149)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if a0 != 0 {
		goto b
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto b
	}
	if base.I32_wrap_i64(k) != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, aa, h, q, x, e, y, ab, ac, z, A, ad, ae, r, B int64
	var l, af, ag, ah, ai, aj, C, ak, al, s, am, an, ao, ap, aq, n int64
	var i, ar, as, D, at, au, av, aw, E, ax, ay, az, aA, aB, aC, F int64
	var aD, aE, t, G, H, aF int64
	var aG, b, f, g, aH, aI, aJ, I, aK, aL, aM, J, aN, K, u, aO int32
	var aP, L, N, aQ, aR, aS, O, o, c, aT, aU, aV, P, aW, aX, aY int32
	var Q, R, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, p, v, S, T, ba, bb, U, V, w, W, X, bc, j, Y float64
	var bd, be, Z, bf float64
	k = 0
	aG = m.G0
	b = aG - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = f + base.I32_trunc_sat_f64_u(a8)
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aH) < 2 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aI) < 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+aJ)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto s
	}
	v = base.F64_reinterpret_i64(d)
	q = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if aK == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aL != 0 {
		goto u
	}
t:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
c:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	z = 4677309270419570688
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn1888(m, b+336, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+336))
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	B = r & 4294967295
	if B != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto g
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if l == 0 {
		goto h
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	K = base.I32_trunc_sat_f64_u(T)
	if l != 7 {
		goto v
	}
	if K == 0 {
		goto h
	}
v:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	u = base.I32_wrap_i64(l)
	if u == 7 {
		L = K
		goto i
	}
	if u != 33 {
		goto w
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn1770(m, b+304, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = ah
	U = ba
x:
	if base.I32_wrap_i64(s) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
k:
	m.G0 = b + 352
	return
y:
	Fn3696(m, 42, 62040)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3696(m, 42, 5120)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3696(m, 42, 61976)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn3696(m, 42, 61904)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3696(m, 42, 5120)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3696(m, 42, 26296)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if d&4398046511104 == 0 {
		goto A
	}
	I = b + 336
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	p = a9
	h = aa
B:
	if h == 0 {
		goto b
	}
	if h != 7 {
		v = p
		q = h
		goto f
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto b
	}
	v = p
	q = h
	goto f
A:
	p = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto B
u:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+aM)))
	if e == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		J = b + 336
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
g:
	if B != 6 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn2465(m, b+336, b+176, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	O = base.I32_wrap_i64(n)
	if O < 6 {
		goto m
	}
	if O&-129 == 67 {
		goto m
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+336))
	w = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = base.I32_trunc_sat_f64_u(w)
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	c = base.I32_wrap_i64(i)
	if c&-129 == 67 {
		goto d
	}
	if c < 6 {
		goto d
	}
	if base.B2i32(c == 7)&base.B2i32(o == 0) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	if c == 7 {
		P = o
		goto n
	}
	if c != 33 {
		goto C
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn1818(m, b+336, b+128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(D+-1) {
		goto D
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+336))
	X = float64(0)
	j = base.F64_convert_i32_u(base.F64_gt(W, X) | base.F64_lt(W, X) ^ 1)
e:
	Y = float64(0)
	if base.F64_gt(j, Y)|base.F64_lt(j, Y) == 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(l0))) = V
	goto k
j:
	Fn1881(m, l0, u)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto k
i:
	N = f + L
	al = int64(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	s = al
	U = base.F64_convert_i32_s(aQ)
	goto x
w:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn1768(m, b+336, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	if base.I32_wrap_i64(C) != 7 {
		goto j
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+320))
	L = base.I32_trunc_sat_f64_u(bb)
	goto i
o:
	if i != 7 {
		goto E
	}
	if o == 0 {
		goto l
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = w
	if c == 7 {
		Q = o
		goto q
	}
	if c != 33 {
		goto F
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn1770(m, b+304, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+304))
	t = aA
	Z = bd
G:
	if base.I32_wrap_i64(t) == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
H:
	G = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	Fn1676(m, b+320, b+48, b+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_eq(bf, float64(0)) != 0 {
		goto y
	}
	goto p
d:
	if i == 0 {
		goto l
	}
	goto o
n:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+P)+4)))
	j = base.F64_convert_i32_u(aW & 1)
	goto e
C:
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	Fn1768(m, b+320, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	if base.I32_wrap_i64(E) != 7 {
		goto p
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = base.I32_trunc_sat_f64_u(bc)
	goto n
D:
	if base.B2i32(D == 0) != 0 {
		j = base.F64_convert_i32_u(int32(1))
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	aU = Fn3682(m, b+112)
	a = m.M
	j = base.F64_convert_i32_u(base.B2i32(aU == 0))
	goto e
r:
	Fn1881(m, b+224, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto H
q:
	R = f + Q
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	t = aE
	Z = base.F64_convert_i32_s(aZ)
	goto G
F:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn1768(m, b+336, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	if base.I32_wrap_i64(F) != 7 {
		goto r
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+320))
	Q = base.I32_trunc_sat_f64_u(be)
	goto q
}
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, C, ag, h, ah, ai, D, aj, ak, al, am, E, an, F, ao, ap int64
	var aq, ar, as, e, G, at, au, av, aw, H, ax, ay, az, aA, aB, q int64
	var d, aC, aD, aE, aF, I, J, aG, aH, f, K, L, N, aI, aJ, aK int64
	var aL, O, aM, aN, aO int64
	var aP, b, j, g, i, aQ, P, l, aR, aS, Q, R, r, S, aT, aU int32
	var s, t, aV, T, U, aW, V, W, aX, u, k, aY, aZ, a0, X, v int32
	var Y, n, a1, Z, w, a2, a3, o, x, a4, a5, a6, aa, a7, ab, a8 int32
	var a9, ba int32
	var bb, bc, p, ac, ad, bd, y, be, bf, z, A, ae, B, af float64
	c = 0
	aP = m.G0
	b = aP - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = j + base.I32_trunc_sat_f64_u(bb)
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ != 72 {
		goto b
	}
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = base.I32_trunc_sat_f64_u(bc)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(P)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	l = *(*int32)(unsafe.Add(a, uint32(j+P)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	Fn1928(m, b+448, b+288)
	a = m.M
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[111]))
	Q = base.B2i32(-1 < l) & base.B2i32(aS == aR)
	p = *(*float64)(unsafe.Add(a, uint32(b)+448))
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if h != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	t = 1
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	Fn1768(m, b+432, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	if base.I32_wrap_i64(E) != 7 {
		V = t
		W = 1
		goto n
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+416))
	T = t
	U = base.I32_trunc_sat_f64_u(bd)
o:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j+U)+4)))
	V = T
	W = (aW ^ -1) & 1
n:
	if Q&(V|W) == 0 {
		goto b
	}
	if h == 0 {
		goto g
	}
p:
	if h != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto g
	}
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l)
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn1927(m, b+448, b+80, b+64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
g:
	if i < 1 {
		goto r
	}
	u = j
	k = 0
s:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aY) <= uint32(k) {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aZ) <= uint32(k) {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(u+a0)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	v = l + k
	y = base.F64_convert_i32_s(v)
	be = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if -1 < v {
		n = v
		goto u
	}
	if base.F64_gt(y, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	n = Y
u:
	if 2147483646 < uint32(n) {
		goto h
	}
	if base.F64_ne(y, base.F64_convert_i32_u(n)) != 0 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn3773(m, base.I32_trunc_sat_f64_u(be), n, b)
	a = m.M
x:
	Z = k + 1
	if i != Z {
		u = u + 8
		k = Z
		goto s
	}
r:
	af = base.F64_convert_i32_s(l + i)
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 464
	return
i:
	Fn3696(m, 42, 4816)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn3696(m, 42, 25368)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto i
	}
	if q != 7 {
		goto A
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto i
	}
A:
	w = base.I32_wrap_i64(q)
	if uint32(w+-1) < 2 {
		goto j
	}
	if w == 195 {
		goto j
	}
	if w != 67 {
		goto B
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	Fn1910(m, b+416, b+224, b+208, b+192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
C:
	I = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	Fn1761(m, b+448, b+176)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(base.F64_add(z, base.F64_convert_i32_s(i)), float64(9.007199254740991e+15)) != 0 {
		goto z
	}
	if i < 1 {
		B = z
		goto D
	}
	o = 0
	x = j
	A = z
E:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = A
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(a4) <= uint32(o) {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(a5) <= uint32(o) {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(x+a6)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	ae = base.F64_add(A, float64(1))
	Fn1776(m, b+448, b+160, b+144, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ab = o + 1
	if i != ab {
		o = ab
		x = x + 8
		A = ae
		goto E
	}
	B = ae
D:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = B
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn1927(m, b+448, b+112, b+96)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	af = B
	goto y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	R = base.I32_trunc_sat_f64_u(p)
	r = base.B2i32(h == 7) & base.B2i32(R == 0)
	S = base.I32_wrap_i64(h)
	if S == 7 {
		T = r
		U = R
		goto o
	}
	if S != 33 {
		t = r
		goto m
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	Fn1818(m, b+448, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(D+-1) {
		goto G
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ad = float64(0)
	s = base.F64_gt(ac, ad) | base.F64_lt(ac, ad) ^ 1
k:
	if Q&(r|(s^1)) == 0 {
		goto b
	}
	goto p
a:
	return
G:
	if base.B2i32(D == 0) != 0 {
		s = 1
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	aU = Fn3682(m, b+256)
	a = m.M
	s = base.B2i32(aU == 0)
	goto k
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	goto d
t:
	if e&4398046511104 != 0 {
		X = b + 448
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
v:
	Y = -1
	goto w
h:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = y
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn1765(m, b+352, b+48, b+32, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto x
B:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	goto C
e:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	goto f
F:
	if f&4398046511104 != 0 {
		aa = b + 448
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
}
func Fn1870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, O, i, n, t, e, u, P, Q, v, w, R, S, o, x int64
	var T, U, V, W, X, Y, Z, y, aa, ab, z, ac, ad, ae, A, af int64
	var ag, ah, ai int64
	var aj, b, j, g, ak, al, am, B, an, ao, ap, C, aq, ar, as, at int32
	var k, p, D, au, av, aw, ax, ay, E, F, G, az, aA, aB int32
	var aC, aD, l, q, H, I, J, r, aE, K, L, aF, h, s, N, c float64
	f = 0
	aj = m.G0
	b = aj - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = j + base.I32_trunc_sat_f64_u(aC)
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ak) < 2 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(al) < 2 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+am)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto k
	}
	q = base.F64_reinterpret_i64(d)
	n = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = q
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if an == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ao != 0 {
		goto m
	}
l:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	v = 4677301573838176256
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn1888(m, b+256, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+256))
	o = *(*int64)(unsafe.Add(a, uint32(b)+264))
	x = o & 4294967295
	if x != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto g
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn1889(m, l0, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
n:
	m.G0 = b + 272
	return
o:
	Fn3696(m, 42, 72904)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3696(m, 42, 72832)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3696(m, 42, 26296)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if d&4398046511104 == 0 {
		goto q
	}
	B = b + 256
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+256))
	l = aD
	i = O
r:
	if i == 0 {
		goto b
	}
	if i != 7 {
		q = l
		n = i
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto b
	}
	q = l
	n = i
	goto f
q:
	l = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	i = int64(uint64(d)>>43) & 255
	goto r
m:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+ap)))
	if e == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		C = b + 256
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
g:
	if x != 6 {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	Fn2465(m, b+192, b+112, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(y+-1) {
		goto s
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+192))
	J = float64(0)
	k = base.F64_gt(I, J) | base.F64_lt(I, J)
h:
	r = float64(0)
	p = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if p&-129 == 67 {
		c = r
		goto e
	}
	if p < 6 {
		c = r
		goto e
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aE) == 0) != 0 {
		c = r
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	D = base.I32_wrap_i64(z)
	if D == 7 {
		goto i
	}
	if D != 33 {
		goto t
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Fn1818(m, b+256, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(A+-1) {
		goto u
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+256))
	L = float64(0)
	h = base.F64_convert_i32_u(base.F64_gt(K, L) | base.F64_lt(K, L) ^ 1)
d:
	s = float64(0)
	if base.F64_gt(h, s)|base.F64_lt(h, s) != 0 {
		goto v
	}
	N = float64(1)
w:
	c = N
e:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	G = base.I32_trunc_sat_f64_s(c)
x:
	if G&k != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(k)
	goto n
s:
	if base.B2i32(y == 0) != 0 {
		k = 0
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	at = Fn3682(m, b+64)
	a = m.M
	k = at
	goto h
i:
	aF = *(*float64)(unsafe.Add(a, uint32(b)+240))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(aF))+4)))
	h = base.F64_convert_i32_u(ay & 1)
	goto d
t:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn1768(m, b+240, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ax != 7 {
		h = float64(0)
		goto d
	}
	goto i
u:
	if base.B2i32(A == 0) != 0 {
		h = base.F64_convert_i32_u(int32(1))
		goto d
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	av = Fn3682(m, b+32)
	a = m.M
	h = base.F64_convert_i32_u(base.B2i32(av == 0))
	goto d
v:
	N = s
	goto w
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto y
	}
	E = 2147483647
z:
	if base.F64_ne(c, c) != 0 {
		goto A
	}
	F = E
B:
	G = F
	goto x
y:
	E = -2147483648
	goto z
A:
	F = 0
	goto B
}
func Fn1889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, i, j, d, k, D, E, F, l, n, G, H, o, e, f int32
	var c, p, I, J, q, K, r, L, s, t, u, v, N, O, P, w int32
	var Q, R, S, T, U, x, y, g, z, A, V, h, W, X, Y, Z int32
	var aa int32
	var ab, ac, ad float64
	var ae, af, B, ag, ah, ai, aj, ak, al int64
	_, _, _, _, _ = F, H, I, X, Z
	C = m.G0
	b = C - 96
	m.G0 = b
	i = -1
	j = 0
h:
	if i == 1 {
		u = j
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto e
	}
	if d < 6 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == k) == k {
		goto i
	}
e:
	Fn3696(m, 42, 51400)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = aa + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = Y + -1
	goto b
a:
	U = int32(m.ExcTag)
	al = int64(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
d:
	if u != 0 {
		goto k
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	v = base.I32_wrap_i64(B)
	if v == 33 {
		goto n
	}
	if v == 7 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1768(m, b+64, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 7 {
		goto c
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+64))
	w = P + base.I32_trunc_sat_f64_u(ac)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	R = Q | 1
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(R)
	goto c
i:
	if d != 33 {
		goto p
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn1870(m, l0, b+40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
p:
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = n
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if l < G {
		r = n
		goto f
	}
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	if o <= e {
		p = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	c = 8
t:
	if c < o {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = c
	p = c
q:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[13]))
	q = Fn1424(m, J, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = q
	if q != 0 {
		goto u
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	s = L + r*164 + -164
	t = b + 60
	if t == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto d
u:
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	r = K
	goto f
s:
	c = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn1870(m, b+80, b+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(ad, float64(0)) != 0 {
		goto c
	}
	Fn3696(m, 42, 72984)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
l:
	x = int32(al)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 60
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A == 0 {
		goto g
	}
	if z == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == z {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn21(m, g, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = y
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = A
	goto x
}
func Fn1898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, a8, a9, ba, T, U, V, bb, bc, bd, W, X, Y, Z, be, aa int64
	var ab, ac, bf, ad, p, bg, ae, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var af, bq, ag, br, bs, bt, ah, ai int64
	var bu, b, c, z, bv, aj, A, ak, q, al, bw, am, an, B, C, bx int32
	var ao, D, e, ap, aq, ar, g, h, as, r, at, by, au, i, E, bz int32
	var av, bA, aw, ax, bB, ay, s, bC, F, G, t, az, aA, bD, u, H int32
	var v, bE, aB, j, aC, aD, bF, aE, aF, bG, aG, I, bH, bI, aH, J int32
	var aI, aJ, k, aK, bJ, bK, K, L, N, bL, aL, bM, l, bN, aM, aN int32
	var aO, aP, aQ, aR, aS, w, bO, O, P, bP, aT, aU, bQ, aV, aW, bR int32
	var aX, aY, bS, d, aZ, bT, bU, bV, a0, bW, x, Q, bX, bY, R, bZ int32
	var b0, S, b1, b2, a1, a2, a3, a4, a5, b3, a6 int32
	var b4, a7, b5, n, f, y, b6 float64
	o = 0
	bu = m.G0
	b = bu - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b4))))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	Fn1768(m, b+336, b+240)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	aj = 3016
	A = *(*int32)(unsafe.Add(a, uint32(c)+3016))
	ak = A + aj
	if A < 4 {
		B = aj
		C = 374761393
		goto j
	}
	q = 3020
	al = 374761393
k:
	bw = *(*int32)(unsafe.Add(a, uint32(c+q)))
	am = base.I32_rotl(bw*-1028477379+al, int32(17)) * 668265263
	an = q + 4
	if an <= ak {
		q = an
		al = am
		goto k
	}
	B = q + 0
	C = am
j:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if B == ak {
		D = C
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+B)+4))
	ao = -1
	D = base.I32_rotl(bx&int32(int64(ao<<(uint(A<<3)%32))^int64(ao))*-1028477379+C, int32(17)) * 668265263
l:
	e = 0
	ap = base.I32_trunc_sat_f64_u(a7)
	if ap == e {
		d = e
		goto a
	}
	aq = (int32(uint32(D)>>15) ^ D) * -2048144777
	ar = (int32(uint32(aq)>>13) ^ aq) * -1028477379
	g = int32(uint32(ar)>>16) ^ ar
	h = c + ap
	as = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	switch as {
	case 0:
		goto m
	case 1:
		d = e
		goto a
	default:
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[112]))
	aQ = as * 24
	aR = aP + aQ
	aS = c + aR
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if 11 < uint32(w) {
		goto n
	}
	if w == 0 {
		d = aO
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	O = c + bO + 8
	P = 0
o:
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if bP == g {
		goto p
	}
	aT = P + 1
	if w != aT {
		O = O + 12
		P = aT
		goto o
	}
	d = 0
a:
	if z == 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	if z < 1 {
		goto q
	}
	aZ = z
	y = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = y
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	bg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn1868(m, b+320, b+112, b+96)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = y
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1680(m, b+304, b+80, b+64)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn1812(m, b+384, b+48, b+32, b+16, 4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		y = base.F64_add(y, float64(1))
		goto r
	}
q:
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	bq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	ag = af & 4294967295
	if ag == 7 {
		ah = ag
		goto s
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	Fn1768(m, b+384, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+392)))
	ah = bt
s:
	if base.I32_wrap_i64(ah) != 7 {
		goto b
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = c + base.I32_trunc_sat_f64_u(b6)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if Q != 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	R = bX
u:
	if R < 1 {
		goto b
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[112]))
	S = bZ
v:
	if Q != 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a1 = 20
	a2 = c + b1
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+a1*S)))
	a4 = int32(uint32(a3)>>3) & 252
	a5 = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[113]))) = int32(int64(a5<<(uint(a3)%32)) | int64(b3))
	a6 = S + a5
	if R != a6 {
		S = a6
		goto v
	}
b:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 400
	return
c:
	return
m:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a7
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if at&8 != 0 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	au = by * 20
	if au < 1 {
		d = e
		goto a
	}
	i = r
z:
	E = c + i
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if bz != g {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if av == 3016 {
		l = i
		goto d
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(E+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(av)
	U = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bA = Fn3789(m, b+176, b+160)
	a = m.M
	if bA != 0 {
		l = i
		goto d
	}
A:
	aw = i + 20
	if aw < au+r {
		i = aw
		goto z
	}
	d = e
	goto a
d:
	if l == 0 {
		d = e
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = base.F64_add(base.F64_div(base.F64_convert_i32_s(l-bN), float64(20)), float64(1))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	d = base.I32_trunc_sat_f64_s(f)
	goto a
y:
	if at&32 == 0 {
		goto B
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	ax = b + 384
	bB = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*float64)(unsafe.Add(a, uint32(b+224)))
	s = ay + base.I32_trunc_sat_f64_u(b5)
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	F = ay + bC
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+19)))
	t = G & 31
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	aA = int32(1) << (uint(G) % 32)
	if aA < 16 {
		u = bB
		goto f
	}
	if 15 < uint32(t) {
		goto C
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(t) % 32))
D:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto g
	}
	u = base.I32_trunc_sat_f64_s(n)
f:
	H = int32(int64(F) + int64(int32(20)<<(uint(G)%32)))
	if u == 0 {
		goto E
	}
	base.MemoryFill(m, H, int32(0), u)
E:
	if az < 1 {
		goto F
	}
	v = 0
G:
	bE = *(*int32)(unsafe.Add(a, uint32(F+v*20)))
	aB = bE
H:
	j = aB & int32(int64(int32(2)<<(uint(t)%32))+int64(int32(-1)))
	if aA < 32769 {
		goto I
	}
	aC = 2
	aD = H + int32(uint32(j)>>(uint(aC)%32))*20 + j<<(uint(aC)%32)&12
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bF != 0 {
		goto h
	}
	aE = v + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	I = aE
J:
	if I != az {
		v = I
		goto G
	}
F:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(ax))) = W
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = W
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	bI = bH & 223
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(bI)
B:
	aH = c + r
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+19)))
	aI = int32(int64(aH) + int64(int32(20)<<(uint(J)%32)))
	aJ = g
K:
	k = aJ & int32(int64(int32(2)<<(uint(J)%32))+int64(int32(-1)))
	if int32(1)<<(uint(J)%32) < 32769 {
		goto L
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+int32(uint32(k)>>(uint(aK)%32))*20+k<<(uint(aK)%32)&12)))
	K = bJ
M:
	if K == 0 {
		d = e
		goto a
	}
	L = r + -20 + K*20
	N = c + L
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if bL != g {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aL == 3016 {
		l = L
		goto d
	}
	X = int64(*(*uint8)(unsafe.Add(a, uint32(N)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(aL)
	Y = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bM = Fn3789(m, b+208, b+192)
	a = m.M
	if bM != 0 {
		l = L
		goto d
	}
N:
	aJ = k + 1
	goto K
g:
	bD = Fn3685(m, n)
	a = m.M
	u = bD
	goto f
C:
	n = base.F64_convert_i32_s(int32(10) << (uint(t) % 32))
	goto D
O:
	aG = v + 1
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(aG)
	I = aG
	goto J
h:
	aB = j + 1
	goto H
I:
	aF = H + j>>3*20 + j<<1&14
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if bG == 0 {
		goto O
	}
	goto h
L:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aI+k>>3*20+k<<1&14))))
	K = bK
	goto M
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto P
	}
	aM = 2147483647
Q:
	if base.F64_ne(f, f) != 0 {
		goto R
	}
	aN = aM
S:
	d = aN
	goto a
P:
	aM = -2147483648
	goto Q
R:
	aN = 0
	goto S
i:
	bR = *(*int32)(unsafe.Add(a, uint32(c+aW+aQ)+8))
	aX = c + bR + aV*12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 3016 {
		goto b
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(aX+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_s(aY)
	ab = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bS = Fn3789(m, b+144, b+128)
	a = m.M
	if bS != 0 {
		goto b
	}
	d = 0
	goto a
p:
	aV = P + 1
	aW = aP
	goto i
n:
	aU = Fn2051(m, aR, w, g)
	a = m.M
	if aU == 0 {
		d = aO
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[112]))
	aV = aU
	aW = bQ
	goto i
t:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	R = bY
	goto u
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+b0+Q*24)+8))
	a1 = 12
	a2 = c + b2 + 8
	goto x
}
func Fn3786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, t, c, K, u, ay, v, az, b, L, j, N, aA, f, h, aB int32
	var aC, aD, w, aE, k, x, d, aF, aG, aH, O, P, Q, aI, aJ, l int32
	var aK, aL, aM, aN, R, S, y, n, aO, aP, aQ, g, i, aR, aS, aT int32
	var z, aU, o, A, e, aV, aW, aX, T, U, V, aY, aZ, p, a0, a1 int32
	var a2, a3, q, a4, B, W, a5, a6, a7, a8, X, Y, a9, Z, aa, ba int32
	var bb, bc, ab, ac, bd, C, be, bf, bg, D, bh, bi, ad, bj, bk, bl int32
	var bm, bn int32
	var bo float64
	var bp, bq, ae, E, br, bs, af, ag, F, ah, G, ai, aj, r, ak, al int64
	var am, bt, bu, bv, an, H, bw, bx, ao, ap, I, aq, J, ar, as, s int64
	var at, au, av, by, bz, bA, aw int64
	_, _, _, _, _, _ = aC, aK, aN, aS, a0, a3
	ax = m.G0
	t = ax - 16
	m.G0 = t
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bo)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	u = K + c
	ay = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(K+ay)+8))
	az = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if az != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	b = 195
i:
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	j = L << (uint(v) % 32)
	N = int32(int64(j) + int64(int32(4)))
	if uint32(N) < 8193 {
		goto j
	}
	aA = m.G0
	f = aA - 32
	m.G0 = f
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[87]))
	if aB != 0 {
		goto k
	}
	Fn3700(m)
	a = m.M
	goto e
a:
	if v != 0 {
		goto l
	}
	aw = 195
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bn)
	m.G0 = t + 16
	return
h:
	b = 67
	goto i
d:
	a4 = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	W = B + q
	*(*int32)(unsafe.Add(a, uint32(W))) = L
	if j == a4 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B+c)+4))
	base.MemoryCopy(m, W+4, B+a5+12, j)
n:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7+c)+8)) = q
	if c == a6 {
		goto a
	}
	a8 = 0
	X = *(*int32)(unsafe.Add(a, _consts[87]))
	if X == a8 {
		goto a
	}
	Y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(X) {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[114]))
	Z = int32(uint32(c) >> 5)
	aa = a9 + Z&134217472 + Z&224
	bz = *(*int64)(unsafe.Add(a, uint32(aa)))
	bA = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bA^-1) == 0 {
		goto p
	}
o:
	ba = *(*int32)(unsafe.Add(a, _consts[115]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
p:
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = bc + Y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 58 {
		goto a
	}
	if ac == 246 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[116]))
	C = int32(uint32(c) >> 13)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+C))))
	switch be + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto a
	}
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(j)+int64(int32(11))))>>3))+uint32(_consts[88]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[7]))))
	y = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(aO) <= uint32(n) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = n + S
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(n)>>4)))) = uint8(b)
	q = n
	goto d
t:
	q = l
	goto d
u:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	bt = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bt) >> 20)
	aM = *(*int32)(unsafe.Add(a, _consts[91]))
	aN = Fn3670(m, aM, 33562026, f)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = d + k
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	if b == 250 {
		goto w
	}
	O = aG
x:
	if uint32(b) < 196 {
		goto y
	}
	P = O
z:
	if b != 0 {
		goto A
	}
	Q = -2
B:
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(d)>>4)))) = uint8(Q)
	if b != 0 {
		l = d
		goto b
	}
	if k == 0 {
		l = d
		goto b
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aJ+d, aI, k)
	l = d
	goto b
k:
	aC = 0
	bp = *(*int64)(unsafe.Add(a, _consts[92]))
	bq = *(*int64)(unsafe.Add(a, _consts[93]))
	ae = bp + bq
	E = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	br = *(*int64)(unsafe.Add(a, _consts[95]))
	if br < 51 {
		G = E
		goto C
	}
	bs = *(*int64)(unsafe.Add(a, _consts[96]))
	af = bs << 1
	ag = 134217728
	if af < ag {
		goto D
	}
	F = ag
E:
	if E < F {
		goto F
	}
	ah = E
G:
	G = ah
C:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(aj) < uint64(ai) {
		goto H
	}
	r = 0
I:
	ak = 1048576
	if uint64(ak) < uint64(r) {
		goto J
	}
	al = ak
K:
	if uint64(r) < uint64(G) {
		goto L
	}
	am = G
M:
	if ae < am {
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn3719(m, ae)
	a = m.M
N:
	if uint32(h) < 8193 {
		goto O
	}
	aD = Fn3720(m, h, b)
	a = m.M
	l = aD
	goto b
D:
	F = af
	goto E
F:
	ah = F
	goto G
H:
	r = int64(uint64(ai-aj) >> 2)
	goto I
J:
	al = r
	goto K
L:
	am = al
	goto M
O:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[88]))))
	aE = Fn3718(m, w)
	a = m.M
	if aE == 0 {
		goto u
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	x = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aF) <= uint32(d) {
		h = k
		goto e
	}
	goto v
w:
	O = b
	goto x
y:
	P = b
	goto z
A:
	Q = P
	goto B
s:
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	i = S
f:
	aR = *(*int32)(unsafe.Add(a, _consts[87]))
	if aR != 0 {
		goto P
	}
	Fn3700(m)
	a = m.M
	goto f
Q:
	q = p
	goto d
R:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	by = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(by) >> 20)
	a2 = *(*int32)(unsafe.Add(a, _consts[91]))
	a3 = Fn3670(m, a2, 33562026, g)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8]))) = e + o
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[10]))
	if b == 250 {
		goto T
	}
	T = aW
U:
	if uint32(b) < 196 {
		goto V
	}
	U = T
W:
	if b != 0 {
		goto X
	}
	V = -2
Y:
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(e)>>4)))) = uint8(V)
	if b != 0 {
		p = e
		goto c
	}
	if o == 0 {
		p = e
		goto c
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aZ+e, aY, o)
	p = e
	goto c
P:
	aS = 0
	bu = *(*int64)(unsafe.Add(a, _consts[92]))
	bv = *(*int64)(unsafe.Add(a, _consts[93]))
	an = bu + bv
	H = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	bw = *(*int64)(unsafe.Add(a, _consts[95]))
	if bw < 51 {
		J = H
		goto Z
	}
	bx = *(*int64)(unsafe.Add(a, _consts[96]))
	ao = bx << 1
	ap = 134217728
	if ao < ap {
		goto aa
	}
	I = ap
ab:
	if H < I {
		goto ac
	}
	aq = H
ad:
	J = aq
Z:
	ar = 134217728
	as = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(as) < uint64(ar) {
		goto ae
	}
	s = 0
af:
	at = 1048576
	if uint64(at) < uint64(s) {
		goto ag
	}
	au = at
ah:
	if uint64(s) < uint64(J) {
		goto ai
	}
	av = J
aj:
	if an < av {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn3719(m, an)
	a = m.M
ak:
	if uint32(i) < 8193 {
		goto al
	}
	aT = Fn3720(m, i, b)
	a = m.M
	p = aT
	goto c
aa:
	I = ao
	goto ab
ac:
	aq = I
	goto ad
ae:
	s = int64(uint64(ar-as) >> 2)
	goto af
ag:
	au = s
	goto ah
ai:
	av = au
	goto aj
al:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[88]))))
	aU = Fn3718(m, z)
	a = m.M
	if aU == 0 {
		goto R
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[7]))))
	A = z * 12
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	if uint32(aV) <= uint32(e) {
		i = o
		goto f
	}
	goto S
T:
	T = b
	goto U
V:
	U = b
	goto W
X:
	V = U
	goto Y
g:
	bl = 58
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bl)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[117]))
	D = bg + C*12
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if bh&8 == bf {
		ad = C
		goto am
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ad = bi
am:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	bk = base.I32_rem_u_s(c-ad<<13, bj)
	if bk == 0 {
		goto g
	}
	goto a
l:
	aw = 67
	goto m
}
