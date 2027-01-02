package p249

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p248"
	"math"
	"unsafe"
)

func Fn96(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var D, a, E, F, j, G, o, k, H, d, I, J, K, L, p, N int32
	var O, P, Q, R, S, q, T, r, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af int32
	var c, ag, ah, s, t, u, v, ai, aj, ak, al, e, am, an, ao, ap int64
	var w, aq, ar, as, at, x, y, l, n, au, av, aw, ax, f, ay, az int64
	var aA, aB, g, aC, aD, aE, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, z, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl int64
	var bm, bn, bo, A, B, C float64
	D = m.G0
	a = D - 2880
	m.G0 = a
	if 33030144 <= uint32(a+832) {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(E-(a+832)) < 131073 {
		goto c
	}
	Fn8678(m, a+832)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	j = Fn10114(m, 0, 1)
	b = m.M
	ag = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ah
	Fn9557(m, a+816, a+592)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	H = Fn10113(m, k+5884, o)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(H)
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	bm = *(*float64)(unsafe.Add(b, uint32(a)+816))
	I = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(bm))+12))
	if I == o {
		goto h
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = s
	Fn10157(m, a+768, a+576, 129848, 5512272)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = u
	ai = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = al
	Fn9870(m, a+688, a+560, a+544, a+528)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	bn = *(*float64)(unsafe.Add(b, uint32(a)+688))
	p = d + j
	w = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*uint8)(unsafe.Add(b, uint32(p)+16)) = uint8(w)
	*(*float64)(unsafe.Add(b, uint32(p)+8)) = bn
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto j
	}
	Fn10056(m, j)
	b = m.M
j:
	aq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ar
	Fn9550(m, a+688, a+464)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = at
	O = Fn10113(m, k+5885, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(O)
	bo = *(*float64)(unsafe.Add(b, uint32(a)+816))
	P = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(bo))+12))
	if P == 0 {
		goto k
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	Fn10157(m, a+688, a+448, 129848, 5512344)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	au = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ax
	Fn9870(m, a+688, a+432, a+416, a+400)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	g = *(*int64)(unsafe.Add(b, uint32(a)+696))
	A = *(*float64)(unsafe.Add(b, uint32(a)+688))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = g
	if g == 0 {
		goto d
	}
	q = base.I32_trunc_sat_f64_u(A)
	if g != 7 {
		goto m
	}
	if q == 0 {
		goto d
	}
m:
	T = Fn10113(m, k+5886, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(T)
	r = base.I32_wrap_i64(g)
	if r == 81 {
		goto n
	}
	if r != 72 {
		goto o
	}
	U = *(*int32)(unsafe.Add(b, uint32(d+q)+12))
	if U == 0 {
		goto p
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aD
	Fn10157(m, a+720, a+192, 97256, 5512416)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aJ
	Fn9870(m, a+736, a+176, a+160, a+144)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
q:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aP
e:
	af = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if af == 0 {
		goto r
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bj
	Fn10004(m, l0, a+16, a)
	b = m.M
s:
	m.G0 = a + 2880
	return
a:
	return
h:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = e
	am = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	Fn8724(m, a+688, a+512, a+496, a+480)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto i
k:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = f
	ay = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f
	Fn8724(m, a+688, a+384, a+368, a+352)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
f:
	be = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bf
	goto e
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = i
	ba = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	Fn9106(m, a+736, a+240, a+224, a+208)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 97192)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a3
	Fn10157(m, a+704, a+80, 97256, 6293112)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a9
	Fn9870(m, a+752, a+64, a+48, a+32)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
n:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aR
	Fn8778(m, a+624, a+336)
	b = m.M
	z = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(z+-1) {
		goto t
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+624))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto g
	}
	goto b
p:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = h
	aK = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	Fn8733(m, a+736, a+128, a+112, a+96)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
g:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aV
	Fn10157(m, a+720, a+304, 97256, 5512488)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a1
	Fn9870(m, a+736, a+288, a+272, a+256)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
t:
	if z == 0 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aT
	Y = Fn10003(m, a+320)
	b = m.M
	if Y == 0 {
		goto b
	}
	goto g
r:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bl
	goto s
}
func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, b, at, au, av, aw, ax, w, d, f, ay, g, r, az, x, y int32
	var z, aA, aB, A, e, h, aC, i, s, aD, B, C, D, aE, aF, c int32
	var E, j, aG, k, t, aH, F, G, H, aI, aJ, aK, I, l, aL, n int32
	var u, aM, J, K, L, aN, aO, N, o, aP, p, v, aQ, O, P, Q int32
	var aR, aS int32
	var q, R, aT, aU, S, aV, aW, aX, aY, aZ, a0, T, U, V, W, a1 int64
	var a2, a3, a4, a5, a6, X, Y, Z, aa, a7, a8, a9, ba, bb, bc, ab int64
	var ac, bd, be, bf, bg, bh, bi, bj, bk, ad, bl, bm, bn, bo, bp, bq int64
	var ae, af, ag, ah, br, bs, bt, bu, bv, bw, ai, aj, ak, al, bx, by int64
	var am, an, ao, ap, bz, bA, bB, bC, bD, bE, aq, ar, bF, bG, bH, bI float64
	as = m.G0
	b = as - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(at-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(R+-1) {
		goto p
	}
	am = *(*float64)(unsafe.Add(a, uint32(l5)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto c
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(S+-1) {
		goto q
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l4)))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto e
	}
f:
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 7 {
		goto r
	}
	h = A
s:
	if h == 0 {
		i = A
		goto t
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aC
t:
	if i == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[3])))
	if int32(uint32(s)>>16) != i {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	B = e + aD
	C = s & 65535
	D = C << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	bC = *(*float64)(unsafe.Add(a, uint32(B+D+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bC
u:
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	Z = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	Fn9870(m, b+464, b+272, b+256, b+240)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = e
h:
	E = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a9 == 7 {
		goto v
	}
	j = E
w:
	if j == 0 {
		k = E
		goto x
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aG
x:
	if k == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[4])))
	if int32(uint32(t)>>16) != k {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + aH
	G = t & 65535
	H = G << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	bE = *(*float64)(unsafe.Add(a, uint32(F+H+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bE
y:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	Fn9933(m, l0, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ad+-1) {
		goto z
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto j
	}
k:
	N = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto A
	}
	o = N
B:
	if o == 0 {
		p = N
		goto C
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aP
C:
	if p == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[5])))
	if int32(uint32(v)>>16) != p {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	O = c + aQ
	P = v & 65535
	Q = P << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	bI = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bI
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	ak = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	Fn9870(m, b+464, b+32, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
D:
	m.G0 = b + 2544
	return
a:
	return
c:
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aw
	goto h
p:
	if R == 0 {
		goto d
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	av = Fn10003(m, b+384)
	a = m.M
	if av == 0 {
		goto d
	}
	goto c
e:
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto E
	}
	f = w
F:
	if f == 0 {
		g = w
		goto G
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = ay
G:
	if g == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[6])))
	if int32(uint32(r)>>16) != g {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	x = d + az
	y = r & 65535
	z = y << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	bA = *(*float64)(unsafe.Add(a, uint32(x+z+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bA
H:
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	Fn9870(m, b+464, b+336, b+320, b+304)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = d
	goto h
q:
	if S == 0 {
		goto f
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	ax = Fn10003(m, b+368)
	a = m.M
	if ax == 0 {
		goto f
	}
	goto e
E:
	f = base.I32_trunc_sat_f64_u(bz)
	goto F
n:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	Fn9162(m, b+464, b+352, 268080, 3490584)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto H
r:
	h = base.I32_trunc_sat_f64_u(bB)
	goto s
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	Fn9162(m, b+464, b+288, 268080, 3490656)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto u
v:
	j = base.I32_trunc_sat_f64_u(bD)
	goto w
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	Fn9162(m, b+464, b+224, 305432, 3490728)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto y
j:
	I = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn == 7 {
		goto I
	}
	l = I
J:
	if l == 0 {
		n = I
		goto K
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aL
K:
	if n == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[7])))
	if int32(uint32(u)>>16) != n {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	J = c + aM
	K = u & 65535
	L = K << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	bG = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bG
L:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	ag = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	Fn9870(m, b+464, b+96, b+80, b+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto D
z:
	if ad == 0 {
		goto k
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	aK = Fn10003(m, b+128)
	a = m.M
	if aK == 0 {
		goto k
	}
	goto j
I:
	l = base.I32_trunc_sat_f64_u(bF)
	goto J
o:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	Fn9162(m, b+464, b+112, 268080, 3490800)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto L
A:
	o = base.I32_trunc_sat_f64_u(bH)
	goto B
l:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	Fn9162(m, b+464, b+48, 268080, 3490872)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, d, c, w, f, x, y, z, g, A, B, C, D int32
	var E int32
	var h, i, j, F, G, H, I, J, K, L, k, l, N, O, P, Q int64
	var R, S, n, o, p, q, T, U, r, V, W, X, Y, Z, aa, ab int64
	var ac, ad, e, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, s, aq, ar, as float64
	t = m.G0
	b = t - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(u-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	al = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = al
	if i != 6 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + w
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	am = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn8974(m, b+2432, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	if o != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_add(s, float64(38))
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9072(m, b+304, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = n
	if n&4294967167 != 67 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
i:
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4691462596409163776
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	as = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4693256655788310528
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4693256587068833792
	Fn10143(m, b+352, 5, b+224)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto j
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn10004(m, l0, b+16, b)
	a = m.M
k:
	m.G0 = b + 2448
	return
a:
	return
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	Fn10157(m, b+2432, b+208, 26152, 6257256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = an
	k = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + z
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ao
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	O = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn9876(m, b+2432, b+192, b+176, b+160, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
e:
	p = 4630544841867001856
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9558(m, b+2432, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aq
	if r&4294967167 != 67 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	goto g
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn9072(m, b+304, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto k
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, i, g, e, E, j, F, G, H, I, k, d, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, h, l, af, ag, ah, ai, aj int32
	var c, n, ak, al, am, o, p, an, ao, ap, aq, q, ar, f, as, at int64
	var au, av, aw, ax, ay, az, r, aA, aB, aC, aD, aE, s, aF, aG, aH int64
	var aI, aJ, t, aK, aL, aM, aN, aO, u, aP, aQ, aR, aS, aT, v, aU int64
	var aV, aW, aX, aY, w, aZ, a0, a1, a2, a3, x, a4, a5, a6, a7, a8 int64
	var y, a9, ba, bb, bc, bd, z, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var A int64
	var bn float64
	B = m.G0
	b = B - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(C-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	c = 0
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
	i = 2
	Fn9120(m, b+688, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+688))
	e = g + base.I32_trunc_sat_f64_u(bn)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(E)
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if j != 0 {
		goto c
	}
	F = Fn10115(m, 482088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(F)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	ak = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	Fn9394(m, b+704, b+448, 2294160, b+432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	Fn9304(m, b+704, b+416, b+400, b+384)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	if base.I32_wrap_i64(q) == 0 {
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	Fn9166(m, b+480, b+368, 482112, b+352, 4333128, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn10113(m, d+4054, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(J)
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == k {
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	Fn9166(m, b+704, b+336, 482144, b+320, 4333200, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn10113(m, d+4055, 0)
	a = m.M
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(N)
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	Fn9166(m, b+480, b+304, 482168, b+288, 4333272, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	P = Fn10113(m, d+4056, 0)
	a = m.M
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(P)
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Fn9166(m, b+480, b+272, 482296, b+256, 4333344, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aJ
	R = Fn10113(m, d+4057, 0)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(R)
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	Fn9166(m, b+480, b+240, 482368, b+224, 4333416, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aO
	T = Fn10113(m, d+4058, 0)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(T)
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	Fn9166(m, b+480, b+208, 482392, b+192, 4333488, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aT
	V = Fn10113(m, d+4062, 0)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(V)
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn9166(m, b+480, b+176, 482472, b+160, 4333560, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aY
	X = Fn10113(m, d+4063, 0)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(X)
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn9166(m, b+480, b+144, 482512, b+128, 4333632, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a3
	Z = Fn10113(m, d+4060, 0)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(Z)
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn9166(m, b+480, b+112, 482552, b+96, 4333704, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	ab = Fn10113(m, d+4061, 0)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ab)
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn9166(m, b+480, b+80, 482576, b+64, 4333776, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	ad = Fn10113(m, d+4059, 0)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ad)
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9166(m, b+480, b+48, 482600, b+32, 4333848, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	h = 0
	l = Fn10106(m, h, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+l))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(l)
	af = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if af == h {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn9166(m, b+480, b+16, 482112, b, 4333920, 1)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
		*(*int64)(unsafe.Add(a, uint32(l0))) = A
		m.G0 = b + 2768
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto d
g:
	Fn10017(m, 42, 96824)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, R, S, l, d, g, T, h, i, U int32
	var n, o, p, V, W, X, Y, q, Z, aa, ab, ac, r, j, ad, s int32
	var f, ae, af, t, ag, ah, u, e, ai, aj, v, ak, al, am int32
	var c, an, ao, ap, aq, ar, as, at, au, av, aw, w, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, x, aL, aM, y, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, z int64
	var A, k, a4, a5, a6, a7, a8, a9, B, ba, bb, bc, bd, be, C, bf int64
	var bg, bh, D, E, bi, bj, bk, bl, bm, bn, F int64
	var bo, G, H, bp, bq, I, J, br, bs, bt, bu, bv float64
	K = m.G0
	b = K - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(L-(b+736)) < 131073 {
		goto d
	}
	Fn8678(m, b+736)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	Fn977(m, b+720, b, b+384, b+368)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if P != 7 {
		goto g
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto b
	}
g:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	Fn10157(m, b+704, b+352, 111736, 5939448)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn9886(m, b+560, b+336, b+320)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(w+-1) {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+560))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto e
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2784
	return
a:
	return
e:
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == 7 {
		goto i
	}
	g = l
j:
	if g == 0 {
		h = l
		goto k
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = T
k:
	if h == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(i)>>16) != h {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	n = d + U
	o = i & 65535
	p = o << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	bq = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bq
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	Fn10157(m, b+688, b+272, 111736, 5939592)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	Fn9886(m, b+544, b+256, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(x+-1) {
		goto m
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+544))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto c
	}
	goto b
h:
	if w == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	S = Fn10003(m, b+304)
	a = m.M
	if S == 0 {
		goto b
	}
	goto e
i:
	g = base.I32_trunc_sat_f64_u(bp)
	goto j
f:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn9162(m, b+656, b+288, 677776, 5939520)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
c:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l1)
	q = d + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1120)))
	br = *(*float64)(unsafe.Add(a, uint32(q)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn10157(m, b+672, b+208, 487464, 5939664)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aQ&4294967167 != 67 {
		goto n
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aS
o:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	Fn10157(m, b+624, b+176, 111736, 5939736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if aZ&4294967167 != 67 {
		goto p
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
q:
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4693959999632703488
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4695745537796734976
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4695745743955165184
	r = b + 528
	Fn10143(m, r, 5, b+448)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+528))
	j = Fn10106(m, 0, 2)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	Fn10157(m, r, b+144, 128032, 5939808)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+528))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	s = 3
	Fn9120(m, b+592, s)
	a = m.M
	bu = *(*float64)(unsafe.Add(a, uint32(b)+592))
	f = d + base.I32_trunc_sat_f64_u(bu)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(a9)
	ae = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	af = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bt
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if t != 0 {
		goto r
	}
	ag = Fn10115(m, 872992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ag)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	Fn9394(m, b+528, b+128, 2584968, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
s:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Fn10112(m, j, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+j))) = 1
	u = 4
	Fn9120(m, b+576, u)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = d + base.I32_trunc_sat_f64_u(bv)
	ai = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a6)
	aj = 1864
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(aj)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bs
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695744575724060672
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if v != 0 {
		goto t
	}
	ak = Fn10115(m, 873032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(ak)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn9394(m, b+528, b+80, 2585040, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
u:
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn9876(m, b+528, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
m:
	if x == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Y = Fn10003(m, b+224)
	a = m.M
	if Y != 0 {
		goto b
	}
	goto c
n:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	Fn9072(m, b+608, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn9072(m, b+528, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(v)
	goto u
}
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var I, a, J, K, L, f, N, j, O, P, k, Q, R, d, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak int32
	var c, al, am, g, l, an, ao, ap, aq, h, n, ar, as, e, o, at int64
	var au, p, q, av, aw, ax, ay, r, az, s, t, aA, aB, aC, aD, aE int64
	var aF, u, aG, aH, v, aI, w, x, aJ, aK, aL, aM, aN, aO, y, aP int64
	var aQ, aR, aS, i, aT, z, A, aU, aV, aW, aX, aY, aZ, a0, a1, B int64
	var a2, a3, a4, C, D, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi int64
	var bj, bk, bl, E, F, bm, G, H, bn float64
	I = m.G0
	a = I - 2832
	m.G0 = a
	if 33030144 <= uint32(a+784) {
		goto f
	}
	J = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(J-(a+784)) < 131073 {
		goto f
	}
	Fn8678(m, a+784)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	al = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = am
	Fn10157(m, a+592, a+512, 124488, 4303104)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = g
	bj = *(*float64)(unsafe.Add(b, uint32(a)+592))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = bj
	l = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = l
	f = base.I32_wrap_i64(l)
	if uint32(f+-80) < 12 {
		e = g
		goto b
	}
	if f == 72 {
		e = 0
		goto b
	}
	if f == 195 {
		e = 0
		goto b
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ao
	Fn9115(m, a+752, a+496)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aq
	Fn10116(m, a+480)
	b = m.M
	bk = *(*float64)(unsafe.Add(b, uint32(a)+752))
	j = base.I32_trunc_sat_f64_u(bk)
	h = *(*int64)(unsafe.Add(b, uint32(a)+760))
	n = h & 4294967295
	if n != 0 {
		goto g
	}
	if j == 0 {
		e = h
		goto b
	}
g:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = as
	Fn9207(m, a+720, a+464)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = base.B2i32(n == 0) | base.B2i32(j != 0)
	q = h
h:
	av = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aw
	if q != 0 {
		goto i
	}
	if k == 0 {
		goto j
	}
i:
	Fn10117(m)
	b = m.M
	ax = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ay
	Fn9116(m, a+592, a+416)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	R = *(*int32)(unsafe.Add(b, _consts[1]))
	d = R + l1
	r = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	bl = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = r
	az = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = az
	Fn10157(m, a+592, a+400, 128816, 4303176)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = s
	Fn10157(m, a+704, a+384, 107440, 4303248)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aF
	Fn9870(m, a+560, a+368, a+352, a+336)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if 1 < uint64(u+-1) {
		goto k
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+560))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto c
	}
d:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aS
l:
	ak = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ak == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bg
	Fn10004(m, l0, a+16, a)
	b = m.M
n:
	m.G0 = a + 2832
	return
a:
	return
b:
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = o
	at = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = au
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = o
	Fn9878(m, a+720, a+448, a+432)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	q = e
	goto h
e:
	aa = *(*int32)(unsafe.Add(b, _consts[12]))
	if aa != 0 {
		goto o
	}
	ab = Fn10115(m, 475176)
	b = m.M
	i = 72
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = base.F64_convert_i32_u(ab)
	ac = Fn10115(m, 475232)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(ac)
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	aT = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aT
	Fn9552(m, a+592, a+208)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = 4684437129424535552
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	aU = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aX
	Fn9136(m, a+592, a+192, a+176, a+160, 0)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aZ
	Fn9552(m, a+592, a+144)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, _consts[12])) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, _consts[13])) = a1
o:
	B = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	bn = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a2
	Fn10157(m, a+640, a+128, 125840, 4303464)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a4
	Fn10157(m, a+592, a+112, 133880, 4303536)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = C
	Fn10157(m, a+608, a+96, 317152, 4303608)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a8
	a9 = *(*int64)(unsafe.Add(b, _consts[13]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a9
	ba = *(*int64)(unsafe.Add(b, _consts[12]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bc
	Fn9876(m, a+688, a+80, a+64, a+48, a+32)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto l
c:
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 37
	bm = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = bm
	v = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = v
	aI = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aI
	Fn10157(m, a+656, a+304, 128816, 4303320)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = w
	Fn10157(m, a+624, a+288, 110752, 4303392)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aO
	Fn9870(m, a+544, a+272, a+256, a+240)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(y+-1) {
		goto p
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+544))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
	goto e
k:
	if u == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aH
	V = Fn10003(m, a+320)
	b = m.M
	if V != 0 {
		goto d
	}
	goto c
p:
	if y == 0 {
		goto e
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aQ
	Z = Fn10003(m, a+224)
	b = m.M
	if Z == 0 {
		goto e
	}
	goto d
m:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bi
	goto n
}
func Fn1556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, u, ad, v, w, ae, af, ag, k, p, ah int32
	var ai, x, f, l, aj, d, y, ak, al, am, an, ao, ap, aq, ar, as int32
	var g, n, z, at, au, av, aw, ax, ay, az int32
	var c, aA, aB, aC, o, q, A, aD, aE, aF, aG, B, aH, aI, C, D int64
	var aJ, E, aK, aL, aM, aN, F, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, G, H, I, aY, r, J, K, L, aZ, s, N, O, P, a0, t int64
	var Q, R, a1, a2, a3, a4, a5, a6, a7, a8, a9, S, ba, bb, bc, T int64
	var e, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, U, V, h, i, bp, j, bq, W, X, br float64
	Y = m.G0
	b = Y - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Z-(b+672)) < 131073 {
		goto e
	}
	Fn8678(m, b+672)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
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
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ab != 0 {
		goto n
	}
	Fn9120(m, b+480, 2)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aA
	*(*float64)(unsafe.Add(a, uint32(l4))) = bo
n:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	Fn10157(m, b+480, b+376, 128032, 2958360)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if o == 0 {
		goto f
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+480))
	u = base.I32_trunc_sat_f64_u(U)
	if o != 7 {
		goto o
	}
	if u == 0 {
		goto f
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = U
	A = o
	w = u
p:
	if A != 7 {
		goto q
	}
	if w == 0 {
		goto g
	}
q:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	Fn10157(m, b+480, b+360, 222232, 2958432)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	B = *(*int64)(unsafe.Add(a, uint32(b)+488))
	h = *(*float64)(unsafe.Add(a, uint32(b)+480))
	Fn10157(m, b+640, b+344, 222240, 2958504)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	i = *(*float64)(unsafe.Add(a, uint32(b)+640))
	Fn10157(m, b+624, b+328, 45288, 2958576)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	p = k + l1
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(k+ah)))
	x = k + ai
	D = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	bp = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	E = *(*int64)(unsafe.Add(a, uint32(b)+632))
	j = *(*float64)(unsafe.Add(a, uint32(b)+624))
	f = b + 464
	l = b + 312
	aj = m.G0
	d = aj - 48
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if y == 6 {
		goto r
	}
	if y != 33 {
		goto s
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aL
	Fn8721(m, d+32, d+16)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
	Fn8779(m, f, d)
	a = m.M
h:
	m.G0 = d + 48
	F = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(F+-1) {
		goto t
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+464))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Fn10017(m, 42, 96968)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	v = ad + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	V = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = V
	if q == 0 {
		goto g
	}
	A = q
	w = base.I32_trunc_sat_f64_u(V)
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(bq))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(am)>>4) & 1)
	goto h
s:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto h
i:
	Fn9120(m, b+480, 3)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	Fn10157(m, b+608, b+280, 376, 2958648)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	Fn9306(m, b+480, b+264, b+248)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = B + -1
	if 3 < uint64(G) {
		goto b
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto u
	}
	H = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(H) {
		goto v
	}
	I = H
w:
	r = I
k:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	J = C + -1
	if 3 < uint64(J) {
		goto c
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	K = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(K) {
		goto y
	}
	L = K
z:
	s = L
l:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	N = E + -1
	if 3 < uint64(N) {
		goto d
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto A
	}
	O = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(O) {
		goto B
	}
	P = O
C:
	t = P
m:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	Q = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	Fn9895(m, b+592, b+232, b+216, b+200, 3, b+440)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn9120(m, b+576, 2)
	a = m.M
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(p)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	br = *(*float64)(unsafe.Add(a, uint32(p)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = br
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	Fn10157(m, b+544, b+184, 243488, 2958720)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	g = Fn10049(m, as, 72)
	a = m.M
	n = k + g
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g + 16
	z = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	Fn10109(m, g, z, b+168)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	Fn10109(m, g, 1, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = base.F64_convert_i32_u(g)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn9309(m, b+528, b+136, b+120)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = Fn10113(m, au+1333, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(av)
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	Fn1555(m, b+496, b+104, l1, b+88, b+72, b+56, b+40)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto D
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	Fn10004(m, l0, b+24, b+8)
	a = m.M
E:
	m.G0 = b + 2720
	return
t:
	if F == 0 {
		goto j
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	an = Fn10003(m, b+296)
	a = m.M
	if an == 0 {
		goto j
	}
	goto i
b:
	r = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto k
u:
	if base.F64_ge(h, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
F:
	aY = Fn9997(m, h)
	a = m.M
	r = aY
	goto k
v:
	I = 9221120237041090560
	goto w
c:
	s = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
x:
	if base.F64_ge(i, float64(0)) == 0 {
		goto G
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
G:
	aZ = Fn9997(m, i)
	a = m.M
	s = aZ
	goto l
y:
	L = 9221120237041090560
	goto z
d:
	t = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto m
A:
	if base.F64_ge(j, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
H:
	a0 = Fn9997(m, j)
	a = m.M
	t = a0
	goto m
B:
	P = 9221120237041090560
	goto C
D:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto E
}
func Fn1983(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var O, a, P, Q, R, h, g, S, T, l, j, n, o, d, p, U int32
	var V, q, W, k, X, Y, Z, r, aa, ab, ac, i, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap int32
	var c, s, aq, t, u, ar, as, at, au, e, av, aw, ax, ay, f, v int64
	var w, az, aA, aB, aC, aD, x, y, z, aE, A, aF, B, C, D, E int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, F, G, H, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var I, J, K, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, L, N, bi, bj float64
	O = m.G0
	a = O - 2720
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto h
	}
	P = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(P-(a+672)) < 131073 {
		goto h
	}
	Fn8678(m, a+672)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	R = 0
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	g = h + l1
	s = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	bf = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = s
	aq = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aq
	Fn10157(m, a+640, a+336, 135176, 5441928)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = t
	bg = *(*float64)(unsafe.Add(b, uint32(a)+640))
	u = int64(*(*uint32)(unsafe.Add(b, uint32(a)+648)))
	if u == 72 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = as
	Fn9115(m, a+624, a+320)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = au
	Fn10116(m, a+304)
	b = m.M
k:
	l = base.I32_trunc_sat_f64_u(bg)
	j = h + l
	n = a + 368
	o = a + 416
	d = R
i:
	if u != 72 {
		goto l
	}
	p = *(*int32)(unsafe.Add(b, uint32(j)))
	if p <= d {
		goto b
	}
	if uint32(p) <= uint32(d) {
		goto c
	}
	U = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if uint32(U) <= uint32(d) {
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(j)+4))
	e = *(*int64)(unsafe.Add(b, uint32(h+V+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
d:
	z = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = z
	aE = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aE
	if base.I32_wrap_i64(z) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(l)
	A = 72
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	aF = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aF
	Fn9424(m, a+592, a+240, d)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
n:
	i = d + 1
e:
	B = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = B
	Fn10157(m, a+480, a+224, 139696, 5442000)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = D
	ae = Fn10129(m, a+208, 102208, 10)
	b = m.M
	aG = int64(*(*uint8)(unsafe.Add(b, uint32(g)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aG
	bj = *(*float64)(unsafe.Add(b, uint32(g)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = bj
	if ae == 0 {
		goto o
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aI
	Fn10157(m, a+560, a+192, 711600, 5442072)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(g)))
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aK
	Fn1984(m, a+544, ag, a+176)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if aL&4294967167 != 67 {
		goto p
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aN
q:
	F = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = G
	*(*int64)(unsafe.Add(b, uint32(o))) = G
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = F
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4676504427908038656
	Fn10143(m, a+512, 3, a+400)
	b = m.M
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aV
	Fn9870(m, a+480, a+144, a+128, a+112)
	b = m.M
	aj = m.ExcPending
	if aj == 0 {
		d = i
		goto i
	}
a:
	return
c:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = y
	goto d
b:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if aB != 0 {
		goto r
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+624))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto s
	}
r:
	Fn10117(m)
	b = m.M
	aC = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aD
	Fn9116(m, a+480, a+256)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
s:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	m.G0 = a + 2720
	return
l:
	av = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aw
	Fn9207(m, a+480, a+288)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ay
	bh = *(*float64)(unsafe.Add(b, uint32(a)+624))
	k = h + base.I32_trunc_sat_f64_u(bh)
	X = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(X) < 3 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(Y) <= 2 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(k)+4))
	f = *(*int64)(unsafe.Add(b, uint32(h+Z)+16))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f
g:
	w = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if 1 < uint64(w+-1) {
		goto u
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+448))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		i = d
		goto e
	}
	goto b
m:
	if e&4398046511104 != 0 {
		q = a + 480
		*(*int64)(unsafe.Add(b, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
f:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = v
	goto g
t:
	if f&4398046511104 != 0 {
		r = a + 448
		*(*int64)(unsafe.Add(b, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
u:
	if w == 0 {
		i = d
		goto e
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aA
	aa = Fn10003(m, a+272)
	b = m.M
	if aa == 0 {
		i = d
		goto e
	}
	goto b
o:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aX
	Fn10157(m, a+480, a+96, 711600, 5442144)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a1
	Fn10157(m, a+544, a+80, 594416, 5442216)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(g)))
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a3
	Fn1984(m, a+528, am, a+64)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if a4&4294967167 != 67 {
		goto v
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a6
j:
	I = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = J
	*(*int64)(unsafe.Add(b, uint32(n))) = J
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = I
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = 4687717797243912192
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = 4676504427908038656
	Fn10143(m, a+496, 3, a+352)
	b = m.M
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a))) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = be
	Fn9870(m, a+480, a+32, a+16, a)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = i
	goto i
p:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aP
	Fn9072(m, a+480, a+160)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto q
v:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a8
	Fn9072(m, a+480, a+48)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2020(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var V, a, W, X, Y, q, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao int32
	var c, r, ap, aq, ar, as, s, t, u, at, au, av, aw, ax, ay, az int64
	var v, w, x, y, z, A, aA, aB, B, aC, aD, aE, aF, C, D, aG int64
	var aH, E, F, aI, aJ, d, aK, aL, j, G, H, aM, aN, e, aO, aP int64
	var k, I, J, aQ, aR, f, aS, aT, l, K, L, aU, aV, N, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, O, P, g, Q, n, h, R, o, i, S, p, T, U float64
	V = m.G0
	a = V - 2832
	m.G0 = a
	if 33030144 <= uint32(a+768) {
		goto g
	}
	W = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(W-(a+768)) < 131073 {
		goto g
	}
	Fn8678(m, a+768)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 37
	Y = *(*int32)(unsafe.Add(b, _consts[1]))
	q = Y + l1
	bc = *(*float64)(unsafe.Add(b, uint32(q)+24))
	r = int64(*(*uint8)(unsafe.Add(b, uint32(q)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = bc
	if r != 9 {
		goto m
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = as
	Fn9603(m, a+704, a+432, a+416)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
n:
	v = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = w
	x = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = x
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	Fn9878(m, a+736, a+400, a+384)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = z
	A = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = z
	aA = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aB
	Fn9878(m, a+720, a+368, a+352)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if 1 < uint64(B+-1) {
		goto o
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+720))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
h:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aF
	C = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = C
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = D
	aG = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	Fn9878(m, a+688, a+320, a+304)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = E
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = F
	aI = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aJ
	Fn9878(m, a+2816, a+288, a+272)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	d = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = g
	if 1 < uint64(d+-1) {
		goto p
	}
	Q = float64(0)
	if base.F64_gt(g, Q)|base.F64_lt(g, Q) != 1 {
		goto d
	}
	n = g
	j = d
i:
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = n
	G = 4617315517961601024
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = G
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = H
	aM = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = H
	Fn9878(m, a+2816, a+240, a+224)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	e = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = h
	if 1 < uint64(e+-1) {
		goto q
	}
	R = float64(0)
	if base.F64_gt(h, R)|base.F64_lt(h, R) != 1 {
		goto e
	}
	o = h
	k = e
j:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = o
	I = 4618441417868443648
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = I
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = J
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = J
	Fn9878(m, a+2816, a+192, a+176)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	f = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = i
	if 1 < uint64(f+-1) {
		goto r
	}
	S = float64(0)
	if base.F64_gt(i, S)|base.F64_lt(i, S) != 1 {
		goto f
	}
	p = i
	l = f
k:
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = p
	K = 4619567317775286272
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = K
	L = 1
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = L
	aU = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = L
	Fn9878(m, a+624, a+144, a+128)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(N+-1) {
		goto s
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+624))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto b
	}
l:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a))) = bb
	Fn2021(m, l0, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	ao = m.ExcPending
	if ao == 0 {
		m.G0 = a + 2832
		return
	}
a:
	return
m:
	s = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	Fn10157(m, a+2816, a+496, 45176, 6215640)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = bd
	u = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = u
	at = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ax
	Fn9870(m, a+2816, a+480, a+464, a+448)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = az
	goto n
c:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = 0
	goto h
o:
	if B == 0 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aD
	ae = Fn10003(m, a+336)
	b = m.M
	if ae != 0 {
		goto h
	}
	goto c
d:
	n = float64(0)
	j = 195
	goto i
p:
	if d == 0 {
		goto d
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aL
	ah = Fn10003(m, a+256)
	b = m.M
	if ah != 0 {
		n = g
		j = d
		goto i
	}
	goto d
e:
	o = float64(127592)
	k = 195
	goto j
q:
	if e == 0 {
		goto e
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aP
	aj = Fn10003(m, a+208)
	b = m.M
	if aj != 0 {
		o = h
		k = e
		goto j
	}
	goto e
f:
	p = float64(0)
	l = 195
	goto k
r:
	if f == 0 {
		goto f
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aT
	al = Fn10003(m, a+160)
	b = m.M
	if al != 0 {
		p = i
		l = f
		goto k
	}
	goto f
b:
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = 0
	goto l
s:
	if N == 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aX
	an = Fn10003(m, a+112)
	b = m.M
	if an != 0 {
		goto l
	}
	goto b
	goto b
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aq, b, ar, as, z, c, j, at, k, q, au, A, B, C, av, aw int32
	var ax, D, l, ay, n, r, az, E, F, G, aA, aB, aC, H, o, aD int32
	var p, s, aE, I, J, K, aF, aG int32
	var d, aH, aI, aJ, aK, aL, aM, aN, aO, L, N, O, P, Q, aP, t int64
	var R, S, T, U, aQ, u, V, W, X, Y, aR, v, Z, aa, ab, ac int64
	var aS, w, ad, ae, af, ag, aT, x, aU, aV, aW, aX, aY, aZ, ah, a0 int64
	var a1, a2, a3, a4, a5, ai, aj, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, y, bi, bj, bk, bl, bm, bn, bo, ak, al, bp, bq int64
	var br, bs, e, f, g, h, i, am, an, bt, bu, ao, ap, bv, bw float64
	aq = m.G0
	b = aq - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ar-(b+400)) < 131073 {
		goto i
	}
	Fn8678(m, b+400)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 7 {
		goto u
	}
	j = z
v:
	if j == 0 {
		k = z
		goto w
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = at
w:
	if k == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[16])))
	if int32(uint32(q)>>16) != k {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	A = c + au
	B = q & 65535
	C = B << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	bs = *(*float64)(unsafe.Add(a, uint32(A+C+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bs
x:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto b
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto y
	}
	P = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(P) {
		goto z
	}
	Q = P
A:
	t = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	S = R + -1
	if 3 < uint64(S) {
		goto c
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto B
	}
	T = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(T) {
		goto C
	}
	U = T
D:
	u = U
l:
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto d
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	X = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(X) {
		goto F
	}
	Y = X
G:
	v = Y
m:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto e
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	ab = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ab) {
		goto I
	}
	ac = ab
J:
	w = ac
n:
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	ad = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto f
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto K
	}
	af = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(af) {
		goto L
	}
	ag = af
M:
	x = ag
o:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	Fn9895(m, b+352, b+232, b+216, b+200, 5, b+264)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(ah+-1) {
		goto N
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+352))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto g
	}
p:
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	bi = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	if 1 < uint64(y+-1) {
		goto O
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+352))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto h
	}
q:
	m.G0 = b + 2448
	return
a:
	return
u:
	j = base.I32_trunc_sat_f64_u(br)
	goto v
j:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	Fn9162(m, b+320, b+248, 292232, 3347952)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
b:
	t = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
P:
	aP = Fn9997(m, e)
	a = m.M
	t = aP
	goto k
z:
	Q = 9221120237041090560
	goto A
c:
	u = R<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
B:
	if base.F64_ge(f, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
Q:
	aQ = Fn9997(m, f)
	a = m.M
	u = aQ
	goto l
C:
	U = 9221120237041090560
	goto D
d:
	v = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto m
E:
	if base.F64_ge(g, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
R:
	aR = Fn9997(m, g)
	a = m.M
	v = aR
	goto m
F:
	Y = 9221120237041090560
	goto G
e:
	w = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
H:
	if base.F64_ge(h, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
S:
	aS = Fn9997(m, h)
	a = m.M
	w = aS
	goto n
I:
	ac = 9221120237041090560
	goto J
f:
	x = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto o
K:
	if base.F64_ge(i, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
T:
	aT = Fn9997(m, i)
	a = m.M
	x = aT
	goto o
L:
	ag = 9221120237041090560
	goto M
g:
	D = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto U
	}
	l = D
V:
	if l == 0 {
		n = D
		goto W
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = ay
W:
	if n == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[17])))
	if int32(uint32(r)>>16) != n {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	E = c + az
	F = r & 65535
	G = F << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	bu = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bu
X:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	Fn9924(m, b+320, b+152, b+136, b+120, b+104, b+88, b+72)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	goto p
N:
	if ah == 0 {
		goto g
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	ax = Fn10003(m, b+184)
	a = m.M
	if ax != 0 {
		goto p
	}
	goto g
U:
	l = base.I32_trunc_sat_f64_u(bt)
	goto V
r:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	Fn9162(m, b+320, b+168, 245272, 3348024)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto X
h:
	H = 0
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto Y
	}
	o = H
Z:
	if o == 0 {
		p = H
		goto aa
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aD
aa:
	if p == 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[18])))
	if int32(uint32(s)>>16) != p {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	I = c + aE
	J = s & 65535
	K = J << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bw = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bw
t:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	Fn9881(m, b+320, b+24, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto q
O:
	if y == 0 {
		goto h
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	aC = Fn10003(m, b+56)
	a = m.M
	if aC != 0 {
		goto q
	}
	goto h
Y:
	o = base.I32_trunc_sat_f64_u(bv)
	goto Z
s:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn9162(m, b+320, b+40, 227976, 3348096)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn3139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, b, as, at, au, E, c, f, av, g, v, aw, F, G, H, ax int32
	var ay, I, h, az, i, w, aA, J, K, L, aB, aC, N, j, aD, k int32
	var x, aE, O, P, Q, aF, aG, R, l, aH, n, y, aI, S, T, U int32
	var aJ, aK, V, o, aL, p, z, aM, W, X, Y, aN, aO, q, Z, d int32
	var aP, r, A, aQ, aa, ab, ac, aR, aS, aT, s, B, aU, ad, ae, af int32
	var aV, aW, ag, e, aX, t, C, aY, ah, ai, aj, ak, aZ, a0, a1 int32
	var al, a2, a3, u, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, am, bx, by, bz, bA, bB, an, bC, bD, bE, bF, bG, bH int64
	var ao, ap, bI, bJ, bK, bL, bM, D, aq, bN, bO float64
	ar = m.G0
	b = ar - 2368
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(as-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(al+-1) {
		goto n
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 486776)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(u) == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4607182418800017408
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto p
	}
	f = E
q:
	if f == 0 {
		g = E
		goto r
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = av
r:
	if g == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[19])))
	if int32(uint32(v)>>16) != g {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	F = c + aw
	G = v & 65535
	H = G << 3
	*(*int64)(unsafe.Add(a, uint32(F+H+v&65528)+8)) = 4607182418800017408
	ax = 2
	*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))) = uint8(ax)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	I = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto t
	}
	h = I
u:
	if h == 0 {
		i = I
		goto v
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = az
v:
	if i == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[20])))
	if int32(uint32(w)>>16) != i {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	J = c + aA
	K = w & 65535
	L = K << 3
	*(*int64)(unsafe.Add(a, uint32(J+L+w&65528)+8)) = 0
	aB = 2
	*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))) = uint8(aB)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	N = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto x
	}
	j = N
y:
	if j == 0 {
		k = N
		goto z
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aD
z:
	if k == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(x)>>16) != k {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	O = c + aE
	P = x & 65535
	Q = P << 3
	*(*int64)(unsafe.Add(a, uint32(O+Q+x&65528)+8)) = 0
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))) = uint8(aF)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	R = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto B
	}
	l = R
C:
	if l == 0 {
		n = R
		goto D
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aH
D:
	if n == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[22])))
	if int32(uint32(y)>>16) != n {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	S = c + aI
	T = y & 65535
	U = T << 3
	*(*int64)(unsafe.Add(a, uint32(S+U+y&65528)+8)) = 0
	aJ = 2
	*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))) = uint8(aJ)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	V = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto F
	}
	o = V
G:
	if o == 0 {
		p = V
		goto H
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aL
H:
	if p == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[23])))
	if int32(uint32(z)>>16) != p {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	W = c + aM
	X = z & 65535
	Y = X << 3
	*(*int64)(unsafe.Add(a, uint32(W+Y+z&65528)+8)) = 0
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))) = uint8(aN)
I:
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = 0
	Z = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+Z))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 72
	aq = base.F64_convert_i32_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = u
	if u == 7 {
		goto J
	}
	d = q
K:
	if d == 0 {
		r = q
		goto L
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = aP
L:
	if r == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[24])))
	if int32(uint32(A)>>16) != r {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aa = c + aQ
	ab = A & 65535
	ac = ab << 3
	*(*float64)(unsafe.Add(a, uint32(aa+ac+A&65528)+8)) = aq
	aR = 72
	*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))) = uint8(aR)
	Fn10056(m, d)
	a = m.M
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = D
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = am
	if d != 0 {
		goto N
	}
	s = 0
O:
	if s == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[25])))
	if int32(uint32(B)>>16) != s {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ad = c + aU
	ae = B & 65535
	af = ae << 3
	*(*int64)(unsafe.Add(a, uint32(ad+af+B&65528)+8)) = 0
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))) = uint8(aV)
P:
	ag = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bB == 7 {
		goto Q
	}
	e = ag
R:
	if e == 0 {
		t = ag
		goto S
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	t = aX
S:
	if t == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[26])))
	if int32(uint32(C)>>16) != t {
		goto m
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ah = c + aY
	ai = C & 65535
	aj = 3
	ak = ai << (uint(aj) % 32)
	bO = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(ah+ak+C&65528)+8)) = bO
	*(*uint8)(unsafe.Add(a, uint32(ah+ai+ak&524224))) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < uint32(aj) {
		goto b
	}
	Fn10056(m, e)
	a = m.M
b:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	m.G0 = b + 2368
	return
n:
	if al == 0 {
		goto e
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	au = Fn10003(m, b+256)
	a = m.M
	if au == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f = base.I32_trunc_sat_f64_u(bI)
	goto q
f:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	Fn9166(m, b+2352, b+240, 486304, b+224, 4343496, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto s
t:
	h = base.I32_trunc_sat_f64_u(bJ)
	goto u
g:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	Fn9166(m, b+2352, b+208, 486320, b+192, 4343568, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto w
x:
	j = base.I32_trunc_sat_f64_u(bK)
	goto y
h:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	Fn9166(m, b+2352, b+176, 486336, b+160, 4343640, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto A
B:
	l = base.I32_trunc_sat_f64_u(bL)
	goto C
i:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	Fn9166(m, b+2352, b+144, 486352, b+128, 4343712, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto E
F:
	o = base.I32_trunc_sat_f64_u(bM)
	goto G
j:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	Fn9166(m, b+2352, b+112, 486368, b+96, 4343784, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto I
J:
	d = base.I32_trunc_sat_f64_u(D)
	goto K
k:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	Fn9166(m, b+2352, b+80, 486384, b+64, 4343856, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto M
N:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = aT
	goto O
l:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	Fn9166(m, b+2352, b+48, 486400, b+32, 4343928, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto P
Q:
	e = base.I32_trunc_sat_f64_u(bN)
	goto R
m:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	Fn9166(m, b+2352, b+16, 486400, b, 4344000, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var O, a, P, Q, f, g, d, R, h, S, T, U, V, W, c, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, i int32
	var an, ao, ap, aq, j, ar, as, at, au, av, aw, ax int32
	var k, l, ay, az, aA, n, o, aB, aC, aD, aE, p, aF, e, aG, aH int64
	var aI, aJ, q, aK, r, s, aL, aM, aN, aO, t, u, v, aP, aQ, aR int64
	var w, x, y, aS, aT, aU, z, A, B, aV, aW, aX, C, D, E, aY int64
	var aZ, a0, F, G, H, a1, a2, a3, a4, a5, a6, a7, a8, a9, I, J int64
	var ba, bb, bc, bd, be, bf, bg, bh, K, L, bi, bj, bk, bl, bm, bn int64
	var bo, bp, N int64
	var bq float64
	O = m.G0
	a = O - 2944
	m.G0 = a
	if 33030144 <= uint32(a+896) {
		goto b
	}
	P = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(P-(a+896)) < 131073 {
		goto b
	}
	Fn8678(m, a+896)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = k
	f = 2
	Fn9120(m, a+864, f)
	b = m.M
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	bq = *(*float64)(unsafe.Add(b, uint32(a)+864))
	d = g + base.I32_trunc_sat_f64_u(bq)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(f)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4607182418800017408
	R = 1
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(R)
	h = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[27])))
	if h != 0 {
		goto c
	}
	S = Fn10115(m, 520256)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(S)
	l = 72
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = l
	ay = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aA
	Fn9394(m, a+880, a+560, 2316264, a+544)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = o
	aB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = n
	aD = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aE
	Fn9304(m, a+880, a+528, a+512, a+496)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = p
	aF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aF
	if base.I32_wrap_i64(p) == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = e
	aG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = e
	Fn9166(m, a+800, a+480, 6328, a+464, 4442208, 1)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aJ
	W = 0
	c = *(*int32)(unsafe.Add(b, _consts[0]))
	X = Fn10113(m, c+4623, W)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(X)
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = q
	aK = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aK
	Fn10157(m, a+880, a+448, 376, 4443504)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = r
	s = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	aL = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aO
	Fn9136(m, a+800, a+432, a+416, a+400, 0)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn10113(m, c+4624, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(aa)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = t
	u = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = v
	aP = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aR
	Fn9430(m, a+800, a+384, a+368, a+352)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn10113(m, c+4625, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_convert_i32_u(ac)
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = w
	x = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = y
	aS = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aU
	Fn9430(m, a+800, a+336, a+320, a+304)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn10113(m, c+4626, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = base.F64_convert_i32_u(ae)
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = z
	A = 4691997371377123328
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = B
	aV = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aX
	Fn9430(m, a+800, a+288, a+272, a+256)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn10113(m, c+4627, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(ag)
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = C
	D = 4691225926531284992
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = E
	aY = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a0
	Fn9430(m, a+800, a+240, a+224, a+208)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn10113(m, c+4628, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(ai)
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = F
	G = 4691557016970199040
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a3
	Fn9430(m, a+800, a+192, a+176, a+160)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ak == 0 {
		goto f
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a7
	Fn9166(m, a+800, a+144, 6328, a+128, 4444152, 1)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = a9
	I = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	ba = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bb
	Fn9303(m, a+800, a+112, a+96, 132808088)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bd
	i = 0
	an = Fn10113(m, c+4629, i)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(an)
	ao = *(*int32)(unsafe.Add(b, uint32(a)+888))
	if ao == i {
		goto g
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bh
	Fn9166(m, a+800, a+80, 477824, a+64, 4444368, 1)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = L
	bi = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bj
	Fn9303(m, a+800, a+48, a+32, 132808088)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bl
	j = 0
	ar = Fn10113(m, c+4630, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(ar)
	as = *(*int32)(unsafe.Add(b, uint32(a)+888))
	if as == j {
		goto h
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a))) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bp
	Fn9166(m, a+800, a+16, 480824, a, 4444584, 1)
	b = m.M
	at = m.ExcPending
	if at == 0 {
		N = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = N
		*(*int64)(unsafe.Add(b, uint32(l0))) = N
		m.G0 = a + 2944
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(h)
	goto d
h:
	Fn10017(m, 42, 96824)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var z, a, A, B, C, D, E, F, G, g, H, I, J, K, h, L int32
	var N, O, i, P, Q, R, S, T, U, V, W, X int32
	var c, j, k, Y, Z, l, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, n, aR, aS, aT, aU, f, o, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, p, q, e, bc, bd, r, d int64
	var s, t, be, bf, bg, bh, u int64
	var v, w, bi, bj, bk, x, y, bl float64
	z = m.G0
	a = z - 2928
	m.G0 = a
	if 33030144 <= uint32(a+880) {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(A-(a+880)) < 131073 {
		goto c
	}
	Fn8678(m, a+880)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = j
	k = 4681370866372575232
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = k
	Fn9239(m, a+864, a+448, -498112278)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(a)+872))
	if D != 6 {
		goto g
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	Fn8778(m, a+656, a+336)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(l+-1) {
		goto h
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+656))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
e:
	O = *(*int32)(unsafe.Add(b, _consts[1]))
	i = O + l1
	aE = int64(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aE
	bk = *(*float64)(unsafe.Add(b, uint32(i)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = bk
	aF = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aI
	Fn10157(m, a+784, a+208, 368, 3664464)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aO
	Fn9870(m, a+832, a+192, a+176, a+160)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aQ
j:
	n = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(n+-1) {
		goto k
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+848))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
l:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	m.G0 = a + 2928
	return
a:
	return
g:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = as
	Fn10157(m, a+720, a+432, 96720, 6211320)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, _consts[1]))
	h = K + l1
	at = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = at
	bj = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = bj
	au = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = av
	Fn10157(m, a+688, a+416, 368, 6211392)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aD
	Fn9876(m, a+848, a+400, a+384, a+368, a+352)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
d:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ad
	Fn10157(m, a+816, a+304, 96720, 3664320)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(l1)
	ae = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = af
	G = *(*int32)(unsafe.Add(b, _consts[1]))
	g = G + l1
	ag = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ag
	bi = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = bi
	ah = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ai
	Fn10157(m, a+752, a+288, 368, 3664392)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aq
	Fn9876(m, a+832, a+272, a+256, a+240, a+224)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
h:
	if l == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ab
	E = Fn10003(m, a+320)
	b = m.M
	if E == 0 {
		goto e
	}
	goto d
b:
	aT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aU
	Fn10157(m, a+640, a+128, 368, 3664536)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f
	o = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = f
	if f&4294967167 != 67 {
		goto m
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aW
n:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if a1&4294967167 != 67 {
		goto o
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a3
p:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	bl = *(*float64)(unsafe.Add(b, uint32(a)+640))
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if a7&4294967167 != 67 {
		goto q
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a9
f:
	p = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = q
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = 4689194853676875776
	bc = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = 4689199389162340352
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a6
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = 4689195540871643136
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = 4689200213796061184
	Fn10143(m, a+800, 7, a+528)
	b = m.M
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = r
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = d
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d
	t = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	be = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bf
	Fn9118(m, a+512, a+64, a+48, a+32, a+16)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a))) = bh
	Fn10015(m, a)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if n == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aS
	R = Fn10003(m, a+144)
	b = m.M
	if R != 0 {
		goto l
	}
	goto b
m:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aY
	Fn9072(m, a+640, a+112)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
o:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a5
	Fn9072(m, a+640, a+96)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto p
q:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bb
	Fn9072(m, a+640, a+80)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, w, c, e, ag, f, s, ah, x, y, z int32
	var ai, aj, ak, A, g, al, h, t, am, B, C, D, an, ao, ap, E int32
	var d, i, aq, j, u, ar, F, G, H, as, at, au, I, k, av, l int32
	var v, aw, J, K, L, ax, ay, az, aA int32
	var n, aB, aC, N, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, o, p int64
	var O, P, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var Q, R, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, S, T int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, U, V int64
	var q, r, W, X, br, bs, bt, bu, bv, bw, Y int64
	var Z, aa, bx, by, bz, bA, bB, bC, bD, bE float64
	ab = m.G0
	b = ab - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn10157(m, b+624, b+448, 142880, 3813792)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(N+-1) {
		goto i
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto c
	}
d:
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto j
	}
	i = E
k:
	if i == 0 {
		j = E
		goto l
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aq
l:
	if j == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[28])))
	if int32(uint32(u)>>16) != j {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	F = d + ar
	G = u & 65535
	H = G << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	bC = *(*float64)(unsafe.Add(a, uint32(F+H+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bC
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	Fn10157(m, b+592, b+192, 141216, 3814224)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	Fn9876(m, b+576, b+176, b+160, b+144, b+128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto n
	}
	k = I
o:
	if k == 0 {
		l = I
		goto p
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = av
p:
	if l == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[29])))
	if int32(uint32(v)>>16) != l {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	J = d + aw
	K = v & 65535
	L = K << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bE = *(*float64)(unsafe.Add(a, uint32(J+L+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bE
q:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	Fn10157(m, b+576, b+96, 131160, 3814368)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	br = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Fn9924(m, b+576, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aA == 0 {
		goto s
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
t:
	m.G0 = b + 2688
	return
a:
	return
c:
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto u
	}
	e = w
v:
	if e == 0 {
		f = w
		goto w
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ag
w:
	if f == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[30])))
	if int32(uint32(s)>>16) != f {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	x = c + ah
	y = s & 65535
	z = y << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	by = *(*float64)(unsafe.Add(a, uint32(x+z+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = by
x:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	Fn10157(m, b+592, b+400, 131160, 3813936)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	Fn9924(m, b+576, b+384, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = 0
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aT == 7 {
		goto y
	}
	g = A
z:
	if g == 0 {
		h = A
		goto A
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = al
A:
	if h == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[31])))
	if int32(uint32(t)>>16) != h {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	B = c + am
	C = t & 65535
	D = C << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aU
	bA = *(*float64)(unsafe.Add(a, uint32(B+D+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bA
B:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	Fn10157(m, b+576, b+272, 141216, 3814080)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	Fn9870(m, b+576, b+256, b+240, b+224)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto r
i:
	if N == 0 {
		goto d
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	af = Fn10003(m, b+432)
	a = m.M
	if af == 0 {
		goto d
	}
	goto c
u:
	e = base.I32_trunc_sat_f64_u(bx)
	goto v
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	Fn9162(m, b+576, b+416, 241168, 3813864)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto x
y:
	g = base.I32_trunc_sat_f64_u(bz)
	goto z
h:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	Fn9162(m, b+576, b+288, 443768, 3814008)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto B
j:
	i = base.I32_trunc_sat_f64_u(bB)
	goto k
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	Fn9162(m, b+576, b+208, 443768, 3814152)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto m
n:
	k = base.I32_trunc_sat_f64_u(bD)
	goto o
f:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn9162(m, b+576, b+112, 241168, 3814296)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto q
s:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto t
}
func Fn4094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, r, c, af, ag, ah, ai, aj, ak, al, j, am, an int32
	var ao, s, ap, k, t, u, v, g, i, aq, d, w, ar, as, at, au int32
	var av, aw, ax, ay, az int32
	var e, x, aA, aB, y, aC, aD, aE, aF, z, A, aG, aH, aI, aJ, B int64
	var C, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, l, aU, aV, aW, aX int64
	var D, aY, E, F, aZ, a0, a1, a2, G, H, I, J, a3, a4, a5, a6 int64
	var a7, K, a8, a9, ba, bb, bc, bd, be, bf, L, N, bg, n, O, P int64
	var bh, o, Q, R, bi, bj, S, bk, bl, T int64
	var bm, U, V, p, W, q, X, bn, Y, Z, bo, f, bp, h, bq, aa float64
	var ab, br float64
	ac = m.G0
	b = ac - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ad-(b+576)) < 131073 {
		goto e
	}
	Fn8678(m, b+576)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	bm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bm
	if x != 9 {
		goto o
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	Fn8778(m, b+464, b+336)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(y+-1) {
		goto p
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+464))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto f
	}
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn8800(m, b+2624, b+240, b+224)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	p = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = l
	if 1 < uint64(l+-1) {
		goto q
	}
	W = float64(0)
	if base.F64_gt(p, W)|base.F64_lt(p, W) == 1 {
		goto i
	}
b:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto r
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
s:
	m.G0 = b + 2640
	return
a:
	return
o:
	B = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	Fn10157(m, b+512, b+400, 97168, 6240984)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	Fn9870(m, b+2624, b+384, b+368, b+352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	Fn10157(m, b+544, b+304, 97168, 4235784)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	Fn9870(m, b+2624, b+288, b+272, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
p:
	if y == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	af = Fn10003(m, b+320)
	a = m.M
	if af == 0 {
		goto g
	}
	goto f
d:
	Fn10017(m, 42, 243456)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	q = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto t
	}
	X = float64(0)
	if base.F64_gt(q, X)|base.F64_lt(q, X) == 1 {
		goto j
	}
c:
	Z = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Z
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(H)
	s = base.I32_wrap_i64(H)
	if uint32(s) < 3 {
		k = s
		f = Z
		goto u
	}
	Fn10056(m, l1)
	a = m.M
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bo = *(*float64)(unsafe.Add(a, uint32(c)+24))
	k = ap
	f = bo
u:
	I = 37
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(t)
	u = r + t
	J = int64(*(*uint8)(unsafe.Add(a, uint32(u)+64)))
	bp = *(*float64)(unsafe.Add(a, uint32(u)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	h = *(*float64)(unsafe.Add(a, uint32(c)+56))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	g = b + 432
	i = b + 112
	aq = m.G0
	d = aq - 48
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if w == 6 {
		goto v
	}
	if w != 33 {
		goto w
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a5
	Fn8721(m, d+32, d+16)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a7
	Fn8779(m, g, d)
	a = m.M
k:
	m.G0 = d + 48
	K = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(K+-1) {
		goto x
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto l
	}
	goto d
q:
	if l == 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	al = Fn10003(m, b+208)
	a = m.M
	if al == 0 {
		goto b
	}
	goto i
j:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bn = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn10157(m, b+528, b+176, 468088, 4235856)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	Fn9870(m, b+448, b+160, b+144, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+448))
	G = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if G != 1 {
		goto y
	}
	if base.F64_eq(Y, float64(1)) != 0 {
		goto c
	}
	goto b
t:
	if j&255 == 0 {
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	am = Fn10003(m, b+192)
	a = m.M
	if am == 0 {
		goto c
	}
	goto j
y:
	if base.I32_wrap_i64(G) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(Y) != 1 {
		goto b
	}
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(bq))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(at)>>4) & 1)
	goto k
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto k
l:
	Fn9120(m, b+496, 8)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	Fn10157(m, b+480, b+80, 376, 4235928)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	Fn9306(m, b+2624, b+64, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	switch k&255 + -1 {
	case 0:
		goto z
	default:
	case 3:
		goto A
	}
B:
	n = base.I64_extend_i32_u(k)&255<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
m:
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	switch v + -1 {
	case 0:
		goto C
	default:
	case 3:
		goto D
	}
E:
	o = base.I64_extend_i32_u(v)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
n:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	bi = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn9895(m, b+2624, b+32, b+16, b, 2, b+416)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	S = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = br
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto b
	}
	Fn10056(m, l1)
	a = m.M
	goto b
x:
	if K == 0 {
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	au = Fn10003(m, b+96)
	a = m.M
	if au == 0 {
		goto d
	}
	goto l
A:
	if base.F64_ge(f, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto B
	}
F:
	bg = Fn9997(m, f)
	a = m.M
	n = bg
	goto m
z:
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto G
	}
	N = L
H:
	n = N
	goto m
G:
	N = 9221120237041090560
	goto H
D:
	if base.F64_ge(h, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto E
	}
I:
	bh = Fn9997(m, h)
	a = m.M
	o = bh
	goto n
C:
	O = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(O) {
		goto J
	}
	P = O
K:
	o = P
	goto n
J:
	P = 9221120237041090560
	goto K
r:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto s
}
func Fn4266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var P, b, Q, R, q, c, i, S, j, k, T, r, s, t, U, u int32
	var V, W, v, X, Y, Z, l, n, h, aa, ab, w, ac, ad, x, f int32
	var ae, af, y, ag, ah, ai, aj, ak, z, d, al, A, am, an, B, g int32
	var ao, ap, C, aq, ar int32
	var e, as, at, au, av, aw, o, ax, D, ay, az, aA, aB, aC, E, aD int64
	var aE, aF, aG, aH, aI, aJ, F, p, aK, G, aL, aM, aN, aO, aP, aQ int64
	var H, I, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, J, be, bf, bg, bh, bi, bj int64
	var K, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, L, N, bt, bu, O, bv, bw, bx, by, bz float64
	var bA, bB, bC, bD float64
	P = m.G0
	b = P - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Q-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto d
	}
	i = q
e:
	if i == 0 {
		j = q
		goto f
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = S
f:
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[32])))
	if int32(uint32(k)>>16) != j {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	r = c + T
	s = k & 65535
	t = s << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	u = r + t + k&65528 + 8
	o = at
g:
	bo = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Fn10157(m, b+528, b+320, 881712, 5997120)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bp
	D = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	Fn9870(m, b+576, b+304, b+288, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = c + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1120)))
	bq = *(*float64)(unsafe.Add(a, uint32(v)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn10157(m, b+464, b+256, 487464, 5997192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	br = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = br
	bs = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(bs) != 0 {
		goto h
	}
	L = float64(0)
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if Y == 7 {
		goto j
	}
	N = float64(1)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = N
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aF&4294967167 != 67 {
		goto l
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
m:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	bt = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4695821266660098048
	l = 3
	Fn10143(m, b+512, l, b+416)
	a = m.M
	n = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, b+496, l)
	a = m.M
	bu = *(*float64)(unsafe.Add(a, uint32(b)+496))
	h = c + base.I32_trunc_sat_f64_u(bu)
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aa)
	ab = 1799
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = p
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(l)
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if w != 0 {
		goto n
	}
	ac = Fn10115(m, 881792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ac)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn9394(m, b+464, b+224, 2595984, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
o:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	Fn10112(m, n, 0, b+192)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	O = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	*(*int32)(unsafe.Add(a, uint32(c+n))) = 1
	x = 4
	Fn9120(m, b+480, x)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = c + base.I32_trunc_sat_f64_u(bv)
	bw = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bw
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aQ)
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ae)
	af = 1864
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(af)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = H
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = H
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if y != 0 {
		goto p
	}
	ag = Fn10115(m, 881832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ag)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	Fn9394(m, b+464, b+176, 2596056, b+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
q:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn9876(m, b+464, b+144, b+128, b+112, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l5)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	Fn10157(m, b+560, b+80, 142488, 5997264)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a5
	by = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	Fn10157(m, b+528, b+64, 97528, 5997336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	z = 5
	Fn9120(m, b+464, z)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	bA = *(*float64)(unsafe.Add(a, uint32(b)+512))
	d = c + base.I32_trunc_sat_f64_u(bA)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bd)
	al = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683233988825841664
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = by
	bB = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bB
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bz
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if A != 0 {
		goto r
	}
	am = Fn10115(m, 881880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	be = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	Fn9394(m, b+464, b+48, 2596128, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
s:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	B = 3
	Fn9120(m, l0, B)
	a = m.M
	bC = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = c + base.I32_trunc_sat_f64_u(bC)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693591388359491584
	bD = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bD
	bj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bj)
	ap = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if C != 0 {
		goto t
	}
	aq = Fn10115(m, 881936)
	a = m.M
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aq)
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9394(m, b+464, b+16, 2596200, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	m.G0 = b + 2640
	return
a:
	return
d:
	i = base.I32_trunc_sat_f64_u(bn)
	goto e
c:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	Fn9162(m, b+544, b+336, 873328, 5997048)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	u = b + 544
	o = aw
	goto g
h:
	L = float64(1)
	goto i
j:
	N = L
	goto k
l:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	Fn9072(m, b+464, b+240)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(w)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(C)
	goto u
}
func Fn4378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, r, e, s, n, i, j, c, t, ag, ah int32
	var u, ai, o, aj, ak, al, v, am, an, ao, f, ap, aq, ar, as, at int32
	var k, p, au, w, x, y, av, aw, ax, ay, l, q, az, z, A, B int32
	var aA, aB, C, aC, aD int32
	var d, aE, aF, D, E, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, h int64
	var F, G, aP, aQ, aR, aS, aT, H, I, J, aU, K, aV, L, N, O int64
	var P, aW, aX, Q, aY, aZ, a0, a1, a2, R, S, T, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, U, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, V, W, bo, X, Y, bp, Z, aa, bq, br float64
	ab = m.G0
	b = ab - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+496)) < 131073 {
		goto i
	}
	Fn8678(m, b+496)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	d = 0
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
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	Fn10157(m, b+480, b+304, 135176, 3558336)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	bl = *(*float64)(unsafe.Add(a, uint32(b)+480))
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+488)))
	if E == 72 {
		goto n
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	Fn9115(m, b+464, b+288)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	Fn10116(m, b+272)
	a = m.M
n:
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	s = base.I32_trunc_sat_f64_u(bl)
	n = e + s
	bm = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aK == 7 {
		goto o
	}
	i = r
p:
	j = e + i
	c = r
b:
	if E != 72 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t <= c {
		goto c
	}
	if uint32(t) <= uint32(c) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ag) <= uint32(c) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+ah+c<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	aU = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	if base.I32_wrap_i64(J) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(s)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	aV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	Fn9424(m, b+432, b+208, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
s:
	f = c + 1
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn10157(m, b+352, b+192, 97528, 3558408)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	aq = Fn10129(m, b+176, 102208, 10)
	a = m.M
	if aq != 0 {
		c = f
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	Fn10157(m, b+416, b+160, 128088, 3558480)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(Q+-1) {
		goto t
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		c = f
		goto b
	}
u:
	if i != 0 {
		goto v
	}
	k = 0
w:
	if k == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+3558552+k<<2&28)))
	if int32(uint32(p)>>16) != k {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = e + au
	x = p & 65535
	y = x << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a0
	bp = *(*float64)(unsafe.Add(a, uint32(w+y+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bp
x:
	R = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn10157(m, b+400, b+112, 263464, 3558624)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(T+-1) {
		goto y
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		c = f
		goto b
	}
k:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a6
	if i != 0 {
		goto z
	}
	l = 0
A:
	if l == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+3558696+l<<2&28)))
	if int32(uint32(q)>>16) != l {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = e + az
	A = q & 65535
	B = A << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	bq = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bq
m:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	aB = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	C = e + aB
	br = *(*float64)(unsafe.Add(a, uint32(C)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = br
	U = int64(*(*uint8)(unsafe.Add(a, uint32(C)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	bc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	Fn10157(m, b+368, b+64, 275696, 3558768)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	Fn9876(m, b+352, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		c = f
		goto b
	}
a:
	return
o:
	i = base.I32_trunc_sat_f64_u(bm)
	goto p
d:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	goto e
c:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aR != 0 {
		goto B
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto C
	}
B:
	Fn10117(m)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn9116(m, b+352, b+224)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
C:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2544
	return
q:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	Fn9207(m, b+352, b+256)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	bn = *(*float64)(unsafe.Add(a, uint32(b)+464))
	o = e + base.I32_trunc_sat_f64_u(bn)
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aj) < 3 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ak) <= 2 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+al)+16))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(G+-1) {
		goto E
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+320))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		f = c
		goto f
	}
	goto c
r:
	if g&4398046511104 != 0 {
		u = b + 352
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	goto h
D:
	if h&4398046511104 != 0 {
		v = b + 320
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
E:
	if G == 0 {
		f = c
		goto f
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	am = Fn10003(m, b+240)
	a = m.M
	if am == 0 {
		f = c
		goto f
	}
	goto c
t:
	if Q == 0 {
		c = f
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	as = Fn10003(m, b+144)
	a = m.M
	if as == 0 {
		c = f
		goto b
	}
	goto u
v:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	k = at
	goto w
j:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	Fn9162(m, b+352, b+128, 245536, 3558552)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
y:
	if T == 0 {
		goto k
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	ax = Fn10003(m, b+96)
	a = m.M
	if ax != 0 {
		c = f
		goto b
	}
	goto k
z:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	l = ay
	goto A
l:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn9162(m, b+352, b+80, 245448, 3558696)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn4631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var T, b, U, V, W, X, Y, e, h, c, Z, aa, ab, i, j, ac int32
	var ad, ae, af, k, l, ag, ah, ai, aj, ak, n, al, am, an, o, ao int32
	var ap, aq, ar, as, p, at, au, av, aw int32
	var d, q, ax, ay, r, s, az, aA, aB, aC, t, aD, aE, u, v, aF int64
	var aG, w, x, aH, aI, y, z, aJ, aK, A, B, aL, aM, C, D, aN int64
	var aO, E, F, aP, aQ, G, H, aR, aS, I, aT, aU, aV, aW, J, aX int64
	var aY, K, L, N, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, O, P, be, bf int64
	var Q, R, bg, bh, g, S, bi float64
	T = m.G0
	b = T - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(U-(b+800)) < 131073 {
		goto f
	}
	Fn8678(m, b+800)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(q+-1) {
		goto g
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l4)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto e
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	Fn10157(m, b+784, b+496, 97528, 2652504)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+784))
	c = h + base.I32_trunc_sat_f64_u(bg)
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Z + -11 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto m
	}
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	Fn10004(m, l0, b+48, b+32)
	a = m.M
d:
	m.G0 = b + 2848
	return
c:
	return
e:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto n
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
g:
	if q == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	W = Fn10003(m, b+512)
	a = m.M
	if W != 0 {
		goto h
	}
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(L == 0) == 0 {
		goto o
	}
	g = float64(1)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	S = float64(0)
	if base.F64_gt(g, S)|base.F64_lt(g, S) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	p = h + l1
	bi = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bi
	N = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn10157(m, b+736, b+160, 6328, 2652648)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	Fn9876(m, b+544, b+144, b+128, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a7
q:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto r
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto d
s:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	aX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	K = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	as = Fn10130(m, b+192, b+176)
	a = m.M
	if as == 0 {
		goto a
	}
	goto b
t:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	I = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	ap = Fn10130(m, b+448, b+432)
	a = m.M
	if ap == 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	Fn10157(m, b+768, b+416, 98312, 2652576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	ar = Fn10129(m, b+400, 102240, 13)
	a = m.M
	if ar != 0 {
		goto b
	}
	goto a
l:
	if e != 195 {
		goto u
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = am
v:
	if o != 84 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	aP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	G = 4681729856919044096
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	ao = Fn10130(m, b+480, b+464)
	a = m.M
	if ao == 0 {
		goto a
	}
	goto b
i:
	if e != 195 {
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aj
x:
	switch n&65535 + -78 {
	case 0:
		goto y
	default:
		goto a
	case 2:
		goto t
	}
k:
	if e != 195 {
		goto z
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ae
A:
	l = k & 65535
	switch l + -66 {
	case 0:
		goto B
	case 1:
		goto a
	case 2:
		goto C
	default:
	}
	if l != 78 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	aH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	y = 4681747998860902400
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	ag = Fn10130(m, b+288, b+272)
	a = m.M
	if ag == 0 {
		goto a
	}
	goto b
j:
	if e != 195 {
		goto D
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = aa
E:
	j = i & 65535
	switch j + -82 {
	case 0:
		goto F
	case 1:
		goto s
	default:
	}
	if j != 66 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	aF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	w = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	ad = Fn10130(m, b+256, b+240)
	a = m.M
	if ad == 0 {
		goto a
	}
	goto b
D:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = ab
	goto E
F:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	aD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	u = 4681763941779505152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	ac = Fn10130(m, b+224, b+208)
	a = m.M
	if ac == 0 {
		goto a
	}
	goto b
z:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = af
	goto A
C:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	aL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	C = 4681583072116736000
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	ai = Fn10130(m, b+352, b+336)
	a = m.M
	if ai == 0 {
		goto a
	}
	goto b
B:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	A = 4681517101419069440
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	ah = Fn10130(m, b+320, b+304)
	a = m.M
	if ah == 0 {
		goto a
	}
	goto b
w:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = ak
	goto x
y:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	E = 4681767240314388480
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	al = Fn10130(m, b+384, b+368)
	a = m.M
	if al == 0 {
		goto a
	}
	goto b
u:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = an
	goto v
o:
	bh = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(L == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bh) == 0))
	goto p
r:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn4681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, b, ai, aj, ak, al, am, an, ao, g, c, d, ap, e, f, aq int32
	var h, i, j, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG int32
	var k, aH, aI, l, n, aJ, aK, o, aL, aM, p, q, aN, aO, r, aP int64
	var aQ, aR, aS, aT, aU, s, t, aV, aW, u, aX, aY, v, w, aZ, a0 int64
	var x, a1, a2, y, z, a3, a4, A, a5, a6, B, C, a7, a8, D, a9 int64
	var ba, E, F, bb, bc, G, bd, be, H, I, bf, bg, J, bh, bi, bj int64
	var bk, K, L, bl, bm, N, bn, bo int64
	var O, P, Q, R, bp, bq, S, T, U, V, W, X, Y, Z, aa, ab float64
	var ac, ad, ae, af, ag float64
	ah = m.G0
	b = ah - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ai-(b+784)) < 131073 {
		goto e
	}
	Fn8678(m, b+784)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	Fn9907(m, b+752, b+464)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	n = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	Fn9906(m, b+736, b+448, b+432)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(o+-1) {
		goto n
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+736))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto d
	}
b:
	ag = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2832
	return
a:
	return
d:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	q = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	Fn9906(m, b+704, b+400, b+384)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(r+-1) {
		goto p
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+704))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto b
	}
f:
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aR == 7 {
		goto q
	}
	d = g
r:
	if d == 0 {
		e = g
		goto s
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ap
s:
	if e == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[37])))
	if int32(uint32(f)>>16) != e {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + aq
	i = f & 65535
	j = i << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	bq = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bq
t:
	s = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn9881(m, b+672, b+336, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(u+-1) {
		goto u
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+672))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto h
	}
c:
	ag = float64(0)
	goto o
n:
	if o == 0 {
		goto d
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	am = Fn10003(m, b+416)
	a = m.M
	if am != 0 {
		goto b
	}
	goto d
p:
	if r == 0 {
		goto f
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	ao = Fn10003(m, b+368)
	a = m.M
	if ao != 0 {
		goto b
	}
	goto f
q:
	d = base.I32_trunc_sat_f64_u(bp)
	goto r
g:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	Fn9162(m, b+752, b+352, 307424, 3524784)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto t
h:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	w = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	Fn9906(m, b+656, b+288, b+272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(x+-1) {
		goto v
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+656))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto b
	}
i:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	z = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	Fn9906(m, b+624, b+240, b+224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(A+-1) {
		goto w
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+624))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto b
	}
j:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn9906(m, b+592, b+192, b+176)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(D+-1) {
		goto x
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+592))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto b
	}
k:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	F = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = F
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn9906(m, b+560, b+144, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(G+-1) {
		goto y
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto b
	}
l:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	I = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn9906(m, b+528, b+96, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(J+-1) {
		goto z
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto m
	}
	goto c
u:
	if u == 0 {
		goto c
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	at = Fn10003(m, b+304)
	a = m.M
	if at == 0 {
		goto c
	}
	goto h
v:
	if x == 0 {
		goto i
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	av = Fn10003(m, b+256)
	a = m.M
	if av != 0 {
		goto b
	}
	goto i
w:
	if A == 0 {
		goto j
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	ax = Fn10003(m, b+208)
	a = m.M
	if ax != 0 {
		goto b
	}
	goto j
x:
	if D == 0 {
		goto k
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	az = Fn10003(m, b+160)
	a = m.M
	if az != 0 {
		goto b
	}
	goto k
y:
	if G == 0 {
		goto l
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	aB = Fn10003(m, b+112)
	a = m.M
	if aB != 0 {
		goto b
	}
	goto l
m:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	Fn9907(m, b+752, b+48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	L = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	Fn9906(m, b+496, b+32, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(N+-1) {
		goto A
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+496))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto b
	}
	goto c
z:
	if J == 0 {
		goto c
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	aD = Fn10003(m, b+64)
	a = m.M
	if aD == 0 {
		goto c
	}
	goto m
A:
	if N == 0 {
		goto c
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	aG = Fn10003(m, b)
	a = m.M
	if aG != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, ad, ae, w, g, x, y, af, z, p, ag, d, A, ah, ai int32
	var B, aj, ak, q, al, am, an, C, ao, h, ap, aq, ar, as, at, au int32
	var av, aw, D, E, ax, ay, az, aA, k, l, F, G, aB, aC, n, aD int32
	var c, H, I, aE, aF, aG, aH, e, aI, r, J, aJ, aK, s, aL, aM int64
	var t, f, K, L, aN, aO, i, aP, aQ, N, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, O, P, a6, a7, Q, R, S int64
	var T, U, V, a8, a9, ba, bb, bc, bd, be, bf, W, bg, bh, bi, bj int64
	var bk, o, bl, bm, bn, bo, bp int64
	var bq, br, X, bs, u, v, bt, Y, Z, j, bu, aa, ab, bv float64
	ac = m.G0
	b = ac - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ad-(b+624)) < 131073 {
		goto i
	}
	Fn8678(m, b+624)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	x = Fn10106(m, w, 2)
	a = m.M
	y = g + x
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if I == H {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	Fn9115(m, b+592, b+368)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	Fn10116(m, b+352)
	a = m.M
m:
	z = base.I32_trunc_sat_f64_u(bq)
	p = g + z
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	d = 0
c:
	if I != 72 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A <= d {
		goto d
	}
	if uint32(A) <= uint32(d) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ah) <= uint32(d) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+ai+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	u = base.F64_reinterpret_i64(e)
	s = 1
j:
	h = d + 1
	j = u
	i = s
e:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	if i == 0 {
		goto k
	}
	if i != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto k
	}
p:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	Fn10157(m, b+448, b+288, 3152, 5110296)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	N = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	Fn10157(m, b+544, b+272, 150880, 5110368)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	Fn10157(m, b+528, b+256, 139696, 5110440)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	as = Fn10129(m, b+240, 102208, 10)
	a = m.M
	if as == 0 {
		d = h
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	Fn10157(m, b+496, b+224, 150880, 5110512)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	Fn10157(m, b+480, b+208, 183536, 5110584)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	Fn10157(m, b+464, b+192, 111736, 5110656)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	Fn9900(m, b+512, b+176, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(O+-1) {
		goto q
	}
	D = 1
	aa = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == D {
		goto l
	}
	n = D
	o = 7
f:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if bl != 0 {
		goto r
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		goto s
	}
r:
	Fn10117(m)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn9116(m, b+448, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
s:
	if n == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
u:
	m.G0 = b + 2672
	return
a:
	return
d:
	n = 0
	o = 0
	goto f
v:
	Fn10017(m, 42, 96968)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	Fn9207(m, b+448, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+456))
	v = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+592))
	q = g + base.I32_trunc_sat_f64_u(bt)
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(al) < 3 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(am) <= 2 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+an)+16))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(L+-1) {
		goto x
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto d
	}
	h = d
	j = v
	i = t
	goto e
b:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(z)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	Fn9424(m, b+448, b+304, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+448))
	u = bs
	s = aK
	goto j
o:
	if e&4398046511104 == 0 {
		goto y
	}
	B = b + 448
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	br = *(*float64)(unsafe.Add(a, uint32(b)+448))
	X = br
	r = aI
z:
	if base.I32_wrap_i64(r) != 0 {
		u = X
		s = r
		goto j
	}
	goto b
y:
	X = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	r = int64(uint64(e)>>43) & 255
	goto z
g:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	goto h
w:
	if f&4398046511104 != 0 {
		C = b + 416
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
x:
	if L == 0 {
		h = d
		j = v
		i = t
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	ao = Fn10003(m, b+320)
	a = m.M
	if ao != 0 {
		goto d
	}
	h = d
	j = v
	i = t
	goto e
k:
	goto v
l:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ay == 0 {
		goto A
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	S = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9303(m, b+448, b+128, b+112, -378767545)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	Fn9870(m, b+448, b+96, b+80, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	d = h
	goto c
q:
	E = 1
	P = 7
	if O == 0 {
		n = E
		o = P
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	ax = Fn10003(m, b+144)
	a = m.M
	if ax == 0 {
		n = E
		o = P
		goto f
	}
	goto l
A:
	k = Fn10049(m, ag, 72)
	a = m.M
	l = g + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	F = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	Fn10109(m, k, G, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(k)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	Fn9301(m, b+448, b+32, b+F)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bk
	d = h
	goto c
t:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto u
}
func Fn6255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, ab, ac, ad, ae, o, af, ag, f, p, ah, ai, g, q, aj int64
	var ak, h, r, y, z, A, l, al, am, an, ao, ap, aq, ar, as, at int64
	var B, au, av, aw, ax, ay, az, aA, C, d, D, E, aB, aC, aD, aE int64
	var F, aF, aG, aH, aI, G, H, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, I int64
	var aV, b, J, aW, s, aX, K, aY, aZ, n, a0, a1, i, a2, L, a3 int32
	var j, a4, N, a5, t, a6, O, a7, a8, P, a9, ba, bb, u, Q, bc int32
	var R, S, T, bd, v, be, bf, w, bg, U, x, bh, bi, bj, V, bk int32
	var bl, bm, bn, k, bo, W, bp, X, Y, bq, br int32
	var bs, bt, bu, Z, aa, bv float64
	_ = a1
	c = 0
	aV = m.G0
	b = aV - 416
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	J = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if J != 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= s {
		goto p
	}
	o = -2251799813685248
q:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	i = s
d:
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	if i < 2 {
		p = -2251799813685248
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+a2)+176))
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	j = i
f:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	if j < 3 {
		q = -2251799813685248
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	g = *(*int64)(unsafe.Add(a, uint32(l1+a4)+184))
	if 18444492273895866367 < uint64(g) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	t = j
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	if t < 4 {
		r = -2251799813685248
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	h = *(*int64)(unsafe.Add(a, uint32(l1+a6)+192))
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	P = a8 + aW
	A = int64(*(*uint8)(unsafe.Add(a, uint32(P)+336)))
	bs = *(*float64)(unsafe.Add(a, uint32(P)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bs
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	al = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn9924(m, b+256, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	Fn9115(m, b+320, b+112)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bb != 1 {
		w = a7
		goto u
	}
v:
	u = l1 + 64
w:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = Q
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bc == Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	au = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if au == 38 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 1
z:
	v = u
A:
	av = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	be = *(*int32)(unsafe.Add(a, _consts[38]))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bf == 1 {
		goto w
	}
	w = be
u:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn9150(m, b+288, b+96, b+80, w)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+320))
	x = U + base.I32_trunc_sat_f64_u(bu)
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bh) < 3 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 2 < uint32(bi) {
		goto C
	}
B:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(E+-1) {
		goto D
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+224))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto k
	}
l:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aO
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = aS
	k = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if k == 0 {
		goto c
	}
	bo = 0
	W = *(*int32)(unsafe.Add(a, _consts[39]))
	if W == bo {
		goto c
	}
	if uint32(k) < uint32(W) {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, _consts[40]))
	X = int32(uint32(k) >> 5)
	Y = bp + X&134217472 + X&224
	aT = *(*int64)(unsafe.Add(a, uint32(Y)))
	aU = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if aT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(aU^-1) == 0 {
		goto c
	}
E:
	bq = *(*int32)(unsafe.Add(a, _consts[41]))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(k)>>9)))) = uint8(br)
c:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
m:
	m.G0 = b + 416
	return
o:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	if J == 1 {
		goto v
	}
	aZ = m.G0
	n = aZ - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(n))) = 33554836
	a0 = *(*int32)(unsafe.Add(a, _consts[42]))
	a1 = Fn9991(m, a0, 33554854, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	e = *(*int64)(unsafe.Add(a, uint32(l1+aX)+168))
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
		i = s
		goto d
	}
	if e&4398046511104 == 0 {
		o = e
		goto q
	}
	K = b + 272
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	i = aY
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	j = i
	goto f
r:
	if f&4398046511104 == 0 {
		p = f
		goto e
	}
	L = b + 272
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	j = a3
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	t = j
	goto h
s:
	if g&4398046511104 == 0 {
		q = g
		goto g
	}
	N = b + 272
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	t = a5
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
t:
	if h&4398046511104 == 0 {
		r = h
		goto i
	}
	O = b + 272
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	goto j
a:
	return
x:
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = bd
	goto z
y:
	bt = *(*float64)(unsafe.Add(a, uint32(u)))
	R = base.I32_trunc_sat_f64_u(bt)
	if R != 0 {
		goto F
	}
	S = 2
G:
	*(*int32)(unsafe.Add(a, _consts[38])) = S
	if R != 0 {
		goto H
	}
	T = l1 + 48
I:
	v = T
	goto A
F:
	S = 1
	goto G
H:
	T = u
	goto I
C:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = *(*int64)(unsafe.Add(a, uint32(U+bj)+16))
	if d == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		V = b + 224
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
k:
	if w != 2 {
		goto J
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto m
D:
	if E == 0 {
		goto l
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	bk = Fn10003(m, b+64)
	a = m.M
	if bk == 0 {
		goto l
	}
	goto k
J:
	F = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if F == 0 {
		goto n
	}
	if F != 7 {
		goto K
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		goto n
	}
K:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	Fn10157(m, b+336, b+48, 513840, 4407576)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn10157(m, b+272, b+32, 482192, 4407648)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9887(m, b+272, b+16, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto m
}
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var G, a, H, I, i, d, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah int32
	var c, j, ai, aj, k, ak, al, l, n, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, o, aG, aH int64
	var p, q, aI, aJ, r, e, s, t, u, aK, aL, aM, aN, aO, v, aP int64
	var aQ, h, aR, w, x, aS, aT, aU, aV, aW, aX, aY, aZ, y, z, A int64
	var a0, a1, a2, B, f, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, C, D, E, F, bf, bg, bh, bi, bj, bk float64
	G = m.G0
	a = G - 2816
	m.G0 = a
	if 33030144 <= uint32(a+768) {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(H-(a+768)) < 131073 {
		goto d
	}
	Fn8678(m, a+768)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	be = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[43])))
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = be
	if j != 9 {
		goto j
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aj
	Fn8778(m, a+624, a+448)
	b = m.M
	k = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(k+-1) {
		goto k
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+624))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
f:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aD
	Fn8800(m, a+720, a+352, a+336)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
l:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aF
m:
	o = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(o+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+736))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto c
	}
o:
	r = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if r == 0 {
		goto p
	}
	if r != 7 {
		goto g
	}
	bf = *(*float64)(unsafe.Add(b, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		goto g
	}
p:
	Fn10017(m, 42, 97192)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	as = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = at
	Fn10157(m, a+640, a+512, 97168, 6292608)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = az
	Fn9870(m, a+736, a+496, a+480, a+464)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto m
e:
	l = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = l
	Fn10157(m, a+688, a+416, 97168, 5508744)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ar
	Fn9870(m, a+720, a+400, a+384, a+368)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
k:
	if k == 0 {
		goto f
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = al
	J = Fn10003(m, a+432)
	b = m.M
	if J == 0 {
		goto f
	}
	goto e
h:
	Fn10017(m, 42, 97192)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = a + 2816
	return
c:
	R = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if R == 0 {
		goto q
	}
	p = 2
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = p
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	aI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aJ
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto b
n:
	if o == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aH
	Q = Fn10003(m, a+320)
	b = m.M
	if Q != 0 {
		goto o
	}
	goto c
q:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
g:
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = e
	s = 4686004483249930240
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = e
	t = 4694547894756179968
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	Fn9329(m, a+752, a+304, a+288)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(b, _consts[0]))
	W = Fn10113(m, V+6201, U)
	b = m.M
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(W)
	aK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = u
	Fn9898(m, a+672, a+272, a+256, a+240)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if v == 0 {
		goto h
	}
	if v != 7 {
		goto r
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+672))
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto h
	}
r:
	Y = *(*int32)(unsafe.Add(b, uint32(a)+680))
	if Y != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	bh = *(*float64)(unsafe.Add(b, uint32(a)+672))
	Z = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(bh))))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(Z)
	g = a + 752
i:
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 1
	bi = *(*float64)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_mul(bi, float64(0.25))
t:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aZ
	Fn9080(m, a+560, a+160)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(b, uint32(a)+560))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_mul(bj, float64(4))
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = y
	z = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a2
	Fn9946(m, a+656, a+144, a+128, a+112)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[45]))))
	bk = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = B
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a5
	Fn9870(m, a+560, a+96, a+80, a+64)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a7
	ag = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ag == 0 {
		goto u
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto b
s:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aQ
	Fn9872(m, a+560, a+224)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = h
	aR = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aR
	if base.I32_wrap_i64(h) != 4 {
		goto v
	}
	w = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	aS = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = x
	Fn9070(m, a+560, 3, a+192, a+176)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aV
	goto t
v:
	if h == 1 {
		g = a + 752
		goto i
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aX
	Fn9067(m, a+560, a+208)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = a + 560
	goto i
u:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bd
	goto b
}
func Fn7528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, an, w, c, e, ao, f, r, ap, x, y, z int32
	var aq, ar, A, g, as, h, s, at, B, C, D, au, av, E, i, aw int32
	var j, t, ax, F, G, H, ay, az, I, k, aA, l, u, aB, J, K int32
	var L, aC, aD, N, n, aE, o, v, aF, O, P, Q, aG, aH, aI, aJ int32
	var d, R, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var S, T, U, V, p, q, W, X, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var Y, Z, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, aa, ab, ac, ad int64
	var bg, bh, bi, bj, bk, bl, ae, af, bm, bn, bo, bp, bq, br, bs, bt int64
	var ag, ah, bu, bv, bw, bx, by, bz, ai int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK float64
	aj = m.G0
	b = aj - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ak-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if R == d {
		goto c
	}
	if R != 7 {
		goto i
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bA) == 0 {
		goto c
	}
i:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	Fn10157(m, b+512, b+368, 127912, 3877008)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	Fn10157(m, b+480, b+352, 133880, 3877080)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto j
	}
	e = w
k:
	if e == 0 {
		f = w
		goto l
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ao
l:
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[47])))
	if int32(uint32(r)>>16) != f {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	x = c + ap
	y = r & 65535
	z = y << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	bC = *(*float64)(unsafe.Add(a, uint32(x+z+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bC
m:
	S = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	U = 4683494023325810688
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	Fn9924(m, b+464, b+320, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	A = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto n
	}
	g = A
o:
	if g == 0 {
		h = A
		goto p
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = as
p:
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[48])))
	if int32(uint32(s)>>16) != h {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	B = c + at
	C = s & 65535
	D = C << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	bE = *(*float64)(unsafe.Add(a, uint32(B+D+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bE
q:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	Fn9870(m, b+464, b+208, b+192, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	E = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bc == 7 {
		goto r
	}
	i = E
s:
	if i == 0 {
		j = E
		goto t
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aw
t:
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[49])))
	if int32(uint32(t)>>16) != j {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	F = c + ax
	G = t & 65535
	H = G << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	bG = *(*float64)(unsafe.Add(a, uint32(F+H+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bG
u:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ab
	ac = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	Fn9870(m, b+464, b+144, b+128, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto v
	}
	k = I
w:
	if k == 0 {
		l = I
		goto x
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aA
x:
	if l == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(u)>>16) != l {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	J = c + aB
	K = u & 65535
	L = K << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	bI = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bI
y:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	Fn9881(m, b+464, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bp
	N = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto z
	}
	n = N
A:
	if n == 0 {
		o = N
		goto B
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aE
B:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[51])))
	if int32(uint32(v)>>16) != o {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	O = c + aF
	P = v & 65535
	Q = P << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = br
	bK = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bK
C:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	Fn9870(m, b+464, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto D
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
E:
	m.G0 = b + 2592
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = base.I32_trunc_sat_f64_u(bB)
	goto k
d:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	Fn9162(m, b+464, b+336, 241168, 3877152)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(bD)
	goto o
e:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	Fn9162(m, b+464, b+224, 443768, 3877224)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(bF)
	goto s
f:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	Fn9162(m, b+464, b+160, 444056, 3877296)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto u
v:
	k = base.I32_trunc_sat_f64_u(bH)
	goto w
g:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	Fn9162(m, b+464, b+96, 444040, 3877368)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto y
z:
	n = base.I32_trunc_sat_f64_u(bJ)
	goto A
h:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	Fn9162(m, b+464, b+48, 443768, 3877440)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto C
D:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto E
}
func Fn7724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, v, e, g, ab, h, s, ac, w, x, y int32
	var ad, ae, z, f, i, af, j, t, ag, A, B, C, ah, ai, d, aj int32
	var ak, al, D, E, k, am, l, u, an, F, G, H, ao, ap, aq, ar int32
	var as, at, n, o, I, J, au, av, aw, ax, ay int32
	var c, az, aA, aB, aC, K, aD, aE, aF, aG, aH, aI, aJ, aK, L, N int64
	var p, q, aL, aM, aN, aO, aP, aQ, O, P, aR, aS, aT, aU, aV, aW int64
	var aX, aY, r, aZ, a0, a1, a2, a3, a4, a5, Q, R, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, S, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, T int64
	var U, V, bx, by, bz, bA, bB, bC, bD float64
	W = m.G0
	b = W - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(X-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	c = 0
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
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	Fn7720(m, b+2672, b+448)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(K+-1) {
		goto j
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto d
	}
e:
	z = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto k
	}
	i = z
l:
	if i == 0 {
		j = z
		goto m
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(f+i)+6)))
	j = af
m:
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+j<<2&28)+uint32(_consts[52])))
	if int32(uint32(t)>>16) != j {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f+i)+12))
	A = f + ag
	B = t & 65535
	C = B << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aO
	bA = *(*float64)(unsafe.Add(a, uint32(A+C+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = bA
n:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	Fn9881(m, b+592, b+320, b+304)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = f
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aj == 0 {
		goto p
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	Fn9166(m, b+576, b+288, 147544, b+272, 3210288, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	Fn10157(m, b+608, b+256, 146936, 3210360)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aZ
	if r == 0 {
		goto g
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+592))
	D = base.I32_trunc_sat_f64_u(bB)
	if r != 7 {
		goto q
	}
	if D == 0 {
		goto g
	}
q:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a1
	E = 0
	bC = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto r
	}
	k = E
s:
	if k == 0 {
		l = E
		goto t
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = am
t:
	if l == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[53])))
	if int32(uint32(u)>>16) != l {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	F = d + an
	G = u & 65535
	H = G << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a3
	bD = *(*float64)(unsafe.Add(a, uint32(F+H+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = bD
u:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	Fn9876(m, b+544, b+224, b+208, b+192, b+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if base.I32_wrap_i64(r) != 72 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+D)+12))
	if aq == 0 {
		goto w
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	Fn10157(m, b+528, b+96, 111680, 3210504)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	Fn9870(m, b+2672, b+80, b+64, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2688
	return
a:
	return
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aG
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto x
	}
	g = v
y:
	if g == 0 {
		h = v
		goto z
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = ab
z:
	if h == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[54])))
	if int32(uint32(s)>>16) != h {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	w = e + ac
	x = s & 65535
	y = x << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aI
	by = *(*float64)(unsafe.Add(a, uint32(w+y+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = by
A:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	Fn9876(m, b+592, b+400, b+384, b+368, b+352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = e
	goto o
j:
	if K == 0 {
		goto e
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	aa = Fn10003(m, b+432)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto d
x:
	g = base.I32_trunc_sat_f64_u(bx)
	goto y
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	Fn9162(m, b+2672, b+416, 277784, 3210144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto A
k:
	i = base.I32_trunc_sat_f64_u(bz)
	goto l
f:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	Fn9162(m, b+2672, b+336, 269720, 3210216)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto n
g:
	Fn10017(m, 42, 97192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k = base.I32_trunc_sat_f64_u(bC)
	goto s
h:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	Fn9162(m, b+2672, b+240, 280672, 3210432)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto u
v:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bq
	Fn10157(m, b+512, b+160, 111680, 6202752)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	Fn9870(m, b+2672, b+144, b+128, b+112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
w:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	n = Fn10049(m, at, 72)
	a = m.M
	o = d + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	I = 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + I
	J = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	bk = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	Fn10109(m, n, J, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(n)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn9301(m, b+2672, b+I, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, u, c, d, aq, e, p, ar, v, w, x, as, at int32
	var au, y, f, av, g, q, aw, z, A, B, ax, ay, az, C, h, aA int32
	var i, r, aB, D, E, F, aC, aD, aE, G, j, aF, k, s, aG, H int32
	var I, J, aH, aI, K, l, aJ, n, t, aK, L, N, O, aL, aM int32
	var o, aN, aO, aP, aQ, P, Q, R, S, aR, aS, T, aT, aU, aV, aW int64
	var aX, aY, U, V, aZ, a0, a1, a2, a3, a4, W, a5, a6, a7, a8, a9 int64
	var ba, X, Y, Z, aa, bb, bc, ab, bd, be, bf, bg, bh, bi, ac, ad int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ae, af, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, ag int64
	var bD, bE, ah, ai, bF, bG, aj, ak, bH, bI, al, am, bJ, bK, bL, bM float64
	an = m.G0
	b = an - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ao-(b+576)) < 131073 {
		goto e
	}
	Fn8678(m, b+576)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto m
	}
	d = u
n:
	if d == 0 {
		e = u
		goto o
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aq
o:
	if e == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(p)>>16) != e {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	v = c + ar
	w = p & 65535
	x = w << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	bE = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bE
p:
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	S = 4637229872563879936
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	Fn9870(m, b+560, b+416, b+400, b+384)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(T+-1) {
		goto q
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto g
	}
b:
	K = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto r
	}
	l = K
s:
	if l == 0 {
		n = K
		goto t
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aJ
t:
	if n == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[56])))
	if int32(uint32(t)>>16) != n {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	L = c + aK
	N = t & 65535
	O = N << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	bM = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bM
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	Fn9924(m, b+512, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2624
	return
a:
	return
m:
	d = base.I32_trunc_sat_f64_u(bD)
	goto n
f:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	Fn9162(m, b+512, b+432, 267832, 3432480)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto p
g:
	y = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aV == 7 {
		goto u
	}
	f = y
v:
	if f == 0 {
		g = y
		goto w
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = av
w:
	if g == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[57])))
	if int32(uint32(q)>>16) != g {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	z = c + aw
	A = q & 65535
	B = A << 3
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	bG = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bG
x:
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	Fn9876(m, b+480, b+336, b+320, b+304, b+288)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(W+-1) {
		goto y
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto d
	}
	goto c
q:
	if T == 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	au = Fn10003(m, b+368)
	a = m.M
	if au == 0 {
		goto b
	}
	goto g
u:
	f = base.I32_trunc_sat_f64_u(bF)
	goto v
j:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	Fn9162(m, b+512, b+352, 280232, 3432552)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto x
d:
	C = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 == 7 {
		goto z
	}
	h = C
A:
	if h == 0 {
		i = C
		goto B
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aA
B:
	if i == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[58])))
	if int32(uint32(r)>>16) != i {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + aB
	E = r & 65535
	F = E << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	bI = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bI
C:
	X = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	aa = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	Fn9870(m, b+464, b+240, b+224, b+208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(ab+-1) {
		goto D
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+464))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto b
	}
E:
	G = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto F
	}
	j = G
G:
	if j == 0 {
		k = G
		goto H
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aF
H:
	if k == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[59])))
	if int32(uint32(s)>>16) != k {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + aG
	I = s & 65535
	J = I << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	bK = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bK
I:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	Fn9876(m, b+512, b+160, b+144, b+128, b+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
y:
	if W == 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	az = Fn10003(m, b+272)
	a = m.M
	if az != 0 {
		goto c
	}
	goto d
z:
	h = base.I32_trunc_sat_f64_u(bH)
	goto A
k:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	Fn9162(m, b+512, b+256, 264544, 3432624)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto C
D:
	if ab == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	aE = Fn10003(m, b+192)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto E
F:
	j = base.I32_trunc_sat_f64_u(bJ)
	goto G
l:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	Fn9162(m, b+512, b+176, 295200, 3432696)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto I
r:
	l = base.I32_trunc_sat_f64_u(bL)
	goto s
h:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	Fn9162(m, b+512, b+96, 295232, 3432768)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn8798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a8, b, h, a9, H, v, I, ba, J, d, f, K, bb, i, L, bc int32
	var j, N, bd, k, O, be, l, P, bf, n, Q, bg, o, R, bh, w int32
	var bi, S, bj, x, T, bk, U, e, g, V, bl, p, W, bm, q, X int32
	var bn, r, Y, bo, s, Z, bp, t, aa, bq, u, ab, br, y, bs, bt int32
	var ac, bu, ad, c, bv, bw, z, bx, ae, af, by, bz, A, bA, ag, ah int32
	var bB, bC, B, bD, ai, aj, bE, bF, C, bG, ak, al, bH, bI, D, bJ int32
	var am, an, bK, bL, E, bM, ao, ap, bN, bO, F, bP, aq, ar, bQ, bR int32
	var G, bS, as, at int32
	var bT, bU, bV, bW, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF float64
	var aG, aH, aI, aJ float64
	var bX, bY, bZ, b0, b1, b2, aK, aL, b3, b4, aM, b5, b6, aN, aO, b7 int64
	var b8, aP, b9, ca, aQ, aR, cb, cc, aS, cd, ce, aT, aU, cf, cg, aV int64
	var ch, ci, aW, aX, cj, ck, aY, cl, cm, aZ, a0, cn, co, a1, cp, cq int64
	var a2, a3, cr, cs, a4, ct, cu, a5, a6, cv, cw, a7, cx, cy int64
	a8 = m.G0
	b = a8 - 704
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&-129 == 67 {
		goto b
	}
	if h < 6 {
		goto b
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bT) == 0) != 0 {
		goto b
	}
	if h == 9 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = a9
u:
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	ad = Fn10049(m, bu, 195)
	a = m.M
	c = ac + ad
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	aL = 4677010203256815616
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aL
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	Fn8791(m, b+672, b+400, b+384)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(aM+-1) {
		goto v
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+672))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto k
	}
c:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aN
	aO = 4677012402280071168
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aO
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	Fn8791(m, b+640, b+352, b+336)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(aP+-1) {
		goto w
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto l
	}
d:
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	aR = 4677014601303326720
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	Fn8791(m, b+608, b+304, b+288)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(aS+-1) {
		goto x
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+608))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto m
	}
e:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	aU = 4677016800326582272
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	Fn8791(m, b+576, b+256, b+240)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aV+-1) {
		goto y
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto n
	}
f:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	aX = 4677018999349837824
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	Fn8791(m, b+544, b+208, b+192)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(aY+-1) {
		goto z
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto o
	}
g:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	a0 = 4677021198373093376
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn8791(m, b+512, b+160, b+144)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(a1+-1) {
		goto A
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto p
	}
h:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	a3 = 4677023397396348928
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	Fn8791(m, b+480, b+112, b+96)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(a4+-1) {
		goto B
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto q
	}
i:
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	a6 = 4677025596419604480
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn8791(m, b+448, b+64, b+48)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(a7+-1) {
		goto C
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto r
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
s:
	m.G0 = b + 704
	return
b:
	Fn10017(m, 42, 49256)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bY
	Fn8778(m, b+688, b+416)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(b)+688))
	H = base.I32_trunc_sat_f64_u(bU)
	if H != 0 {
		goto D
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	v = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	J = Fn10049(m, ba, 195)
	a = m.M
	d = I + J
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	bV = *(*float64)(unsafe.Add(a, uint32(b)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(bV))+4)))
	if f&64 == v {
		i = v
		goto E
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	bb = 100
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bb)
	i = K
E:
	if f&1 != 0 {
		goto F
	}
	j = i
G:
	if f&2 != 0 {
		goto H
	}
	k = j
I:
	if f&4 != 0 {
		goto J
	}
	l = k
K:
	if f&8 != 0 {
		goto L
	}
	n = l
M:
	if f&16 != 0 {
		goto N
	}
	o = n
O:
	if f&128 != 0 {
		goto P
	}
	w = o
Q:
	if f&32 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	bi = 121
	*(*uint8)(unsafe.Add(a, uint32(d+w)+4)) = uint8(bi)
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	goto s
D:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(S+H))))
	if bj != 0 {
		ac = S
		goto u
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	x = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	U = Fn10049(m, bk, 195)
	a = m.M
	e = T + U
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	bW = *(*float64)(unsafe.Add(a, uint32(b+16)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(bW))+4)))
	if g&64 == x {
		p = x
		goto S
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	bl = 100
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bl)
	p = V
S:
	if g&1 != 0 {
		goto T
	}
	q = p
U:
	if g&2 != 0 {
		goto V
	}
	r = q
W:
	if g&4 != 0 {
		goto X
	}
	s = r
Y:
	if g&8 != 0 {
		goto Z
	}
	t = s
aa:
	if g&16 != 0 {
		goto ab
	}
	u = t
ac:
	if g&128 != 0 {
		goto ad
	}
	y = u
ae:
	if g&32 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	bs = 121
	*(*uint8)(unsafe.Add(a, uint32(e+y)+4)) = uint8(bs)
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(U)
	goto s
F:
	L = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	bc = 103
	*(*uint8)(unsafe.Add(a, uint32(d+i)+4)) = uint8(bc)
	j = L
	goto G
H:
	N = j + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	bd = 105
	*(*uint8)(unsafe.Add(a, uint32(d+j)+4)) = uint8(bd)
	k = N
	goto I
J:
	O = k + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	be = 109
	*(*uint8)(unsafe.Add(a, uint32(d+k)+4)) = uint8(be)
	l = O
	goto K
L:
	P = l + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	bf = 115
	*(*uint8)(unsafe.Add(a, uint32(d+l)+4)) = uint8(bf)
	n = P
	goto M
N:
	Q = n + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	bg = 117
	*(*uint8)(unsafe.Add(a, uint32(d+n)+4)) = uint8(bg)
	o = Q
	goto O
P:
	R = o + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	bh = 118
	*(*uint8)(unsafe.Add(a, uint32(d+o)+4)) = uint8(bh)
	w = R
	goto Q
T:
	W = p + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	bm = 103
	*(*uint8)(unsafe.Add(a, uint32(e+p)+4)) = uint8(bm)
	q = W
	goto U
V:
	X = q + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	bn = 105
	*(*uint8)(unsafe.Add(a, uint32(e+q)+4)) = uint8(bn)
	r = X
	goto W
X:
	Y = r + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	bo = 109
	*(*uint8)(unsafe.Add(a, uint32(e+r)+4)) = uint8(bo)
	s = Y
	goto Y
Z:
	Z = s + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	bp = 115
	*(*uint8)(unsafe.Add(a, uint32(e+s)+4)) = uint8(bp)
	t = Z
	goto aa
ab:
	aa = t + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	bq = 117
	*(*uint8)(unsafe.Add(a, uint32(e+t)+4)) = uint8(bq)
	u = aa
	goto ac
ad:
	ab = u + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	br = 118
	*(*uint8)(unsafe.Add(a, uint32(e+u)+4)) = uint8(br)
	y = ab
	goto ae
a:
	return
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = 100
	*(*uint8)(unsafe.Add(a, uint32(c+z)+4)) = uint8(bx)
	ae = -1
	if ae < z {
		goto ag
	}
	af = ae
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	goto c
v:
	if aM == 0 {
		goto c
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b6
	bw = Fn10003(m, b+368)
	a = m.M
	if bw == 0 {
		goto c
	}
	goto k
ag:
	af = z
	goto ah
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = 103
	*(*uint8)(unsafe.Add(a, uint32(c+A)+4)) = uint8(bA)
	ag = -1
	if ag < A {
		goto ai
	}
	ah = ag
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	goto d
w:
	if aP == 0 {
		goto d
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ca
	bz = Fn10003(m, b+320)
	a = m.M
	if bz == 0 {
		goto d
	}
	goto l
ai:
	ah = A
	goto aj
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = 105
	*(*uint8)(unsafe.Add(a, uint32(c+B)+4)) = uint8(bD)
	ai = -1
	if ai < B {
		goto ak
	}
	aj = ai
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	goto e
x:
	if aS == 0 {
		goto e
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	bC = Fn10003(m, b+272)
	a = m.M
	if bC == 0 {
		goto e
	}
	goto m
ak:
	aj = B
	goto al
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = 109
	*(*uint8)(unsafe.Add(a, uint32(c+C)+4)) = uint8(bG)
	ak = -1
	if ak < C {
		goto am
	}
	al = ak
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	goto f
y:
	if aV == 0 {
		goto f
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	bF = Fn10003(m, b+224)
	a = m.M
	if bF == 0 {
		goto f
	}
	goto n
am:
	al = C
	goto an
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = 115
	*(*uint8)(unsafe.Add(a, uint32(c+D)+4)) = uint8(bJ)
	am = -1
	if am < D {
		goto ao
	}
	an = am
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	goto g
z:
	if aY == 0 {
		goto g
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	bI = Fn10003(m, b+176)
	a = m.M
	if bI == 0 {
		goto g
	}
	goto o
ao:
	an = D
	goto ap
p:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = 117
	*(*uint8)(unsafe.Add(a, uint32(c+E)+4)) = uint8(bM)
	ao = -1
	if ao < E {
		goto aq
	}
	ap = ao
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
	goto h
A:
	if a1 == 0 {
		goto h
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	bL = Fn10003(m, b+128)
	a = m.M
	if bL == 0 {
		goto h
	}
	goto p
aq:
	ap = E
	goto ar
q:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = 118
	*(*uint8)(unsafe.Add(a, uint32(c+F)+4)) = uint8(bP)
	aq = -1
	if aq < F {
		goto as
	}
	ar = aq
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	goto i
B:
	if a4 == 0 {
		goto i
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	bO = Fn10003(m, b+80)
	a = m.M
	if bO == 0 {
		goto i
	}
	goto q
as:
	ar = F
	goto at
r:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = 121
	*(*uint8)(unsafe.Add(a, uint32(c+G)+4)) = uint8(bS)
	as = -1
	if as < G {
		goto au
	}
	at = as
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
	goto j
C:
	if a7 == 0 {
		goto j
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	bR = Fn10003(m, b+32)
	a = m.M
	if bR == 0 {
		goto j
	}
	goto r
au:
	at = G
	goto av
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aH, b, aI, e, aJ, k, c, aK, x, y, X, Y, Z, s, I, aa int32
	var ab, J, t, aL, ac, aM, aN, aO, ad, ae, af, ag, o, aP, z, A int32
	var ah, ai, aj, u, K, ak, al, L, N, am, an, O, B, v, ao, ap int32
	var f, P, aQ, aR, aS, aT, aq, aU, ar, aV, C, D, Q, as, at, au int32
	var av, R, aW, aX, aY, S, aZ, a0, a1, a2 int32
	var aw, a3, E, ax, a4, a5, a6, T, ay, a7, a8, a9, U, l, az, ba int64
	var bb, bc, aA, bd, be, bf, bg, i, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, p, F, bq, aB, br, bs, q, V, aC, aD, d, n, G, r, g float64
	var aE, W, H, h, bt, j, aF, aG, w float64
	aH = m.G0
	b = aH - 304
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI != 0 {
		goto A
	}
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l3))) = aw
A:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(a3)
	if uint32(e+-92) <= 4294967283 {
		goto B
	}
	aJ = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = k + base.I32_trunc_sat_f64_u(bp)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(k+(aK-x)+-4)))
	if y < aJ {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < X {
		t = X
		goto j
	}
	if 83 <= uint32(e) {
		goto C
	}
	s = 1
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < I {
		goto D
	}
	if y < x {
		goto i
	}
	p = base.F64_floor(base.F64_div(base.F64_convert_i32_s(y-x), base.F64_convert_i32_u(s)))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto o
	}
	J = base.I32_trunc_sat_f64_s(p)
E:
	if -1 < J {
		t = J
		goto j
	}
i:
	Fn10017(m, 42, 52488)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 52456)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = float64(-1)
	if t == 0 {
		w = F
		goto d
	}
	bq = *(*float64)(unsafe.Add(a, uint32(l4)))
	aL = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bq))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aL)
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	ac = t + -1
	aB = base.F64_convert_i32_u(ac)
	aM = Fn10148(m, b+192, b+176)
	a = m.M
	if aM != 1 {
		d = aB
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN != 1 {
		goto F
	}
	br = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = br
G:
	V = float64(0)
	if base.F64_gt(q, V)|base.F64_lt(q, V) != 1 {
		d = V
		goto e
	}
	if base.F64_ne(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto H
	}
	d = q
e:
	n = base.F64_add(d, base.F64_convert_i32_u(t))
	if base.F64_lt(n, float64(0)) != 0 {
		w = F
		goto d
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto I
	}
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto p
	}
	o = base.I32_trunc_sat_f64_s(n)
f:
	G = float64(0)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(k+(aP-z)+-4)))
	if A < 0 {
		g = G
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ah {
		N = ah
		goto q
	}
	if 83 <= uint32(e) {
		goto J
	}
	u = 1
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < K {
		goto K
	}
	if A < z {
		g = G
		goto g
	}
	r = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(u)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto r
	}
	L = base.I32_trunc_sat_f64_s(r)
L:
	if L < 0 {
		g = G
		goto g
	}
	N = L
q:
	g = base.F64_convert_i32_u(N)
g:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto s
	}
	O = base.I32_trunc_sat_f64_s(g)
M:
	if o < O {
		goto N
	}
	B = O + -1
O:
	if B < 0 {
		w = F
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = e & 255
	ao = 67
	ap = base.I32_wrap_i64(T)
	f = B
	P = B << 3
P:
	if 80 < v {
		goto Q
	}
	if v == ao {
		goto t
	}
	if v == 72 {
		goto R
	}
S:
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(f)
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	Fn9290(m, b+288, b+80, b+64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
m:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+296))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+288))
	j = bt
	i = bg
c:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	if i == 1 {
		aF = j
		goto u
	}
	S = base.I32_wrap_i64(i)
	if S&-129 != 67 {
		goto T
	}
	if ap&-129 == ao {
		goto U
	}
T:
	if S != ap {
		goto a
	}
	if S != 4 {
		aG = j
		goto v
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	aZ = Fn10146(m, b+48, b+32)
	a = m.M
	if aZ != 0 {
		goto a
	}
n:
	w = base.F64_convert_i32_u(f)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 304
	return
C:
	if !(85 <= uint32(e)) {
		s = 2
		goto k
	}
	if !(87 <= uint32(e)) {
		s = 4
		goto k
	}
	if e == 90 {
		goto V
	}
	Y = 8
W:
	if e == 89 {
		goto X
	}
	Z = Y
Y:
	s = Z
	goto k
V:
	Y = 4
	goto W
X:
	Z = 2
	goto Y
D:
	if y < I*s+x {
		goto i
	}
	t = I
	goto j
o:
	if base.F64_lt(p, float64(0)) != 0 {
		goto Z
	}
	aa = 2147483647
aa:
	if base.F64_ne(p, p) != 0 {
		goto ab
	}
	ab = aa
ac:
	J = ab
	goto E
Z:
	aa = -2147483648
	goto aa
ab:
	ab = 0
	goto ac
F:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	Fn9062(m, b+288, b+160)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		bs = *(*float64)(unsafe.Add(a, uint32(b)+288))
		q = bs
		goto G
	}
b:
	return
H:
	aC = float64(0)
	aD = base.F64_trunc(q)
	if base.F64_eq(aD, aC) != 0 {
		d = aC
		goto e
	}
	d = aD
	goto e
I:
	if base.F64_lt(d, aB) == 0 {
		o = ac
		goto f
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto w
	}
	o = base.I32_trunc_sat_f64_s(d)
	goto f
p:
	if base.F64_lt(n, float64(0)) != 0 {
		goto ad
	}
	ad = 2147483647
ae:
	if base.F64_ne(n, n) != 0 {
		goto af
	}
	ae = ad
ag:
	o = ae
	goto f
ad:
	ad = -2147483648
	goto ae
af:
	ae = 0
	goto ag
w:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ah
	}
	af = 2147483647
ai:
	if base.F64_ne(d, d) != 0 {
		goto aj
	}
	ag = af
ak:
	o = ag
	goto f
ah:
	af = -2147483648
	goto ai
aj:
	ag = 0
	goto ak
J:
	if !(85 <= uint32(e)) {
		u = 2
		goto l
	}
	if !(87 <= uint32(e)) {
		u = 4
		goto l
	}
	if e == 90 {
		goto al
	}
	ai = 8
am:
	if e == 89 {
		goto an
	}
	aj = ai
ao:
	u = aj
	goto l
al:
	ai = 4
	goto am
an:
	aj = 2
	goto ao
r:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ap
	}
	ak = 2147483647
aq:
	if base.F64_ne(r, r) != 0 {
		goto ar
	}
	al = ak
as:
	L = al
	goto L
K:
	if K*u+z <= A {
		N = K
		goto q
	}
	g = G
	goto g
ap:
	ak = -2147483648
	goto aq
ar:
	al = 0
	goto as
s:
	if base.F64_lt(g, float64(0)) != 0 {
		goto at
	}
	am = 2147483647
au:
	if base.F64_ne(g, g) != 0 {
		goto av
	}
	an = am
aw:
	O = an
	goto M
at:
	am = -2147483648
	goto au
av:
	an = 0
	goto aw
N:
	B = o
	goto O
ax:
	w = F
	goto d
a:
	if 0 < f {
		f = f + -1
		P = P + -8
		goto P
	}
	goto ax
U:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	a0 = Fn10130(m, b+16, b)
	a = m.M
	if a0 == 0 {
		goto a
	}
	goto n
v:
	if base.I32_trunc_sat_f64_u(aG) == base.I32_trunc_sat_f64_u(aE) {
		goto n
	}
	goto a
u:
	if T != 1 {
		goto a
	}
	if base.F64_ne(aF, aE) != 0 {
		goto a
	}
	goto n
ay:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != -1 {
		R = ar
		goto x
	}
	H = float64(0)
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k+(aV-C)+-4)))
	if D < 0 {
		h = H
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < Q {
		goto az
	}
	if D < C {
		h = H
		goto h
	}
	as = D - C
	if 0 <= as {
		at = as
		goto y
	}
	h = H
h:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto z
	}
	R = base.I32_trunc_sat_f64_s(h)
x:
	if uint32(R) <= uint32(f) {
		goto aA
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k+(f+aW)+4))))
	aF = base.F64_convert_i32_u(aX)
	goto u
R:
	if f == 2147483647 {
		goto aB
	}
	W = float64(0)
	U = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aR) <= uint32(f) {
		j = W
		i = U
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aS) <= uint32(f) {
		j = W
		i = U
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(k+(P+aT))))
	if l == 0 {
		j = W
		i = U
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto aC
	}
	j = base.F64_reinterpret_i64(l)
	i = 1
	goto c
t:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	Fn9060(m, b+288, b+144, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto m
Q:
	if v == 81 {
		goto ay
	}
	if base.B2i32(v == 195) == 0 {
		goto S
	}
	goto t
aB:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(f)
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	Fn9290(m, b+288, b+112, b+96)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto m
aC:
	if l&4398046511104 != 0 {
		aq = b + 288
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	i = int64(uint64(l)>>43) & 255
	goto c
y:
	h = base.F64_convert_i32_u(at)
	goto h
az:
	if D < Q+C {
		h = H
		goto h
	}
	at = Q
	goto y
z:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aD
	}
	au = 2147483647
aE:
	if base.F64_ne(h, h) != 0 {
		goto aF
	}
	av = au
aG:
	R = av
	goto x
aD:
	au = -2147483648
	goto aE
aF:
	av = 0
	goto aG
aA:
	if base.B2i32(T&4294967295 == 0) == 0 {
		goto a
	}
	aG = float64(0)
	goto v
}
func Fn9059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bx, b, c, d, i, W, by, bz, bA, bB, as, at, au, bC, av, B int32
	var bD, C, D, aw, p, ax, ay, q, az, X, bE, aA, Y, r, aB, aC int32
	var aD, bF, j, Z, bG, bH, bI, bJ, aE, aF, aG, bK, aH, E, bL, F int32
	var G, aI, s, aJ, aK, t, aL, aa, bM, aM, ab, u, aN, aO, aP, bN int32
	var H, bO, bP, bQ, I, aQ, bR, bS, bT, aR, bU, aS, J, bV, K, L int32
	var aT, v, aU, aV, w, aW, ac, bW, aX, ad, x, aY, aZ, ae, bX, a0 int32
	var a1, bY, N, bZ, b0, b1, O, a2, b2, b3, b4, a3, b5, a4, P, b6 int32
	var Q, R, a5, y, a6, a7, z, a8, af, b7, a9, ag, A, ba, bb, ah int32
	var b8, bc, bd, b9, ca, cb int32
	var ai, aj, cc, S, cd, k, be, ak, al, ce, T, cf, l, bf, am, cg float64
	var ch, e, ci, U, bg, an, bh, ao, cj, ck, f, cl, V, bi, ap, bj float64
	var aq, g, bk, bl, cm, cn, co, cp, bm, bn, cq, cr, cs, n, ar, h int64
	var bo, bp, ct, cu, cv, cw, bq, br, cx, cy, cz, o, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, bs, bt, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, bu, bv, cW, cX, cY, cZ, bw int64
	bx = m.G0
	b = bx - 480
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	ai = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ai
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(i)
	if 80 < i {
		goto F
	}
	if i == 67 {
		goto v
	}
	if i != 72 {
		goto w
	}
	aj = float64(0)
	aq = 0
	W = c + base.I32_trunc_sat_f64_u(ai)
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(by) < 2 {
		k = aj
		n = aq
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(bz) < 2 {
		k = aj
		n = aq
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+bA)+8))
	if g == 0 {
		k = aj
		n = aq
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto G
	}
	k = base.F64_reinterpret_i64(g)
	n = 1
b:
	if base.I32_wrap_i64(n) != 0 {
		goto f
	}
	be = k
H:
	if base.I32_trunc_sat_f64_u(be) != 0 {
		goto f
	}
	ak = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ak
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(j)
	if 80 < j {
		goto I
	}
	if j == 67 {
		goto x
	}
	if j != 72 {
		goto y
	}
	al = float64(0)
	ar = 0
	Z = c + base.I32_trunc_sat_f64_u(ak)
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(bG) < 3 {
		l = al
		o = ar
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(bH) < 3 {
		l = al
		o = ar
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+bI)+16))
	if h == 0 {
		l = al
		o = ar
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto J
	}
	l = base.F64_reinterpret_i64(h)
	o = 1
c:
	if base.I32_wrap_i64(o) != 0 {
		goto g
	}
	bf = l
K:
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		goto g
	}
	am = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = am
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(H)
	if H == 72 {
		goto L
	}
	if H == 81 {
		goto M
	}
	if H != 0 {
		goto N
	}
	Fn10017(m, 42, 66120)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 54704)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+448))
	k = cd
	n = cs
	goto b
w:
	bm = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	cq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	Fn9290(m, b+448, b+288, b+272)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto h
O:
	at = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ai))))
	if at != -1 {
		aD = at
		goto P
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cp
	au = b + 336
	bC = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(au)))
	B = av + base.I32_trunc_sat_f64_u(cc)
	bD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(av+(bD-C)+-4)))
	if bC <= D {
		goto Q
	}
	r = -1
i:
	aB = 0
	if aB < r {
		goto R
	}
	aC = aB
S:
	aD = aC
P:
	if uint32(aD) <= 1 {
		be = float64(0)
		goto H
	}
	goto f
G:
	if g&4398046511104 == 0 {
		goto T
	}
	as = b + 448
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	goto h
v:
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	Fn9060(m, b+448, b+320, b+304)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto h
F:
	if i == 81 {
		goto O
	}
	if i != 195 {
		goto w
	}
	goto v
a:
	return
T:
	k = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	n = int64(uint64(g)>>43) & 255
	goto b
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if -1 < aw {
		Y = aw
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if 83 <= p {
		goto U
	}
	q = 1
k:
	az = -1
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if az < X {
		goto V
	}
	if D < C {
		Y = az
		goto j
	}
	S = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(q)))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto z
	}
	r = base.I32_trunc_sat_f64_s(S)
	goto i
j:
	r = Y
	goto i
U:
	if !(85 <= uint32(p)) {
		q = 2
		goto k
	}
	if !(87 <= uint32(p)) {
		q = 4
		goto k
	}
	if p == 90 {
		goto W
	}
	ax = 8
X:
	if p == 89 {
		goto Y
	}
	ay = ax
Z:
	q = ay
	goto k
W:
	ax = 4
	goto X
Y:
	ay = 2
	goto Z
V:
	if D < X*q+C {
		goto aa
	}
	aA = X
ab:
	Y = aA
	goto j
z:
	bE = Fn10005(m, S)
	a = m.M
	r = bE
	goto i
aa:
	aA = -1
	goto ab
R:
	aC = r
	goto S
g:
	Fn10017(m, 42, 54752)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+448))
	l = cf
	o = cz
	goto c
y:
	bq = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	cx = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	Fn9290(m, b+448, b+208, b+192)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto l
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ak))))
	if aF != -1 {
		aP = aF
		goto ad
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cw
	aG = b + 256
	bK = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = *(*float64)(unsafe.Add(a, uint32(aG)))
	E = aH + base.I32_trunc_sat_f64_u(ce)
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	G = *(*int32)(unsafe.Add(a, uint32(aH+(bL-F)+-4)))
	if bK <= G {
		goto ae
	}
	u = -1
m:
	aN = 0
	if aN < u {
		goto af
	}
	aO = aN
ag:
	aP = aO
ad:
	if uint32(aP) <= 2 {
		bf = float64(0)
		goto K
	}
	goto g
J:
	if h&4398046511104 == 0 {
		goto ah
	}
	aE = b + 448
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	goto l
x:
	bo = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	ct = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	Fn9060(m, b+448, b+240, b+224)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto l
I:
	if j == 81 {
		goto ac
	}
	if j != 195 {
		goto y
	}
	goto x
ah:
	l = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	o = int64(uint64(h)>>43) & 255
	goto c
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if -1 < aI {
		ab = aI
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if 83 <= s {
		goto ai
	}
	t = 1
o:
	aL = -1
	aa = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aL < aa {
		goto aj
	}
	if G < F {
		ab = aL
		goto n
	}
	T = base.F64_floor(base.F64_div(base.F64_convert_i32_s(G-F), base.F64_convert_i32_u(t)))
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto A
	}
	u = base.I32_trunc_sat_f64_s(T)
	goto m
n:
	u = ab
	goto m
ai:
	if !(85 <= uint32(s)) {
		t = 2
		goto o
	}
	if !(87 <= uint32(s)) {
		t = 4
		goto o
	}
	if s == 90 {
		goto ak
	}
	aJ = 8
al:
	if s == 89 {
		goto am
	}
	aK = aJ
an:
	t = aK
	goto o
ak:
	aJ = 4
	goto al
am:
	aK = 2
	goto an
aj:
	if G < aa*t+F {
		goto ao
	}
	aM = aa
ap:
	ab = aM
	goto n
A:
	bM = Fn10005(m, T)
	a = m.M
	u = bM
	goto m
ao:
	aM = -1
	goto ap
af:
	aO = u
	goto ag
d:
	ao = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ao
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(N)
	if N == 72 {
		goto aq
	}
	if N == 81 {
		goto ar
	}
	if N != 0 {
		goto as
	}
	Fn10017(m, 42, 66120)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	bt = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	Fn9292(m, b+448, b+128, b+112, b+96)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto d
M:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC != 1 {
		goto at
	}
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = cg
au:
	I = c + base.I32_trunc_sat_f64_u(am)
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aQ != -1 {
		ae = aQ
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bR-bS+c)))
	if bT&2147483647 == 2147483646 {
		ae = 0
		goto B
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	aR = b + 160
	bU = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, uint32(aR)))
	J = aS + base.I32_trunc_sat_f64_u(ci)
	bV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = *(*int32)(unsafe.Add(a, uint32(aS+(bV-K)+-4)))
	if bU <= L {
		goto av
	}
	x = -1
p:
	aY = 0
	if aY < x {
		goto aw
	}
	aZ = aY
ax:
	ae = aZ
B:
	if uint32(ae) < 2 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
az:
	*(*uint8)(unsafe.Add(a, uint32(c+bX+5))) = uint8(a1)
	goto d
L:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cB
	Fn10112(m, base.I32_trunc_sat_f64_u(am), 1, b+144)
	a = m.M
	goto d
at:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP != 1 {
		goto aA
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cE
aB:
	ch = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = ch
	goto au
aA:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	Fn9062(m, b+448, b+176)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto aB
av:
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < aT {
		ad = aT
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if 83 <= v {
		goto aC
	}
	w = 1
r:
	aW = -1
	ac = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aW < ac {
		goto aD
	}
	if L < K {
		ad = aW
		goto q
	}
	U = base.F64_floor(base.F64_div(base.F64_convert_i32_s(L-K), base.F64_convert_i32_u(w)))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto C
	}
	x = base.I32_trunc_sat_f64_s(U)
	goto p
q:
	x = ad
	goto p
aC:
	if !(85 <= uint32(v)) {
		w = 2
		goto r
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto r
	}
	if v == 90 {
		goto aE
	}
	aU = 8
aF:
	if v == 89 {
		goto aG
	}
	aV = aU
aH:
	w = aV
	goto r
aE:
	aU = 4
	goto aF
aG:
	aV = 2
	goto aH
aD:
	if L < ac*w+K {
		goto aI
	}
	aX = ac
aJ:
	ad = aX
	goto q
C:
	bW = Fn10005(m, U)
	a = m.M
	x = bW
	goto p
aI:
	aX = -1
	goto aJ
aw:
	aZ = x
	goto ax
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		a0 = 0
		goto aK
	}
	bg = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bg)), e)
	if base.F64_lt(an, float64(0)) != 0 {
		goto aL
	}
	bh = an
aM:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
aK:
	a1 = a0
	goto az
aL:
	bh = base.F64_add(an, bg)
	goto aM
e:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	m.G0 = b + 480
	return
as:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	bv = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	cW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	Fn9292(m, b+448, b+32, b+16, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto e
ar:
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cP != 1 {
		goto aN
	}
	cj = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = cj
aO:
	O = c + base.I32_trunc_sat_f64_u(ao)
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 != -1 {
		ah = a2
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b2-b3+c)))
	if b4&2147483647 == 2147483646 {
		ah = 0
		goto D
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cV
	a3 = b + 64
	b5 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	cl = *(*float64)(unsafe.Add(a, uint32(a3)))
	P = a4 + base.I32_trunc_sat_f64_u(cl)
	b6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = *(*int32)(unsafe.Add(a, uint32(a4+(b6-Q)+-4)))
	if b5 <= R {
		goto aP
	}
	A = -1
s:
	ba = 0
	if ba < A {
		goto aQ
	}
	bb = ba
aR:
	ah = bb
D:
	if uint32(ah) < 3 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aT:
	*(*uint8)(unsafe.Add(a, uint32(c+b8+6))) = uint8(bd)
	goto e
aq:
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cO
	Fn10112(m, base.I32_trunc_sat_f64_u(ao), 2, b+48)
	a = m.M
	goto e
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 != 1 {
		goto aU
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cR
aV:
	ck = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = ck
	goto aO
aU:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	Fn9062(m, b+448, b+80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto aV
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if -1 < a5 {
		ag = a5
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 83 <= y {
		goto aW
	}
	z = 1
u:
	a8 = -1
	af = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if a8 < af {
		goto aX
	}
	if R < Q {
		ag = a8
		goto t
	}
	V = base.F64_floor(base.F64_div(base.F64_convert_i32_s(R-Q), base.F64_convert_i32_u(z)))
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto E
	}
	A = base.I32_trunc_sat_f64_s(V)
	goto s
t:
	A = ag
	goto s
aW:
	if !(85 <= uint32(y)) {
		z = 2
		goto u
	}
	if !(87 <= uint32(y)) {
		z = 4
		goto u
	}
	if y == 90 {
		goto aY
	}
	a6 = 8
aZ:
	if y == 89 {
		goto a0
	}
	a7 = a6
a1:
	z = a7
	goto u
aY:
	a6 = 4
	goto aZ
a0:
	a7 = 2
	goto a1
aX:
	if R < af*z+Q {
		goto a2
	}
	a9 = af
a3:
	ag = a9
	goto t
E:
	b7 = Fn10005(m, V)
	a = m.M
	A = b7
	goto s
a2:
	a9 = -1
	goto a3
aQ:
	bb = A
	goto aR
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		bc = 0
		goto a4
	}
	bi = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bi)), f)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto a5
	}
	bj = ap
a6:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bj))
a4:
	bd = bc
	goto aT
a5:
	bj = base.F64_add(ap, bi)
	goto a6
}
func Fn9145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, ai, a5, a6, a7, aj, a8, a9, ak, al, am, ba, bb, bc, bd, j int64
	var be, bf, bg, bh, bi, an, B, ao, r, bj, bk, bl, bm, bn, bo, ap int64
	var aq, bp, bq, br, bs, bt, bu, bv, bw, ar, as, at, au, bx, by int64
	var bz, b, bA, av, aw, C, ax, D, ay, k, t, E, F, G, az, aA int32
	var bB, bC, H, u, bD, bE, bF, bG, bH, aB, aC, I, aD, J, aE, l int32
	var v, K, L, N, aF, aG, bI, bJ, O, bK, bL, aH, aI, aJ, P, aK int32
	var Q, aL, n, w, R, S, T, aM, aN, bM, bN, U, aO, aP, bO, aQ int32
	var aR, aS, V, aT, W, aU, o, x, X, Y, Z, aV, aW, bP, bQ, aa int32
	var aX, aY, ab, aZ, ac, a0, p, y, ad, ae, af, a1, a2, bR, bS, ag int32
	var s, z, bT, c, a3, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5 int32
	var d, b6, e, A, f, ah, q, a4, g, h, b7, b8 float64
	i = 0
	bz = m.G0
	b = bz - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bA == 72 {
		goto w
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto x
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto e
	}
	C = base.I32_trunc_sat_f64_s(d)
y:
	if 65536 < C {
		goto z
	}
	ax = C
A:
	D = Fn10106(m, 0, ax)
	a = m.M
	if base.F64_gt(d, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto f
	}
	k = base.I32_trunc_sat_f64_u(d)
B:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	E = t + D
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(F) <= uint32(k) {
		H = t
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(G) <= uint32(k) {
		H = t
		goto g
	}
	if uint32(F) < uint32(G) {
		goto C
	}
	az = G
D:
	aA = (az - k) << 3
	if aA == 0 {
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	base.MemoryFill(m, t+bB+k<<3, int32(0), aA)
E:
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	H = bC
g:
	*(*int32)(unsafe.Add(a, uint32(H+D))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(D)
b:
	m.G0 = b + 432
	return
F:
	Fn10017(m, 42, 6056)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 45, 6008)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 45, 6008)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 45, 6008)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 45, 6008)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 45, 6008)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(b6))+12))
	if bD != 0 {
		goto K
	}
	Fn9435(m, b+384, 72)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn9364(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(bF)
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ai
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	bH = Fn10151(m, b+240, b+224)
	a = m.M
	switch bH {
	case 0, 2:
		goto L
	default:
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto J
	}
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto h
	}
	I = base.I32_trunc_sat_f64_s(e)
M:
	if 65536 < I {
		goto N
	}
	aD = I
O:
	J = Fn10106(m, 0, aD)
	a = m.M
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	l = base.I32_trunc_sat_f64_u(e)
P:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	K = v + J
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(L) <= uint32(l) {
		O = v
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(N) <= uint32(l) {
		O = v
		goto j
	}
	if uint32(L) < uint32(N) {
		goto Q
	}
	aF = N
R:
	aG = (aF - l) << 3
	if aG == 0 {
		goto S
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	base.MemoryFill(m, v+bI+l<<3, int32(0), aG)
S:
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	O = bJ
j:
	*(*int32)(unsafe.Add(a, uint32(O+J))) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	goto b
e:
	if base.F64_lt(d, float64(0)) != 0 {
		goto T
	}
	av = 2147483647
U:
	if base.F64_ne(d, d) != 0 {
		goto V
	}
	aw = av
W:
	C = aw
	goto y
T:
	av = -2147483648
	goto U
V:
	aw = 0
	goto W
z:
	ax = 4
	goto A
f:
	if base.F64_gt(d, float64(0)) != 0 {
		goto X
	}
	ay = 0
Y:
	k = ay
	goto B
X:
	ay = -1
	goto Y
C:
	az = F
	goto D
k:
	A = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aH = base.I32_trunc_sat_f64_u(A)
	j = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if j != 6 {
		goto l
	}
	if aH != 87744 {
		goto l
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto I
	}
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto m
	}
	P = base.I32_trunc_sat_f64_s(f)
Z:
	if 65536 < P {
		goto aa
	}
	aK = P
ab:
	Q = Fn10106(m, 0, aK)
	a = m.M
	if base.F64_gt(f, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto n
	}
	n = base.I32_trunc_sat_f64_u(f)
ac:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	R = w + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) <= uint32(n) {
		U = w
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(T) <= uint32(n) {
		U = w
		goto o
	}
	if uint32(S) < uint32(T) {
		goto ad
	}
	aM = T
ae:
	aN = (aM - n) << 3
	if aN == 0 {
		goto af
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	base.MemoryFill(m, w+bM+n<<3, int32(0), aN)
af:
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bN
o:
	*(*int32)(unsafe.Add(a, uint32(U+Q))) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Q)
	goto b
K:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	am = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	Fn9290(m, b+416, b+272, b+256)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		bc = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
		bd = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
		goto k
	}
a:
	return
L:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	ak = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn9290(m, b+400, b+208, b+192)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto k
h:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ag
	}
	aB = 2147483647
ah:
	if base.F64_ne(e, e) != 0 {
		goto ai
	}
	aC = aB
aj:
	I = aC
	goto M
ag:
	aB = -2147483648
	goto ah
ai:
	aC = 0
	goto aj
N:
	aD = 4
	goto O
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ak
	}
	aE = 0
al:
	l = aE
	goto P
ak:
	aE = -1
	goto al
Q:
	aF = L
	goto R
l:
	aO = base.I32_wrap_i64(j)
	if aO&-129 == 67 {
		q = A
		r = j
		goto c
	}
	if aO < 6 {
		q = A
		r = j
		goto c
	}
	aP = 0
	if base.B2i32(j != 7)|base.B2i32(aH != aP) == aP {
		q = A
		r = j
		goto c
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	Fn9290(m, b+368, b+176, b+160)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	an = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	ah = *(*float64)(unsafe.Add(a, uint32(b)+400))
	B = an & 4294967295
	if B != 7 {
		q = ah
		r = B
		goto c
	}
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		q = ah
		r = B
		goto c
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ao
	a4 = float64(0)
am:
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto H
	}
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto p
	}
	V = base.I32_trunc_sat_f64_s(g)
an:
	if 65536 < V {
		goto ao
	}
	aT = V
ap:
	W = Fn10106(m, 0, aT)
	a = m.M
	if base.F64_gt(g, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_u(g)
aq:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	X = x + W
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(Y) <= uint32(o) {
		aa = x
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(Z) <= uint32(o) {
		aa = x
		goto r
	}
	if uint32(Y) < uint32(Z) {
		goto ar
	}
	aV = Z
as:
	aW = (aV - o) << 3
	if aW == 0 {
		goto at
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	base.MemoryFill(m, x+bP+o<<3, int32(0), aW)
at:
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = bQ
r:
	*(*int32)(unsafe.Add(a, uint32(aa+W))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(W)
	goto b
m:
	if base.F64_lt(f, float64(0)) != 0 {
		goto au
	}
	aI = 2147483647
av:
	if base.F64_ne(f, f) != 0 {
		goto aw
	}
	aJ = aI
ax:
	P = aJ
	goto Z
au:
	aI = -2147483648
	goto av
aw:
	aJ = 0
	goto ax
aa:
	aK = 4
	goto ab
n:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ay
	}
	aL = 0
az:
	n = aL
	goto ac
ay:
	aL = -1
	goto az
ad:
	aM = S
	goto ae
d:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	s = b + 416
	z = b + 144
	bT = m.G0
	c = bT - 48
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if a3 == 6 {
		goto aA
	}
	if a3 != 33 {
		goto aB
	}
	bl = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm
	Fn8721(m, c+32, c+16)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bo
	Fn8779(m, s, c)
	a = m.M
s:
	m.G0 = c + 48
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(b8, float64(0)) != 0 {
		goto F
	}
	Fn9120(m, b+368, 4)
	a = m.M
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	bp = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	Fn9303(m, b+352, b+128, b+112, 132808088)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	Fn9306(m, b+416, b+96, b+80)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[63]))) = 2
	*(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[64]))) = 9007267974217728
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	Fn10109(m, 2097152, 0, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64]))) = 1
	ar = 4701758010974797824
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	bx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn9894(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
aC:
	if base.I32_trunc_sat_f64_u(q) != 87744 {
		goto d
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(2.147483647e+09)) != 0 {
		goto G
	}
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto t
	}
	ab = base.I32_trunc_sat_f64_s(h)
aD:
	if 65536 < ab {
		goto aE
	}
	aZ = ab
aF:
	ac = Fn10106(m, 0, aZ)
	a = m.M
	if base.F64_gt(h, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto u
	}
	p = base.I32_trunc_sat_f64_u(h)
aG:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = y + ac
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ae) <= uint32(p) {
		ag = y
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(af) <= uint32(p) {
		ag = y
		goto v
	}
	if uint32(ae) < uint32(af) {
		goto aH
	}
	a1 = af
aI:
	a2 = (a1 - p) << 3
	if a2 == 0 {
		goto aJ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryFill(m, y+bR+p<<3, int32(0), a2)
aJ:
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = bS
v:
	*(*int32)(unsafe.Add(a, uint32(ag+ac))) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ac)
	goto b
c:
	aQ = base.I32_wrap_i64(r)
	if aQ == 6 {
		goto aC
	}
	if aQ != 0 {
		goto d
	}
	a4 = q
	goto am
p:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aK
	}
	aR = 2147483647
aL:
	if base.F64_ne(g, g) != 0 {
		goto aM
	}
	aS = aR
aN:
	V = aS
	goto an
aK:
	aR = -2147483648
	goto aL
aM:
	aS = 0
	goto aN
ao:
	aT = 4
	goto ap
q:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aO
	}
	aU = 0
aP:
	o = aU
	goto aq
aO:
	aU = -1
	goto aP
ar:
	aV = Y
	goto as
t:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aQ
	}
	aX = 2147483647
aR:
	if base.F64_ne(h, h) != 0 {
		goto aS
	}
	aY = aX
aT:
	ab = aY
	goto aD
aQ:
	aX = -2147483648
	goto aR
aS:
	aY = 0
	goto aT
aE:
	aZ = 4
	goto aF
u:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aU
	}
	a0 = 0
aV:
	p = a0
	goto aG
aU:
	a0 = -1
	goto aV
aH:
	a1 = ae
	goto aI
aA:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*float64)(unsafe.Add(a, uint32(z)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+base.I32_trunc_sat_f64_u(b7))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(bW)>>4) & 1)
	goto s
aB:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto s
}
func Fn9775(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var x, a, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, g, O, P, Q, R, S, T, U, e, V, W, X, Y, Z, aa int32
	var ab, d int32
	var c, ac, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, i, j, aA, aB, aC, aD int64
	var aE, aF, k, aG, l, aH, aI, n, aJ, aK, o, aL, aM, p, aN, aO int64
	var h, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, q, r, ba, bb, bc, bd, s, t, be, bf int64
	var u, bg, v, w, bh, bi, bj, bk, bl float64
	_, _ = A, B
	x = m.G0
	a = x - 2912
	m.G0 = a
	if 33030144 <= uint32(a+864) {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(y-(a+864)) < 131073 {
		goto e
	}
	Fn8678(m, a+864)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	A = 8
	ac = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ac
	B = 0
	ad = *(*int64)(unsafe.Add(b, _consts[66]))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	ae = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ae
	af = *(*int64)(unsafe.Add(b, _consts[66]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	ag = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ah
	Fn9870(m, a+848, a+528, a+512, a+496)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = f
	ai = *(*int64)(unsafe.Add(b, _consts[67]))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ai
	aj = *(*int64)(unsafe.Add(b, _consts[68]))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aj
	Fn9881(m, a+816, a+480, a+464)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = al
	Fn10157(m, a+832, a+448, 1110280, 6346680)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = an
	F = Fn10129(m, a+432, 1191256, 2)
	b = m.M
	if F == 0 {
		goto h
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ap
	Fn10157(m, a+784, a+416, 1110280, 6346752)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ar
	Fn10157(m, a+752, a+400, 1110384, 6346824)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = at
	Fn10157(m, a+720, a+384, 1110304, 6346896)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = az
	Fn9694(m, a+800, a+368, a+352, a+336)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = i
	j = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	aA = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aB
	Fn9878(m, a+656, a+320, a+304)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aD
	L = Fn10129(m, a+288, 1191264, 4)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 195
	if L != 0 {
		goto i
	}
	u = float64(1.191256e+06)
j:
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = u
	d = a + 784
b:
	be = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bf
	m.G0 = a + 2912
	return
a:
	return
h:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aF
	Fn10157(m, a+624, a+272, 1110280, 6346968)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = k
	aG = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aG
	g = base.I32_wrap_i64(k)
	if g < 6 {
		goto c
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+832))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bg) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = l
	aH = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aI
	n = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	Fn9293(m, a+784, a+256, a+240)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = o
	aL = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aM
	p = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	Fn9233(m, a+768, a+224, a+208)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aO
	Fn10157(m, a+752, a+192, 1110304, 6347040)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = h
	aP = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aP
	if 1 < uint64(h+-1) {
		goto l
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+752))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto d
	}
f:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aT
	Fn9769(m, a+720, a+160)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if aU != 1 {
		goto g
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if aV != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = 1
	bh = *(*float64)(unsafe.Add(b, uint32(a)+768))
	bi = *(*float64)(unsafe.Add(b, uint32(a)+720))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_add(bh, bi)
m:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a3
	Fn9878(m, a+576, a+112, a+96)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = a + 704
	V = *(*int32)(unsafe.Add(b, uint32(a)+584))
	if V != 0 {
		d = e
		goto b
	}
	bj = *(*float64)(unsafe.Add(b, uint32(a)+576))
	if base.I32_trunc_sat_f64_u(bj) != 0 {
		d = e
		goto b
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a5
	a6 = *(*int64)(unsafe.Add(b, _consts[69]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a6
	a7 = *(*int64)(unsafe.Add(b, _consts[70]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a7
	Fn9878(m, a+560, a+80, a+64)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(a)+568))
	if X != 0 {
		d = e
		goto b
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+560))
	if base.I32_trunc_sat_f64_u(bk) != 0 {
		d = e
		goto b
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a9
	Fn10157(m, a+624, a+48, 1110280, 6347112)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = r
	ba = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = q
	Fn9878(m, a+544, a+32, a+16)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if aa != 0 {
		goto n
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+544))
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto o
	}
n:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a))) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bd
	Fn10157(m, a+624, a, 1110280, 6347184)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = s
	d = a + 784
	goto b
i:
	u = float64(1.191272e+06)
	goto j
c:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aK
	goto k
d:
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 0
	goto f
l:
	if h == 0 {
		goto d
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aR
	R = Fn10003(m, a+176)
	b = m.M
	if R != 0 {
		goto f
	}
	goto d
g:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aZ
	Fn9558(m, a+704, a+144, a+128)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
o:
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = 4697656489005809664
	d = a + 784
	goto b
}
