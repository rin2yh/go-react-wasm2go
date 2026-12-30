package p65

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p64"
	"unsafe"
)

func Fn33(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, P, Q, f, c, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, g, ac, ad, h, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, i, aq, j, ar, as int32
	var d, at, au, av, aw, k, l, ax, ay, n, o, az, aA, p, q, aB int64
	var aC, r, s, aD, aE, t, u, aF, aG, v, w, aH, aI, x, y, aJ int64
	var aK, z, A, aL, aM, B, C, aN, aO, aP, D, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, E, F, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, G, H, bh, bi, I, bj, bk, bl int64
	var bm, bn, J int64
	var e, bo, bp, K, bq float64
	_, _ = R, S
	L = m.G0
	b = L - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+880)) < 131073 {
		goto e
	}
	Fn1427(m, b+880)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = au
	Fn1283(m, b+864, l1, b+624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	Fn3806(m, b+864, b+608, 86328, 1578896)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+864))
	k = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if k != 1 {
		goto h
	}
	if base.F64_eq(e, float64(3)) != 0 {
		goto f
	}
	if base.F64_eq(e, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(e, float64(27)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(5)) != 0 {
		goto d
	}
c:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	Fn405(m, b+672, l1, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2928
	return
a:
	return
g:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	Fn431(m, b+672, l1, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	Fn428(m, b+672, l1, b+192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	i = Fn3804(m, b+176, b+160)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	if i != 0 {
		goto i
	}
	K = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = K
	if i != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aq + l1
	bq = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bq
	I = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	Fn400(m, b+672, l1, b+144, b+128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	Fn3806(m, b+848, b+320, 86568, 1579040)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	Fn414(m, b+672, l1, b+304, b+288)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
l:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a6
	Fn432(m, b+672, l1, b+368)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	Fn431(m, b+672, l1, b+416)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
n:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	Fn3806(m, b+848, b+512, 149152, 1578968)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	ai = Fn3804(m, b+496, b+480)
	a = m.M
	if ai != 0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	Fn431(m, b+672, l1, b+464)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	Fn23(m, b+672, l1, b+560)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
f:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	h = ad + l1
	bp = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bp
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	Fn414(m, b+672, l1, b+32, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn23(m, b+672, l1, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
d:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	ax = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	n = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	T = Fn3804(m, b+592, b+576)
	a = m.M
	if T != 0 {
		goto o
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	az = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	p = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	U = Fn3804(m, b+544, b+528)
	a = m.M
	if U != 0 {
		goto n
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	r = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	V = Fn3804(m, b+448, b+432)
	a = m.M
	if V != 0 {
		goto m
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	t = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	W = Fn3804(m, b+400, b+384)
	a = m.M
	if W != 0 {
		goto l
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	aF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	v = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	X = Fn3804(m, b+352, b+336)
	a = m.M
	if X != 0 {
		goto k
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	x = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	Y = Fn3804(m, b+272, b+256)
	a = m.M
	if Y != 0 {
		goto g
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	z = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	Z = Fn3804(m, b+240, b+224)
	a = m.M
	if Z != 0 {
		goto g
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	B = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	aa = Fn3804(m, b+112, b+96)
	a = m.M
	if aa == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	g = ab + l1
	bo = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bo
	C = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	Fn414(m, b+672, l1, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	f = base.I32_trunc_sat_f64_u(e)
	c = base.I32_wrap_i64(k)
	R = base.B2i32(c != 1)
	if c != 1 {
		goto p
	}
	if f == 3 {
		goto f
	}
p:
	if c != 1 {
		goto q
	}
	if f == 26 {
		goto c
	}
q:
	S = base.B2i32(c != 1)
	if c != 1 {
		goto r
	}
	if f == 27 {
		goto c
	}
r:
	if c != 1 {
		goto d
	}
	if f == 5 {
		goto c
	}
	goto d
i:
	K = float64(0)
	goto j
}
func Fn38(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, ao, z, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT int32
	var c, aU, aV, aW, aX, aY, aZ, a0, g, a1, a2, a3, a4, l, A, t int64
	var a5, a6, a7, a8, n, B, C, a9, ba, bb, bc, bd, d, be, bf, bg int64
	var bh, D, e, bi, bj, bk, bl, E, F, h, bm, bn, bo, bp, bq, br int64
	var bs, bt, G, H, bu, bv, bw, bx, by, bz, bA, bB, I, J, bC, bD int64
	var bE, bF, bG, bH, u, bI, bJ, bK, bL, K, L, v, bM, bN, bO, bP int64
	var bQ, bR, N, i, bS, bT, bU, bV, O, bW, bX, bY, P, bZ, Q, R int64
	var S, b0, b1, b2, T int64
	var b3, j, U, w, p, V, x, y, q, W, X, b4, o, Y, Z, aa float64
	var f, ab, b5, r, ac, ad, b6, ae, af, ag, ah, b7, ai, k, aj, b8 float64
	var s, ak, b9, ca float64
	al = m.G0
	b = al - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+752)) < 131073 {
		goto j
	}
	Fn1427(m, b+752)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ao + l1
	b3 = *(*float64)(unsafe.Add(a, uint32(z)+1384))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(z)+1392)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = b3
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aW
	Fn3806(m, b+720, b+592, 86568, 1261664)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	Fn2471(m, b+2800, b+576, b+560)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = j
	if 1 < uint64(g+-1) {
		goto w
	}
	U = float64(0)
	if base.F64_gt(j, U)|base.F64_lt(j, U) == 1 {
		p = j
		A = g
		goto x
	}
k:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	Fn3806(m, b+2800, b+528, 157128, 1261736)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = w
	if 1 < uint64(l+-1) {
		goto y
	}
	p = w
	A = l
x:
	V = float64(0)
	if base.F64_gt(p, V)|base.F64_lt(p, V) == 1 {
		q = p
		B = A
		goto z
	}
l:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	Fn3806(m, b+2800, b+496, 167744, 1261808)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = y
	if 1 < uint64(n+-1) {
		goto A
	}
	q = y
	B = n
z:
	W = float64(0)
	if base.F64_gt(q, W)|base.F64_lt(q, W) != 1 {
		goto b
	}
	o = q
	d = B
m:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	if 1 < uint64(d+-1) {
		goto B
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto c
	}
	f = o
	e = d
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	if 1 < uint64(e+-1) {
		goto C
	}
	ab = float64(0)
	if base.F64_gt(f, ab)|base.F64_lt(f, ab) != 1 {
		goto d
	}
	r = f
	h = e
e:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	if 1 < uint64(h+-1) {
		goto D
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto f
	}
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bH
	Fn3806(m, b+2800, b+192, 157128, 1262384)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = b6
	if 1 < uint64(u+-1) {
		goto E
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+736))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto h
	}
o:
	v = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	bM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
	if 1 < uint64(v+-1) {
		goto F
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto p
	}
q:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bR
	Fn3806(m, b+2800, b+128, 120784, 1262528)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ai
	k = ai
	i = N
G:
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	if 1 < uint64(i+-1) {
		goto H
	}
	aj = float64(0)
	if base.F64_gt(k, aj)|base.F64_lt(k, aj) != 1 {
		goto i
	}
	s = k
r:
	ak = float64(0)
	if base.F64_gt(s, ak)|base.F64_lt(s, ak) != 1 {
		goto s
	}
t:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2816
	return
a:
	return
b:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bc
	Fn3806(m, b+704, b+464, 121616, 1261880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	o = b4
	d = bd
	goto m
u:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	av = Fn3680(m, b+480)
	a = m.M
	if av != 0 {
		o = X
		d = C
		goto m
	}
	goto b
A:
	if n == 0 {
		goto b
	}
	X = y
	C = n
	goto u
v:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a6
	at = Fn3680(m, b+512)
	a = m.M
	if at == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = x
	X = x
	C = t
	goto u
y:
	if l == 0 {
		goto l
	}
	x = w
	t = l
	goto v
w:
	if g == 0 {
		goto k
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a2
	ar = Fn3680(m, b+544)
	a = m.M
	if ar == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = j
	x = j
	t = g
	goto v
c:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	Fn3806(m, b+2800, b+432, 120784, 1261952)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aa
	f = aa
	e = D
	goto n
B:
	if d == 0 {
		goto c
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	ax = Fn3680(m, b+448)
	a = m.M
	if ax != 0 {
		f = o
		e = d
		goto n
	}
	goto c
d:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	Fn3806(m, b+688, b+400, 3152, 1262024)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 2
	F = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.B2i32(F == 0) == 0 {
		goto I
	}
	r = float64(1)
	h = E
	goto e
C:
	if e == 0 {
		goto d
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	az = Fn3680(m, b+416)
	a = m.M
	if az != 0 {
		r = f
		h = e
		goto e
	}
	goto d
I:
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	r = base.F64_convert_i32_u(base.B2i32(F == 7) & base.B2i32(base.I32_trunc_sat_f64_u(b5) == 0))
	h = E
	goto e
f:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	aC = Fn3786(m, b+368, 149984, 6)
	a = m.M
	if aC == 0 {
		goto J
	}
	bq = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	Fn3806(m, b+672, b+352, 84560, 1262096)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	Fn3806(m, b+656, b+336, 84576, 1262168)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	G = 4685004202546561024
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	bu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	Fn2464(m, b+2800, b+320, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto g
D:
	if h == 0 {
		goto f
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	aB = Fn3680(m, b+384)
	a = m.M
	if aB != 0 {
		goto g
	}
	goto f
J:
	by = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	Fn3806(m, b+672, b+272, 84560, 1262240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	Fn3806(m, b+656, b+256, 84576, 1262312)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	I = 4685010799616327680
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	Fn2464(m, b+2800, b+240, b+224, b+208)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
h:
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	Fn3806(m, b+2800, b+160, 121616, 1262456)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	goto o
E:
	if u == 0 {
		goto h
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	aK = Fn3680(m, b+176)
	a = m.M
	if aK != 0 {
		goto o
	}
	goto h
p:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	k = b7
	i = bP
	goto G
F:
	if v == 0 {
		goto q
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	aM = Fn3680(m, b+144)
	a = m.M
	if aM == 0 {
		goto q
	}
	goto p
s:
	bX = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	Fn3806(m, b+2800, b+64, 84560, 1262672)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b9
	P = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	Fn3806(m, b+2800, b+48, 84576, 1262744)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ca
	Q = 4685018221319815168
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	Fn2464(m, b+2800, b+32, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto t
K:
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	aQ = Fn3680(m, b+96)
	a = m.M
	if aQ != 0 {
		goto t
	}
	goto s
i:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	Fn3806(m, b+2800, b+80, 120480, 1262600)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if base.B2i32(O == 0) == 0 {
		goto L
	}
	s = float64(1)
	goto r
H:
	if i == 0 {
		goto i
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	aO = Fn3680(m, b+112)
	a = m.M
	if aO != 0 {
		goto K
	}
	goto i
L:
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	s = base.F64_convert_i32_u(base.B2i32(O == 7) & base.B2i32(base.I32_trunc_sat_f64_u(b8) == 0))
	goto r
}
func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, b, av, aw, ax, c, ay, az, aA, aB, aC, i, C, aD, j, D int32
	var aE, aF, p, aG, aH, k, E, aI, aJ, q, l, F, aK, aL, r, aM int32
	var aN, G, aO, H, I, aP, aQ, aR, aS, J, aT, K, L, N, aU, O int32
	var P, aV int32
	var d, Q, aW, aX, aY, aZ, a0, R, S, T, a1, a2, U, V, a3, a4 int64
	var a5, a6, W, a7, a8, a9, ba, X, bb, bc, bd, be, Y, Z, bf, bg int64
	var bh, bi, bj, aa, ab, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, h, ac, n, bz, ad, ae, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, o, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, af int64
	var bY, bZ, b0, e, s, ag, t, ah, ai, u, aj, v, w, ak, x, al float64
	var am, b1, b2, y, an, z, b3, ao, b4, b5, ap, g, aq, A, ar, b6 float64
	var f, as, B, at float64
	au = m.G0
	b = au - 2752
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+688)) < 131073 {
		goto h
	}
	Fn1427(m, b+688)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ax + l1
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	Fn3723(m, l1)
	a = m.M
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	bY = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bY
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bZ
	if Q == d {
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	Fn1559(m, b+2736, b+464, 85736, b+448, 1666088, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	b0 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b0
	if R == 0 {
		goto p
	}
	e = base.F64_convert_i32_u(l1)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	Fn1559(m, b+2736, b+432, 85904, b+416, 1666160, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+960)) = uint8(aB)
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+952)) = U
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+928)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+920)) = U
	Fn3723(m, l1)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = s
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V != 1 {
		goto q
	}
	if i != 1 {
		goto b
	}
	if base.F64_ne(ag, s) != 0 {
		goto b
	}
c:
	Fn244(m, l3, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(p)
	ai = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = e
	if uint32(p) < 3 {
		goto r
	}
	Fn3723(m, l1)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ai
s:
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = b3
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto t
	}
	Fn3723(m, l1)
	a = m.M
t:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	ao = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ao
	if ae != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(I)
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = b4
	if uint32(I) < 3 {
		goto u
	}
	Fn3723(m, l1)
	a = m.M
u:
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bA
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b5
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	Fn3806(m, b+608, b+96, 91560, 1666304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	Fn235(m, b+576, l1, b+80, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	Fn2469(m, b+2736, b+48, b+32, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
j:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 2752
	return
a:
	return
d:
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = u
	aj = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if X != 1 {
		goto v
	}
	if k != 1 {
		goto e
	}
	if base.F64_ne(aj, u) != 0 {
		goto e
	}
k:
	Fn244(m, l3, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(q)
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = e
	Y = base.I64_extend_i32_u(q)
	if 2 < uint32(q) {
		ac = Y
		an = v
		goto l
	}
	n = Y
	z = v
m:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	goto s
p:
	Fn3694(m, 42, 85048)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = t
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if W != 1 {
		goto w
	}
	if j != 1 {
		goto d
	}
	if base.F64_ne(ah, t) != 0 {
		goto d
	}
	goto c
q:
	C = base.I32_wrap_i64(V)
	if C&-129 != 67 {
		goto x
	}
	if i&127 == 67 {
		goto y
	}
x:
	if C != i {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ag) != base.I32_trunc_sat_f64_u(s) {
		goto b
	}
	goto c
y:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	aD = Fn3787(m, b+400, b+384)
	a = m.M
	if aD != 0 {
		goto c
	}
	goto b
w:
	D = base.I32_wrap_i64(W)
	if D&-129 != 67 {
		goto z
	}
	if j&127 == 67 {
		goto A
	}
z:
	if D != j {
		goto d
	}
	if base.I32_trunc_sat_f64_u(ah) == base.I32_trunc_sat_f64_u(t) {
		goto c
	}
	goto d
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	aE = Fn3787(m, b+368, b+352)
	a = m.M
	if aE == 0 {
		goto d
	}
	goto c
l:
	Fn3723(m, l1)
	a = m.M
	n = ac
	z = an
	goto m
e:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = e
	w = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = w
	ak = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Z != 1 {
		goto B
	}
	if l != 1 {
		goto f
	}
	if base.F64_ne(ak, w) != 0 {
		goto f
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = e
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	h = bj
	H = c + 9304
C:
	y = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = y
	if uint32(base.I32_wrap_i64(h)) < 3 {
		n = h
		z = y
		goto m
	}
	ac = h
	an = y
	goto l
v:
	E = base.I32_wrap_i64(X)
	if E&-129 != 67 {
		goto D
	}
	if k&127 == 67 {
		goto E
	}
D:
	if E != k {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aj) == base.I32_trunc_sat_f64_u(u) {
		goto k
	}
	goto e
E:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	aI = Fn3787(m, b+336, b+320)
	a = m.M
	if aI == 0 {
		goto e
	}
	goto k
f:
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	aL = Fn3804(m, b+272, b+256)
	a = m.M
	if aL != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r != 33 {
		goto F
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	Fn1896(m, b+528, b+240)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	aM = Fn3786(m, b+224, 26712, 6)
	a = m.M
	x = base.F64_convert_i32_s(aM)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = x
	if base.F64_eq(x, float64(0)) != 0 {
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	Fn3806(m, b+624, b+208, 47120, 1666232)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if G != 33 {
		goto H
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	Fn1896(m, b+512, b+192)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	aO = Fn3786(m, b+176, 26696, 8)
	a = m.M
	am = base.F64_convert_i32_s(aO)
I:
	if base.F64_eq(am, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = e
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	b1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b1
J:
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	h = by
	H = b + 624
	goto C
B:
	F = base.I32_wrap_i64(Z)
	if F&-129 != 67 {
		goto K
	}
	if l&127 == 67 {
		goto L
	}
K:
	if F != l {
		goto f
	}
	if base.I32_trunc_sat_f64_u(ak) == base.I32_trunc_sat_f64_u(w) {
		goto n
	}
	goto f
L:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	aK = Fn3787(m, b+304, b+288)
	a = m.M
	if aK == 0 {
		goto f
	}
	goto n
g:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = e
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b2
	goto J
F:
	x = base.F64_convert_i32_u(base.B2i32(2 < uint32(r&-5)) & base.B2i32(r&-129 != 67))
	goto G
H:
	if G == 6 {
		goto M
	}
	al = float64(0)
N:
	am = al
	goto I
M:
	al = float64(1)
	goto N
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	Fn3806(m, b+672, b+160, 123240, 1666376)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ap
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(J) & 255
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if bR == 1 {
		K = b + 672
		goto O
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	Fn1523(m, b+2736, b+144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	K = b + 2736
O:
	g = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
Q:
	if J&255 == 1 {
		f = ap
		goto R
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	Fn1523(m, b+480, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = b6
R:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
T:
	if P&N == 0 {
		goto j
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	Fn241(m, b+2736, l1, b+112)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto j
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		L = 0
		goto U
	}
	aq = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aq)), g)
	if base.F64_lt(A, float64(0)) != 0 {
		goto V
	}
	ar = A
W:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
U:
	N = L
	goto Q
V:
	ar = base.F64_add(A, aq)
	goto W
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		O = 0
		goto X
	}
	as = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), as)), f)
	if base.F64_lt(B, float64(0)) != 0 {
		goto Y
	}
	at = B
Z:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
X:
	P = O
	goto T
Y:
	at = base.F64_add(B, as)
	goto Z
}
func Fn592(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bd, b, be, bf, u, k, q, v, bg, e, L, bh, N, w, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, O, bs, x, P, Q, bt, r, y int32
	var bu, f, R, bv, S, z, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var T, bG, A, U, V, bH, s, B, bI, g, W, bJ, X, C, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, Y, bU, D, Z, aa, bV, t, E int32
	var bW, h, ab, bX, ac, F, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var ad, b8, G, ae, af, b9, ag, i, ah, ca, cb, cc, cd, ce, cf int32
	var d, ai, j, cg, aj, l, ak, al, am, an, ch, ci, cj, ck, cl, cm int64
	var cn, co, ao, ap, aq, ar, H, as, at, cp, cq, cr, au, cs, av, n int64
	var aw, ax, ay, az, ct, cu, cv, cw, cx, cy, cz, cA, aA, aB, aC, aD int64
	var I, aE, aF, cB, cC, cD, aG, cE, aH, o, aI, aJ, aK, aL, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, aM, aN, aO, aP, J, aQ, aR, cN, cO, cP int64
	var aS, cQ, aT, p, aU, aV, aW, aX, cR, cS, cT, cU, cV, cW, cX, cY int64
	var aY, aZ, a0, a1, K, a2, a3, cZ, c0, c1, a4, c2, c3, c4 int64
	var c, c5, c6, c7, a5, a6, c8, c9, da, db, a7, a8, dc, dd, de, df float64
	var a9, ba, dg, dh, di, dj, bb, bc, dk, dl float64
	bd = m.G0
	b = bd - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(be-(b+896)) < 131073 {
		goto j
	}
	Fn1427(m, b+896)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	k = u + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))))
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c5 = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ai
	cg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	q = b + 688
	v = b + 528
	bg = m.G0
	e = bg - 48
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if L == 6 {
		goto E
	}
	if L != 33 {
		goto F
	}
	bh = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*float64)(unsafe.Add(a, uint32(v)))
	w = N + base.I32_trunc_sat_f64_u(c6)
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if bi == bh {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bj != 0 {
		goto H
	}
G:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aj
b:
	al = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = al
	Fn1891(m, q, e)
	a = m.M
k:
	m.G0 = e + 48
	an = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(an+-1) {
		goto I
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto l
	}
m:
	Fn3694(m, 42, 86776)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
E:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = *(*float64)(unsafe.Add(a, uint32(v)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+base.I32_trunc_sat_f64_u(c7))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[43]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(bn)>>4) & 1)
	goto k
F:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto k
H:
	bk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = *(*int64)(unsafe.Add(a, uint32(N+bk)))
	if l == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = ak
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = ak
		goto b
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
		goto b
	}
	if l&4398046511104 != 0 {
		Fn3675(m, e+32, l)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto b
l:
	Fn1511(m, b+864, 2)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	Fn3806(m, b+848, b+496, 376, 1306016)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	Fn1786(m, b+672, b+480, b+464)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = -536561674208552
	ao = j + -1
	if 3 < uint64(ao) {
		goto f
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto J
	}
	ap = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ap) {
		goto K
	}
	aq = ap
L:
	H = aq
n:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	as = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	cp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	Fn2513(m, b+672, b+448, b+432, b+416, 2, b+656)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+680))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	c9 = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c9
	au = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cs
	r = b + 640
	y = b + 400
	bu = m.G0
	f = bu - 48
	m.G0 = f
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R == 6 {
		goto M
	}
	if R != 33 {
		goto N
	}
	bv = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	da = *(*float64)(unsafe.Add(a, uint32(y)))
	z = S + base.I32_trunc_sat_f64_u(da)
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if bw == bv {
		goto O
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bx != 0 {
		goto P
	}
O:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = av
c:
	ax = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(f))) = ay
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ax
	Fn1891(m, r, f)
	a = m.M
o:
	m.G0 = f + 48
	az = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(az+-1) {
		goto Q
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto p
	}
q:
	Fn3694(m, 42, 86776)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if an == 0 {
		goto m
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	bo = Fn3680(m, b+512)
	a = m.M
	if bo == 0 {
		goto m
	}
	goto l
f:
	H = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto n
J:
	if base.F64_ge(c, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
R:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
S:
	H = base.I64_extend_i32_u(Q) | -2212217395085312
	goto n
K:
	aq = 9221120237041090560
	goto L
r:
	br = 0
	O = Fn3674(m, br, 4)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	x = O + bs
	ar = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(c, float64(0))
	if uint64(ar) < 4294967296 {
		goto T
	}
	P = 2
U:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	Q = O
	goto S
T:
	P = 1
	goto U
M:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	db = *(*float64)(unsafe.Add(a, uint32(y)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(db))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[43]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(bB)>>4) & 1)
	goto o
N:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto o
P:
	by = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = *(*int64)(unsafe.Add(a, uint32(S+by)))
	if n == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = aw
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = aw
		goto c
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		Fn3675(m, f+32, n)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
p:
	Fn1511(m, b+816, 2)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cw
	Fn3806(m, b+800, b+368, 376, 1306088)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cA
	Fn1786(m, b+672, b+352, b+336)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = -536561674180128
	aA = j + -1
	if 3 < uint64(aA) {
		goto g
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto V
	}
	aB = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aB) {
		goto W
	}
	aC = aB
X:
	I = aC
s:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	aE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	Fn2513(m, b+672, b+320, b+304, b+288, 2, b+624)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+672))
	dd = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = dd
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cE
	s = b + 608
	B = b + 272
	bI = m.G0
	g = bI - 48
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if W == 6 {
		goto Y
	}
	if W != 33 {
		goto Z
	}
	bJ = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	de = *(*float64)(unsafe.Add(a, uint32(B)))
	C = X + base.I32_trunc_sat_f64_u(de)
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if bK == bJ {
		goto aa
	}
	bL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bL != 0 {
		goto ab
	}
aa:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aH
d:
	aJ = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(g))) = aK
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aJ
	Fn1891(m, s, g)
	a = m.M
t:
	m.G0 = g + 48
	aL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aL+-1) {
		goto ac
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto u
	}
v:
	Fn3694(m, 42, 86776)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if az == 0 {
		goto q
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cu
	bC = Fn3680(m, b+384)
	a = m.M
	if bC == 0 {
		goto q
	}
	goto p
g:
	I = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
V:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto g
	}
ad:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	V = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
ae:
	I = base.I64_extend_i32_u(V) | -2212217395085312
	goto s
W:
	aC = 9221120237041090560
	goto X
w:
	bF = 0
	T = Fn3674(m, bF, 4)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	A = T + bG
	aD = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(c, float64(0))
	if uint64(aD) < 4294967296 {
		goto af
	}
	U = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = U
	V = T
	goto ae
af:
	U = 1
	goto ag
Y:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	df = *(*float64)(unsafe.Add(a, uint32(B)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+base.I32_trunc_sat_f64_u(df))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[43]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(bP)>>4) & 1)
	goto t
Z:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto t
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o = *(*int64)(unsafe.Add(a, uint32(X+bM)))
	if o == 0 {
		aI = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = aI
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = aI
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn3675(m, g+32, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
u:
	Fn1511(m, b+768, 2)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cI
	Fn3806(m, b+752, b+240, 376, 1306160)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	Fn1786(m, b+672, b+224, b+208)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = -536561674180112
	aM = j + -1
	if 3 < uint64(aM) {
		goto h
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ah
	}
	aN = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aN) {
		goto ai
	}
	aO = aN
aj:
	J = aO
x:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	cN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn2513(m, b+672, b+192, b+176, b+160, 2, b+592)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	dg = *(*float64)(unsafe.Add(a, uint32(b)+672))
	dh = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dh
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	t = b + 576
	E = b + 144
	bW = m.G0
	h = bW - 48
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ab == 6 {
		goto ak
	}
	if ab != 33 {
		goto al
	}
	bX = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	di = *(*float64)(unsafe.Add(a, uint32(E)))
	F = ac + base.I32_trunc_sat_f64_u(di)
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if bY == bX {
		goto am
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bZ != 0 {
		goto an
	}
am:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aT
e:
	aV = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(h))) = aW
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aV
	Fn1891(m, t, h)
	a = m.M
y:
	m.G0 = h + 48
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aX+-1) {
		goto ao
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto z
	}
A:
	Fn3694(m, 42, 86776)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if aL == 0 {
		goto v
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	bQ = Fn3680(m, b+256)
	a = m.M
	if bQ == 0 {
		goto v
	}
	goto u
h:
	J = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto x
ah:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto h
	}
ap:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
aq:
	J = base.I64_extend_i32_u(aa) | -2212217395085312
	goto x
ai:
	aO = 9221120237041090560
	goto aj
B:
	bT = 0
	Y = Fn3674(m, bT, 4)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Y + bU
	aP = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(c, float64(0))
	if uint64(aP) < 4294967296 {
		goto ar
	}
	Z = 2
as:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Z
	aa = Y
	goto aq
ar:
	Z = 1
	goto as
ak:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	dj = *(*float64)(unsafe.Add(a, uint32(E)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+base.I32_trunc_sat_f64_u(dj))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[43]))))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(int32(uint32(b3)>>4) & 1)
	goto y
al:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto y
an:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int64)(unsafe.Add(a, uint32(ac+b0)))
	if p == 0 {
		aU = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = aU
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = aU
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		Fn3675(m, h+32, p)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
z:
	Fn1511(m, b+720, 2)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	Fn3806(m, b+704, b+112, 376, 1306232)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	Fn1786(m, b+672, b+96, b+80)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = -536561674180104
	aY = j + -1
	if 3 < uint64(aY) {
		goto i
	}
	switch base.I32_wrap_i64(aY) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto at
	}
	aZ = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aZ) {
		goto au
	}
	a0 = aZ
av:
	K = a0
C:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn2513(m, b+672, b+64, b+48, b+32, 2, b+560)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+672))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	ag = 5
	Fn1511(m, l0, ag)
	a = m.M
	dl = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = u + base.I32_trunc_sat_f64_u(dl)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cD)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(c1)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = c8
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dc
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = dg
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = dk
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	if ah != 0 {
		goto aw
	}
	ca = Fn3774(m, 174608)
	a = m.M
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ca)
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn2020(m, b+672, b+16, 1069496, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ax:
	m.G0 = b + 2944
	return
ao:
	if aX == 0 {
		goto A
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	b4 = Fn3680(m, b+128)
	a = m.M
	if b4 == 0 {
		goto A
	}
	goto z
i:
	K = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto C
at:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	af = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
az:
	K = base.I64_extend_i32_u(af) | -2212217395085312
	goto C
au:
	a0 = 9221120237041090560
	goto av
D:
	b7 = 0
	ad = Fn3674(m, b7, 4)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ad + b8
	a1 = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(c, float64(0))
	if uint64(a1) < 4294967296 {
		goto aA
	}
	ae = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ae
	af = ad
	goto az
aA:
	ae = 1
	goto aB
aw:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ah)
	goto ax
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, j, W, X, k, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, l, n, o, d, p, q, aB, aC int32
	var c, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, r, s, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, g, a3, a4 int64
	var a5, a6, a7, a8, a9, h, ba, bb, bc, bd, be, bf, bg, i, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, t, bs, bt, bu, bv, bw, bx int64
	var by, u, v, bz, bA, bB, bC, bD, bE, w, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var x, b1, b2, b3 int64
	var y, z, f, A, B, C, D, E, F, G, H, I, J, K, L, b4 float64
	var N, O, P, b5, b6, b7, b8, e, b9, ca, cb float64
	Q = m.G0
	b = Q - 2864
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+784)) < 131073 {
		goto f
	}
	Fn1427(m, b+784)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	Fn3806(m, b+768, b+576, 156784, 1480904)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	Fn3806(m, b+752, b+560, 156808, 1480976)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	Fn3806(m, b+2848, b+544, 206464, 1481048)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	j = Fn3786(m, b+528, 206480, 8)
	a = m.M
	if j != 0 {
		k = j
		goto m
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	Fn3806(m, b+736, b+512, 206464, 1481120)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	X = Fn3786(m, b+496, 206496, 5)
	a = m.M
	k = X
m:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	y = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = y
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	Fn3806(m, b+720, b+480, 114280, 1481192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aU
	Z = Fn3786(m, b+464, 172576, 4)
	a = m.M
	if Z != 0 {
		goto n
	}
	f = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = f
	A = float64(0)
	if base.F64_gt(f, A)|base.F64_lt(f, A) != 0 {
		goto p
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a0
	Fn3806(m, b+688, b+416, 94472, 1481336)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a2
	ad = Fn3786(m, b+400, 172576, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	if ad != 0 {
		goto q
	}
	B = float64(1)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = B
p:
	g = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
	if 1 < uint64(g+-1) {
		goto s
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+704))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
g:
	h = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	if 1 < uint64(h+-1) {
		goto t
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+688))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto d
	}
h:
	i = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bh
	if 1 < uint64(i+-1) {
		goto u
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+672))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto e
	}
i:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn3806(m, b+624, b+240, 107544, 1481624)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 0
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = t
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bs != t {
		goto v
	}
	L = float64(0)
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ge(b4, L) == 0 {
		e = L
		goto b
	}
w:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	Fn3806(m, b+2848, b+192, 107568, 1481696)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = N
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = v
	if u != v {
		goto x
	}
	O = float64(0)
	if base.F64_ge(N, O) == 0 {
		e = O
		goto b
	}
y:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	Fn3806(m, b+2848, b+144, 107584, 1481768)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	Fn3806(m, l0, b+128, 198048, 1481840)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = P
	if w != 1 {
		goto j
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bH != 1 {
		goto j
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_le(P, b5) != 0 {
		goto k
	}
	e = float64(0)
b:
	n = 4
	Fn1511(m, b+2848, n)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = o + base.I32_trunc_sat_f64_u(b9)
	ca = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ca
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = y
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bZ)
	p = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	cb = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cb
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	if q != 0 {
		goto z
	}
	aB = Fn3774(m, 206560)
	a = m.M
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aB)
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn2020(m, b+2848, b+16, 1080728, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
A:
	m.G0 = b + 2864
	return
a:
	return
n:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	Fn3806(m, b+704, b+448, 111760, 1481264)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aY
	ab = Fn3786(m, b+432, 206512, 7)
	a = m.M
	if ab != 0 {
		goto B
	}
	z = float64(1)
C:
	f = z
	goto o
B:
	z = float64(0)
	goto C
q:
	B = float64(0)
	goto r
c:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	Fn3806(m, b+672, b+368, 111704, 1481408)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ag = Fn3786(m, b+352, 172576, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	if ag != 0 {
		goto D
	}
	E = float64(1)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = E
	goto g
s:
	if g == 0 {
		goto c
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	ae = Fn3680(m, b+384)
	a = m.M
	if ae != 0 {
		goto g
	}
	goto c
D:
	E = float64(0)
	goto E
d:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	Fn3806(m, b+656, b+320, 111704, 1481480)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	aj = Fn3786(m, b+304, 172576, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	if aj != 0 {
		goto F
	}
	H = float64(1)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = H
	goto h
t:
	if h == 0 {
		goto d
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	ah = Fn3680(m, b+336)
	a = m.M
	if ah != 0 {
		goto h
	}
	goto d
F:
	H = float64(0)
	goto G
e:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	Fn3806(m, b+640, b+272, 111208, 1481552)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	am = Fn3786(m, b+256, 206528, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	if am != 0 {
		goto H
	}
	K = float64(1)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = K
	goto i
u:
	if i == 0 {
		goto e
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	ak = Fn3680(m, b+288)
	a = m.M
	if ak != 0 {
		goto i
	}
	goto e
H:
	K = float64(0)
	goto I
v:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	ao = Fn3800(m, b+224, b+208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao <= 0 {
		goto w
	}
	e = float64(0)
	goto b
x:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	ar = Fn3800(m, b+176, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar <= 0 {
		goto y
	}
	e = float64(0)
	goto b
k:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	Fn3806(m, b+2848, b+80, 107560, 1481912)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*float64)(unsafe.Add(a, uint32(l0))) = b6
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	Fn3806(m, b+608, b+64, 206536, 1481984)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bR != 1 {
		goto l
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bS != 1 {
		goto l
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	l = base.F64_le(b7, b8)
J:
	e = base.F64_convert_i32_u(l)
	goto b
j:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	av = Fn3800(m, b+112, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto k
	}
	e = float64(0)
	goto b
l:
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	az = Fn3800(m, b+48, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = base.B2i32(az < 1)
	goto J
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto A
}
func Fn922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, b, al, am, g, e, an, x, ao, ap, aq, ar, as, y, o, z int32
	var h, A, p, at, au, av, B, aw, ax, ay, az, aA, j, C, aB, aC int32
	var D, E, aD, aE, k, F, aF, G, H, q, aG, I, l, aH, aI, aJ int32
	var J, r, aK, aL, aM, aN, aO, aP int32
	var c, K, aQ, aR, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, L, N, bd, O, be, bf int64
	var bg, P, Q, s, bh, bi, bj, bk, bl, bm, R, S, bn, bo, bp, bq int64
	var br, bs, t, bt, bu, bv, bw, bx, T, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, U, V, W, X, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, Y, Z, bU, bV, bW, bX, bY, bZ, aa int64
	var ab, ac, d, f, ad, b0, ae, u, v, af, ag, w, ah, ai, n, aj float64
	var b1, b2 float64
	ak = m.G0
	b = ak - 2832
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+752)) < 131073 {
		goto j
	}
	Fn1427(m, b+752)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	e = g + l1
	ab = base.F64_convert_i32_u(l1)
	ac = float64(0)
	d = ac
	f = ac
p:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = f
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	x = g + an
	K = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	ad = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ad
	if K != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ad))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ao)
r:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aS != 1 {
		goto s
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_lt(f, b0) != 0 {
		goto k
	}
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	J = g + aJ
	aj = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aj
	r = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(r)
	if r != 72 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aj))
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	Fn1677(m, b+2816, b+464, b+448, b+432)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
v:
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	Fn3806(m, b+2816, b+416, 162696, 1251296)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = b1
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	Fn2464(m, b+2816, b+400, b+384, b+368)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto w
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
x:
	m.G0 = b + 2832
	return
a:
	return
q:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	Fn2465(m, b+688, b+544)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto r
k:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = f
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	y = g + as
	o = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[46]))))
	ae = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(o)
	if o != 72 {
		goto y
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(f)
z:
	if 2147483646 < uint32(h) {
		goto m
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto m
	}
	A = base.I32_trunc_sat_f64_u(ae)
	p = g + A
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(at) <= uint32(h) {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(au) <= uint32(h) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+av+h<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = i
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bd
	if base.I32_wrap_i64(N) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(A)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	Fn2157(m, b+608, b+256, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
B:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn3806(m, b+2816, b+240, 149368, 1251008)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = v
	if s != 1 {
		goto C
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(u, v) != 0 {
		goto g
	}
b:
	T = 37
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(G)
	H = g + G
	q = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[46]))))
	ai = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = d
	if q == 72 {
		goto D
	}
	if q != 0 {
		goto E
	}
	Fn3694(m, 42, 85048)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	aq = Fn3800(m, b+528, b+512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto t
	}
	goto k
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = L
	goto e
y:
	if o&127 != 67 {
		goto F
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	Fn1679(m, b+2816, b+320, b+304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a6
	goto f
l:
	if base.F64_gt(f, float64(0)) != 0 {
		goto G
	}
	z = 0
H:
	h = z
	goto z
G:
	z = -1
	goto H
m:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	Fn2471(m, b+624, b+288, b+272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
A:
	if i&4398046511104 != 0 {
		B = b + 2816
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
F:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	Fn2471(m, b+2816, b+352, b+336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	goto f
c:
	d = n
	f = base.F64_add(f, float64(1))
	goto p
g:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	Fn3806(m, b+656, b+192, 149392, 1251080)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+656))
	S = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if S != 1 {
		goto I
	}
	if R != 1 {
		goto b
	}
	if base.F64_eq(ag, af) != 0 {
		goto h
	}
	goto b
C:
	C = base.I32_wrap_i64(s)
	if C&-129 != 67 {
		goto J
	}
	if j&127 == 67 {
		goto K
	}
J:
	if C != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(v) {
		goto g
	}
	goto b
K:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	aB = Fn3787(m, b+224, b+208)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto g
h:
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	Fn3806(m, b+2816, b+144, 149408, 1251152)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ab
	w = *(*float64)(unsafe.Add(a, uint32(e)+24))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = w
	ah = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if t != 1 {
		goto L
	}
	if k != 1 {
		goto b
	}
	if base.F64_ne(ah, w) != 0 {
		goto b
	}
	n = d
	goto c
I:
	D = base.I32_wrap_i64(R)
	E = base.I32_wrap_i64(S)
	if E&-129 != 67 {
		goto M
	}
	if D&-129 == 67 {
		goto N
	}
M:
	if E != D {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ag) == base.I32_trunc_sat_f64_u(af) {
		goto h
	}
	goto b
N:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	aD = Fn3787(m, b+176, b+160)
	a = m.M
	if aD == 0 {
		goto b
	}
	goto h
L:
	F = base.I32_wrap_i64(t)
	if F&-129 != 67 {
		goto O
	}
	if k&127 == 67 {
		goto P
	}
O:
	if F != k {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ah) != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	n = d
	goto c
P:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	aF = Fn3787(m, b+128, b+112)
	a = m.M
	if aF != 0 {
		n = d
		goto c
	}
	goto b
i:
	n = base.F64_add(d, float64(1))
	goto c
E:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn1764(m, b+2816, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto i
D:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto n
	}
	l = base.I32_trunc_sat_f64_u(d)
Q:
	if 2147483646 < uint32(l) {
		goto o
	}
	if base.F64_ne(d, base.F64_convert_i32_u(l)) != 0 {
		goto o
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	Fn3771(m, base.I32_trunc_sat_f64_u(ai), l, b+48)
	a = m.M
	goto i
n:
	if base.F64_gt(d, float64(0)) != 0 {
		goto R
	}
	I = 0
S:
	l = I
	goto Q
R:
	I = -1
	goto S
o:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	Fn1764(m, b+2816, b+96, b+80, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
T:
	Fn3694(m, 42, 85048)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	if r == 0 {
		goto T
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	Fn1559(m, b+2816, b+496, 352, b+480, 1251224, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto v
w:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto x
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, al, b, y, j, h, z, am, an, ao, ap, c, aq, d, A, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, B, C, aB, aC, D, n, o int32
	var i, E, aD, aE, F, aF, G, aG, H, I, e, f, J, aH, aI, aJ int32
	var k, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, K, L, p, N int32
	var O, aV, q, aW, aX, aY int32
	var g, P, aZ, a0, a1, a2, a3, Q, R, a4, a5, S, a6, a7, a8, a9 int64
	var r, ba, bb, bc, bd, be, s, t, T, U, bf, bg, bh, bi, V, W int64
	var X, Y, bj, bk, bl, bm, Z, aa, bn, bo, bp, bq, u, v, ab, ac int64
	var ad, ae, br, bs, bt, bu, bv, bw, w, bx, by, bz, bA, bB, bC int64
	var af, ag, ah, ai, bD, bE, aj, ak, x float64
	_, _, _, _, _, _ = aA, aC, aD, aK, aM, aO
	l = 0
	al = m.G0
	b = al - 2768
	m.G0 = b
	y = -1
	j = l
	h = l
	z = l
n:
	if y == 1 {
		e = j
		f = h
		J = z
		goto g
	}
	if 33030144 <= uint32(b+704) {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+704)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = h
	Fn1427(m, b+704)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = j
	ao = Fn1861(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ao)
	c = b + 696
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	Fn3806(m, b+672, b+392, 84088, 1079144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = b + 680
	A = *(*int32)(unsafe.Add(a, uint32(b)+680))
	switch A {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 33:
		goto u
	case 67:
		goto i
	default:
	}
	if A == 195 {
		goto i
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673071752606121984
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	ar = Fn3786(m, b+360, 536, 9)
	a = m.M
	if ar == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2768
	return
d:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = x
	bB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	goto c
e:
	x = float64(0)
	goto d
w:
	if aT == 0 {
		goto e
	}
	x = float64(1)
	goto d
a:
	aU = int32(m.ExcTag)
	bA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aU == 0 {
		goto x
	}
	m.ExcPending = 1
y:
	return
g:
	if J != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l1)
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	Fn3806(m, b+496, b+88, 202624, 1459448)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = e
	bj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	bk = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	Fn2464(m, b+608, b+72, b+56, b+40)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aJ + l1
	bD = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(k)+968)) = bD
	Z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(k)+976)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	Fn3723(m, l1)
	a = m.M
A:
	bE = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(k)+984)) = bE
	aa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(k)+992)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	Fn3723(m, l1)
	a = m.M
B:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = aL + -1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = e
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	Fn3806(m, b+416, b+24, 202696, 1459664)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	bx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bx
	if 1 < uint64(w+-1) {
		goto D
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto e
	}
	x = float64(1)
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4658498825491578880
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	Fn1896(m, b+656, b+376)
	a = m.M
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680518744861048832
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4673067354559610880
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4647925921678884864
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4680517645349421056
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4641803840935428096
	goto b
v:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	R = 4680514896570351616
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	Fn1978(m, b+640, b+344, 1159059753)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	Fn3806(m, b+688, b+328, 202408, 1459160)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(S+-1) {
		goto E
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	Fn3806(m, b+560, b+296, 202424, 1459232)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	if 1 < uint64(r+-1) {
		goto F
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto f
	}
G:
	aA = 0
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	C = B + 1
	*(*int32)(unsafe.Add(a, _consts[48])) = C
	aB = *(*int32)(unsafe.Add(a, _consts[49]))
	if B < aB {
		G = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	aC = 0
	D = *(*int32)(unsafe.Add(a, _consts[48]))
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	if D <= n {
		E = n
		goto H
	}
	o = n
I:
	if o != 0 {
		goto J
	}
	i = 8
K:
	if i < D {
		o = i
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = i
	E = i
H:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[50]))
	F = Fn1423(m, aE, E*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = F
	if F != 0 {
		goto L
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
E:
	if S == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	au = Fn3680(m, b+312)
	a = m.M
	if au == 0 {
		goto k
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	bd = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	Fn3806(m, b+544, b+264, 84560, 1459304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	Fn3806(m, b+624, b+248, 84576, 1459376)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	U = 4686196073151070208
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	Fn2464(m, b+512, b+232, b+216, b+200)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
F:
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	aw = Fn3680(m, b+280)
	a = m.M
	if aw != 0 {
		goto G
	}
	goto f
l:
	aG = *(*int32)(unsafe.Add(a, _consts[50]))
	H = aG + G*164 + -164
	I = b + 412
	if I == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	e = c
	f = d
	J = 0
	goto g
L:
	aF = *(*int32)(unsafe.Add(a, _consts[48]))
	G = aF
	goto l
J:
	i = o << 1
	goto K
M:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = aN + -1
	bn = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	aO = 8
	bo = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = e
	bp = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	Fn3806(m, b+480, b+184, 84560, 1459520)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn3806(m, b+464, b+168, 84576, 1459592)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ad
	ae = 4686202670220836864
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	Fn2469(m, b+432, b+152, b+136, b+120, b+104)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto C
D:
	if w == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2764)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2760)) = f
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	aT = Fn3680(m, b+8)
	a = m.M
	goto w
x:
	K = int32(bA)
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	N = b + 412
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if O == 0 {
		goto m
	}
	if N == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if aV == N {
		goto N
	}
	q = 0
O:
	if q != 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(b)+2764))
		aX = *(*int32)(unsafe.Add(a, uint32(b)+2760))
		y = q
		j = aW
		h = aX
		z = L
		goto n
	}
	Fn21(m, p, L)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	q = O
	goto O
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Z, b, aa, ab, h, g, e, i, ac, ad, t, ae, af, ag, u, ah int32
	var j, ai, aj, k, ak, l, al, am, an, v, ao, ap, aq, w, ar, as int32
	var x, n, at, au, y, o, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var c, z, A, aE, aF, B, C, aG, aH, D, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, E, F, G, aT, aU, H, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, I, J, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, K, L, N, bh, bi, O, P, bj, bk, bl, bm, bn, p int64
	var bo, bp, bq, q, br, bs, bt, Q, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, R int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca int64
	var f, cb, cc, cd, S, ce, cf, T, cg, ch, U, ci, r, cj, s, V float64
	var W, X, Y, d float64
	Z = m.G0
	b = Z - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+1072)) < 131073 {
		goto h
	}
	Fn1427(m, b+1072)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	f = float64(0)
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h|128 != 195 {
		d = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = g + base.I32_trunc_sat_f64_u(cb)
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	switch base.I32_rotl(i+-7, int32(31)) {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto e
	default:
		d = f
	case 5:
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 3120
	return
a:
	return
j:
	Fn3694(m, 42, 87936)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = float64(1)
	goto b
l:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	Fn2481(m, b+976, b+176, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(R+-1) {
		goto p
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+976))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto d
	}
m:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	Fn1185(m, b+960, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	Fn2484(m, b+864, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto k
q:
	bo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	Fn3806(m, b+864, b+432, 138176, 1228328)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bq
	cj = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cj
	y = g + l1
	s = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = s
	o = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))))
	q = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	if o == 0 {
		goto j
	}
	if o != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto j
	}
r:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	br = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bt
	Fn2481(m, b+992, b+416, b+400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(Q+-1) {
		goto s
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+992))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto f
	}
n:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	Fn1185(m, b+976, l1, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	Fn2484(m, b+864, b+272, b+256, b+240)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
c:
	if h != 195 {
		goto t
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	w = ap
u:
	if w != 103 {
		d = f
		goto b
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = O
	P = 4684609752750096384
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = P
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	ar = Fn3787(m, b+224, b+208)
	a = m.M
	if ar == 0 {
		d = f
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	Fn3806(m, b+864, b+192, 138176, 1228400)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bn
	ci = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ci
	x = g + l1
	r = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = r
	n = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[56]))))
	p = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = p
	if n == 0 {
		goto v
	}
	if n != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto l
	}
v:
	Fn3694(m, 42, 87936)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h != 195 {
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	v = am
x:
	if v != 112 {
		goto y
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	N = 4684557800825683968
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = N
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	ao = Fn3787(m, b+464, b+448)
	a = m.M
	if ao != 0 {
		goto q
	}
y:
	if i != 17 {
		d = f
		goto b
	}
	goto c
g:
	switch i + -11 {
	case 0:
		goto e
	default:
		d = f
		goto b
	case 6:
		goto c
	}
z:
	l = g + l1
	cg = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cg
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = J
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	Fn1185(m, b+1024, l1, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[57]))) = ch
	K = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))) = uint8(K)
	U = float64(1)
	if uint32(base.I32_wrap_i64(K)) < 3 {
		d = U
		goto b
	}
	Fn3723(m, l1)
	a = m.M
	d = U
	goto b
A:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	G = 4684568795941961728
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	aj = Fn3787(m, b+592, b+576)
	a = m.M
	if aj == 0 {
		goto g
	}
	k = g + l1
	ce = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ce
	H = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = H
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a5
	Fn1185(m, b+1024, l1, b+560, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[59]))) = cf
	I = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[60]))) = uint8(I)
	T = float64(1)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		d = T
		goto b
	}
	Fn3723(m, l1)
	a = m.M
	d = T
	goto b
B:
	j = g + l1
	cc = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cc
	D = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = D
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	Fn1185(m, b+1024, l1, b+816, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))) = cd
	E = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))) = uint8(E)
	S = float64(1)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		d = S
		goto b
	}
	Fn3723(m, l1)
	a = m.M
	d = S
	goto b
i:
	if h != 195 {
		goto C
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	u = af
D:
	switch u&65535 + -100 {
	case 0:
		goto A
	default:
		goto g
	case 9:
		goto E
	}
o:
	if h != 195 {
		goto F
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	t = ac
G:
	if t != 102 {
		goto H
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = z
	A = 4684564397895450624
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = A
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = z
	ae = Fn3787(m, b+848, b+832)
	a = m.M
	if ae != 0 {
		goto B
	}
H:
	switch i + -9 {
	case 0:
		goto i
	default:
		d = f
		goto b
	case 2:
		goto e
	case 8:
		goto c
	}
F:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	t = ad
	goto G
C:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	u = ag
	goto D
E:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	C = 4684569895453589504
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = B
	ah = Fn3787(m, b+720, b+704)
	a = m.M
	if ah != 0 {
		goto z
	}
	goto g
w:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	v = an
	goto x
t:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	w = aq
	goto u
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 0
	goto n
s:
	if Q == 0 {
		goto f
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	aw = Fn3680(m, b+384)
	a = m.M
	if aw != 0 {
		goto n
	}
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 0
	goto m
p:
	if R == 0 {
		goto d
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	aA = Fn3680(m, b+144)
	a = m.M
	if aA != 0 {
		goto m
	}
	goto d
	goto d
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var Z, a, aa, ab, ac, ad, ae, g, d, af, ag, h, ah, ai, aj, ak int32
	var i, al, am, an, ao, ap, aq, ar, as, at, j, au, av, aw, k, ax int32
	var ay, az, aA, aB, aC, l, aD, aE int32
	var c, n, aF, aG, o, p, q, aH, aI, r, aJ, aK, s, t, u, aL int64
	var aM, aN, aO, v, aP, aQ, w, aR, aS, aT, aU, aV, aW, x, aX, aY int64
	var y, aZ, a0, z, a1, a2, A, B, C, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, e, D, E, bb, bc, F, bd, be, G, H, I, J, K, L, N int64
	var bf, bg, O, bh, bi, P, bj, bk, Q, R, bl, bm, S, bn, bo, bp int64
	var bq, br, bs, T, bt, bu, U, bv, bw, V, bx, by, W, bz, bA, bB int64
	var bC, bD, X, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, Y, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 float64
	var b1 float64
	_ = af
	Z = m.G0
	a = Z - 3168
	m.G0 = a
	if 33030144 <= uint32(a+1120) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aa-(a+1120)) < 131073 {
		goto g
	}
	Fn1427(m, a+1120)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	n = int64(*(*uint32)(unsafe.Add(b, uint32(l1)+8)))
	if n != 72 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(b, _consts[1]))
	bN = *(*float64)(unsafe.Add(b, uint32(l1)))
	ad = *(*int32)(unsafe.Add(b, uint32(ac+base.I32_trunc_sat_f64_u(bN))))
	f = base.F64_convert_i32_u(ad)
s:
	if base.F64_eq(f, float64(0)) != 0 {
		goto h
	}
	if base.F64_eq(f, float64(1)) != 0 {
		goto i
	}
	if base.F64_eq(f, float64(2)) != 0 {
		goto j
	}
k:
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = D
	E = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e
	bb = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = e
	Fn2467(m, a+1104, a+672, a+656, a+640)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if aq != 72 {
		goto t
	}
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = F
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = be
	G = 4680844200302870528
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = F
	Fn1660(m, a+1088, a+560, a+544)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	j = *(*int32)(unsafe.Add(b, uint32(a)+1096))
	if j < 6 {
		goto c
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bU) == 0) != 0 {
		goto c
	}
	if j|128 == 195 {
		goto c
	}
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = O
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bi
	P = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = O
	Fn1765(m, a+1072, a+528, a+512)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
v:
	Q = 4680844200302870528
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = R
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = R
	Fn1710(m, a+944, a+496, a+480)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = S
	bn = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bn
	if S != 1 {
		goto l
	}
	bo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if bo != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	bV = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	bW = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_add(bV, bW)
d:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bw
w:
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = V
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = by
	W = 4677078372977737728
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = V
	Fn1710(m, a+1008, a+400, a+384)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if n != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	az = *(*int32)(unsafe.Add(b, _consts[1]))
	bY = *(*float64)(unsafe.Add(b, uint32(l1)))
	aA = *(*int32)(unsafe.Add(b, uint32(az+base.I32_trunc_sat_f64_u(bY))))
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(aA)
	l = a + 992
m:
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = X
	bZ = *(*float64)(unsafe.Add(b, uint32(l)))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_add(bZ, float64(-1))
	bE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = X
	Fn2471(m, a+960, a+336, a+320)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if bH != 1 {
		goto n
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if bI != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+960))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(b0, b1)
b:
	m.G0 = a + 3168
	return
a:
	return
o:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = v
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aQ
	w = 4677078372977737728
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = v
	Fn1710(m, a+1072, a+208, a+192)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if aR != 1 {
		goto p
	}
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aS != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = 1
	bP = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	bQ = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_add(bP, bQ)
e:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a0
y:
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = z
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a2
	A = 4677078372977737728
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	Fn1710(m, a+1024, a+112, a+96)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = C
	a3 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = B
	Fn2471(m, a+1008, a+80, a+64)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if a5 != 1 {
		goto q
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if a6 != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	bS = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	bT = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(bS, bT)
	goto b
f:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aO
	goto o
i:
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = t
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = u
	aL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aM
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn2471(m, l0, a+16, a)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
j:
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = p
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = q
	aH = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	Fn2471(m, a+1104, a+272, a+256)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if h < 6 {
		goto f
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bO) == 0) != 0 {
		goto f
	}
	if h|128 == 195 {
		goto f
	}
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = r
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aK
	s = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	Fn1765(m, a+1088, a+240, a+224)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto o
z:
	g = base.I32_trunc_sat_f64_u(Y)
	d = base.I32_wrap_i64(o)
	af = base.B2i32(d != 1)
	if d != 1 {
		goto A
	}
	if g == 0 {
		goto h
	}
A:
	if d != 1 {
		goto B
	}
	if g == 1 {
		goto i
	}
B:
	if d != 1 {
		goto k
	}
	if g != 2 {
		goto k
	}
	goto j
r:
	aF = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aG
	Fn2465(m, a+944, a+688)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+944))
	o = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if o != 1 {
		goto z
	}
	f = Y
	goto s
p:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aW
	Fn1974(m, a+1056, a+176, a+160)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+1064))
	if i < 6 {
		goto e
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bR) == 0) != 0 {
		goto e
	}
	if i|128 == 195 {
		goto e
	}
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = x
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aY
	y = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn1765(m, a+1040, a+144, a+128)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto y
q:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ba
	Fn1974(m, l0, a+48, a+32)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
t:
	H = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = H
	Fn3806(m, a+1056, a+624, 48888, 1688264)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = 4680844200302870528
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = L
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bg
	Fn2464(m, a+1088, a+608, a+592, a+576)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto u
c:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bk
	goto v
l:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bs
	Fn1974(m, a+1040, a+464, a+448)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+1048))
	if k < 6 {
		goto d
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bX) == 0) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = T
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bu
	U = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = T
	Fn1765(m, a+1024, a+432, a+416)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto w
x:
	bz = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bA
	Fn2465(m, a+992, a+368)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if bB == 1 {
		l = a + 992
		goto m
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bD
	Fn1523(m, a+944, a+352)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = a + 944
	goto m
n:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bM
	Fn1974(m, l0, a+304, a+288)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var T, a, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, k, l, n, al, am, an, ao, ap, o, p, aq, ar, as int32
	var q, at, au, r, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var c, aE, aF, s, aG, aH, aI, aJ, aK, aL, aM, aN, t, aO, aP, e int64
	var aQ, aR, aS, aT, aU, u, aV, aW, aX, aY, aZ, a0, v, a1, a2, a3 int64
	var a4, a5, w, x, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, y, bl, bm, bn, z, bo, bp, bq, br, bs, bt, bu, A int64
	var B, C, D, bv, bw, bx, by, bz, bA, E, bB, bC, F, bD, bE, bF int64
	var f, bG, bH, bI, bJ, bK, bL, bM, g, h, bN, bO, G, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, i, H, I, J, K, L, b6, d, N, j, O, b7 float64
	var P, Q, b8, R, b9, S, ca, cb, cc float64
	T = m.G0
	a = T - 2656
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto k
	}
	U = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(U-(a+608)) < 131073 {
		goto k
	}
	Fn1427(m, a+608)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	aE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aF
l:
	s = int64(*(*uint32)(unsafe.Add(b, uint32(a)+600)))
	if s != 7 {
		goto q
	}
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		goto d
	}
q:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aH
	Fn3806(m, a+528, a+512, 86328, 1562120)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if aI != 1 {
		goto m
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if base.F64_ne(b3, float64(13)) != 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aK
	Fn3806(m, a+576, a+496, 149152, 1562192)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(a)+584))
	if Y != 7 {
		goto r
	}
	b4 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.I32_trunc_sat_f64_u(b4) == 0 {
		goto b
	}
r:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aM
	Fn3806(m, a+528, a+480, 155488, 1562264)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aN
	t = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 2
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	i = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(t) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(b5) == 0))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = i
	H = float64(0)
	if base.F64_gt(i, H)|base.F64_lt(i, H) != 0 {
		goto s
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aP
	Fn1163(m, a+560, l1, a+464)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
s:
	e = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aQ
	if 1 < uint64(e+-1) {
		goto t
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+560))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto g
	}
n:
	u = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(u+-1) {
		goto u
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+544))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto o
	}
b:
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	P = *(*float64)(unsafe.Add(b, uint32(l2)))
	Q = *(*float64)(unsafe.Add(b, uint32(a)+592))
	D = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if D != 1 {
		goto v
	}
	if C != 1 {
		goto e
	}
	if base.F64_eq(Q, P) != 0 {
		goto d
	}
e:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	Fn3806(m, a+528, a+176, 149136, 1563344)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, uint32(a)+536))
	if as != 7 {
		goto f
	}
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if base.I32_trunc_sat_f64_u(b8) != 0 {
		goto f
	}
	R = *(*float64)(unsafe.Add(b, uint32(l2)))
	E = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	q = base.I32_wrap_i64(E)
w:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bC
	Fn3806(m, a+528, a+160, 5712, 1563416)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = F
	bD = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bD
	if base.I32_wrap_i64(F) != 7 {
		goto x
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.I32_trunc_sat_f64_u(b9) == 0 {
		goto h
	}
x:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bF
	Fn3806(m, a+528, a+144, 5712, 1563488)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = f
	bG = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bG
	S = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if f != 1 {
		goto y
	}
	if E != 1 {
		goto c
	}
	if base.F64_ne(S, R) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
i:
	m.G0 = a + 2656
	return
a:
	return
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto i
p:
	Fn3694(m, 42, 85048)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a0
	Fn3806(m, a+528, a+400, 86328, 1562768)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	if v != 1 {
		goto j
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.F64_ne(b6, float64(19)) != 0 {
		goto j
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a3
	Fn3806(m, a+560, a+384, 159616, 1562840)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a5
	Fn3806(m, a+528, a+368, 216112, 1562912)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = w
	ah = Fn3786(m, a+352, 216128, 11)
	b = m.M
	if ah != 0 {
		goto j
	}
	if s != 9 {
		goto z
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a7
	Fn1996(m, a+528, a+320)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a9
A:
	be = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if be == 1 {
		k = a + 560
		goto B
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bg
	Fn1523(m, a+528, a+304)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = a + 528
B:
	d = *(*float64)(unsafe.Add(b, uint32(k)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
D:
	if n&128 == 0 {
		goto b
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bi
	goto i
g:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aU
	Fn1143(m, a+544, l1, a+432)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
t:
	if e == 0 {
		goto g
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aS
	ab = Fn3680(m, a+448)
	b = m.M
	if ab != 0 {
		goto n
	}
	goto g
o:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aY
	goto i
u:
	if u == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	ad = Fn3680(m, a+416)
	b = m.M
	if ad == 0 {
		goto b
	}
	goto o
j:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bk
	Fn3806(m, a+528, a+288, 146088, 1563056)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = y
	bl = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bl
	if base.I32_wrap_i64(y) != 7 {
		goto E
	}
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto b
	}
E:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bn
	Fn3806(m, a+528, a+272, 146088, 1563128)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	bo = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bo
	if base.I32_wrap_i64(z) == 0 {
		goto F
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bs
	Fn1559(m, a+528, a+256, 5712, a+240, 1563200, 1)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bu
	Fn3806(m, a+528, a+224, 146088, 1563272)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = A
	goto l
z:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bb
	Fn3806(m, a+528, a+336, 48512, 1562984)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bd
	goto A
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		l = 0
		goto G
	}
	N = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), N)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto H
	}
	O = j
I:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
G:
	n = l
	goto D
H:
	O = base.F64_add(j, N)
	goto I
F:
	Fn3694(m, 42, 85048)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	o = base.I32_wrap_i64(C)
	p = base.I32_wrap_i64(D)
	if p&-129 != 67 {
		goto J
	}
	if o&-129 == 67 {
		goto K
	}
J:
	if p != o {
		goto e
	}
	if base.I32_trunc_sat_f64_u(Q) != base.I32_trunc_sat_f64_u(P) {
		goto e
	}
	goto d
K:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	aq = Fn3787(m, a+208, a+192)
	b = m.M
	if aq != 0 {
		goto d
	}
	goto e
f:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bO
	Fn3806(m, a+528, a+64, 149136, 1563632)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = G
	cb = *(*float64)(unsafe.Add(b, uint32(a)+528))
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = cb
	bP = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bQ
	Fn3806(m, a+528, a+48, 5712, 1563704)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bS
	if base.I32_wrap_i64(G) == 0 {
		goto p
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bW
	Fn1559(m, a+528, a+32, 5712, a+16, 1563776, 1)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b0
	Fn3806(m, a+528, a, 149136, 1563848)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b1
	cc = *(*float64)(unsafe.Add(b, uint32(a)+528))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = cc
	goto l
c:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bM
	Fn3806(m, a+528, a+96, 5712, 1563560)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	Fn3806(m, a+528, a+80, 149136, 1563344)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(a)+536))
	if ay != 7 {
		goto f
	}
	ca = *(*float64)(unsafe.Add(b, uint32(a)+528))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto w
	}
	goto f
y:
	r = base.I32_wrap_i64(f)
	if r&-129 != 67 {
		goto L
	}
	if q&-129 == 67 {
		goto M
	}
L:
	if r != q {
		goto c
	}
	if base.I32_trunc_sat_f64_u(S) == base.I32_trunc_sat_f64_u(R) {
		goto h
	}
	goto c
M:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bK
	av = Fn3787(m, a+128, a+112)
	b = m.M
	if av == 0 {
		goto c
	}
	goto h
	goto p
}
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, ak, al, am, an, B, C, ao, l, D, n int32
	var E, v, o, ap, F, G, H, aq, ar, as, w, I, f, at, au, av int32
	var J, aw, ax, ay, az, K, g, aA, aB, aC, L, aD, aE, aF, aG, N int32
	var O, aH, aI, aJ, aK, aL, aM, aN, aO, P, aP, aQ, aR, aS int32
	var d, Q, aT, aU, aV, p, R, aW, aX, aY, q, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, h, a8, x, S, a9, ba, r, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, s, i, bs, y int64
	var T, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, j int64
	var bH, bI, bJ, bK, bL, bM, U, bN, V, W, bO, bP, bQ, bR, X, e int64
	var Y, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, Z, b2, aa, ab, b3 int64
	var b4, b5, b6, ac int64
	var b7, b8, t, b9, ca, u, cb, cc, c, cd, ce, ad, cf, z, A, cg float64
	var ae, ch, k, ci, cj float64
	_ = ap
	af = m.G0
	b = af - 2928
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+848)) < 131073 {
		goto i
	}
	Fn1427(m, b+848)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if Q != 72 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(b7))))
	t = base.F64_convert_i32_u(aj)
	p = 1
t:
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if R != 72 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	b9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+base.I32_trunc_sat_f64_u(b9))))
	u = base.F64_convert_i32_u(am)
	q = 1
v:
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = p
	if p != 1 {
		goto w
	}
	if q != 1 {
		goto b
	}
	if base.F64_ne(t, u) != 0 {
		goto b
	}
j:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*float64)(unsafe.Add(a, uint32(l4)))
	D = base.I32_trunc_sat_f64_u(cb)
	n = l + D
	cc = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = base.I32_trunc_sat_f64_u(cc)
	v = l + E
	o = base.I32_wrap_i64(R)
	ap = base.B2i32(o != 72)
	F = -129
	G = 67
	H = base.I32_wrap_i64(Q)
	c = float64(0)
x:
	if o != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aq)
	w = b + 832
k:
	cd = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(c, base.F64_add(cd, float64(-1))) == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c
	if H != 72 {
		goto A
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(at) <= uint32(f) {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(au) <= uint32(f) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(l+av+f<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto C
	}
	r = 1
	z = base.F64_reinterpret_i64(h)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = z
	s = r
D:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c
	A = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if o != 72 {
		goto E
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(c)
F:
	if 2147483646 < uint32(g) {
		goto p
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aA) <= uint32(g) {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aB) <= uint32(g) {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = *(*int64)(unsafe.Add(a, uint32(l+aC+g<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	k = base.F64_reinterpret_i64(i)
	j = 1
q:
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = s
	if s != 1 {
		goto H
	}
	if j != 1 {
		goto c
	}
	if base.F64_eq(A, k) != 0 {
		goto g
	}
c:
	bL = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	Fn3806(m, b+2912, b+256, 84560, 1450808)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ci
	U = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	Fn3806(m, b+752, b+240, 85584, 1450880)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	W = 4686095742715035648
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	bO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	Fn2464(m, b+2912, b+224, b+208, b+192)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
r:
	m.G0 = b + 2928
	return
a:
	return
s:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	Fn2465(m, b+2912, b+608)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	t = b8
	p = aV
	goto t
u:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aX
	Fn2465(m, b+2912, b+592)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	u = ca
	q = aY
	goto v
b:
	b0 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	Fn3806(m, b+2912, b+64, 84560, 1450664)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cj
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	Fn3806(m, b+816, b+48, 85584, 1450736)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	ab = 4686093818569687040
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	Fn2464(m, b+2912, b+32, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto r
w:
	B = base.I32_wrap_i64(q)
	C = base.I32_wrap_i64(p)
	if C&-129 != 67 {
		goto I
	}
	if B&-129 == 67 {
		goto J
	}
I:
	if C != B {
		goto b
	}
	if base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(u) {
		goto j
	}
	goto b
J:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	ao = Fn3787(m, b+576, b+560)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto j
y:
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	Fn2465(m, b+832, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if a5 == 1 {
		w = b + 832
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	Fn1523(m, b+2912, b+528)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = b + 2912
	goto k
g:
	c = base.F64_add(c, float64(1))
	goto x
z:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[63]))
	aN = Fn3674(m, aL, 6)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aN + aO
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(P))) = aM + 198
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	Fn1202(m, l0, b+176, l1, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto r
h:
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	s = br
	goto D
A:
	if H&F != G {
		goto K
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	Fn1679(m, b+2912, b+480, b+464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	goto h
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto L
	}
	I = 0
M:
	f = I
	goto B
L:
	I = -1
	goto M
m:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	Fn2471(m, b+800, b+448, b+432)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto h
d:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(E)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	Fn2157(m, b+2912, b+416, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	r = ba
	z = cf
	goto n
C:
	if h&4398046511104 == 0 {
		goto N
	}
	J = b + 2912
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	x = a8
	ad = ce
O:
	if base.I32_wrap_i64(x) != 0 {
		r = x
		z = ad
		goto n
	}
	goto d
N:
	x = int64(uint64(h)>>43) & 255
	ad = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto O
K:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	Fn2471(m, b+2912, b+512, b+496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	goto h
f:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	k = ch
	j = bG
	goto q
E:
	if o&F != G {
		goto P
	}
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	Fn1679(m, b+2912, b+368, b+352)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto f
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto Q
	}
	K = 0
R:
	g = K
	goto F
Q:
	K = -1
	goto R
p:
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	Fn2471(m, b+2912, b+336, b+320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(D)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	Fn2157(m, b+2912, b+304, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
G:
	if i&4398046511104 == 0 {
		goto S
	}
	L = b + 2912
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ae = cg
	y = bs
T:
	if base.I32_wrap_i64(y) != 0 {
		k = ae
		j = y
		goto q
	}
	goto e
S:
	ae = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	y = int64(uint64(i)>>43) & 255
	goto T
P:
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bF
	Fn2471(m, b+2912, b+400, b+384)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto f
H:
	N = base.I32_wrap_i64(j)
	O = base.I32_wrap_i64(s)
	if O&-129 != 67 {
		goto U
	}
	if N&-129 == 67 {
		goto V
	}
U:
	if O != N {
		goto c
	}
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(k) {
		goto c
	}
	goto g
V:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	aH = Fn3787(m, b+288, b+272)
	a = m.M
	if aH != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn1527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, R, S, n, T, be, bf, bg, bh, bi, bj, w, U, V, bk, bl int64
	var W, X, bm, bn, bo, bp, Y, bq, br, Z, aa, o, bs, bt, bu, bv int64
	var ab, bw, bx, by, bz, ac, ad, ae, bA, bB, bC, af, ag, ah, ai, bD int64
	var aj, ak, al, bE, am, an, bF, bG, bH, bI, bJ, bK, ao, ap, bL, bM int64
	var bN, bO, aq int64
	var bP, b, x, ar, c, bQ, bR, bS, bT, bU, y, bV, bW, as, d, bX int32
	var bY, at, bZ, b0, b1, b2, b3, b4, b5, b6, z, au, A, av, aw, p int32
	var b7, ax, ay, B, C, b8, az, D, aA, aB, f, g, aC, q, aD, b9 int32
	var aE, h, E, ca, aF, cb, aG, aH, cc, aI, r, cd, F, G, s, aJ int32
	var aK, ce, t, H, u, cf, aL, i, aM, aN, cg, aO, aP, ch, aQ, I int32
	var ci, cj, aR, J, aS, aT, j, aU, ck, cl, K, L, N, cm, aV, cn int32
	var k, co, aW, aX, aY, aZ, v, cp, O, P, cq, a0, a1, cr, a2, a3 int32
	var cs, a4, a5, ct, a6, a7, a8, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, a9, ba, bb, bc, cH, bd, cI, l, e, cJ float64
	Q = 0
	bP = m.G0
	b = bP - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	x = base.I32_wrap_i64(R)
	if x&-129 == 67 {
		goto e
	}
	if x < 6 {
		goto e
	}
	S = R & 4294967295
	cB = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = base.I32_trunc_sat_f64_u(cB)
	if base.B2i32(S == 7)&base.B2i32(ar == 0) != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = *(*float64)(unsafe.Add(a, uint32(l3)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cC))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(bQ)
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = T
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = be
	bR = Fn3801(m, b+464, b+448)
	a = m.M
	switch bR {
	case 0, 2:
		goto q
	default:
	}
	Fn3694(m, 42, 59768)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3694(m, 42, 59864)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 704
	return
b:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	Fn1530(m, b+688, b+256)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(cJ, float64(0)) != 0 {
		goto r
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	ap = 4678437369349668864
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	bL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	Fn1531(m, b+688, b+240, b+224, b+208, 14)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
f:
	Fn3694(m, 42, 51104)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3694(m, 42, 59824)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3694(m, 42, 59712)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bT = Fn1812(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if S != 7 {
		goto t
	}
	if bT == ar {
		goto s
	}
t:
	if x != 33 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4678437369349668864
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y&-129 == 67 {
		goto f
	}
	if y < 6 {
		goto f
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cD) == 0) != 0 {
		goto f
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	Fn1779(m, b+608, b+192, b+176)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if bW != 0 {
		goto j
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(cE) != 0 {
		goto j
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = 4
	Fn1511(m, b+640, as)
	a = m.M
	cG = *(*float64)(unsafe.Add(a, uint32(b)+640))
	d = c + base.I32_trunc_sat_f64_u(cG)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bj)
	bX = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bX)
	bY = 514
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(bY)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cF
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = w
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if at != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = -536561674351640
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = -536561674351584
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = -536561674351552
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = -536561674351536
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = 4508513069957124
	U = 4697259256070537216
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = U
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	Fn2020(m, b+688, b+80, 1049632, b+64)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
w:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	X = 4678437369349668864
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn1528(m, b+576, b+48, b+32, b+16)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(Y+-1) {
		goto x
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto g
	}
	goto c
a:
	return
u:
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	Fn1767(m, b+688, b+432)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	cH = *(*float64)(unsafe.Add(a, uint32(b)+688))
	z = base.I32_trunc_sat_f64_u(cH)
	bd = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bd
	au = 59696
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	av = A + au
	if A < 4 {
		B = 374761393
		C = au
		goto y
	}
	aw = 374761393
	p = 59700
z:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+p)))
	ax = base.I32_rotl(b7*-1028477379+aw, int32(17)) * 668265263
	ay = p + 4
	if ay <= av {
		aw = ax
		p = ay
		goto z
	}
	B = ax
	C = p + 0
y:
	if C == av {
		D = B
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+C)+4))
	az = -1
	D = base.I32_rotl(b8&int32(int64(az<<(uint(A<<3)%32))^int64(az))*-1028477379+B, int32(17)) * 668265263
A:
	if z == 0 {
		goto b
	}
	aA = (int32(uint32(D)>>15) ^ D) * -2048144777
	aB = (int32(uint32(aA)>>13) ^ aA) * -1028477379
	f = int32(uint32(aB)>>16) ^ aB
	g = c + z
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	switch aC {
	case 0:
		goto B
	case 1:
		goto b
	default:
	}
	aW = *(*int32)(unsafe.Add(a, _consts[72]))
	aX = aC * 24
	aY = aW + aX
	aZ = c + aY
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+6)))
	if 11 < uint32(v) {
		goto C
	}
	if v == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	O = 0
	P = c + cp + 8
D:
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if cq == f {
		goto E
	}
	a0 = O + 1
	if v != a0 {
		O = a0
		P = P + 12
		goto D
	}
	goto b
j:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	aa = 4678437369349668864
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	Fn2181(m, b+544, b+160, b+144, b+128, b+112)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(ab+-1) {
		goto F
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		goto h
	}
	goto c
v:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(at)
	goto w
g:
	Fn3694(m, 42, 59864)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if Y == 0 {
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	b1 = Fn3680(m, b)
	a = m.M
	if b1 != 0 {
		goto c
	}
	goto g
h:
	Fn3694(m, 42, 73128)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if ab == 0 {
		goto h
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	b4 = Fn3680(m, b+96)
	a = m.M
	if b4 != 0 {
		goto c
	}
	goto h
i:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = 4678437369349668864
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	Fn1764(m, b+688, b+304, b+288, b+272)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
k:
	if a8 == 0 {
		goto b
	}
	goto i
l:
	if base.F64_lt(e, float64(0)) != 0 {
		goto G
	}
	a6 = 2147483647
H:
	if base.F64_ne(e, e) != 0 {
		goto I
	}
	a7 = a6
J:
	a8 = a7
	goto k
B:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bd
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aD&8 != 0 {
		goto K
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = b9 * 20
	if aE < 1 {
		goto b
	}
	h = q
L:
	E = c + h
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if ca != f {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if aF == 59696 {
		k = h
		goto d
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(E+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(aF)
	ad = 4678437369349668864
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ac
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	cb = Fn3787(m, b+368, b+352)
	a = m.M
	if cb != 0 {
		k = h
		goto d
	}
M:
	aG = h + 20
	if aG < aE+q {
		h = aG
		goto L
	}
	goto b
d:
	if k == 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-co), float64(20)), float64(1))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto l
	}
	a8 = base.I32_trunc_sat_f64_s(e)
	goto k
K:
	if aD&32 == 0 {
		goto N
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	aH = b + 688
	cc = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	cI = *(*float64)(unsafe.Add(a, uint32(b+416)))
	r = aI + base.I32_trunc_sat_f64_u(cI)
	cd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = aI + cd
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+19)))
	s = G & 31
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = int32(1) << (uint(G) % 32)
	if aK < 16 {
		t = cc
		goto m
	}
	if 15 < uint32(s) {
		goto O
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(s) % 32))
P:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto n
	}
	t = base.I32_trunc_sat_f64_s(l)
m:
	H = int32(int64(F) + int64(int32(20)<<(uint(G)%32)))
	if t == 0 {
		goto Q
	}
	base.MemoryFill(m, H, int32(0), t)
Q:
	if aJ < 1 {
		goto R
	}
	u = 0
S:
	cf = *(*int32)(unsafe.Add(a, uint32(F+u*20)))
	aL = cf
T:
	i = aL & int32(int64(int32(2)<<(uint(s)%32))+int64(int32(-1)))
	if aK < 32769 {
		goto U
	}
	aM = 2
	aN = H + int32(uint32(i)>>(uint(aM)%32))*20 + i<<(uint(aM)%32)&12
	cg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cg != 0 {
		goto o
	}
	aO = u + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	I = aO
V:
	if I != aJ {
		u = I
		goto S
	}
R:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(aH))) = af
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = af
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	cj = ci & 223
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(cj)
N:
	aR = c + q
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+19)))
	aS = int32(int64(aR) + int64(int32(20)<<(uint(J)%32)))
	aT = f
W:
	j = aT & int32(int64(int32(2)<<(uint(J)%32))+int64(int32(-1)))
	if int32(1)<<(uint(J)%32) < 32769 {
		goto X
	}
	aU = 2
	ck = *(*int32)(unsafe.Add(a, uint32(aS+int32(uint32(j)>>(uint(aU)%32))*20+j<<(uint(aU)%32)&12)))
	K = ck
Y:
	if K == 0 {
		goto b
	}
	L = q + -20 + K*20
	N = c + L
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if cm != f {
		goto Z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aV == 59696 {
		k = L
		goto d
	}
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(N)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(aV)
	ah = 4678437369349668864
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bD
	cn = Fn3787(m, b+400, b+384)
	a = m.M
	if cn != 0 {
		k = L
		goto d
	}
Z:
	aT = j + 1
	goto W
n:
	ce = Fn3683(m, l)
	a = m.M
	t = ce
	goto m
O:
	l = base.F64_convert_i32_s(int32(10) << (uint(s) % 32))
	goto P
aa:
	aQ = u + 1
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aQ)
	I = aQ
	goto V
o:
	aL = i + 1
	goto T
U:
	aP = H + i>>3*20 + i<<1&14
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if ch == 0 {
		goto aa
	}
	goto o
X:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aS+j>>3*20+j<<1&14))))
	K = cl
	goto Y
p:
	cs = *(*int32)(unsafe.Add(a, uint32(c+a3+aX)+8))
	a4 = c + cs + a2*12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == 59696 {
		goto i
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(a4+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(a5)
	ak = 4678437369349668864
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bE
	ct = Fn3787(m, b+336, b+320)
	a = m.M
	if ct == 0 {
		goto b
	}
	goto i
E:
	a2 = O + 1
	a3 = aW
	goto p
C:
	a1 = Fn2050(m, aY, v, f)
	a = m.M
	if a1 == 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, _consts[72]))
	a2 = a1
	a3 = cr
	goto p
G:
	a6 = -2147483648
	goto H
I:
	a7 = 0
	goto J
}
func Fn1555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c8, c, b, e, a9, ba, A, bb, bc, bd, ae, be, w, af, bf, bg int32
	var bh, bi, bj, ag, B, ah, bk, bl, bm, bn, ai, P, C, bo, bp, bq int32
	var aj, ak, br, bs, bt, bu, bv, al, Q, bw, bx, c9, by, R, am, da int32
	var bz, an, bA, bB, D, bC, bD, S, bE, d, db, dc, bF, dd, de, df int32
	var bG, dg, bH, dh, ao, bI, ap, bJ, bK, bL, di, bM, bN, T, aq, bO int32
	var dj, ar, dk, dl, dm, dn, do, bP, bQ, bR, bS, bT, bU, bV, k, r int32
	var h, as, at, bW, bX, bY, j, s, U, V, dp, t, x, dq, W, E int32
	var bZ, au, b0, dr, ds, b1, b2, av, b3, dt, aw, F, b4, ax, du, dv int32
	var dw, dx, dy, dz, dA, b5, b6, dB, l, X, b7, ay, az, dC, dD, dE int32
	var dF, dG, dH, b8, b9, ca, dI, dJ, f, dK, cb, dL, cc, cd, dM, ce int32
	var cf, cg, ch, ci, cj, y, dN, dO, G, Y, ck, cl, aA, dP, cm, dQ int32
	var cn, co, cp, cq, aB, H, u, Z, aC, I, aa, aD, aE, ab, cr, dR int32
	var dS, dT, dU, dV, cs, ct, dW, cu, dX, dY, cv, z, J, dZ, aF, cw int32
	var d0, cx, cy, d1, d2, cz, cA, cB, ac, aG, v, ad, cC, aH, aI, d3 int32
	var d4, d5, d6, d7, d8, cD, cE, cF, d9, ea, g, eb, cG, ec, cH, cI int32
	var ed, ee, ef, n, o, aJ, aK, aL, eg, eh, aM, aN, aO, ei, ej, aP int32
	var aQ, aR, ek, el, aS, aT, aU, em, en, aV, aW, aX, eo, ep, aY, aZ int32
	var a0, eq, er, a1, a2, a3, es, et, a4, a5, a6, eu, ev, ew, p, i int32
	var q, cJ, cK, cL, cM, ex, cN, cO, cP, cQ, ey, cR, cS, cT, cU, cV int32
	var cW, K, cX, cY int32
	var ez, eA, L, eB, eC, cZ, c0, eD, eE, eF, eG, N, c1, eH, eI, eJ int64
	var eK, a7, c2, c3, eL, eM, eN, eO, O, c4, eP, eQ, eR, eS, eT, eU int64
	var eV, c5, eW int64
	var eX, eY, eZ, a8, e0, e1, e2, c6, e3, e4, e5, c7, e6, e7, e8 float64
	_ = dm
	c8 = m.G0
	c = c8 - 128
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	e = b + l3
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if a9 != 0 {
		d = a9
		goto C
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = eA
	ba = c + 96
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = A + l3
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	if bc != 0 {
		bE = bc
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bd == 5 {
		S = 0
		goto q
	}
	eX = *(*float64)(unsafe.Add(a, uint32(ba)))
	ae = base.I32_trunc_sat_f64_u(eX)
	be = 2147483647
	if uint32(ae) < uint32(be) {
		goto E
	}
	w = be
F:
	af = *(*int32)(unsafe.Add(a, uint32(A+ae)))
	if bd != 67 {
		goto G
	}
	bf = 1
	bg = af << (uint(bf) % 32)
	if bf <= bg {
		goto H
	}
	D = 374761393
g:
	bC = (int32(uint32(D)>>15) ^ D) * -2048144777
	bD = (int32(uint32(bC)>>13) ^ bC) * -1028477379
	S = int32(uint32(bD)>>16) ^ bD
q:
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = S
	bE = S
D:
	d = bE
C:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch db + -6 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
b:
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eV
	Fn1882(m, l0, c+16, c, d, l3)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto r
	}
a:
	m.G0 = c + 128
	return
E:
	w = ae
	goto F
G:
	al = w + af
	if af < 4 {
		R = w
		am = 374761393
		goto K
	}
	Q = w
	bw = 374761393
L:
	bx = Q + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(A+4+Q)))
	by = base.I32_rotl(c9*-1028477379+bw, int32(17)) * 668265263
	if Q+8 <= al {
		Q = bx
		bw = by
		goto L
	}
	R = bx
	am = by
K:
	if al == R {
		an = am
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(A+R)+4))
	bz = -1
	an = base.I32_rotl(da&int32(int64(bz<<(uint((al-R)<<3)%32))^int64(bz))*-1028477379+am, int32(17)) * 668265263
M:
	bA = (int32(uint32(an)>>15) ^ an) * -2048144777
	bB = (int32(uint32(bA)>>13) ^ bA) * -1028477379
	S = int32(uint32(bB)>>16) ^ bB
	goto q
H:
	bh = w + bg
	bi = 0
	bj = bi
	ag = bi
	B = w + 2
	ah = 374761393
N:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(A+B+2))))
	bl = int32(int64(bk&255<<(uint(ag)%32)) | int64(bj))
	bm = ag + 8
	if bm != 32 {
		ai = bl
		P = bm
		C = ah
		goto O
	}
	bn = 0
	ai = bn
	P = bn
	C = base.I32_rotl(bl*-1028477379+ah, int32(17)) * 668265263
O:
	bo = int32(uint32(bk) >> 8)
	if bo == 0 {
		aj = ai
		ak = P
		goto P
	}
	bp = int32(int64(bo<<(uint(P)%32)) | int64(ai))
	bq = P + 8
	if bq == 32 {
		goto Q
	}
	aj = bp
	ak = bq
P:
	if bh <= B {
		goto R
	}
	bt = aj
	bu = ak
	bv = C
S:
	bj = bt
	ag = bu
	B = B + 2
	ah = bv
	goto N
R:
	if ak == 0 {
		D = C
		goto g
	}
	D = base.I32_rotl(aj*-1028477379+C, int32(17)) * 668265263
	goto g
Q:
	br = base.I32_rotl(bp*-1028477379+C, int32(17)) * 668265263
	bs = 0
	if B < bh {
		bt = bs
		bu = bs
		bv = br
		goto S
	}
	D = br
	goto g
c:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if cJ != base.I32_trunc_sat_f64_u(e7) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = i | h<<16
	cK = c + 112
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[73]))
	if cM == cL {
		goto U
	}
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = cM
	cS = ex
V:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(cK))) = c5
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = c5
	cT = 15
	cU = d ^ j<<(uint(cT)%32)
	cV = (int32(uint32(cU)>>(uint(cT)%32)) ^ cU) * -2048144777
	cW = (int32(uint32(cV)>>13) ^ cV) * -1028477379
	K = cS + cR + (int32(uint32(cW)>>16)^cW)&4095*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = -3
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(K))) = j
T:
	cX = b + as
	cY = i << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(cX+i+cY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	e8 = *(*float64)(unsafe.Add(a, uint32(cX+cY+p&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e8
	goto a
s:
	if k == 0 {
		goto b
	}
	r = b + k
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if h == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bU != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)))
	if int32(uint32(at)>>16) != h {
		goto t
	}
	bW = b + as
	bX = at & 65535
	bY = bX << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	e1 = *(*float64)(unsafe.Add(a, uint32(bW+bY+at&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e1
	goto a
J:
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = base.I32_trunc_sat_f64_u(e0)
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto W
	}
	bT = bS
X:
	bU = 1
	bV = 0
	k = bT
	goto s
I:
	dc = 0
	bF = *(*int32)(unsafe.Add(a, _consts[74]))
	if bF == dc {
		goto b
	}
	dd = 0
	de = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if de&64 == dd {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+bF)))
	if df == 0 {
		goto b
	}
	eY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, _consts[76]))
	if bG != 0 {
		bH = bG
		goto Y
	}
	Fn1918(m, c+112)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[76]))
	bH = dg
Y:
	dh = *(*int32)(unsafe.Add(a, _consts[77]))
	ao = base.I32_trunc_sat_f64_u(eY)
	bI = 2147483647
	if uint32(ao) < uint32(bI) {
		goto Z
	}
	ap = bI
aa:
	bJ = (int32(uint32(ap)>>16) ^ ap) * 2146121005
	bK = (dh + -1) & (int32(uint32(bJ)>>15) ^ bJ ^ 6)
	bL = *(*int32)(unsafe.Add(a, uint32(b+bH+bK<<2)))
	if bL == 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, _consts[74]))
	bM = bL
	bN = bK
	T = di
ab:
	aq = b + T + bM<<4
	L = *(*int64)(unsafe.Add(a, uint32(aq+-8)))
	if 18444492273895866367 < uint64(L) {
		goto ac
	}
	a8 = base.F64_reinterpret_i64(L)
	ar = T
u:
	if base.I32_trunc_sat_f64_u(a8) != ao {
		goto v
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	if dk&255 != 6 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	bU = 0
	bV = 65536
	k = dl
	goto s
Z:
	ap = ao
	goto aa
ac:
	if L&4398046511104 != 0 {
		bO = c + 112
		*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		dj = *(*int32)(unsafe.Add(a, _consts[74]))
		eZ = *(*float64)(unsafe.Add(a, uint32(c)+112))
		a8 = eZ
		ar = dj
		goto u
	}
	a8 = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	ar = T
	goto u
v:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[76]))
	do = *(*int32)(unsafe.Add(a, _consts[77]))
	bP = (do + -1) & (bN + 1)
	bQ = *(*int32)(unsafe.Add(a, uint32(b+dn+bP<<2)))
	if bQ != 0 {
		bM = bQ
		bN = bP
		T = ar
		goto ab
	}
	goto b
W:
	bT = bR
	goto X
t:
	j = bV | h
	s = l3 + 32
	U = s
ad:
	V = b + U
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if dp == j {
		goto ae
	}
	if !(l3+48 <= U) {
		U = U + 16
		goto ad
	}
d:
	dM = 0
	ce = *(*int32)(unsafe.Add(a, _consts[73]))
	if ce == dM {
		goto f
	}
	cf = 15
	cg = j<<(uint(cf)%32) ^ d
	ch = (int32(uint32(cg)>>(uint(cf)%32)) ^ cg) * -2048144777
	ci = (int32(uint32(ch)>>13) ^ ch) * -1028477379
	cj = ce + (int32(uint32(ci)>>16)^ci)&4095*20
	y = b + cj
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if dN != j {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if dO != base.I32_trunc_sat_f64_u(e4) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if G != -3 {
		goto af
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = Y | h<<16
	ck = b + as
	cl = Y << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(Y+ck+cl&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	e5 = *(*float64)(unsafe.Add(a, uint32(ck+cl+Y&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e5
	goto a
ae:
	t = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dq = base.B2i32(t == x)
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	E = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if E < 65536 {
		goto h
	}
	if W != -1 {
		goto h
	}
	bZ = 0
	if dq|base.B2i32(x == bZ) == bZ {
		goto h
	}
	au = E & 65535
	b0 = b + t
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+6)))
	if int32(uint32(E)>>16) != dr {
		b3 = au
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = b + ds
	b2 = au << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(b1+au+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	e2 = *(*float64)(unsafe.Add(a, uint32(b1+b2+E&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e2
	goto a
x:
	X = b + t
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if b7 != 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(X)+12))
	az = l * 20
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+ay+az+16))))
	if dC&1 == 0 {
		goto ah
	}
	b8 = ay
	b9 = az + 8
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	ca = *(*int32)(unsafe.Add(a, uint32(b+b9+b8)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(ca)
	if ca != 0 {
		goto aj
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto a
y:
	dB = *(*int32)(unsafe.Add(a, uint32(b5+b6*F)))
	if dB != d {
		goto d
	}
	l = F
	goto x
ak:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if uint32(dy) <= uint32(F) {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, _consts[72]))
	dA = *(*int32)(unsafe.Add(a, uint32(b+dz+aw&65535*24)+8))
	b5 = b + dA + 8
	b6 = 12
	goto y
al:
	dw = *(*int32)(unsafe.Add(a, _consts[78]))
	if W != dw {
		goto d
	}
	if x == 0 {
		goto am
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b+x)+4)))
	if dx&16 == 0 {
		goto d
	}
am:
	if t != 0 {
		l = av
		goto x
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	goto a
z:
	ax = b + b4
	if aw&65535 != 0 {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if du <= F {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	b5 = b + dv
	b6 = 20
	goto y
w:
	if t == x {
		goto an
	}
	if x != 0 {
		goto d
	}
an:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b+t)+6)))
	aw = dt
	F = b3
	b4 = t
	goto z
h:
	av = E & 65535
	if -1 < W {
		goto al
	}
	if W == -2 {
		aw = h
		F = av
		b4 = k
		goto z
	}
	b3 = av
	goto w
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cc = b + dL
	cd = l << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cc+l+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	e3 = *(*float64)(unsafe.Add(a, uint32(cc+cd+l&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e3
	goto a
ah:
	dJ = m.G0
	f = dJ - 48
	m.G0 = f
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = dK + (ay + az)
	c6 = *(*float64)(unsafe.Add(a, uint32(cb)+8))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+17)))
	if N != 58 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = N
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(f))) = c1
	Fn3784(m, f+32, f)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
aq:
	m.G0 = f + 48
	goto a
ag:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[72]))
	dF = *(*int32)(unsafe.Add(a, uint32(b+dE+b7*24)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+dF+l*12+16))))
	if dG&1 == dD {
		goto ao
	}
	dH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b8 = dH
	b9 = l<<3 + l&65528 + 8
	goto ai
aj:
	eD = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eG
	Fn2475(m, l0, c+80, c+64)
	a = m.M
	dI = m.ExcPending
	if dI == 0 {
		goto a
	}
r:
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(l0))) = c6
	goto aq
f:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[72]))
	ef = *(*int32)(unsafe.Add(a, uint32(b+ee+h*24)+8))
	n = b + ef + 8
	o = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == ed {
		goto i
	}
	aK = aJ & 65535
	if uint32(o) <= uint32(aK) {
		goto i
	}
	aL = n + aK*12
	eg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eg != d {
		goto i
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if eh&1 == 0 {
		p = aJ
		i = aK
		q = aL
		goto c
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM == 0 {
		goto j
	}
	aN = aM & 65535
	if uint32(o) <= uint32(aN) {
		goto j
	}
	aO = n + aN*12
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ei != d {
		goto j
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if ej&1 == 0 {
		p = aM
		i = aN
		q = aO
		goto c
	}
j:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto k
	}
	aQ = aP & 65535
	if uint32(o) <= uint32(aQ) {
		goto k
	}
	aR = n + aQ*12
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ek != d {
		goto k
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if el&1 == 0 {
		p = aP
		i = aQ
		q = aR
		goto c
	}
k:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aS == 0 {
		goto l
	}
	aT = aS & 65535
	if uint32(o) <= uint32(aT) {
		goto l
	}
	aU = n + aT*12
	em = *(*int32)(unsafe.Add(a, uint32(aU)))
	if em != d {
		goto l
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if en&1 == 0 {
		p = aS
		i = aT
		q = aU
		goto c
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aV == 0 {
		goto m
	}
	aW = aV & 65535
	if uint32(o) <= uint32(aW) {
		goto m
	}
	aX = n + aW*12
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eo != d {
		goto m
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if ep&1 == 0 {
		p = aV
		i = aW
		q = aX
		goto c
	}
m:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aY == 0 {
		goto n
	}
	aZ = aY & 65535
	if uint32(o) <= uint32(aZ) {
		goto n
	}
	a0 = n + aZ*12
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eq != d {
		goto n
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if er&1 == 0 {
		p = aY
		i = aZ
		q = a0
		goto c
	}
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a1 == 0 {
		goto o
	}
	a2 = a1 & 65535
	if uint32(o) <= uint32(a2) {
		goto o
	}
	a3 = n + a2*12
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	if es != d {
		goto o
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if et&1 == 0 {
		p = a1
		i = a2
		q = a3
		goto c
	}
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 == 0 {
		goto b
	}
	a5 = a4 & 65535
	if uint32(o) <= uint32(a5) {
		goto b
	}
	a6 = n + a5*12
	eu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eu != d {
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if ev&1 == 0 {
		p = a4
		i = a5
		q = a6
		goto c
	}
	goto b
af:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aA != 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, _consts[78]))
	if G != dP {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+cm)+4)))
	cn = 0
	if (int32(uint32(dQ)>>4)|base.B2i32(cm == cn))&1 == cn {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if co != 0 {
		goto ar
	}
	cp = s
as:
	if co != j {
		goto at
	}
	cq = s
au:
	aB = b + cq
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = G
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(aB))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto a
p:
	H = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(u+k)+8))
	aC = u + cj
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if -1 < aD {
		goto av
	}
	if aD == -2 {
		aE = k
		goto A
	}
	if aa != Z {
		goto aw
	}
	aE = aa
A:
	ab = u + aE
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if cr != 0 {
		goto ax
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dR <= I {
		z = H
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cs = u + dS
	ct = 20
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(cs+ct*I)))
	if dW == d {
		goto az
	}
	cu = 0
aA:
	J = cu
aB:
	if J == 0 {
		goto f
	}
	if G != -2 {
		goto aC
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[72]))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if aF != 0 {
		goto aD
	}
	cw = r + 12
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = J + -1
	if aF != 0 {
		goto aF
	}
	cy = 20
aG:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d0+cx*cy+16))))
	if d1&1 != 0 {
		aG = k
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = cx | h<<16
	aG = k
B:
	if J != -1 {
		goto aH
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto a
ar:
	cp = l3 + 48
	goto as
at:
	cq = cp
	goto au
e:
	J = z
	goto aB
av:
	dX = *(*int32)(unsafe.Add(a, _consts[78]))
	if aD != dX {
		z = H
		goto e
	}
	if Z == 0 {
		goto aI
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(u+Z)+4)))
	if dY&16 == 0 {
		z = H
		goto e
	}
aI:
	if aa != 0 {
		goto aJ
	}
	cv = -1
aK:
	z = cv
	goto e
aw:
	if Z != 0 {
		z = H
		goto e
	}
	aE = aa
	goto A
ax:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(dT) <= uint32(I) {
		z = H
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, _consts[72]))
	dV = *(*int32)(unsafe.Add(a, uint32(u+dU+cr*24)+8))
	cs = u + dV + 8
	ct = 12
	goto ay
az:
	cu = I + 1
	goto aA
aJ:
	cv = I + 1
	goto aK
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if cz != 0 {
		goto aL
	}
	cA = s
aM:
	if cz != j {
		goto aN
	}
	cB = s
aO:
	ac = b + cB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	aG = aA
	goto B
aD:
	cw = b + dZ + aF*24 + 8
	goto aE
aF:
	cy = 12
	goto aG
aL:
	cA = l3 + 48
	goto aM
aN:
	cB = cA
	goto aO
aH:
	v = J + -1
	ad = b + aG
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if cC != 0 {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aI = v * 20
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH+aI+16))))
	if d3&1 == 0 {
		goto aQ
	}
	cD = aI + 8
	cE = aH
aR:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	cF = *(*int32)(unsafe.Add(a, uint32(b+cD+cE)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(cF)
	if cF != 0 {
		goto aS
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto a
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cH = b + ec
	cI = v << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(cH+v+cI&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	e6 = *(*float64)(unsafe.Add(a, uint32(cH+cI+v&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e6
	goto a
aQ:
	ea = m.G0
	g = ea - 48
	m.G0 = g
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = eb + (aH + aI)
	c7 = *(*float64)(unsafe.Add(a, uint32(cG)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+17)))
	if O != 58 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = O
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = c4
	*(*int64)(unsafe.Add(a, uint32(g))) = c4
	Fn3784(m, g+32, g)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
aV:
	m.G0 = g + 48
	goto a
aP:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[72]))
	d6 = *(*int32)(unsafe.Add(a, uint32(b+d5+cC*24)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d6+v*12+16))))
	if d7&1 == d4 {
		goto aT
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cD = v<<3 + v&-8 + 8
	cE = d8
	goto aR
aS:
	eL = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eO
	Fn2475(m, l0, c+48, c+32)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto r
	}
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = c7
	goto aV
U:
	cN = 0
	cO = 81920
	cP = Fn3696(m, cO, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[73])) = cP
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cP+cQ, cN, cO)
	ey = *(*int32)(unsafe.Add(a, _consts[73]))
	cR = ey
	cS = cQ
	goto V
}
func Fn1614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, bj, b, ae, R, af, ag, S, A, bk, bl, bm, bn, n, bo, ah int32
	var B, ai, c, g, v, w, aj, d, ak, al, o, bp, bq, br, am, bs int32
	var an, C, bt, bu, ao, p, bv, bw, bx, ap, by, aq, ar, as, at, e int32
	var bz, x, au, q, bA, bB, bC, av, bD, aw, ax, bE, ay, az, T, bF int32
	var aA, aB, U, D, bG, bH, bI, bJ, y, bK, aC, E, aD, z, aE, r int32
	var bL, bM, bN, aF, bO, aG, F, bP, aH, s, bQ, bR, bS, aI, bT, aJ int32
	var aK, bU, aL, aM, bV, G, bW, V, bX, bY, bZ, H, I, b0, aN, aO int32
	var aP, aQ, b1, b2, W, b3, aR, aS, b4, b5, b6, aT, aU, aV, b7, aW int32
	var J, aX, aY, K, b8, b9, X, ca, L, N, cb, cc, O, cd, ce, aZ int32
	var Y, a0, Z, a1, P, cf, cg int32
	var t, h, a2, ch, ci, cj, a3, ck, cl, i, a4, cm, cn, co, cp, cq int64
	var a5, cr, cs, j, a6, ct, cu, cv, cw, cx, a7, cy, cz, a8, cA, cB int64
	var cC, a9, ba, cD, k, bb, cE, cF, cG, cH, cI, bc, cJ, cK, l, bd int64
	var cL, cM, cN, cO, cP, be, cQ, cR, bf, cS, cT, cU, bg, cV, cW, bh int64
	var cX int64
	var cY, f, aa, cZ, u, ab, Q, c0, bi, ac, c1, c2, c3, c4, c5, c6 float64
	var c7, c8, c9 float64
	_, _ = bu, bZ
	ad = 0
	t = 0
	bj = m.G0
	b = bj - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	ae = 8
	R = Fn1607(m, ae, ad)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[80]))))
	S = af * 12
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[81])))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[82])))
	if uint32(bk) <= uint32(A) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[81]))) = A + ag
	bl = *(*int32)(unsafe.Add(a, _consts[83]))
	bm = 72
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(A)>>4)))) = uint8(bm)
	n = A
y:
	bo = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ah + n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ae
	ai = n + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	base.MemoryFill(m, ah+ai, int32(0), int32(64))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(n)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = c + base.I32_trunc_sat_f64_u(cY)
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v < 1 {
		goto n
	}
	w = c + n
	f = base.F64_convert_i32_s(l1)
	aj = 0
	d = aj
	ak = aj
o:
	aa = base.F64_convert_i32_s(d)
	if -1 < d {
		o = d
		goto z
	}
	if base.F64_gt(aa, float64(0)) != 0 {
		goto A
	}
	al = 0
B:
	o = al
z:
	if 2147483646 < uint32(o) {
		goto p
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(o)) != 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bp) <= uint32(o) {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bq) <= uint32(o) {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+br+o<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
d:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
D:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	an = base.I32_trunc_sat_f64_u(cZ)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(an)
	C = c + an
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_eq(base.F64_convert_i32_u(bt), f) != 0 {
		goto E
	}
	bu = base.B2i32(-1 < l1)
	if -1 < l1 {
		p = l1
		goto F
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto G
	}
	ao = 0
H:
	p = ao
F:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bv) <= uint32(p) {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bw) <= uint32(p) {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bx+p<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
f:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
J:
	u = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto r
	}
	e = base.I32_trunc_sat_f64_s(u)
K:
	ab = base.F64_convert_i32_s(e)
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if bz == 0 {
		goto L
	}
	Q = float64(0)
	x = 0
M:
	if -1 < x {
		q = x
		goto N
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto O
	}
	au = 0
P:
	q = au
N:
	if 2147483646 < uint32(q) {
		goto s
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(q)) != 0 {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bA) <= uint32(q) {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bB) <= uint32(q) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+bC+q<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
h:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
R:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ab
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	cA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	cC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aw = Fn3801(m, b+160, b+144)
	a = m.M
	if aw != 2 {
		ay = aw
		goto S
	}
	if a9 == 2 {
		goto i
	}
	if a9&4294967167 != 67 {
		goto i
	}
	if e != 0 {
		goto i
	}
	ax = base.I32_trunc_sat_f64_u(c0)
	if ax == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+ax)))
	ay = base.B2i32(bE == 0)
S:
	if ay != 0 {
		goto t
	}
i:
	az = x + 1
	if az < x {
		goto T
	}
	T = az
U:
	bi = base.F64_convert_i32_s(T)
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(bi, base.F64_convert_i32_u(bF)) != 0 {
		Q = bi
		x = T
		goto M
	}
L:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ab
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	cD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	Fn3779(m, b+432, n, b+128)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[80]))))
	U = aA * 12
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[81])))
	bG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[82])))
	if uint32(bG) <= uint32(D) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[81]))) = D + aB
	bH = *(*int32)(unsafe.Add(a, _consts[83]))
	bI = 72
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(D)>>4)))) = uint8(bI)
	y = D
W:
	bK = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aC + y
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aD = y + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, aC+aD, int32(0), int32(32))
	if v <= d {
		goto X
	}
	z = d
Y:
	ac = base.F64_convert_i32_s(z)
	if -1 < z {
		r = z
		goto Z
	}
	if base.F64_gt(ac, float64(0)) != 0 {
		goto aa
	}
	aE = 0
ab:
	r = aE
Z:
	if 2147483646 < uint32(r) {
		goto u
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(r)) != 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bL) <= uint32(r) {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bM) <= uint32(r) {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bN+r<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
k:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cK
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aG = base.I32_trunc_sat_f64_u(c1)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aG)
	F = c + aG
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.F64_gt(base.F64_convert_i32_u(bP), f) == 0 {
		goto b
	}
	if -1 < l1 {
		s = l1
		goto ae
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto af
	}
	aH = 0
ag:
	s = aH
ae:
	if 2147483646 < uint32(s) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(s)) != 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bQ) <= uint32(s) {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bR) <= uint32(s) {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bS+s<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ab
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	cS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	cU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	aJ = Fn3801(m, b+48, b+32)
	a = m.M
	if aJ != 2 {
		aL = aJ
		goto aj
	}
	if bg == 2 {
		goto b
	}
	if bg&4294967167 != 67 {
		goto b
	}
	if e != 0 {
		goto b
	}
	aK = base.I32_trunc_sat_f64_u(c2)
	if aK == 0 {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+aK)))
	aL = base.B2i32(bU == 0)
aj:
	if aL == 0 {
		goto b
	}
ak:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	Fn3779(m, b+432, y, b+16)
	a = m.M
b:
	aM = z + 1
	if v != aM {
		z = aM
		goto Y
	}
X:
	bV = 0
	G = Fn1607(m, 9, bV)
	a = m.M
	bW = m.G0
	V = bW - 16
	m.G0 = V
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if bX&2 != 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = bY
am:
	b7 = 0
	aW = Fn1607(m, 1, b7)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(aV+aW*24+base.I32_trunc_sat_f64_u(c6))+4)) = e
	J = aW
an:
	m.G0 = V + 16
	aX = c + G*24
	c7 = *(*float64)(unsafe.Add(a, _consts[86]))
	aY = base.I32_trunc_sat_f64_u(c7)
	K = aX + aY
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if b8 != -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
ap:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(y)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	cX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	X = Fn1614(m, b, l1+1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, _consts[86]))
	L = base.I32_trunc_sat_f64_u(c8)
	N = aX + L
	cb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if cb != -1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = X
ar:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = X
	O = c + R*24 + L
	cd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if cd != -1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = G
at:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = G
t:
	aZ = d + 1
	if aZ < d {
		goto au
	}
	Y = aZ
av:
	if Y < v {
		d = Y
		goto o
	}
	if ak&1 == 0 {
		goto n
	}
aw:
	a0 = 0
	Z = Fn1607(m, a0, a0)
	a = m.M
	c9 = *(*float64)(unsafe.Add(a, _consts[86]))
	a1 = base.I32_trunc_sat_f64_u(c9)
	P = c + R*24 + a1
	cf = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cf != -1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Z
ay:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = Z
n:
	m.G0 = b + 448
	return R
x:
	bn = Fn3696(m, ag, 72)
	a = m.M
	n = bn
	goto y
A:
	al = -1
	goto B
c:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	goto d
p:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aa
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	Fn1759(m, b+368, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto D
C:
	if h&4398046511104 != 0 {
		am = b + 432
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
a:
	return 0
e:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	goto f
E:
	aq = 1
	ar = d + aq
	if ar < v {
		d = ar
		ak = aq
		goto o
	}
	goto aw
G:
	ao = -1
	goto H
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = f
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	cm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	co = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	Fn1759(m, b+432, b+224, b+208)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	goto J
I:
	if i&4398046511104 != 0 {
		ap = b + 432
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
r:
	if base.F64_lt(u, float64(0)) != 0 {
		goto az
	}
	as = 2147483647
aA:
	if base.F64_ne(u, u) != 0 {
		goto aB
	}
	at = as
aC:
	e = at
	goto K
az:
	as = -2147483648
	goto aA
aB:
	at = 0
	goto aC
O:
	au = -1
	goto P
g:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	goto h
s:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Q
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	ct = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	cv = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	Fn1759(m, b+432, b+192, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	goto R
Q:
	if j&4398046511104 != 0 {
		av = b + 432
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
T:
	T = 2147483647
	goto U
V:
	bJ = Fn3696(m, aB, 72)
	a = m.M
	y = bJ
	goto W
aa:
	aE = -1
	goto ab
j:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	goto k
u:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	cE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	Fn1759(m, b+432, b+112, b+96)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	goto ad
ac:
	if k&4398046511104 != 0 {
		aF = b + 432
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
af:
	aH = -1
	goto ag
l:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	goto m
v:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	cL = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	cN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	Fn1759(m, b+432, b+80, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	goto ai
ah:
	if l&4398046511104 != 0 {
		aI = b + 432
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
al:
	bZ = 0
	H = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn1609(m, V, 1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, _consts[87]))
	c3 = *(*float64)(unsafe.Add(a, _consts[88]))
	aN = b0<<3 + base.I32_trunc_sat_f64_u(c3)
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto aD
	}
	aP = aO
aE:
	aQ = I + aP
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[87]))
	W = 1
	*(*int32)(unsafe.Add(a, _consts[87])) = b2 + W
	b3 = *(*int32)(unsafe.Add(a, _consts[85]))
	aR = Fn1722(m, H, W, base.B2i32(b3&144 == b1))
	a = m.M
	if W < aR {
		goto w
	}
	c4 = *(*float64)(unsafe.Add(a, _consts[88]))
	aS = I + base.I32_trunc_sat_f64_u(c4) + H<<3
	b4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b4 != e {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if b5 == e {
		goto aF
	}
w:
	b6 = 0
	aT = Fn1607(m, 2, b6)
	a = m.M
	c5 = *(*float64)(unsafe.Add(a, _consts[86]))
	aU = I + aT*24 + base.I32_trunc_sat_f64_u(c5)
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = H
	J = aT
	goto an
aD:
	aP = aN
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[87])) = H
	aV = I
	goto am
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(c+b9*24+aY)+16)) = J
	goto ap
aq:
	cc = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cc*24+L)+16)) = X
	goto ar
as:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ce*24+L)+16)) = G
	goto at
au:
	Y = 2147483647
	goto av
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(c+cg*24+a1)+16)) = Z
	goto ay
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, bo, b, F, ar, c, v, as, L, at, N, O, au, bp, av, aw int32
	var X, P, bq, br, bs, bt, h, ax, ay, Q, az, bu, G, aA, w, bv int32
	var bw, bx, aB, by, aC, Y, bz, i, aD, j, aE, e, bA, bB, aF, bC int32
	var bD, H, bE, bF, bG, aG, bH, aH, k, bI, bJ, aI, aJ, Z, d, x int32
	var bK, bL, bM, aK, bN, bO, bP, aL, aM, bQ, R, bR, aN, aa, aO, aP int32
	var aQ, bS, aR, I, bT, bU, bV, aS, bW, bX, bY, aT, bZ, b0, aU, b1 int32
	var S, b2, aV, ab, aW, aX, aY, b3, aZ, b4, a0, a1, ac int32
	var T, a2, ad, l, a3, b5, b6, b7, b8, n, b9, ae, o, a4, ca, cb int64
	var cc, cd, p, ce, cf, cg, y, a5, ch, ci, cj, af, q, ck, f, r int64
	var a6, z, a7, cl, a8, ag, s, cm, A, t, a9, cn, co, cp, ba, cq int64
	var cr, cs, ct, bb, cu, cv, U, cw, J, cx, bc, bd, be, cy, cz, bf int64
	var cA, cB, cC, bg int64
	var cD, cE, V, ah, cF, B, bh, ai, aj, cG, C, ak, cH, D, bi, bj float64
	var u, al, cI, g, bk, am, an, ao, cJ, E, bl, cK, W, bm, ap, aq float64
	var bn float64
	_, _, _, _ = bQ, bR, b1, b2
	K = 0
	T = 0
	bo = m.G0
	b = bo - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	cD = *(*float64)(unsafe.Add(a, _consts[89]))
	F = base.I32_trunc_sat_f64_u(cD)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(F)
	cE = *(*float64)(unsafe.Add(a, _consts[90]))
	ar = base.I32_trunc_sat_f64_u(cE)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ar)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	v = c + ar
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if K < as {
		goto C
	}
	L = K
D:
	at = 4
	if at < L {
		goto E
	}
	N = at
F:
	if 16777217 <= L {
		goto G
	}
	O = N << 3
	au = O + 16
	if uint32(au) < 8193 {
		goto H
	}
	bp = Fn3696(m, au, 72)
	a = m.M
	h = bp
m:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = ay + h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	az = h + 16
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	if O == ax {
		goto I
	}
	base.MemoryFill(m, ay+az, int32(0), O)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(h)
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if bu == 0 {
		goto J
	}
	G = K
	V = float64(0)
K:
	if -1 < G {
		w = G
		goto L
	}
	if base.F64_gt(V, float64(0)) != 0 {
		goto M
	}
	aA = 0
N:
	w = aA
L:
	if 2147483646 < uint32(w) {
		goto n
	}
	if base.F64_ne(V, base.F64_convert_i32_u(w)) != 0 {
		goto n
	}
	ah = float64(0)
	ad = 0
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bv) <= uint32(w) {
		B = ah
		n = ad
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bw) <= uint32(w) {
		B = ah
		n = ad
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bx+w<<3)))
	if l == 0 {
		B = ah
		n = ad
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto O
	}
	B = base.F64_reinterpret_i64(l)
	n = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b9
	Fn3779(m, b+528, h, b+288)
	a = m.M
	aC = G + 1
	if aC < G {
		goto P
	}
	Y = aC
Q:
	bh = base.F64_convert_i32_s(Y)
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(bh, base.F64_convert_i32_u(bz)) != 0 {
		G = Y
		V = bh
		goto K
	}
J:
	i = c + F
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD == 0 {
		goto o
	}
	j = c + h
	aE = aD
	ai = float64(0)
	e = 0
R:
	if e == 2147483647 {
		goto p
	}
	if base.F64_ne(ai, base.F64_convert_i32_u(e)) != 0 {
		goto p
	}
	aj = float64(0)
	ae = 0
	if uint32(aE) <= uint32(e) {
		C = aj
		p = ae
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bA) <= uint32(e) {
		C = aj
		p = ae
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bB+e<<3)))
	if o == 0 {
		C = aj
		p = ae
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto S
	}
	C = base.F64_reinterpret_i64(o)
	p = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ce = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cg
	bD = Fn3787(m, b+240, b+224)
	a = m.M
	if bD == 0 {
		goto a
	}
	H = e + 2
	if H == 2147483647 {
		goto T
	}
	ak = float64(0)
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bE) <= uint32(H) {
		D = ak
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bF) <= uint32(H) {
		D = ak
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+bG+H<<3)))
	if y == 0 {
		D = ak
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto U
	}
	D = base.F64_reinterpret_i64(y)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	aH = base.I32_trunc_sat_f64_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aH)
	k = c + aH
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = base.F64_convert_i32_u(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = base.F64_convert_i32_u(bJ)
	if base.F64_lt(bi, bj) != 0 {
		goto V
	}
	u = bj
W:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Z = base.I32_trunc_sat_f64_s(u)
X:
	if Z < 2 {
		goto b
	}
	d = 0
	x = c
Y:
	al = float64(0)
	af = 0
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bK) <= uint32(d) {
		g = al
		f = af
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bL) <= uint32(d) {
		g = al
		f = af
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = *(*int64)(unsafe.Add(a, uint32(x+bM)))
	if q == 0 {
		g = al
		f = af
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto Z
	}
	g = base.F64_reinterpret_i64(q)
	f = 1
g:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bN) <= uint32(d) {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bO) <= uint32(d) {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int64)(unsafe.Add(a, uint32(x+bP)))
	if r == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(r) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	cl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cl
	bk = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aM = Fn3801(m, b+176, b+160)
	a = m.M
	if aM != 2 {
		aR = aM
		goto r
	}
	bQ = base.B2i32(base.I32_wrap_i64(z) == 2)
	if base.I32_wrap_i64(z) == 2 {
		goto ab
	}
	am = bk
ac:
	R = base.I32_wrap_i64(f)
	bR = base.B2i32(R == 2)
	if R == 2 {
		goto ad
	}
	an = g
ae:
	if base.I32_wrap_i64(z) == 2 {
		goto af
	}
	a8 = z
ag:
	aN = base.I32_wrap_i64(a8)
	if R == 2 {
		goto ah
	}
	aa = R
ai:
	if aa&-129 != 67 {
		goto s
	}
	if aN != 1 {
		goto s
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto b
	}
	aO = base.I32_trunc_sat_f64_u(an)
	if aO != 0 {
		aQ = aO
		goto t
	}
u:
	I = d + 1
	if d == 2147483646 {
		goto aj
	}
	ao = float64(0)
	ag = 0
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bT) <= uint32(I) {
		E = ao
		A = ag
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bU) <= uint32(I) {
		E = ao
		A = ag
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = *(*int64)(unsafe.Add(a, uint32(x+bV+8)))
	if s == 0 {
		E = ao
		A = ag
		goto h
	}
	if 18444492273895866367 < uint64(s) {
		goto ak
	}
	E = base.F64_reinterpret_i64(s)
	A = 1
h:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bW) <= uint32(I) {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bX) <= uint32(I) {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int64)(unsafe.Add(a, uint32(x+bY+8)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
l:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cv
	W = E
	U = A
am:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	cw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	cx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	bm = *(*float64)(unsafe.Add(a, uint32(b)+432))
	aU = Fn3801(m, b+80, b+64)
	a = m.M
	if aU != 2 {
		aZ = aU
		goto v
	}
	b1 = base.B2i32(base.I32_wrap_i64(J) == 2)
	if base.I32_wrap_i64(J) == 2 {
		goto an
	}
	ap = bm
ao:
	S = base.I32_wrap_i64(U)
	b2 = base.B2i32(S == 2)
	if S == 2 {
		goto ap
	}
	aq = W
aq:
	if base.I32_wrap_i64(J) == 2 {
		goto ar
	}
	bc = J
as:
	aV = base.I32_wrap_i64(bc)
	if S == 2 {
		goto at
	}
	ab = S
au:
	if ab&-129 != 67 {
		goto w
	}
	if aV != 1 {
		goto w
	}
	if base.F64_ne(ap, float64(0)) != 0 {
		goto a
	}
	aW = base.I32_trunc_sat_f64_u(aq)
	if aW != 0 {
		aY = aW
		goto x
	}
y:
	if d+3 < Z {
		d = d + 2
		x = x + 16
		goto Y
	}
b:
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	be = 4676442855256883200
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	Fn1718(m, b, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	L = as
	goto D
E:
	N = L
	goto F
G:
	Fn3764(m, base.I64_extend_i32_u(N))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+23)>>3))+uint32(_consts[91]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[80]))))
	X = av * 12
	P = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[81])))
	bq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[82])))
	if !(uint32(bq) <= uint32(P)) {
		*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[81]))) = P + aw
		br = *(*int32)(unsafe.Add(a, _consts[83]))
		bs = 72
		*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(P)>>4)))) = uint8(bs)
		h = P
		goto m
	}
	bt = Fn3696(m, aw, 72)
	a = m.M
	h = bt
	goto m
M:
	aA = -1
	goto N
z:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+528))
	B = cF
	n = b8
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = V
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	Fn1759(m, b+528, b+320, b+304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto z
O:
	if l&4398046511104 != 0 {
		aB = b + 528
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto z
	}
	B = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	n = int64(uint64(l)>>43) & 255
	goto d
c:
	return
P:
	Y = 2147483647
	goto Q
o:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	ac = b + 528
	Fn3779(m, ac, F, b+32)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(l2)
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	cA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	Fn3779(m, ac, F, b+16)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	Fn3779(m, ac, F, b)
	a = m.M
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	m.G0 = b + 544
	return
A:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+528))
	C = cG
	p = cd
	goto e
p:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ai
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	ca = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	cc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	Fn1759(m, b+528, b+272, b+256)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	goto A
S:
	if o&4398046511104 != 0 {
		aF = b + 528
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto A
	}
	C = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	p = int64(uint64(o)>>43) & 255
	goto e
a:
	a0 = e + 3
	bn = base.F64_convert_i32_u(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(bn, base.F64_convert_i32_u(a1)) != 0 {
		aE = a1
		ai = bn
		e = a0
		goto R
	}
	goto o
B:
	cH = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = cH
	goto f
T:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(H)
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	ch = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	cj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cj
	Fn1759(m, b+528, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	goto B
U:
	if y&4398046511104 != 0 {
		aG = b + 528
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto B
	}
	D = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto f
q:
	if base.F64_lt(u, float64(0)) != 0 {
		goto av
	}
	aI = 2147483647
aw:
	if base.F64_ne(u, u) != 0 {
		goto ax
	}
	aJ = aI
ay:
	Z = aJ
	goto X
V:
	u = bi
	goto W
av:
	aI = -2147483648
	goto aw
ax:
	aJ = 0
	goto ay
Z:
	if q&4398046511104 != 0 {
		aK = b + 528
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		ck = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cI = *(*float64)(unsafe.Add(a, uint32(b)+528))
		g = cI
		f = ck
		goto g
	}
	g = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	f = int64(uint64(q)>>43) & 255
	goto g
i:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	goto j
aa:
	if r&4398046511104 != 0 {
		aL = b + 528
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
r:
	if aR == 0 {
		goto b
	}
	goto u
ab:
	am = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bk))
	goto ac
ad:
	an = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g))
	goto ae
af:
	a8 = 1
	goto ag
t:
	bS = *(*int32)(unsafe.Add(a, uint32(c+aQ)))
	aR = base.B2i32(bS == 0)
	goto r
s:
	if aa != 1 {
		goto b
	}
	if aN&-129 != 67 {
		goto b
	}
	if base.F64_ne(an, float64(0)) != 0 {
		goto b
	}
	aP = base.I32_trunc_sat_f64_u(am)
	if aP == 0 {
		goto u
	}
	aQ = aP
	goto t
ah:
	aa = 1
	goto ai
k:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	goto l
aj:
	bl = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bl
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	cn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	cp = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	Fn1759(m, b+528, b+144, b+128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bl
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+536))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn1759(m, b+432, b+112, b+96)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	W = cK
	U = ct
	goto am
ak:
	if s&4398046511104 != 0 {
		aS = b + 528
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		cm = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
		E = cJ
		A = cm
		goto h
	}
	E = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	A = int64(uint64(s)>>43) & 255
	goto h
al:
	if t&4398046511104 != 0 {
		aT = b + 528
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
v:
	if aZ == 0 {
		goto a
	}
	goto y
an:
	ap = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bm))
	goto ao
ap:
	aq = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	goto aq
ar:
	bc = 1
	goto as
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+aY)))
	aZ = base.B2i32(b3 == 0)
	goto v
w:
	if ab != 1 {
		goto a
	}
	if aV&-129 != 67 {
		goto a
	}
	if base.F64_ne(aq, float64(0)) != 0 {
		goto a
	}
	aX = base.I32_trunc_sat_f64_u(ap)
	if aX == 0 {
		goto y
	}
	aY = aX
	goto x
at:
	ab = 1
	goto au
}
func Fn1875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var co, b, cp, cq, A, S, aC, l, B, T, aD, aE, aF, aG, s, U int32
	var aH, V, aI, aJ, aK, aL, C, W, t, aM, aN, aO, X, Y, aP, aQ int32
	var aR, aS, aT, Z, aU, D, aV, cr, aW, aa, E, cs, aX, ab, aY, aZ int32
	var u, a0, a1, g, c, d, e, F, ct, ac, v, a2, a3, a4, a5, G int32
	var a6, cu, cv, a7, a8, w, ad, cw, a9, cx, ba, bb, cy, bc, H, cz int32
	var ae, af, I, bd, be, cA, J, ag, K, cB, bf, x, bg, bh, cC, bi int32
	var bj, cD, bk, ah, cE, cF, bl, ai, bm, bn, y, bo, cG, cH, aj, ak int32
	var al, cI, bp, cJ, n, cK, bq, cL, cM, cN, L, am, cO, cP, br, bs int32
	var bt, bu, bv, N, cQ, an, ao, cR, bw, bx, cS, O, by, cT, bz, bA int32
	var cU, bB, bC, ap, cV, cW, P, h, Q, bD, bE, cX, cY, bF, bG, cZ int32
	var bH, c0, c1, bI, bJ, bK, aq, c2, ar, bL, bM, bN, c3, c4, as, c5 int32
	var c6, c7, c8, c9, bO, o, bP, bQ, bR, at, bS, bT, au, da, i, p int32
	var db, dc, dd, bU, de, bV, bW, bX, bY, df, dg, bZ, dh, di, dj, b0 int32
	var b1, b2, b3, b4, dk, dl, dm, b5, b6, dn, b7, b8, do, dp, dq, b9 int32
	var dr, ds, av, dt, du, dv, aw, dw, dx, ca, dy, dz, dA, dB, cb, cc int32
	var dC, cd, ce, dD, dE, dF, cf, dG, dH, ax, dI, dJ, dK, ay, dL, dM int32
	var cg, dN, dO, dP int32
	var dQ, dR, dS, dT, j, az, ch, dU, dV, dW, dX, ci, cj, dY, dZ, ck int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, cl int64
	var f, R, ec, z, q, cm, aA, aB, cn, k, r float64
	_, _ = c6, dc
	co = m.G0
	b = co - 224
	m.G0 = b
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cp == 7 {
		goto v
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dR
	Fn1767(m, b+208, b+160)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto g
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dT
v:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = base.I32_wrap_i64(j)
	if A == 5 {
		g = 0
		goto h
	}
	S = base.I32_trunc_sat_f64_u(f)
	aC = 2147483647
	if uint32(S) < uint32(aC) {
		goto w
	}
	l = aC
x:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(B+S)))
	if A != 67 {
		goto y
	}
	aD = 1
	aE = T << (uint(aD) % 32)
	if aD <= aE {
		goto z
	}
	u = 374761393
f:
	a0 = (int32(uint32(u)>>15) ^ u) * -2048144777
	a1 = (int32(uint32(a0)>>13) ^ a0) * -1028477379
	g = int32(uint32(a1)>>16) ^ a1
h:
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(R)
	if c == 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + c
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if F != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = ct * 20
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = ac + v
	if A != 5 {
		goto B
	}
	if ac < 1 {
		goto a
	}
	a3 = base.I32_trunc_sat_f64_u(f)
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto C
	}
	a5 = a4
D:
	G = v
E:
	a6 = d + G
	cu = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if cu != a5 {
		goto F
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a6+18))))
	if cv&255 == 5 {
		n = G
		goto d
	}
F:
	a7 = G + 20
	if a7 < a2 {
		G = a7
		goto E
	}
a:
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d5
	cV = Fn1532(m, b+16, b, g, 15)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto g
	}
	k = float64(0)
	o = cV
	bP = 0
G:
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto i
	}
	at = base.I32_trunc_sat_f64_s(r)
H:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto j
	}
	au = base.I32_trunc_sat_f64_s(k)
I:
	da = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	p = i + c
	db = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if db&16 == da {
		goto J
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = dd + 1
J:
	bU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	if de != 0 {
		goto K
	}
	bV = i + o*20 + bU
	*(*int32)(unsafe.Add(a, uint32(bV+12))) = au
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = at
L:
	dh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b0 = 20
	b1 = i + dh
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+b0*o)))
	b3 = 3
	b4 = int32(uint32(b2)>>(uint(b3)%32)) & 252
	dk = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[92]))) = int32(int64(int32(1)<<(uint(b2)%32)) | int64(dk))
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(dl) < uint32(b3) {
		goto c
	}
	if c == 0 {
		goto c
	}
	dm = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[93]))
	if b5 == dm {
		goto c
	}
	b6 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(b5) {
		goto N
	}
	dn = *(*int32)(unsafe.Add(a, _consts[94]))
	b7 = int32(uint32(c) >> 5)
	b8 = dn + b7&134217472 + b7&224
	d8 = *(*int64)(unsafe.Add(a, uint32(b8)))
	d9 = *(*int64)(unsafe.Add(a, uint32(b8)+16))
	if d8&(int64(1)<<(uint(base.I64_extend_i32_u(b6))%64))&(d9^-1) == 0 {
		goto O
	}
N:
	do = *(*int32)(unsafe.Add(a, _consts[95]))
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(c)>>9)))) = uint8(dp)
O:
	dq = *(*int32)(unsafe.Add(a, _consts[83]))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(dq+b6))))
	if b9 == 7 {
		goto c
	}
	if b9 == 246 {
		goto c
	}
	dr = 7
	ds = *(*int32)(unsafe.Add(a, _consts[96]))
	av = int32(uint32(c) >> 13)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds+av))))
	switch dt + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
c:
	if bP == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	dB = 0
	cb = *(*int32)(unsafe.Add(a, _consts[93]))
	if cb == dB {
		goto b
	}
	cc = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cb) {
		goto R
	}
	dC = *(*int32)(unsafe.Add(a, _consts[94]))
	cd = int32(uint32(c) >> 5)
	ce = dC + cd&134217472 + cd&224
	ea = *(*int64)(unsafe.Add(a, uint32(ce)))
	eb = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	if ea&(int64(1)<<(uint(base.I64_extend_i32_u(cc))%64))&(eb^-1) == 0 {
		goto S
	}
R:
	dD = *(*int32)(unsafe.Add(a, _consts[95]))
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(c)>>9)))) = uint8(dE)
S:
	dF = *(*int32)(unsafe.Add(a, _consts[83]))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(dF+cc))))
	if cf == 7 {
		goto b
	}
	if cf == 246 {
		goto b
	}
	dG = 7
	dH = *(*int32)(unsafe.Add(a, _consts[96]))
	ax = int32(uint32(c) >> 13)
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+ax))))
	switch dI + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
b:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	m.G0 = b + 224
	return
g:
	return
w:
	l = S
	goto x
y:
	Z = T + l
	if T < 4 {
		aa = 374761393
		E = l
		goto V
	}
	aU = 374761393
	D = l
W:
	aV = D + 4
	cr = *(*int32)(unsafe.Add(a, uint32(B+4+D)))
	aW = base.I32_rotl(cr*-1028477379+aU, int32(17)) * 668265263
	if D+8 <= Z {
		aU = aW
		D = aV
		goto W
	}
	aa = aW
	E = aV
V:
	if Z == E {
		ab = aa
		goto X
	}
	cs = *(*int32)(unsafe.Add(a, uint32(B+E)+4))
	aX = -1
	ab = base.I32_rotl(cs&int32(int64(aX<<(uint((Z-E)<<3)%32))^int64(aX))*-1028477379+aa, int32(17)) * 668265263
X:
	aY = (int32(uint32(ab)>>15) ^ ab) * -2048144777
	aZ = (int32(uint32(aY)>>13) ^ aY) * -1028477379
	g = int32(uint32(aZ)>>16) ^ aZ
	goto h
z:
	aF = aE + l
	aG = 0
	s = l + 2
	U = aG
	aH = aG
	V = 374761393
Y:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(B+s+2))))
	aJ = int32(int64(aI&255<<(uint(U)%32)) | int64(aH))
	aK = U + 8
	if aK != 32 {
		C = aK
		W = aJ
		t = V
		goto Z
	}
	aL = 0
	C = aL
	W = aL
	t = base.I32_rotl(aJ*-1028477379+V, int32(17)) * 668265263
Z:
	aM = int32(uint32(aI) >> 8)
	if aM == 0 {
		X = C
		Y = W
		goto aa
	}
	aN = int32(int64(aM<<(uint(C)%32)) | int64(W))
	aO = C + 8
	if aO == 32 {
		goto ab
	}
	X = aO
	Y = aN
aa:
	if aF <= s {
		goto ac
	}
	aR = X
	aS = Y
	aT = t
ad:
	s = s + 2
	U = aR
	aH = aS
	V = aT
	goto Y
ac:
	if X == 0 {
		u = t
		goto f
	}
	u = base.I32_rotl(Y*-1028477379+t, int32(17)) * 668265263
	goto f
ab:
	aP = base.I32_rotl(aN*-1028477379+t, int32(17)) * 668265263
	aQ = 0
	if s < aF {
		aR = aQ
		aS = aQ
		aT = aP
		goto ad
	}
	u = aP
	goto f
e:
	h = P + -1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if Q != 0 {
		goto ae
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = h * 20
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d+bD+bE+16))))
	if cX&1 != 0 {
		goto af
	}
	as = 0
	aB = float64(0)
k:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if c5&16 == 0 {
		goto ag
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = c7 + 1
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = 15
	*(*uint8)(unsafe.Add(a, uint32(d+c8+h*20)+16)) = uint8(c9)
	bO = as
	cn = aB
ah:
	k = cn
	o = h
	bP = base.B2i32(2 < uint32(bO))
	goto G
ai:
	P = am + 1
	goto e
l:
	if ap != 0 {
		P = ap
		goto e
	}
	goto a
m:
	if base.F64_lt(q, float64(0)) != 0 {
		goto aj
	}
	bB = 2147483647
ak:
	if base.F64_ne(q, q) != 0 {
		goto al
	}
	bC = bB
am:
	ap = bC
	goto l
A:
	if A != 5 {
		goto an
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bq == 0 {
		goto a
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[72]))
	cN = *(*int32)(unsafe.Add(a, uint32(d+cM+F*24)+8))
	L = cN + d + 17
	am = cL
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(L+-5)))
	if cO != base.I32_trunc_sat_f64_u(f) {
		goto ap
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cP&255 == 5 {
		goto ai
	}
ap:
	br = am + 1
	if bq != br {
		L = L + 12
		am = br
		goto ao
	}
	goto a
d:
	if n == 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(n-cK), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ap = base.I32_trunc_sat_f64_s(q)
	goto l
B:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a8&8 != 0 {
		goto aq
	}
	if ac < 1 {
		goto a
	}
	w = v
ar:
	ad = d + w
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cw != g {
		goto as
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if a9 == base.I32_trunc_sat_f64_u(f) {
		n = w
		goto d
	}
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(ad+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(a9)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ch
	dU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dV
	cx = Fn3787(m, b+64, b+48)
	a = m.M
	if cx != 0 {
		n = w
		goto d
	}
as:
	ba = w + 20
	if ba < a2 {
		w = ba
		goto ar
	}
	goto a
C:
	a5 = a3
	goto D
aq:
	if a8&32 == 0 {
		goto at
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dX
	bb = b + 208
	cy = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*float64)(unsafe.Add(a, uint32(b+112)))
	H = bc + base.I32_trunc_sat_f64_u(ec)
	cz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ae = bc + cz
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+19)))
	I = af & 31
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	be = int32(1) << (uint(af) % 32)
	if be < 16 {
		J = cy
		goto n
	}
	if 15 < uint32(I) {
		goto au
	}
	z = base.F64_convert_i32_u(int32(5) << (uint(I) % 32))
av:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto o
	}
	J = base.I32_trunc_sat_f64_s(z)
n:
	ag = int32(int64(ae) + int64(int32(20)<<(uint(af)%32)))
	if J == 0 {
		goto aw
	}
	base.MemoryFill(m, ag, int32(0), J)
aw:
	if bd < 1 {
		goto ax
	}
	K = 0
ay:
	cB = *(*int32)(unsafe.Add(a, uint32(ae+K*20)))
	bf = cB
az:
	x = bf & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if be < 32769 {
		goto aA
	}
	bg = 2
	bh = ag + int32(uint32(x)>>(uint(bg)%32))*20 + x<<(uint(bg)%32)&12
	cC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cC != 0 {
		goto p
	}
	bi = K + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	ah = bi
aB:
	if ah != bd {
		K = ah
		goto ay
	}
ax:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(bb))) = ci
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = ci
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	cF = cE & 223
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(cF)
at:
	bl = d + v
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+19)))
	bm = int32(int64(bl) + int64(int32(20)<<(uint(ai)%32)))
	bn = g
aC:
	y = bn & int32(int64(int32(2)<<(uint(ai)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ai)%32) < 32769 {
		goto aD
	}
	bo = 2
	cG = *(*int32)(unsafe.Add(a, uint32(bm+int32(uint32(y)>>(uint(bo)%32))*20+y<<(uint(bo)%32)&12)))
	aj = cG
aE:
	if aj == 0 {
		goto a
	}
	ak = v + -20 + aj*20
	al = d + ak
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if cI != g {
		goto aF
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bp == base.I32_trunc_sat_f64_u(f) {
		n = ak
		goto d
	}
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(al)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	dY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	cJ = Fn3787(m, b+96, b+80)
	a = m.M
	if cJ != 0 {
		n = ak
		goto d
	}
aF:
	bn = y + 1
	goto aC
o:
	cA = Fn3683(m, z)
	a = m.M
	J = cA
	goto n
au:
	z = base.F64_convert_i32_s(int32(10) << (uint(I) % 32))
	goto av
aG:
	bk = K + 1
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(bk)
	ah = bk
	goto aB
p:
	bf = x + 1
	goto az
aA:
	bj = ag + x>>3*20 + x<<1&14
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if cD == 0 {
		goto aG
	}
	goto p
aD:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bm+y>>3*20+y<<1&14))))
	aj = cH
	goto aE
an:
	if F == 1 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[72]))
	bt = F * 24
	bu = bs + bt
	bv = d + bu
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+6)))
	if 11 < uint32(N) {
		goto aH
	}
	if N == 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	an = d + cQ + 8
	ao = 0
aI:
	cR = *(*int32)(unsafe.Add(a, uint32(an)))
	if cR == g {
		goto aJ
	}
	bw = ao + 1
	if N != bw {
		an = an + 12
		ao = bw
		goto aI
	}
	goto a
q:
	cT = *(*int32)(unsafe.Add(a, uint32(d+by+bt)+8))
	bz = d + cT + O*12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == base.I32_trunc_sat_f64_u(f) {
		P = O
		goto e
	}
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(bz+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(bA)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ck
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d1
	cU = Fn3787(m, b+144, b+128)
	a = m.M
	if cU == 0 {
		goto a
	}
	P = O
	goto e
aJ:
	O = ao + 1
	by = bs
	goto q
aH:
	bx = Fn2050(m, bu, N, g)
	a = m.M
	if bx == 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[72]))
	O = bx
	by = cS
	goto q
aj:
	bB = -2147483648
	goto ak
al:
	bC = 0
	goto am
r:
	c3 = *(*int32)(unsafe.Add(a, uint32(d+bM+bL)+8))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+c3+bN+16))))
	if c4 == 15 {
		bO = ar
		cn = aA
		goto ah
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	Fn1533(m, b+208, b+32)
	a = m.M
	as = ar
	aB = aA
	goto k
s:
	bK = *(*int32)(unsafe.Add(a, uint32(d+bJ+bI)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	if bK != 0 {
		goto aK
	}
	aq = 0
aL:
	cm = base.F64_convert_i32_s(bK)
	if Q == 0 {
		as = aq
		aB = cm
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[72]))
	ar = aq
	aA = cm
	bL = Q * 24
	bM = c2
	bN = h * 12
	goto r
aM:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = c1
	bJ = h<<3 + h&-8 + 8
	goto s
af:
	bI = bD
	bJ = bE + 8
	goto s
ae:
	cY = 0
	bF = *(*int32)(unsafe.Add(a, _consts[72]))
	bG = Q * 24
	cZ = *(*int32)(unsafe.Add(a, uint32(d+bF+bG)+8))
	bH = h * 12
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+cZ+bH+16))))
	if c0&1 != 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	ar = cY
	aA = float64(0)
	bL = bG
	bM = bF
	bN = bH
	goto r
aK:
	aq = 6
	goto aL
i:
	if base.F64_lt(r, float64(0)) != 0 {
		goto aN
	}
	bQ = 2147483647
aO:
	if base.F64_ne(r, r) != 0 {
		goto aP
	}
	bR = bQ
aQ:
	at = bR
	goto H
aN:
	bQ = -2147483648
	goto aO
aP:
	bR = 0
	goto aQ
j:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aR
	}
	bS = 2147483647
aS:
	if base.F64_ne(k, k) != 0 {
		goto aT
	}
	bT = bS
aU:
	au = bT
	goto I
aR:
	bS = -2147483648
	goto aS
aT:
	bT = 0
	goto aU
aV:
	di = *(*int32)(unsafe.Add(a, _consts[72]))
	dj = *(*int32)(unsafe.Add(a, uint32(i+di+bZ*24)+8))
	b0 = bW
	b1 = i + dj + 8
	goto M
K:
	bW = 12
	bX = o << 3
	bY = i + bX + o&-8 + bU
	*(*int32)(unsafe.Add(a, uint32(bY+bW))) = au
	*(*int32)(unsafe.Add(a, uint32(bY+8))) = at
	df = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dg = 255
	*(*uint8)(unsafe.Add(a, uint32(i+df+o+bX&-64))) = uint8(dg)
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	if bZ != 0 {
		goto aV
	}
	goto L
t:
	dA = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*uint8)(unsafe.Add(a, uint32(dA+int32(uint32(c)>>4)))) = uint8(dr)
	goto c
Q:
	if c&8191 != 0 {
		goto c
	}
	goto t
P:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[97]))
	aw = dv + av*12
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	if dw&8 == du {
		ca = av
		goto aW
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ca = dx
aW:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	dz = base.I32_rem_u_s(c-ca<<13, dy)
	if dz == 0 {
		goto t
	}
	goto c
u:
	dP = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(c)>>4)))) = uint8(dG)
	goto b
U:
	if c&8191 != 0 {
		goto b
	}
	goto u
T:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[97]))
	ay = dK + ax*12
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if dL&8 == dJ {
		cg = ax
		goto aX
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cg = dM
aX:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	dO = base.I32_rem_u_s(c-cg<<13, dN)
	if dO == 0 {
		goto u
	}
	goto b
	goto b
}
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, A, x, k, X, Y, Z, aa, ab, ac, B, C, D, ad, ae, af int64
	var l, ag, E, ah, ai, aj, f, F, ak, al, am, G, an, ao, ap, aq int64
	var n, ar, as, H, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, I, aO, aP, aQ, aR, aS, J int64
	var aT, aU, K, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var L, a8, a9, ba, bb, bc, N, bd, be, bf, bg, o, O, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, p int64
	var bC, b, bD, y, bE, bF, bG, bH, q, r, bI, P, g, e, bJ, bK int32
	var bL, bM, Q, h, bN, bO, bP, R, bQ, bR, bS, bT, S, s, bU, bV int32
	var bW, bX, T, t, bY, U, z, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, j, u, b8, v, d, b9, ca, V, i, cb, cc, W, w float64
	_ = bM
	c = 0
	bC = m.G0
	b = bC - 992
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD != 0 {
		goto o
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l3))) = A
o:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	if x != 7 {
		goto p
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto h
	}
p:
	y = base.I32_wrap_i64(x)
	if uint32(y+-1) < 2 {
		goto i
	}
	if y == 195 {
		goto i
	}
	if y != 67 {
		goto q
	}
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	X = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	Fn1909(m, b+768, b+656, b+640, b+624)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
r:
	B = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	Fn1760(m, b+976, b+608)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bG != 6 {
		goto s
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = j
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	ad = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	af = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	Fn1541(m, b+976, b+592, b+576)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+976))
	l = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if base.I32_wrap_i64(l) != 72 {
		goto c
	}
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(b)+952)))
	if ag != 72 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = base.I32_trunc_sat_f64_u(u)
	bI = *(*int32)(unsafe.Add(a, uint32(q+r)+12))
	if bI != 0 {
		goto c
	}
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	P = base.I32_trunc_sat_f64_u(b8)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(P)
	v = base.F64_convert_i32_u(r)
	if base.F64_gt(j, float64(0)) == 0 {
		p = E
		w = v
		goto d
	}
	g = q + P
	e = 0
	d = float64(0)
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bJ) <= uint32(e) {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bK) <= uint32(e) {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int64)(unsafe.Add(a, uint32(q+bL+e<<3)))
	if ah == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aj
	bM = base.B2i32(-1 < e)
	if -1 < e {
		h = e
		goto u
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto v
	}
	Q = 0
w:
	h = Q
u:
	if 2147483646 < uint32(h) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bN) <= uint32(h) {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bO) <= uint32(h) {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+bP+h<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
g:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aU
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	Fn3633(m, b+896, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if -1 < e {
		t = e
		goto z
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto A
	}
	T = 0
B:
	t = T
z:
	if 2147483646 < uint32(t) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(t)) != 0 {
		goto k
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	Fn3771(m, r, t, b+208)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
b:
	U = e + 1
	if U < e {
		goto C
	}
	z = U
D:
	V = base.F64_convert_i32_s(z)
	if base.F64_gt(j, V) != 0 {
		e = z
		d = V
		goto t
	}
	p = 72
	w = v
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 992
	return
E:
	Fn3694(m, 42, 26024)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3694(m, 42, 26096)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.F64_gt(j, float64(0)) == 0 {
		p = l
		w = u
		goto d
	}
	i = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = i
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	bf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bf
	Fn1761(m, b+976, b+560, b+544)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_eq(cb, float64(0)) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = i
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bg
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	if o == 0 {
		goto l
	}
	if o != 7 {
		goto H
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(cc) == 0 {
		goto l
	}
H:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = i
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	bj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bj
	Fn1762(m, b+976, b+528, b+512)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = i
	if base.I32_wrap_i64(o) != 6 {
		goto E
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	Fn3633(m, b+784, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	Fn1763(m, b+976, b+416, b+400, b+384)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
G:
	W = base.F64_add(i, float64(1))
	if base.F64_lt(W, j) != 0 {
		i = W
		goto F
	}
	p = l
	w = u
	goto d
h:
	Fn3694(m, 42, 4816)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ac
	goto r
a:
	return
s:
	Fn3694(m, 42, 25992)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = J
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	an = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn1761(m, b+976, b+192, b+176)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_eq(b9, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aq
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	if n == 0 {
		goto m
	}
	if n != 7 {
		goto I
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto m
	}
I:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = as
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	at = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	av = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn1759(m, b+976, b+160, b+144)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = d
	if base.I32_wrap_i64(n) != 6 {
		goto J
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	Fn3633(m, b+832, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if -1 < e {
		s = e
		goto K
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto L
	}
	S = 0
M:
	s = S
K:
	if 2147483646 < uint32(s) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto n
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	Fn3771(m, r, s, b)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aN
	goto b
v:
	Q = -1
	goto w
j:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	ak = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	am = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	Fn1759(m, b+864, b+368, b+352)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto y
x:
	if f&4398046511104 != 0 {
		R = b + 976
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
J:
	Fn3694(m, 42, 26024)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 26096)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	S = -1
	goto M
n:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn1764(m, b+816, b+48, b+32, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
A:
	T = -1
	goto B
k:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	ba = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	Fn1764(m, b+880, b+256, b+240, b+224)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
C:
	z = 2147483647
	goto D
}
func Fn1928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, w, n, ab, ac, ad, ae, af, ag, A, B, o, C, ah, ai int64
	var aj, p, D, ak, q, al, am, E, an, ao, ap, aq, F, ar, as, at int64
	var G, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, H, r int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, e, aV int64
	var aW, aX, aY, I, aZ, a0, a1, J, a2, a3, a4, a5, a6, K, s, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, L, bi, bj, N, t, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, b, bw, x, bx, by, bz, u, O, bA, bB, bC, bD, bE, y, bF int32
	var bG, P, bH, bI, bJ, bK, bL, bM, bN, bO, Q, f, R, S, v, bP int32
	var bQ, bR, T, g, bS, bT, bU, U, bV, bW, bX, bY, bZ int32
	var b0, h, b1, V, W, i, j, X, Y, k, l, b2, Z, b3, c, b4 float64
	var aa float64
	d = 0
	bv = m.G0
	b = bv - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw != 0 {
		goto o
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
o:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto f
	}
	if w != 7 {
		goto p
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto f
	}
p:
	x = base.I32_wrap_i64(w)
	if uint32(x+-1) < 2 {
		goto g
	}
	if x == 195 {
		goto g
	}
	if x != 67 {
		goto q
	}
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ae
	Fn1909(m, b+800, b+672, b+656, b+640)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	Fn1760(m, b+944, b+624)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz != 6 {
		goto s
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+944))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = u + base.I32_trunc_sat_f64_u(b1)
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(bA)
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	C = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	ah = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ah
	V = float64(0)
	bB = Fn3799(m, b+608, b+592)
	a = m.M
	if base.F64_ne(h, V) != 0 {
		goto t
	}
	if bB == -1 {
		goto u
	}
t:
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bC)
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	D = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	ak = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	bD = Fn3799(m, b+576, b+560)
	a = m.M
	if bD != -1 {
		k = V
		goto h
	}
	W = float64(0)
	q = 2
	i = W
	j = W
v:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	if 1 < uint64(q+-1) {
		goto w
	}
	X = float64(0)
	y = base.F64_gt(j, X) | base.F64_lt(j, X) ^ 1
i:
	if base.F64_lt(i, h) == 0 {
		goto j
	}
	if y == 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	ap = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn1761(m, b+944, b+48, b+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(Y, float64(0)) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	at = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn1762(m, l0, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
x:
	q = aq
	i = base.F64_add(i, float64(1))
	j = Y
	goto v
b:
	m.G0 = b + 960
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	Q = base.I32_trunc_sat_f64_u(b3)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(Q)
	if base.F64_lt(k, h) == 0 {
		goto b
	}
	f = u + Q
	c = k
z:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	v = base.I32_trunc_sat_f64_s(c)
A:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bP) <= uint32(v) {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bQ) <= uint32(v) {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(u+bR+v<<3)))
	if aS == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	g = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(g) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bS) <= uint32(g) {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bT) <= uint32(g) {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(u+bU+g<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
e:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
D:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	Fn2507(m, b+944, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
n:
	aa = base.F64_add(c, float64(1))
	if base.F64_lt(aa, h) != 0 {
		c = aa
		goto z
	}
	goto b
E:
	Fn3694(m, 42, 53264)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn3694(m, 42, 53264)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3694(m, 42, 53232)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 4816)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ag
	goto r
a:
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if P == 72 {
		goto y
	}
	if base.F64_lt(k, h) == 0 {
		goto b
	}
	l = k
F:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = l
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	aw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aw
	Fn1761(m, b+944, b+528, b+512)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(b2, float64(0)) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = l
	if base.B2i32(P|128 == 195) == 0 {
		goto H
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	Fn1679(m, b+832, b+496, b+480)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
I:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = l
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	Fn2507(m, b+944, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
G:
	Z = base.F64_add(l, float64(1))
	if base.F64_lt(Z, h) != 0 {
		l = Z
		goto F
	}
	goto b
J:
	if base.F64_eq(j, float64(0)) != 0 {
		goto E
	}
	k = i
	goto h
w:
	if base.B2i32(q == 0) != 0 {
		y = 1
		goto i
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	bE = Fn3680(m, b+544)
	a = m.M
	y = base.B2i32(bE == 0)
	goto i
j:
	goto J
H:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	Fn1759(m, b+944, b+464, b+448)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aG
	goto I
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto K
	}
	R = 2147483647
L:
	if base.F64_ne(c, c) != 0 {
		goto M
	}
	S = R
N:
	v = S
	goto A
K:
	R = -2147483648
	goto L
M:
	S = 0
	goto N
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = L
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	Fn1761(m, b+944, b+208, b+192)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(b4, float64(0)) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	Fn1759(m, b+832, b+176, b+160)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	bd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	Fn2507(m, b+944, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto n
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto O
	}
	T = 0
P:
	g = T
	goto B
O:
	T = -1
	goto P
m:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	Fn1759(m, b+848, b+336, b+320)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto D
C:
	if e&4398046511104 != 0 {
		U = b + 944
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
}
func Fn2150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, a5, b, J, v, w, K, a6, f, a7, e, j, a8, a9, ba, L int32
	var bb, N, O, P, x, l, bc, bd, be, n, y, Q, R, S, bf, bg int32
	var bh, bi, bj, T, bk, U, V, bl, bm, W, z, A, k, X, bn, bo int32
	var Y, bp, Z, bq, aa, ab, c, d, ac, br, bs, bt, B, bu, bv, bw int32
	var ad, bx, by, bz, bA, ae, af, ag, C, o, bB, bC, bD, p, D, ah int32
	var ai, aj, bE, bF, ak, al, am, E, q, bG, bH, bI, r, F, an, ao int32
	var ap, bJ, bK, bL, aq, ar, G, as, at, bM, H, bN, bO, bP int32
	var s, bQ, bR, g, au, av, aw, ax, ay, az, aA, aB, aC, bS, bT, bU int64
	var aD, aE, bV, bW, bX, bY, aF, aG, h, aH, bZ, b0, t, b1, b2, b3 int64
	var b4, b5, b6, i, aI, aJ, b7, b8, b9, ca, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, cb, cc, cd, aT, aU, ce, cf, cg, ch, aV, aW, ci, cj int64
	var aX, aY, aZ, ck, cl, cm, a0, a1, cn, co, cp, cq, cr int64
	var cs, a2, a3, a4, I float64
	_, _, _ = bk, bm, bn
	u = 0
	a5 = m.G0
	b = a5 - 1072
	m.G0 = b
	J = -1
	v = u
	w = u
	K = u
l:
	if J == 1 {
		c = v
		d = w
		ac = K
		goto h
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = w
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	Fn2151(m, b+616, b+464)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 72
	cs = *(*float64)(unsafe.Add(a, uint32(b)+616))
	f = base.I32_trunc_sat_f64_u(cs)
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = base.F64_convert_i32_u(f)
	a7 = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	j = e + f
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a8 == a7 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a9 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+ba)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
c:
	av = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	ay = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	bb = Fn3801(m, b+448, b+432)
	a = m.M
	switch bb {
	case 0, 2:
		goto n
	default:
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
	N = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	O = 7
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[80]))))
	x = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[81])))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	if uint32(bc) <= uint32(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[81]))) = l + P
	bd = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(l)>>4)))) = uint8(O)
	n = l
p:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	y = e + n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 281474976841728
	Q = n + 16
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto q
	}
	S = R
r:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aB
	aC = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	a2 = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+808)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	bS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	Fn1780(m, b+776, b+400, b+384, b+368, 344506837)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aD
	aE = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
	bV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	bX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	Fn1780(m, b+744, b+352, b+336, b+320, 931225541)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	I = a2
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 1072
	return
a:
	bL = int32(m.ExcTag)
	cr = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bL == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
h:
	if ac != 0 {
		goto u
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b4
	Fn2464(m, b+552, b+272, b+256, b+240)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bt + -1
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b6
	B = c + d
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if bu == bs {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bv == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bw)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
e:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aN
	aO = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	bA = Fn3801(m, b+224, b+208)
	a = m.M
	switch bA {
	case 0, 2:
		goto w
	default:
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	af = 7
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[80]))))
	C = ae * 12
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	if uint32(bB) <= uint32(o) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81]))) = o + ag
	bC = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(o)>>4)))) = uint8(af)
	p = o
y:
	D = c + p
	*(*int64)(unsafe.Add(a, uint32(D))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	ah = p + 16
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto z
	}
	aj = ai
A:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aj
	aQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aQ
	a3 = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = a3
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aR
	aS = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	cb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	cc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	Fn1780(m, b+904, b+80, b+64, b+48, 344506837)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aT
	aU = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn1780(m, b+872, b+32, b+16, b, 931225541)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	I = a3
	goto i
b:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	goto c
m:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
		L = b + 600
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
n:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	aG = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	Fn3771(m, f, 0, b+416)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bh) < 2 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bi) <= 1 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+bj)+8))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
g:
	bk = 0
	U = *(*int32)(unsafe.Add(a, _consts[48]))
	V = U + 1
	*(*int32)(unsafe.Add(a, _consts[48])) = V
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b0
	bl = *(*int32)(unsafe.Add(a, _consts[49]))
	if U < bl {
		Z = V
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	bm = 0
	W = *(*int32)(unsafe.Add(a, _consts[48]))
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	if W <= z {
		X = z
		goto C
	}
	A = z
D:
	if A != 0 {
		goto E
	}
	k = 8
F:
	if k < W {
		A = k
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = k
	X = k
C:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[50]))
	Y = Fn1423(m, bo, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = Y
	if Y != 0 {
		goto G
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	be = Fn3696(m, P, O)
	a = m.M
	n = be
	goto p
q:
	S = Q
	goto r
f:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	goto g
B:
	if h&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
		T = b + 568
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
j:
	bq = *(*int32)(unsafe.Add(a, _consts[50]))
	aa = bq + Z*164 + -164
	ab = b + 484
	if ab == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	c = e
	d = f
	ac = 0
	goto h
G:
	bp = *(*int32)(unsafe.Add(a, _consts[48]))
	Z = bp
	goto j
E:
	k = A << 1
	goto F
H:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	goto e
u:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = by + -1
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	aJ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	b7 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	Fn3771(m, d, bx, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ca
	Fn3692(m, b+288)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
		ad = b + 504
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
w:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	Fn3771(m, d, 0, b+192)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	al = 7
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[80]))))
	E = ak * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82])))
	if uint32(bG) <= uint32(q) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81]))) = q + am
	bH = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(q)>>4)))) = uint8(al)
	r = q
J:
	F = c + r
	*(*int64)(unsafe.Add(a, uint32(F))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	an = r + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto K
	}
	ap = ao
L:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ap
	aX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aX
	a4 = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1048)) = a4
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aY
	aZ = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	cl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	Fn1780(m, b+1016, b+176, b+160, b+144, 344506837)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a0
	a1 = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = d
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	cp = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	Fn1780(m, b+984, b+128, b+112, b+96, 931225541)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	I = a4
	goto i
x:
	bD = Fn3696(m, ag, af)
	a = m.M
	p = bD
	goto y
z:
	aj = ah
	goto A
I:
	bI = Fn3696(m, am, al)
	a = m.M
	r = bI
	goto J
K:
	ap = an
	goto L
s:
	aq = int32(cr)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 484
	at = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if at == 0 {
		goto k
	}
	if as == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if bM == as {
		goto M
	}
	H = 0
N:
	if H != 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(b)+1068))
		bO = *(*int32)(unsafe.Add(a, uint32(b)+1064))
		J = H
		v = bO
		w = bN
		K = ar
		goto l
	}
	Fn21(m, G, ar)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	H = at
	goto N
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var S, a, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, f, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, k, aU, aV, aW, aX int64
	var l, aY, aZ, a0, a1, a2, n, a3, a4, a5, a6, g, a7, a8, a9, o int64
	var p, d, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, e, bk, bl, bm int64
	var bn, h, bo, bp, bq, q, r, br, bs, bt, bu, bv, bw, s, t, bx int64
	var by, bz, bA, u, v, bB, bC, bD, bE, bF, bG, bH, bI, bJ, i, bK int64
	var bL, bM, w, x, bN, bO, bP, bQ, bR, bS, y, z, bT, bU, bV, bW int64
	var A, B, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, C, D, b8, E, F, G, H, I, J, b9, K, L, N, O float64
	var j, P, ca, Q, R float64
	_, _ = V, W
	S = m.G0
	a = S - 5072
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto h
	}
	T = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(T-(a+960)) < 131073 {
		goto h
	}
	Fn1427(m, a+960)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	V = 8
	aK = *(*int64)(unsafe.Add(b, _consts[99]))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aK
	W = 0
	aL = *(*int64)(unsafe.Add(b, _consts[100]))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	aM = *(*int64)(unsafe.Add(b, _consts[99]))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aM
	aN = *(*int64)(unsafe.Add(b, _consts[100]))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aP
	Fn2464(m, a+944, a+672, a+656, a+640)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(a)+952))
	if Y != 7 {
		goto m
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	if base.I32_trunc_sat_f64_u(b6) == 0 {
		goto b
	}
m:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aR
	Fn3806(m, a+928, a+624, 371048, 1708712)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if aa != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	ab = *(*int32)(unsafe.Add(b, _consts[1]))
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ac = *(*int32)(unsafe.Add(b, uint32(ab+base.I32_trunc_sat_f64_u(b7))))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(ac)
o:
	k = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if 1 < uint64(k+-1) {
		goto p
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+912))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
d:
	m.G0 = a + 5072
	return
a:
	return
e:
	o = *(*int64)(unsafe.Add(b, _consts[101]))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = o
	p = *(*int64)(unsafe.Add(b, _consts[102]))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = o
	ba = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bb
	Fn2464(m, a+3024, a+496, a+480, a+464)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bf
	Fn3806(m, a+880, a+448, 370808, 1708928)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bj
	Fn2471(m, a+896, a+432, a+416)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	bk = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bl
	ap = Fn3804(m, a+400, a+384)
	b = m.M
	if ap == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto d
n:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aT
	Fn2465(m, a+912, a+608)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
c:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aX
	Fn3806(m, a+3024, a+576, 371368, 1708784)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = l
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aY
	if base.I32_wrap_i64(l) != 72 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	ag = *(*int32)(unsafe.Add(b, _consts[1]))
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+928))
	ah = *(*int32)(unsafe.Add(b, uint32(ag+base.I32_trunc_sat_f64_u(b8))))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_u(ah)
s:
	n = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if 1 < uint64(n+-1) {
		goto t
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+912))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto f
	}
	goto b
p:
	if k == 0 {
		goto c
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aV
	ae = Fn3680(m, a+592)
	b = m.M
	if ae != 0 {
		goto b
	}
	goto c
r:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a0
	Fn2465(m, a+3024, a+560)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = a2
	goto s
f:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a6
	Fn3806(m, a+3024, a+528, 371376, 1708856)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = g
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = a7
	if 1 < uint64(g+-1) {
		goto u
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+928))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto b
	}
	goto e
t:
	if n == 0 {
		goto f
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a4
	aj = Fn3680(m, a+544)
	b = m.M
	if aj != 0 {
		goto b
	}
	goto f
u:
	if g == 0 {
		goto e
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a9
	al = Fn3680(m, a+512)
	b = m.M
	if al == 0 {
		goto e
	}
	goto b
q:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bn
	Fn3806(m, a+3024, a+368, 370832, 1709000)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bo
	if 1 < uint64(h+-1) {
		goto v
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+928))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto i
	}
g:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bJ
	Fn3806(m, a+3024, a+176, 370912, 1709144)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = i
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bK
	if 1 < uint64(i+-1) {
		goto w
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+928))
	O = float64(0)
	f = base.F64_gt(N, O) | base.F64_lt(N, O) ^ 1
j:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 2
	j = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = j
	P = float64(0)
	if base.F64_gt(j, P)|base.F64_lt(j, P) != 0 {
		goto x
	}
	w = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = x
	bN = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn2471(m, a+3024, a+144, a+128)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bS
	Fn3806(m, a+3024, a+112, 370912, 1709216)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = y
	Fn2278(m, a+848, a+96)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 33030144 <= uint32(a+3024) {
		goto k
	}
	aF = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aF-(a+3024)) < 131073 {
		goto k
	}
	Fn1427(m, a+3024)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
k:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bW
	Fn2268(m, a+3008, a+80, a+64)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 2
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = A
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = B
	bX = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bY
	ca = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	if base.F64_ne(ca, float64(-1)) != 0 {
		goto y
	}
	Q = float64(0)
z:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	if bZ == 1 {
		goto A
	}
	R = float64(1)
B:
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = R
	Fn2471(m, a+704, a+48, a+32)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a))) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b3
	aJ = Fn3804(m, a+16, a)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = base.F64_convert_i32_s(aJ)
x:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b5
	goto d
i:
	q = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = q
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = r
	br = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	Fn2471(m, a+3024, a+336, a+320)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bw
	Fn3806(m, a+3024, a+304, 370832, 1709072)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = s
	Fn2371(m, a+864, a+288)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if 33030144 <= uint32(a+3024) {
		goto l
	}
	av = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(av-(a+3024)) < 131073 {
		goto l
	}
	Fn1427(m, a+3024)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
l:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bA
	Fn2268(m, a+3008, a+272, a+256)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 2
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = u
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = v
	bB = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bC
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	if base.F64_ne(b9, float64(-1)) != 0 {
		goto C
	}
	K = float64(0)
D:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	if bD == 1 {
		goto E
	}
	L = float64(1)
F:
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = L
	Fn2471(m, a+752, a+240, a+224)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bH
	az = Fn3804(m, a+208, a+192)
	b = m.M
	if az != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto d
v:
	if h == 0 {
		goto g
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bq
	ar = Fn3680(m, a+352)
	b = m.M
	if ar == 0 {
		goto g
	}
	goto i
C:
	K = float64(1)
	goto D
E:
	L = K
	goto F
w:
	if base.B2i32(i == 0) != 0 {
		f = 1
		goto j
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bM
	aB = Fn3680(m, a+160)
	b = m.M
	f = base.B2i32(aB == 0)
	goto j
y:
	Q = float64(1)
	goto z
A:
	R = Q
	goto B
}
func Fn2399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var n, o, ab, ac, ad, ae, g, af, ag, ah, ai, aj, ak, al, am, an int32
	var p, q, ao, ap, aq, r, ar, as, s, at, au, t, i, av, aw, ax int32
	var ay, az, aA int32
	var c, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, u, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, v int64
	var w, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, d int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, x, bH, bI, bJ, bK, bL, y int64
	var bM, bN, bO, bP, bQ, z, bR, bS, bT, bU, bV, A, bW, bX, bY, bZ int64
	var b0, B, b1, b2, b3, b4, b5, C, b6, b7, b8, b9, ca, D, E, cb int64
	var cc int64
	var cd, F, ce, G, cf, cg, e, ch, ci, j, k, cj, H, f, I, ck float64
	var h, J, cl, l, K, cm, cn float64
	_, _, _ = ae, af, av
	L = m.G0
	b = L - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+832)) < 131073 {
		goto f
	}
	Fn1427(m, b+832)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+base.I32_trunc_sat_f64_u(cd))))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(R)
p:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aI
	Fn2396(m, b+800, b+656, b+640)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aK
	Fn2398(m, b+784, b+624)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	Fn2397(m, l0, b+608, b+592)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	W = Fn3786(m, b+576, 494496, 1)
	a = m.M
	if W != 0 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+816))
	u = *(*int64)(unsafe.Add(a, uint32(b)+824))
g:
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aT != 1 {
		goto h
	}
	if u != 1 {
		goto h
	}
	ce = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(ce, F) != 0 {
		goto i
	}
b:
	m.G0 = b + 2896
	return
a:
	return
o:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aC
	Fn2465(m, b+800, b+672)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
i:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	Fn2396(m, b+752, b+528, b+512)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a3
	Fn2398(m, b+2880, b+496)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+792))
	G = *(*float64)(unsafe.Add(a, uint32(b)+784))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if w != 1 {
		goto q
	}
	if v != 1 {
		goto e
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.F64_ne(cf, G) != 0 {
		goto e
	}
j:
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	Fn2397(m, b+2880, b+448, b+432)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto g
h:
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	X = Fn3800(m, b+560, b+544)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto b
	}
	goto i
e:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	ad = Fn3786(m, b+416, 494488, 1)
	a = m.M
	if ad == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+752))
	d = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ae = base.B2i32(d != 1)
	if d != 1 {
		goto r
	}
	if base.F64_eq(e, float64(39)) != 0 {
		goto d
	}
	if base.F64_eq(e, float64(8217)) != 0 {
		goto d
	}
	if base.F64_eq(e, float64(46)) != 0 {
		goto d
	}
	if base.F64_ne(e, float64(44)) != 0 {
		goto b
	}
d:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	Fn2397(m, b+736, b+400, b+384)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bm != 1 {
		goto k
	}
	if u != 1 {
		goto k
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_ge(ch, F) != 0 {
		goto b
	}
s:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	Fn2396(m, b+800, b+336, b+320)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	Fn2398(m, b+688, b+304)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	al = Fn3786(m, b+288, 494488, 1)
	a = m.M
	if al == 0 {
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	Fn2396(m, b+720, b+272, b+256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	Fn2396(m, b+704, b+240, b+224)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4631952216750555136
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = x
	bH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bH != x {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	ci = *(*float64)(unsafe.Add(a, uint32(b)+720))
	p = base.F64_ge(ci, float64(48))
	if p != 0 {
		goto u
	}
	j = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = j
	if p != 0 {
		goto l
	}
	f = j
m:
	I = float64(0)
	if base.F64_gt(f, I)|base.F64_lt(f, I) != 1 {
		h = f
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4631952216750555136
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = z
	bR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bR != z {
		goto x
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+704))
	s = base.F64_ge(ck, float64(48))
y:
	h = base.F64_convert_i32_u(s)
w:
	J = float64(0)
	if base.F64_gt(h, J)|base.F64_lt(h, J) != 1 {
		l = h
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4633218854145753088
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = A
	bW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if bW != A {
		goto A
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+704))
	t = base.F64_le(cl, float64(57))
B:
	l = base.F64_convert_i32_u(t)
z:
	K = float64(0)
	if base.F64_gt(l, K)|base.F64_lt(l, K) != 0 {
		goto c
	}
	if d != 1 {
		goto C
	}
	if base.F64_eq(e, float64(39)) != 0 {
		goto c
	}
	if base.F64_eq(e, float64(8217)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(46)) != 0 {
		goto b
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4631952216750555136
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = B
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if b1 != B {
		goto E
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ge(cm, float64(48)) != 0 {
		goto n
	}
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = E
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	Fn2397(m, l0, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
q:
	n = base.I32_wrap_i64(v)
	o = base.I32_wrap_i64(w)
	if o&-129 != 67 {
		goto F
	}
	if n&-129 == 67 {
		goto G
	}
F:
	if o != n {
		goto e
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.I32_trunc_sat_f64_u(cg) == base.I32_trunc_sat_f64_u(G) {
		goto j
	}
	goto e
G:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	ab = Fn3787(m, b+480, b+464)
	a = m.M
	if ab == 0 {
		goto e
	}
	goto j
r:
	g = base.I32_trunc_sat_f64_u(e)
	af = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto H
	}
	if g == 39 {
		goto d
	}
H:
	if base.I32_wrap_i64(d) != 1 {
		goto I
	}
	if g == 8217 {
		goto d
	}
I:
	if base.I32_wrap_i64(d) != 1 {
		goto J
	}
	if g == 46 {
		goto d
	}
J:
	if base.I32_wrap_i64(d) != 1 {
		goto b
	}
	if g != 44 {
		goto b
	}
	goto d
k:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	ah = Fn3800(m, b+368, b+352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if uint32(ah) < 2 {
		goto b
	}
	goto s
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4633218854145753088
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = y
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bM != y {
		goto K
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+720))
	r = base.F64_le(cj, float64(57))
L:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	H = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = H
	f = H
	goto m
t:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bL
	q = Fn3800(m, b+208, b+192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	if uint32(q) < 2 {
		goto M
	}
	k = float64(0)
N:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = k
	if 1 < uint32(q) {
		f = k
		goto m
	}
	goto l
u:
	j = float64(1)
	goto v
M:
	k = float64(1)
	goto N
K:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bQ
	ap = Fn3800(m, b+176, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = base.B2i32(ap < 1)
	goto L
x:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	ar = Fn3800(m, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = base.B2i32(uint32(ar) < 2)
	goto y
A:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	at = Fn3800(m, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = base.B2i32(at < 1)
	goto B
C:
	i = base.I32_trunc_sat_f64_u(e)
	av = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto O
	}
	if i == 39 {
		goto c
	}
O:
	if base.I32_wrap_i64(d) != 1 {
		goto P
	}
	if i == 8217 {
		goto c
	}
P:
	if base.I32_wrap_i64(d) != 1 {
		goto b
	}
	if i != 46 {
		goto b
	}
	goto D
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4633218854145753088
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = C
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if b6 != C {
		goto Q
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_le(cn, float64(57)) != 0 {
		goto b
	}
	goto c
E:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	aw = Fn3800(m, b+80, b+64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 1 < uint32(aw) {
		goto c
	}
	goto n
Q:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	ay = Fn3800(m, b+48, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 1 {
		goto b
	}
	goto c
	goto c
}
func Fn2402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, g, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var h, aB, aC, aD, aE, aF, i, aG, aH, aI, aJ, aK, aL, aM, j, aN int64
	var aO, aP, aQ, aR, k, aS, aT, aU, aV, aW, l, aX, aY, aZ, a0, a1 int64
	var n, a2, a3, a4, a5, a6, o, a7, a8, a9, ba, bb, p, bc, bd, be int64
	var bf, bg, q, bh, bi, bj, bk, bl, r, bm, bn, bo, bp, bq, e, s int64
	var t, br, bs, u, v, bt, bu, w, x, bv, bw, y, z, bx, by, bz int64
	var bA, bB, A, bC, bD, bE, bF, bG, B, bH, bI, bJ, bK, bL, C, bM int64
	var bN, bO, bP, bQ, D, bR, bS, bT, bU, bV, E, bW, bX, bY, bZ, b0 int64
	var F, b1, b2, b3, b4, b5, G, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, f, H, c, d, cl, cm float64
	var cn, co, cp, cq, cr, cs float64
	_ = ah
	I = m.G0
	b = I - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+736)) < 131073 {
		goto o
	}
	Fn1427(m, b+736)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4649966615260037120
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB != h {
		goto A
	}
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cb, float64(768)) != 0 {
		goto p
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4682925919411634176
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = j
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN != j {
		goto B
	}
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cd, float64(119173)) != 0 {
		goto q
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4682928462032273408
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = l
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX != l {
		goto C
	}
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cf, float64(119210)) != 0 {
		goto r
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4652794559166676992
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = o
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 != o {
		goto D
	}
	ch = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ch, float64(1155)) != 0 {
		goto s
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4665843563165122560
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = q
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh != q {
		goto E
	}
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cj, float64(8400)) == 0 {
		goto t
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4665850160234889216
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = r
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bm != r {
		goto G
	}
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(f, float64(8412)) != 0 {
		c = f
		goto u
	}
	d = f
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y != 1 {
		goto H
	}
	if base.F64_ne(d, float64(66045)) != 0 {
		goto j
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
k:
	m.G0 = b + 2800
	return
a:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4650942981585502208
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = i
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG != i {
		goto I
	}
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cc, float64(879)) == 0 {
		goto f
	}
J:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
	Fn2382(m, l0, b+608)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto k
A:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aF
	L = Fn3800(m, b+672, b+656)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 1 < uint32(L) {
		goto f
	}
	goto p
I:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	O = Fn3800(m, b+640, b+624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 < O {
		goto f
	}
	goto J
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4642296422144671744
	goto k
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4682926194289541120
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = k
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS != k {
		goto K
	}
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(ce, float64(119177)) == 0 {
		goto g
	}
	goto d
B:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	R = Fn3800(m, b+592, b+576)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 1 < uint32(R) {
		goto g
	}
	goto q
K:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	T = Fn3800(m, b+560, b+544)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 1 {
		goto d
	}
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4682928668190703616
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = n
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 != n {
		goto L
	}
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cg, float64(119213)) == 0 {
		goto h
	}
	goto d
C:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	V = Fn3800(m, b+528, b+512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 1 < uint32(V) {
		goto h
	}
	goto r
L:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a6
	X = Fn3800(m, b+496, b+480)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 1 {
		goto d
	}
	goto h
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4652812151352721408
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = p
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc != p {
		goto M
	}
	ci = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(ci, float64(1159)) == 0 {
		goto i
	}
	goto d
D:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	Z = Fn3800(m, b+464, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 1 < uint32(Z) {
		goto i
	}
	goto s
M:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	ab = Fn3800(m, b+432, b+416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 1 {
		goto d
	}
	goto i
t:
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = ck
	goto c
E:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	ad = Fn3800(m, b+400, b+384)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if uint32(ad) < 2 {
		goto F
	}
	goto t
u:
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e != 1 {
		goto N
	}
	if base.F64_eq(c, float64(8402)) != 0 {
		d = c
		goto c
	}
	if base.F64_eq(c, float64(8403)) != 0 {
		d = c
		goto c
	}
v:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	t = 4665847961211633664
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ai = Fn3804(m, b+336, b+320)
	a = m.M
	if ai != 0 {
		d = c
		goto c
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	v = 4665848510967447552
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = v
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	aj = Fn3804(m, b+304, b+288)
	a = m.M
	if aj != 0 {
		d = c
		goto c
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	x = 4665849060723261440
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = x
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	ak = Fn3804(m, b+272, b+256)
	a = m.M
	if ak != 0 {
		d = c
		goto c
	}
	goto d
G:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	af = Fn3800(m, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 0 < af {
		d = H
		goto c
	}
	c = H
	goto u
N:
	g = base.I32_trunc_sat_f64_u(c)
	ah = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto O
	}
	if g == 8402 {
		d = c
		goto c
	}
O:
	if base.I32_wrap_i64(e) != 1 {
		goto v
	}
	if g == 8403 {
		d = c
		goto c
	}
	goto v
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto k
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4682925232216866816
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = z
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx != z {
		goto P
	}
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cl, float64(119163)) != 0 {
		goto w
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4682923720388378624
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = B
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bH != B {
		goto Q
	}
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cn, float64(119141)) != 0 {
		goto x
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4664233878142058496
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = D
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bR != D {
		goto R
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cp, float64(6832)) != 0 {
		goto y
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4665095895258234880
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = F
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b1 != F {
		goto S
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cr, float64(7616)) != 0 {
		goto z
	}
	goto e
H:
	if base.I32_wrap_i64(y) != 1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(d) == 66045 {
		goto b
	}
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4682925713253203968
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = A
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC != A {
		goto T
	}
	cm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cm, float64(119170)) == 0 {
		goto l
	}
	goto b
P:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	al = Fn3800(m, b+240, b+224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 1 < uint32(al) {
		goto l
	}
	goto w
T:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	an = Fn3800(m, b+208, b+192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 1 {
		goto b
	}
	goto l
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4682924613741576192
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = C
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bM != C {
		goto U
	}
	co = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(co, float64(119154)) == 0 {
		goto m
	}
	goto b
Q:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	ap = Fn3800(m, b+176, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 1 < uint32(ap) {
		goto m
	}
	goto x
U:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	ar = Fn3800(m, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 1 {
		goto b
	}
	goto m
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4664320739560652800
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = E
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bW != E {
		goto V
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cq, float64(6911)) == 0 {
		goto n
	}
	goto b
R:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	at = Fn3800(m, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if 1 < uint32(at) {
		goto n
	}
	goto y
V:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	av = Fn3800(m, b+80, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 1 {
		goto b
	}
	goto n
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = 4665165164490784768
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = G
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b6 != G {
		goto W
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cs, float64(7679)) == 0 {
		goto e
	}
	goto b
S:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	ax = Fn3800(m, b+48, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 1 < uint32(ax) {
		goto e
	}
	goto z
W:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	az = Fn3800(m, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 < az {
		goto e
	}
	goto b
	goto b
}
