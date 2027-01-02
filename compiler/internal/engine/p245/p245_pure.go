package p245

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p244"
	"unsafe"
)

func Fn44(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, k, d, g, h, H, o, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, f, p, q, W, X, r, e, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as int32
	var c, s, at, au, av, t, u, aw, ax, ay, az, l, n, v, i, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, w, j, aW, aX, aY, x, aZ, a0, a1, a2, y int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, z, be, bf, bg, bh int64
	var bi, A, bj, bk, bl, bm, bn, B, bo, bp, bq, C int64
	var br, bs, bt, D float64
	E = m.G0
	b = E - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+816)) < 131073 {
		goto b
	}
	Fn8678(m, b+816)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	k = 2
	d = Fn10114(m, l1, k)
	a = m.M
	Fn9120(m, b+784, k)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*float64)(unsafe.Add(a, uint32(b)+784))
	h = g + base.I32_trunc_sat_f64_u(br)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(H)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	if o != 0 {
		goto c
	}
	I = Fn10115(m, 587160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(I)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	at = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	Fn9394(m, b+800, b+496, 2343840, b+480)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	ay = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	Fn9304(m, b+800, b+464, b+448, b+432)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if v == 0 {
		goto e
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	Fn9166(m, b+752, b+416, 587280, b+400, 4513560, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	Fn9166(m, b+736, b+384, 587256, b+368, 4513632, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	Fn9166(m, b+720, b+352, 587240, b+336, 4513704, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if Q == 0 {
		goto h
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	Fn9166(m, b+704, b+320, 587224, b+304, 4513776, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if S == 0 {
		goto i
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	Fn9166(m, b+688, b+288, 587208, b+272, 4513848, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if U == 0 {
		goto j
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn9166(m, b+528, b+256, 587184, b+240, 4513920, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	f = g + d
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(p)
	q = g + p
	w = int64(*(*uint8)(unsafe.Add(a, uint32(q)+928)))
	bs = *(*float64)(unsafe.Add(a, uint32(q)+920))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bs
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	Fn9881(m, b+768, b+224, b+208)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	Fn45(m, b+528, b+192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+528))
	x = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bt
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = Fn10113(m, e+5083, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z == r {
		goto l
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	Fn9166(m, b+800, b+176, 587280, b+160, 4515288, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn10113(m, e+5085, d)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ab)
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	Fn9166(m, b+528, b+144, 587256, b+128, 4515720, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	ad = Fn10113(m, e+5087, d)
	a = m.M
	ae = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	D = base.F64_convert_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = D
	Fn10056(m, d)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn9166(m, b+528, b+112, 587240, b+96, 4516152, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bd
	ag = Fn10113(m, e+5088, d)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ag)
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn9166(m, b+528, b+80, 587224, b+64, 4516584, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bi
	ai = Fn10113(m, e+5089, 0)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(ai)
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn9166(m, b+528, b+48, 587208, b+32, 4517448, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bn
	ak = Fn10113(m, e+5090, 0)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ak)
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9166(m, b+528, b+16, 587184, b, 4517952, 1)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(a, uint32(l0))) = C
		m.G0 = b + 2864
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto d
l:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, b, ak, al, am, c, e, f, y, g, an, h, r, ao, z, A int32
	var B, ap, aq, ar, as, C, i, at, j, s, au, D, E, F, av, aw int32
	var ax, G, k, ay, l, t, az, H, I, J, aA, aB, aC, aD, aE, aF int32
	var aG, n, aH, o, u, aI, K, L, N, aJ, aK, O, p, aL, q, v int32
	var aM, P, Q, R, aN, aO, aP, aQ int32
	var d, S, T, aR, aS, aT, aU, aV, aW, U, V, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, W, X, a7, a8, Y, Z, aa, ab, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, ac, ad, ae, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, af, ag, by, bz, bA, bB, bC int64
	var bD, w, x, ah, ai, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT float64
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	am = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, am, 2)
	a = m.M
	f = c + e
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bI
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bJ
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	y = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto k
	}
	g = y
l:
	if g == 0 {
		h = y
		goto m
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = an
m:
	if h == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(r)>>16) != h {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ao
	A = r & 65535
	B = A << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	bL = *(*float64)(unsafe.Add(a, uint32(z+B+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bL
n:
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	Fn9881(m, b+496, b+368, b+352)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ar == 0 {
		goto o
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	Fn9166(m, b+480, b+336, 111736, b+320, 3535080, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 7 {
		goto p
	}
	i = C
q:
	if i == 0 {
		j = C
		goto r
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = at
r:
	if j == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(s)>>16) != j {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + au
	E = s & 65535
	F = E << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	bN = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bN
s:
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	Fn10157(m, b+432, b+288, 111736, 3535224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	aa = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	Fn9876(m, b+432, b+272, b+256, b+240, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	G = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto t
	}
	k = G
u:
	if k == 0 {
		l = G
		goto v
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ay
v:
	if l == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[6])))
	if int32(uint32(t)>>16) != l {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + az
	I = t & 65535
	J = I << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	bP = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bP
w:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = Fn10113(m, aC+2301, e)
	a = m.M
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(aD)
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	bp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	Fn9870(m, b+448, b+192, b+176, b+160)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if aF == 0 {
		goto x
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	Fn9166(m, b+432, b+144, 127912, b+128, 3536016, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bu == 7 {
		goto y
	}
	n = 0
z:
	if n == 0 {
		o = aB
		goto A
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aH
A:
	if o == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[7])))
	if int32(uint32(u)>>16) != o {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	K = c + aI
	L = u & 65535
	N = L << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	bR = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bR
B:
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	Fn9881(m, b+432, b+96, b+80)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	O = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto C
	}
	p = O
D:
	if p == 0 {
		q = O
		goto E
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aL
E:
	if q == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[8])))
	if int32(uint32(v)>>16) != q {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	P = c + aM
	Q = v & 65535
	R = Q << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
	bT = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bT
h:
	w = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	ah = 4681606711616733184
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		m.G0 = b + 2592
		return
	}
a:
	return
k:
	g = base.I32_trunc_sat_f64_u(bK)
	goto l
c:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	Fn9162(m, b+432, b+384, 269720, 3535008)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto n
x:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = base.I32_trunc_sat_f64_u(bM)
	goto q
d:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	Fn9162(m, b+432, b+304, 270184, 3535152)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto s
t:
	k = base.I32_trunc_sat_f64_u(bO)
	goto u
e:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	Fn9162(m, b+432, b+208, 307448, 3535296)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto w
y:
	n = base.I32_trunc_sat_f64_u(bQ)
	goto z
f:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	Fn9162(m, b+432, b+112, 268064, 3536088)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto B
C:
	p = base.I32_trunc_sat_f64_u(bS)
	goto D
g:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	Fn9162(m, b+432, b+64, 245008, 3536160)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, b, ae, af, y, o, c, ag, z, ah, ai, e, aj, ak, al, am int32
	var an, ao, ap, aq int32
	var A, ar, as, at, au, p, av, aw, B, ax, ay, az, C, aA, j, D int64
	var E, aB, q, aC, k, F, G, H, aD, r, I, J, K, aE, s, L int64
	var N, O, aF, t, aG, aH, aI, aJ, aK, aL, aM, aN, aO, u, aP, l int64
	var P, Q, R, aQ, v, S, T, U, aR, w, V, W, X, Y, aS, x int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, Z, aa, n, ab, ac, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var f, be, bf, bg, bh, d, bi, g, bj, h, i, bk float64
	ad = m.G0
	b = ad - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ae-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = 4
	Fn9120(m, b+544, y)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = o + base.I32_trunc_sat_f64_u(be)
	bf = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bf
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	ag = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681781533965549568
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(p)
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(av)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bg
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aw)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if z != 0 {
		goto o
	}
	ah = Fn10115(m, 187496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ah)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	Fn9394(m, b+496, b+304, 2173920, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
p:
	e = o + l1
	bh = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bh
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	j = *(*int64)(unsafe.Add(a, uint32(b)+552))
	d = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn10157(m, b+560, b+272, 102520, 2800680)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	bi = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	Fn10157(m, b+496, b+256, 129200, 2800752)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	F = q + -1
	if 3 < uint64(F) {
		goto b
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	G = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(G) {
		goto r
	}
	H = G
s:
	r = H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	I = j + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto u
	}
	K = J
v:
	s = K
j:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674225488
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	L = p + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	N = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(N) {
		goto x
	}
	O = N
y:
	t = O
k:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	Fn9895(m, b+496, b+240, b+224, b+208, 5, b+424)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	bj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bj
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn10157(m, b+496, b+192, 124488, 2800824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	h = *(*float64)(unsafe.Add(a, uint32(b)+560))
	P = u + -1
	if 3 < uint64(P) {
		goto e
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	Q = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Q) {
		goto A
	}
	R = Q
B:
	v = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	S = j + -1
	if 3 < uint64(S) {
		goto f
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	T = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(T) {
		goto D
	}
	U = T
E:
	w = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674230200
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto g
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	X = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(X) {
		goto G
	}
	Y = X
H:
	x = Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	Fn9895(m, b+496, b+176, b+160, b+144, 5, b+352)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	bk = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bk
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	Fn10157(m, b+496, b+128, 128088, 2800896)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aa
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	ac = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	Fn9924(m, b+496, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto I
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2640
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto p
b:
	r = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	aD = Fn9997(m, g)
	a = m.M
	r = aD
	goto i
r:
	H = 9221120237041090560
	goto s
c:
	s = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aE = Fn9997(m, d)
	a = m.M
	s = aE
	goto j
u:
	K = 9221120237041090560
	goto v
d:
	t = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	aF = Fn9997(m, f)
	a = m.M
	t = aF
	goto k
x:
	O = 9221120237041090560
	goto y
e:
	v = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aQ = Fn9997(m, h)
	a = m.M
	v = aQ
	goto l
A:
	R = 9221120237041090560
	goto B
f:
	w = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aR = Fn9997(m, d)
	a = m.M
	w = aR
	goto m
D:
	U = 9221120237041090560
	goto E
g:
	x = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aS = Fn9997(m, i)
	a = m.M
	x = aS
	goto n
G:
	Y = 9221120237041090560
	goto H
I:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto J
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, f, e, d, W, q, X, Y, r, s, Z, aa, k int32
	var ab, t, ac, ad, u, v, w, ae, af, x, ag, ah, ai, y, z, aj int32
	var ak, al, am, an, g, h, A, ao, ap, aq, ar, as, at, au, av, aw int32
	var c, B, C, D, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var E, F, aJ, aK, l, aL, aM, aN, aO, aP, n, G, aQ, aR, aS, i int64
	var H, I, aT, aU, aV, J, o, aW, aX, aY, K, L, aZ, a0, a1, p int64
	var a2, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, N, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var O, P, bw, bx, by, bz, Q int64
	var bA, bB, bC, bD, bE, bF, bG, R, bH, bI, S, bJ float64
	T = m.G0
	b = T - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(U-(b+704)) < 131073 {
		goto d
	}
	Fn8678(m, b+704)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 4)
	a = m.M
	d = f + e
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bA
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	bB = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bB
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	q = f + W
	D = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[10]))))
	bC = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ax
	Fn10157(m, b+656, b+512, 127168, 5532648)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	Fn9876(m, b+576, b+496, b+480, b+464, b+448)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(r)
	s = f + r
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[12]))))
	bD = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	Fn10157(m, b+576, b+432, 444352, 5532720)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = F
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	Fn9878(m, b+624, b+416, b+400)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	aL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	k = base.I32_wrap_i64(aL)
	if uint32(k+-80) < 12 {
		i = l
		goto b
	}
	if k == 72 {
		i = 0
		goto b
	}
	if k == 195 {
		i = 0
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	Fn9115(m, b+640, b+384)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	Fn10116(m, b+368)
	a = m.M
	bE = *(*float64)(unsafe.Add(a, uint32(b)+640))
	t = base.I32_trunc_sat_f64_u(bE)
	n = *(*int64)(unsafe.Add(a, uint32(b)+648))
	G = n & 4294967295
	if G != 0 {
		goto h
	}
	if t == 0 {
		i = n
		goto b
	}
h:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	Fn9207(m, b+576, b+352)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+576))
	v = base.B2i32(G == 0) | base.B2i32(t != 0)
	J = n
	w = 1
	o = aS
	R = bF
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = R
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	Fn9207(m, b+576, b+272)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+576))
	x = v
	p = aY
	S = bH
l:
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = S
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	if (base.B2i32(J != 0)|x)&1 == 0 {
		goto n
	}
	Fn10117(m)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	Fn9116(m, b+576, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	Fn10157(m, b+688, b+240, 721928, 5532792)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	Fn10157(m, b+672, b+224, 747752, 5532864)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a8
	if j == 0 {
		goto e
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	y = base.I32_trunc_sat_f64_u(bJ)
	if j != 7 {
		goto o
	}
	if y == 0 {
		goto e
	}
o:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = Fn10113(m, z+6095, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aj)
	if base.I32_wrap_i64(j) != 72 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+y)+12))
	if ak == 0 {
		goto q
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	Fn10157(m, b+608, b+144, 111680, 5533368)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	Fn9870(m, b+576, b+128, b+112, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	Fn10157(m, b+576, b+32, 721928, 5533440)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	as = Fn10113(m, z+6096, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if at == 0 {
		goto r
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn9166(m, b+576, b+16, 721656, b, 5534160, 1)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
		m.G0 = b + 2752
		return
	}
a:
	return
b:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	Fn9878(m, b+576, b+336, b+320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+576))
	u = 0
	v = u
	J = i
	w = u
	o = aV
	R = bG
	goto i
k:
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Fn9878(m, b+576, b+304, b+288)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+576))
	x = 0
	p = a1
	S = bI
	goto l
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 97192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	Fn10157(m, b+592, b+208, 111680, 6296064)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	Fn9870(m, b+576, b+192, b+176, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
q:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	g = Fn10049(m, an, 72)
	a = m.M
	h = f + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	Fn10109(m, g, A, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(g)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	Fn9301(m, b+576, b+64, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, f, i, J, K, L, N, O, P, j, Q, R, S int32
	var g, T, U, k, d, V, W, l, X, Y, n, e, Z, aa, o, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var c, p, ao, ap, aq, ar, as, at, au, q, r, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, s, t, aE, aF, aG, aH, aI, aJ, aK, u, v, aL int64
	var w, aM, aN, aO, aP, aQ, x, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, y, z, a8, a9, A, B, C, D int64
	var E, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, F, br, bs, bt, bu, bv, bw, bx, h float64
	G = m.G0
	b = G - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = 0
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
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = f + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1120)))
	bm = *(*float64)(unsafe.Add(a, uint32(i)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	ao = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ao
	Fn10157(m, b+688, b+464, 487464, 5331336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	Fn10157(m, b+656, b+448, 183536, 5331408)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	Fn10157(m, b+640, b+432, 368, 5331480)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if q == 0 {
		goto j
	}
	if q != 7 {
		goto d
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(bn) != 0 {
		goto d
	}
j:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
k:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	O = Fn10129(m, b+400, 469880, 5)
	a = m.M
	if O != 0 {
		goto l
	}
	F = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = F
	g = Fn10106(m, 0, 2)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	Fn10157(m, b+512, b+320, 183536, 5331840)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	Fn10157(m, b+576, b+304, 128032, 5331912)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	k = 3
	Fn9120(m, b+560, k)
	a = m.M
	bs = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = f + base.I32_trunc_sat_f64_u(bs)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aL)
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(V)
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	if l != 0 {
		goto n
	}
	X = Fn10115(m, 699400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(X)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	Fn9394(m, b+512, b+288, 2460624, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
o:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn10112(m, g, 0, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+g))) = 1
	n = 3
	Fn9120(m, b+544, n)
	a = m.M
	bt = *(*float64)(unsafe.Add(a, uint32(b)+544))
	e = f + base.I32_trunc_sat_f64_u(bt)
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Z)
	aa = 18439
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694254531309993984
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(g)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if o != 0 {
		goto p
	}
	ab = Fn10115(m, 699440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ab)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	Fn9394(m, b+512, b+240, 2460696, b+224)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
q:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn9876(m, b+512, b+208, b+192, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn10157(m, b+720, b+144, 183536, 5331984)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	Fn10157(m, b+704, b+128, 368, 5332056)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	Fn10157(m, b+512, b+112, 3152, 5332128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	Fn10157(m, b+512, b+96, 183536, 5332200)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn10157(m, b+512, b+80, 368, 5332272)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn10157(m, b+512, b+64, 3152, 5332344)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bb != 1 {
		goto e
	}
	if E != 1 {
		goto e
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_lt(bu, bv) == 0 {
		goto f
	}
r:
	h = float64(-1)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2784
	return
a:
	return
d:
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	Fn10157(m, b+512, b+416, 139696, 5331552)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	bo = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bo
	goto k
l:
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	Fn10157(m, b+608, b+384, 183536, 5331624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	j = 368
	Fn10157(m, b+592, b+j, j, 5331696)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if s == 0 {
		goto s
	}
	if s != 7 {
		goto h
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bp) != 0 {
		goto h
	}
s:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = t
t:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	S = Fn10129(m, b+336, 469880, 5)
	a = m.M
	F = base.F64_convert_i32_s(S)
	goto m
h:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	Fn10157(m, b+512, b+352, 139696, 5331768)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	bq = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bq
	goto t
n:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto q
f:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bg != 1 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bh != 1 {
		goto i
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(bw, bx) == 0 {
		goto b
	}
u:
	h = float64(1)
	goto g
e:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	ak = Fn10149(m, b+48, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto r
	}
	goto f
b:
	h = float64(0)
	goto g
i:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	am = Fn10149(m, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 1 {
		goto u
	}
	goto b
	goto b
}
func Fn3216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, ag, ah, A, c, h, ai, i, n, aj, B, C, D, ak, al int32
	var o, am, an, ao, ap, p, E, q, r, F, G, aq, j, s, ar, H int32
	var I, J, as, K, f, at, au, av, L, aw, ax, ay, az, aA, N, k int32
	var aB, l, t, aC, O, P, Q, aD, u, R, aE, aF, aG, aH int32
	var d, aI, aJ, aK, aL, v, aM, aN, aO, S, aP, aQ, aR, T, U, V int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, W, X, g, a4 int64
	var w, Y, a5, a6, x, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, Z int64
	var aa, bx, by, bz, bA, ab int64
	var bB, bC, bD, bE, bF, bG, ac, y, bH, bI, e, bJ, bK, ad, bL, z float64
	var ae, bM, bN float64
	af = m.G0
	b = af - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ag-(b+464)) < 131073 {
		goto d
	}
	Fn8678(m, b+464)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	d = 0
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
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI == 7 {
		goto n
	}
	h = A
o:
	if h == 0 {
		i = A
		goto p
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ai
p:
	if i == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[17])))
	if int32(uint32(n)>>16) != i {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + aj
	C = n & 65535
	D = C << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	bC = *(*float64)(unsafe.Add(a, uint32(B+D+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bC
q:
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	if v == 0 {
		goto f
	}
	if v != 7 {
		goto r
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(bD) == 0 {
		goto f
	}
r:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	Fn10157(m, b+416, b+288, 262456, 2994216)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	o = base.I32_wrap_i64(S)
	if o != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	bE = *(*float64)(unsafe.Add(a, uint32(b)+432))
	am = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bE))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(am)
	p = b + 448
g:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	bG = *(*float64)(unsafe.Add(a, uint32(p)))
	ac = base.F64_add(bG, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ac
	y = ac
t:
	if base.F64_ge(y, float64(0)) == 0 {
		goto u
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+432))
	E = base.I32_trunc_sat_f64_u(bH)
	q = c + E
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY == 7 {
		goto v
	}
	r = 0
w:
	F = c + r
	e = y
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	G = 0
	if r == G {
		j = G
		goto y
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	j = aq
y:
	if j == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+2994288+j<<2&28)))
	if int32(uint32(s)>>16) != j {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = c + ar
	I = s & 65535
	J = I << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	bJ = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bJ
z:
	W = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = e
	if o != 72 {
		goto A
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(e)
B:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(at) <= uint32(f) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(au) <= uint32(f) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+av+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto C
	}
	x = 1
	z = base.F64_reinterpret_i64(g)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = z
c:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	br = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	Fn9870(m, b+352, b+80, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ae = base.F64_add(e, float64(-1))
	if base.F64_ge(ae, float64(0)) != 0 {
		e = ae
		goto x
	}
u:
	N = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto D
	}
	k = N
E:
	if k == 0 {
		l = N
		goto F
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aB
F:
	if l == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[18])))
	if int32(uint32(t)>>16) != l {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + aC
	P = t & 65535
	Q = P << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	bN = *(*float64)(unsafe.Add(a, uint32(O+Q+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bN
m:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	u = 0
	R = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+R))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(R)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if aE == u {
		goto G
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn9166(m, b+384, b+16, 262456, b, 2994432, 1)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
		m.G0 = b + 2512
		return
	}
a:
	return
n:
	h = base.I32_trunc_sat_f64_u(bB)
	goto o
e:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	Fn9162(m, b+352, b+304, 245536, 2994144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
G:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96968)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	Fn9872(m, b+448, b+272)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if base.I32_wrap_i64(T) != 4 {
		goto H
	}
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	Fn9070(m, b+352, 1, b+240, b+224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	bF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	y = bF
	goto t
H:
	if T == 1 {
		p = b + 448
		goto g
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	Fn9067(m, b+352, b+256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = b + 352
	goto g
v:
	r = base.I32_trunc_sat_f64_u(bI)
	goto w
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn9162(m, b+352, b+208, 262512, 2994288)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
A:
	if o&-129 != 67 {
		goto I
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	Fn9060(m, b+352, b+160, b+144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	goto c
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto J
	}
	K = 0
K:
	f = K
	goto B
J:
	K = -1
	goto K
j:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	Fn9878(m, b+368, b+128, b+112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(E)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	Fn9424(m, b+352, b+96, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+352))
	x = a6
	z = bL
	goto k
C:
	if g&4398046511104 == 0 {
		goto L
	}
	L = b + 352
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+352))
	w = a4
	ad = bK
M:
	if base.I32_wrap_i64(w) != 0 {
		x = w
		z = ad
		goto k
	}
	goto b
L:
	w = int64(uint64(g)>>43) & 255
	ad = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto M
I:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	goto c
D:
	k = base.I32_trunc_sat_f64_u(bM)
	goto E
l:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	Fn9162(m, b+352, b+32, 245536, 2994360)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn3720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, b, T, U, l, d, V, W, X, Y, o, p, Z, aa, ab, q int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, r, s, n, t, an int32
	var ao, ap int32
	var c, u, aq, e, ar, as, at, au, v, av, aw, ax, ay, az, aA, aB int64
	var aC, w, aD, x, y, f, aE, aF, z, aG, aH, A, aI, g, aJ, aK int64
	var aL, aM, B, aN, aO, C, aP, h, aQ, aR, aS, aT, D, aU, aV, E int64
	var aW, i, aX, aY, aZ, a0, a1, a2, F, a3, j, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, G, bc, H, I, k, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, J, K, bm, L, N, bn, O, P, bo, Q, R, bp, bq, br float64
	S = m.G0
	b = S - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(T-(b+944)) < 131073 {
		goto e
	}
	Fn8678(m, b+944)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	c = 0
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aq
	Fn10157(m, b+912, b+576, 98624, 2920560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	Fn9870(m, b+768, b+560, b+544, b+528)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(v+-1) {
		goto l
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+768))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto f
	}
g:
	o = 0
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+p))) = o
	bm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(p)
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	Fn10157(m, b+736, b+464, 100824, 2920632)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	Fn9870(m, b+720, b+448, b+432, b+416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(z+-1) {
		goto m
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+720))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto h
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	bn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bn
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	aI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aI
	Fn10157(m, b+848, b+384, 107328, 2920704)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	Fn9870(m, b+688, b+368, b+352, b+336)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(B+-1) {
		goto n
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+688))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto b
	}
c:
	r = 0
	s = Fn10106(m, r, 2)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	Fn10109(m, s, r, b+96)
	a = m.M
	n = s
	t = 1
o:
	*(*int32)(unsafe.Add(a, uint32(l+n))) = t
	br = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(n)
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	bc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	Fn10157(m, b+736, b+80, 179232, 2920992)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = I
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	bd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	Fn9870(m, b+880, b+64, b+48, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto p
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2992
	return
a:
	return
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto q
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	Fn10004(m, l0, b+496, b+480)
	a = m.M
	goto d
l:
	if v == 0 {
		goto g
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aw
	X = Fn10003(m, b+512)
	a = m.M
	if X == 0 {
		goto g
	}
	goto f
q:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto d
h:
	q = 0
	ac = Fn10106(m, q, 2)
	a = m.M
	n = ac
	t = q
	goto o
m:
	if z == 0 {
		goto i
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	ab = Fn10003(m, b+400)
	a = m.M
	if ab == 0 {
		goto i
	}
	goto h
b:
	bo = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bo
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	aP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	Fn10157(m, b+816, b+304, 103912, 2920776)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Fn9870(m, b+656, b+288, b+272, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(D+-1) {
		goto r
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+656))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto j
	}
k:
	bq = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bq
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn10157(m, b+784, b+160, 182800, 2920920)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	Fn9870(m, b+736, b+144, b+128, b+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a9
	goto c
n:
	if B == 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	af = Fn10003(m, b+320)
	a = m.M
	if af != 0 {
		goto c
	}
	goto b
j:
	bp = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bp
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	aW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	Fn10157(m, b+784, b+224, 188392, 2920848)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	aX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	Fn9870(m, b+736, b+208, b+192, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a2
	goto c
r:
	if D == 0 {
		goto k
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	ai = Fn10003(m, b+240)
	a = m.M
	if ai == 0 {
		goto k
	}
	goto j
p:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto d
}
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var X, a, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var c, aB, aC, d, h, i, aD, aE, aF, aG, aH, aI, j, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, k, aR, aS, aT, aU, l, n, aV, aW, o, p int64
	var aX, aY, q, r, s, t, aZ, a0, u, a1, a2, a3, a4, v, a5, a6 int64
	var a7, a8, a9, ba, w, x, y, z, bb, bc, A, bd, be, bf, bg, B int64
	var C, D, E, bh, bi, F, bj, bk, bl, bm, f, bn, bo, bp, g, bq int64
	var br, bs, G int64
	var e, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W float64
	X = m.G0
	a = X - 2752
	m.G0 = a
	if 33030144 <= uint32(a+704) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(Y-(a+704)) < 131073 {
		goto f
	}
	Fn8678(m, a+704)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	aB = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aC
	d = c
	e = float64(0)
g:
	h = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = h
	Fn10157(m, a+624, a+512, 430216, 3736392)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aI
	Fn9870(m, a+656, a+496, a+480, a+464)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(j+-1) {
		goto l
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+656))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto h
	}
i:
	v = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(v+-1) {
		goto m
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+656))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto e
	}
b:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bm
	Fn10157(m, a+576, a+32, 430584, 3737112)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f
	bn = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bp
	U = *(*float64)(unsafe.Add(b, uint32(a)+640))
	Fn10157(m, a+672, a+16, 317016, 3736320)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = g
	bq = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bq
	if 1 < uint64(g+-1) {
		goto n
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+672))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		d = f
		e = U
		goto g
	}
d:
	G = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(b, uint32(l0))) = G
o:
	m.G0 = a + 2752
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = d
	if d == 0 {
		goto c
	}
	if d != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto c
	}
p:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aM
	Fn10157(m, a+640, a+432, 106584, 3736464)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aQ
	Fn9881(m, a+592, a+416, a+400)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if 1 < uint64(k+-1) {
		goto q
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+592))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto j
	}
c:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a4
	goto o
l:
	if j == 0 {
		goto i
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aK
	ac = Fn10003(m, a+448)
	b = m.M
	if ac == 0 {
		goto i
	}
	goto h
j:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aU
	Fn10157(m, a+576, a+368, 139696, 3736536)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = l
	ah = Fn10129(m, a+352, 132904, 5)
	b = m.M
	if ah != 0 {
		goto c
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aW
	Fn10157(m, a+576, a+336, 139696, 3736608)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = o
	aj = Fn10129(m, a+320, 147544, 5)
	b = m.M
	if aj != 0 {
		goto c
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aY
	Fn10157(m, a+576, a+304, 430584, 3736680)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = q
	Fn10157(m, a+576, a+288, 98928, 3736752)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = s
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a0
	Fn9881(m, a+560, a+272, a+256)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if 1 < uint64(u+-1) {
		goto r
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+560))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto c
	}
	goto b
q:
	if k == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aS
	af = Fn10003(m, a+384)
	b = m.M
	if af == 0 {
		goto c
	}
	goto j
r:
	if u == 0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a2
	an = Fn10003(m, a+240)
	b = m.M
	if an == 0 {
		goto b
	}
	goto c
e:
	a7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a8
	ap = Fn10129(m, a+208, 124488, 9)
	b = m.M
	if ap == 0 {
		goto b
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ba
	Fn10157(m, a+576, a+192, 430584, 3736824)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = w
	Fn10157(m, a+576, a+176, 103912, 3736896)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = y
	bb = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bc
	Fn9881(m, a+544, a+160, a+144)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(A+-1) {
		goto s
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+544))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto k
	}
	goto b
m:
	if v == 0 {
		goto e
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a6
	ao = Fn10003(m, a+224)
	b = m.M
	if ao != 0 {
		goto b
	}
	goto e
k:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bg
	Fn10157(m, a+576, a+112, 430584, 3736968)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	Fn10157(m, a+576, a+96, 97816, 3737040)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = D
	bh = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bi
	Fn9881(m, a+528, a+80, a+64)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if 1 < uint64(F+-1) {
		goto t
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+528))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto b
	}
	goto d
s:
	if A == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = be
	at = Fn10003(m, a+128)
	b = m.M
	if at == 0 {
		goto b
	}
	goto k
t:
	if F == 0 {
		goto d
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bk
	ax = Fn10003(m, a+48)
	b = m.M
	if ax == 0 {
		goto d
	}
	goto b
n:
	if g == 0 {
		goto d
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a))) = bs
	aA = Fn10003(m, a)
	b = m.M
	if aA != 0 {
		d = f
		e = U
		goto g
	}
	goto d
	goto d
}
func Fn4172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, d, x, ai, aj, ak, p, al, f, am, g int32
	var q, an, y, z, A, ao, ap, aq, B, C, D, E, h, ar, i, r int32
	var as, F, G, H, at, au, I, j, av, k, s, aw, J, K, L, ax int32
	var ay, az, aA, aB, aC, aD, l, n, N, O, aE, aF, aG, aH int32
	var c, aI, aJ, aK, aL, P, aM, aN, aO, aP, aQ, aR, aS, o, aT, Q int64
	var R, aU, aV, aW, aX, aY, aZ, a0, a1, a2, t, a3, S, a4, a5, T int64
	var a6, a7, a8, a9, ba, bb, u, bc, bd, be, bf, bg, bh, bi, U, V int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, W, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, e, X, v, Y, Z, w, aa, bL, bM, ab, ac float64
	var bN, bO, bP float64
	ad = m.G0
	b = ad - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ae-(b+640)) < 131073 {
		goto d
	}
	Fn8678(m, b+640)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ag != 0 {
		goto h
	}
	Fn9120(m, b+624, 2)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aJ
h:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(l1)
	ah = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	x = d + l1
	bG = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bG
	P = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	Fn9164(m, b+512, b+432, b+416)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bH, float64(0)) != 0 {
		p = l4
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	Fn10157(m, b+576, b+400, 128032, 3069528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	Fn10157(m, b+560, b+384, 128016, 3069600)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = b + 560
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	Q = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	Fn9876(m, l0, b+368, b+352, b+336, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto j
	}
	f = 0
k:
	if f == 0 {
		g = ah
		goto l
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = am
l:
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[19])))
	if int32(uint32(q)>>16) != g {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	y = d + an
	z = q & 65535
	A = z << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	bJ = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bJ
m:
	t = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	if base.I32_wrap_i64(t) != 4 {
		goto n
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	T = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	Fn9070(m, b+608, 6, b+272, b+256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+608))
	w = bK
o:
	aa = float64(0)
	if base.F64_gt(w, aa)|base.F64_lt(w, aa) == 0 {
		goto p
	}
	E = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto q
	}
	h = E
r:
	if h == 0 {
		i = E
		goto s
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ar
s:
	if i == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[20])))
	if int32(uint32(r)>>16) != i {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	F = d + as
	G = r & 65535
	H = G << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	bM = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bM
t:
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	if 1 < uint64(u+-1) {
		goto u
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto c
	}
b:
	m.G0 = b + 2688
	return
a:
	return
j:
	f = base.I32_trunc_sat_f64_u(bI)
	goto k
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	Fn9162(m, b+512, b+304, 244056, 3069672)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
n:
	if t == 1 {
		B = b + 624
		goto v
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	Fn9067(m, b+512, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = b + 512
v:
	e = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
x:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	Z = base.F64_convert_i32_u(D & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = Z
	w = Z
	goto o
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		C = 0
		goto y
	}
	X = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), X)), e)
	if base.F64_lt(v, float64(0)) != 0 {
		goto z
	}
	Y = v
A:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
y:
	D = C
	goto x
z:
	Y = base.F64_add(v, X)
	goto A
p:
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	Fn10015(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h = base.I32_trunc_sat_f64_u(bL)
	goto r
f:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	Fn9162(m, b+512, b+240, 264104, 3069744)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto t
c:
	I = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf == 7 {
		goto B
	}
	j = I
C:
	if j == 0 {
		k = I
		goto D
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = av
D:
	if k == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(s)>>16) != k {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	J = d + aw
	K = s & 65535
	L = K << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	bO = *(*float64)(unsafe.Add(a, uint32(J+L+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bO
E:
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	Fn10157(m, b+592, b+192, 262976, 3069888)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if az != 72 {
		goto F
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aA = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bP))+12))
	if aA == 0 {
		goto G
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	Fn10157(m, b+544, b+112, 111680, 3069960)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	Fn9870(m, b+512, b+96, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
u:
	if u == 0 {
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	au = Fn10003(m, b+224)
	a = m.M
	if au != 0 {
		goto b
	}
	goto c
B:
	j = base.I32_trunc_sat_f64_u(bN)
	goto C
g:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	Fn9162(m, b+512, b+208, 245536, 3069816)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto E
F:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	Fn10157(m, b+528, b+176, 111680, 6199656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	Fn9870(m, b+512, b+160, b+144, b+128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
G:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	l = Fn10049(m, aD, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	N = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	Fn10109(m, l, O, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	bt = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	Fn9301(m, b+512, b+32, b+N)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, b, at, au, E, c, j, av, k, o, aw, F, G, H, ax, ay int32
	var az, aA, aB, p, I, l, aC, n, q, aD, J, K, L, aE, N, O int32
	var e, P, r, aF, aG, aH, Q, aI, aJ, aK, aL, aM, aN, aO, aP, R int32
	var S, aQ, aR, T, U, V, aS int32
	var h, aT, aU, aV, aW, W, aX, aY, aZ, X, Y, Z, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, aa, a8, f, a9, s, t, ab, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, u, v, bn, bo, bp, bq, w, ac int64
	var br, bs, ad, bt, bu, x, bv, ae, af, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, ag, d, bH, bI, bJ, bK, ah, y, ai, aj, ak float64
	var bL, bM, g, al, z, am, A, an, bN, i, ao, B, ap, aq, C, D float64
	var ar float64
	as = m.G0
	b = as - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(at-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto k
	}
	j = E
l:
	if j == 0 {
		k = E
		goto m
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = av
m:
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[22])))
	if int32(uint32(o)>>16) != k {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + aw
	G = o & 65535
	H = G << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	bD = *(*float64)(unsafe.Add(a, uint32(F+H+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bD
n:
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	aX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	if base.I32_wrap_i64(W) != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	bE = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ay = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bE))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ay)
	p = b + 448
f:
	bG = *(*float64)(unsafe.Add(a, uint32(p)))
	ag = base.F64_add(bG, float64(-1))
p:
	d = ag
q:
	I = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 7 {
		goto r
	}
	l = I
s:
	if l == 0 {
		n = I
		goto t
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aC
t:
	if n == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+2982696+n<<2&28)))
	if int32(uint32(q)>>16) != n {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	J = c + aD
	K = q & 65535
	L = K << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	bI = *(*float64)(unsafe.Add(a, uint32(J+L+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bI
u:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = d
	N = base.I32_wrap_i64(aa)
	if N != 72 {
		goto v
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(d)
w:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	P = base.I32_trunc_sat_f64_u(bJ)
	r = c + P
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aF) <= uint32(e) {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aG) <= uint32(e) {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+aH+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	t = 1
	y = base.F64_reinterpret_i64(f)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = y
	v = t
	aj = y
z:
	if v != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto j
	}
A:
	if base.I32_wrap_i64(v) != 9 {
		goto B
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	Fn8798(m, b+400, b+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
C:
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	if base.I32_wrap_i64(w) != 4 {
		goto D
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	br = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	ad = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9070(m, b+464, 6, b+64, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	A = bL
E:
	an = float64(0)
	if base.F64_gt(A, an)|base.F64_lt(A, an) == 0 {
		goto F
	}
	ar = float64(1)
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = ar
	m.G0 = b + 2528
	return
a:
	return
k:
	j = base.I32_trunc_sat_f64_u(bC)
	goto l
e:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	Fn9162(m, b+400, b+320, 261336, 2982624)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto n
o:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	Fn9872(m, b+448, b+304)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if base.I32_wrap_i64(X) != 4 {
		goto H
	}
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	Fn9070(m, b+400, 1, b+272, b+256)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ag = bF
	goto p
H:
	if X == 1 {
		p = b + 448
		goto f
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	Fn9067(m, b+400, b+288)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = b + 400
	goto f
I:
	Fn10017(m, 42, 96968)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = base.I32_trunc_sat_f64_u(bH)
	goto s
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	Fn9162(m, b+400, b+240, 261336, 2982696)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto u
j:
	goto I
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	if u == 0 {
		goto j
	}
	v = u
	aj = ai
	goto z
v:
	if N&-129 != 67 {
		goto J
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	Fn9060(m, b+400, b+192, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto K
	}
	O = 0
L:
	e = O
	goto w
K:
	O = -1
	goto L
i:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	Fn9878(m, b+400, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(P)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	Fn9424(m, b+400, b+128, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
x:
	if f&4398046511104 == 0 {
		goto M
	}
	Q = b + 400
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+400))
	s = a9
	ah = bK
N:
	if base.I32_wrap_i64(s) == 0 {
		goto b
	}
	t = s
	y = ah
	goto y
M:
	s = int64(uint64(f)>>43) & 255
	ah = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto N
J:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	Fn9878(m, b+400, b+224, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
B:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	Fn10157(m, b+400, b+112, 46304, 2982768)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto C
D:
	if w == 1 {
		g = ak
		goto O
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	Fn9067(m, b+400, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+400))
	g = bM
O:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
Q:
	A = base.F64_convert_i32_u(S & 128)
	goto E
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		R = 0
		goto R
	}
	al = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), al)), g)
	if base.F64_lt(z, float64(0)) != 0 {
		goto S
	}
	am = z
T:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(am))
R:
	S = R
	goto Q
S:
	am = base.F64_add(z, al)
	goto T
F:
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	bv = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bv
	if base.I32_wrap_i64(x) != 4 {
		goto U
	}
	ae = 4655327833957072896
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	bw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9070(m, b+400, 6, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bz
	bN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	C = bN
V:
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 0 {
		ar = D
		goto G
	}
	d = base.F64_add(d, float64(-1))
	goto q
U:
	if x == 1 {
		T = b + 464
		goto W
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	Fn9067(m, b+400, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	T = b + 400
W:
	i = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	aq = base.F64_convert_i32_u(V & 1731)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aq
	C = aq
	goto V
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		U = 0
		goto Z
	}
	ao = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ao)), i)
	if base.F64_lt(B, float64(0)) != 0 {
		goto aa
	}
	ap = B
ab:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
Z:
	V = U
	goto Y
aa:
	ap = base.F64_add(B, ao)
	goto ab
}
func Fn4470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, aj, y, c, e, ak, f, p, al, z, A, B, am int32
	var an, ao, C, g, ap, h, q, aq, D, E, F, ar, as, at, G, i int32
	var au, j, r, av, H, I, J, aw, ax, ay, K, k, az, l, s, aA int32
	var L, N, O, aB, aC, aD, aE, aF, P, n, aG, o, t, aH, Q, R int32
	var S, aI, aJ, aK int32
	var d, aL, aM, aN, aO, aP, aQ, aR, T, U, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, V, W, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, u, v, X, Y, bk, bl, Z, bm int64
	var bn, bo, bp, bq, br, aa, ab, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, w, x, ac, ad, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, ae, af, bM, bN, bO, bP float64
	ag = m.G0
	b = ag - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ah-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	Fn9907(m, b+464, b+400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto k
	}
	e = y
l:
	if e == 0 {
		f = y
		goto m
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ak
m:
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + al
	A = p & 65535
	B = A << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	bH = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bH
n:
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	Fn9881(m, b+528, b+368, b+352)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if aO == 0 {
		goto o
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	Fn9166(m, b+512, b+336, 97168, b+320, 3403320, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = 0
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY == 7 {
		goto p
	}
	g = C
q:
	if g == 0 {
		h = C
		goto r
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ap
r:
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + aq
	E = q & 65535
	F = E << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	bJ = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bJ
s:
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	Fn9881(m, b+464, b+288, b+272)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	if aZ == 0 {
		goto t
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	Fn9166(m, b+464, b+256, 127032, b+240, 3403464, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = be
	G = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto u
	}
	i = G
v:
	if i == 0 {
		j = G
		goto w
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = au
w:
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[25])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + av
	I = r & 65535
	J = I << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	bL = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bL
x:
	u = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	X = 4634344754052595712
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	Fn9870(m, b+448, b+208, b+192, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(Z+-1) {
		goto y
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+448))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
z:
	if bg == 0 {
		goto A
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	Fn9166(m, b+480, b+96, 127056, b+80, 3403680, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	P = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if by == 7 {
		goto B
	}
	n = P
C:
	if n == 0 {
		o = P
		goto D
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aG
D:
	if o == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[26])))
	if int32(uint32(t)>>16) != o {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + aH
	R = t & 65535
	S = R << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	bP = *(*float64)(unsafe.Add(a, uint32(Q+S+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bP
i:
	w = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	ac = 4681573176512086016
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		m.G0 = b + 2608
		return
	}
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bG)
	goto l
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	Fn9162(m, b+464, b+384, 294576, 3403248)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto n
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g = base.I32_trunc_sat_f64_u(bI)
	goto q
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	Fn9162(m, b+464, b+304, 293768, 3403392)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
u:
	i = base.I32_trunc_sat_f64_u(bK)
	goto v
e:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	Fn9162(m, b+464, b+224, 264544, 3403536)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
f:
	K = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == 7 {
		goto E
	}
	k = K
F:
	if k == 0 {
		l = K
		goto G
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = az
G:
	if l == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[27])))
	if int32(uint32(s)>>16) != l {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + aA
	N = s & 65535
	O = N << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bN = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bN
H:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	Fn9881(m, b+496, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto z
y:
	if Z == 0 {
		goto g
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	ay = Fn10003(m, b+160)
	a = m.M
	if ay == 0 {
		goto g
	}
	goto f
E:
	k = base.I32_trunc_sat_f64_u(bM)
	goto F
j:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	Fn9162(m, b+464, b+144, 293768, 3403608)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto H
A:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	n = base.I32_trunc_sat_f64_u(bO)
	goto C
h:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	Fn9162(m, b+464, b+64, 245008, 3403752)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn4601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, e, k, f, ae, n, af, ag, ah, o, ai, aj, p int32
	var q, ak, al, am, an, ao, r, s, ap, aq, ar, as, t, u, at, au int32
	var v, i, h, j, av, d, w, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var x, aF, aG, aH int32
	var c, y, z, aI, aJ, aK, A, aL, aM, B, aN, aO, aP, C, aQ, aR int64
	var D, aS, aT, aU, aV, aW, E, aX, aY, F, aZ, a0, a1, l, a2, G int64
	var a3, a4, a5, H, I, g, J, a6, a7, a8, a9, ba, bb, bc, bd, K int64
	var be, bf, bg, bh, bi, L, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var N, O, bt, bu, bv, bw, bx, by, bz, bA, P, Q, R, bB, bC, bD int64
	var S int64
	var bE, bF, T, U, bG, V, W, bH, bI, X, Y, bJ, bK, bL, bM, bN float64
	var bO, Z, aa, bP float64
	ab = m.G0
	b = ab - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+800)) < 131073 {
		goto d
	}
	Fn8678(m, b+800)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10114(m, l1, 1)
	a = m.M
	f = e + k
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bE
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto k
	}
	Fn10056(m, k)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	n = e + ae
	bF = *(*float64)(unsafe.Add(a, uint32(n)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bF
	z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	Fn9878(m, b+672, b+536, b+520)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(A+-1) {
		goto l
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+672))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	H = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = H
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(t)
	u = e + t
	bL = *(*float64)(unsafe.Add(a, uint32(u)+200))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(u)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bL
	Fn9121(m, b+752, b+312, b+296, b+280)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	Fn9873(m, b+640, b+264, b+248, b+232)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	i = e + v
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(i)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	bM = *(*float64)(unsafe.Add(a, uint32(i)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(v)
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i)+224)))
	bN = *(*float64)(unsafe.Add(a, uint32(i)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	h = b + 576
	j = b + 216
	av = m.G0
	d = av - 48
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if w == 6 {
		goto m
	}
	if w != 33 {
		goto n
	}
	bf = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg
	Fn8721(m, d+32, d+16)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bi
	Fn8779(m, h, d)
	a = m.M
f:
	m.G0 = d + 48
	L = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(L+-1) {
		goto o
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto c
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn10017(m, 42, 97192)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	o = e + ah
	B = int64(*(*uint8)(unsafe.Add(a, uint32(o)+176)))
	bG = *(*float64)(unsafe.Add(a, uint32(o)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	Fn9878(m, b+656, b+488, b+472)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(C+-1) {
		goto p
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+656))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto i
	}
	goto b
l:
	if A == 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	ag = Fn10003(m, b+504)
	a = m.M
	if ag == 0 {
		goto b
	}
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(p)
	q = e + p
	D = int64(*(*uint8)(unsafe.Add(a, uint32(q)+176)))
	bH = *(*float64)(unsafe.Add(a, uint32(q)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	Fn9878(m, b+736, b+440, b+424)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if al != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	bI = *(*float64)(unsafe.Add(a, uint32(b)+736))
	am = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bI))))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(am)
r:
	E = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(E+-1) {
		goto s
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+720))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto j
	}
	goto b
p:
	if C == 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	aj = Fn10003(m, b+456)
	a = m.M
	if aj == 0 {
		goto b
	}
	goto i
q:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	Fn9872(m, b+720, b+408)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto r
j:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(r)
	s = e + r
	F = int64(*(*uint8)(unsafe.Add(a, uint32(s)+176)))
	bJ = *(*float64)(unsafe.Add(a, uint32(s)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	Fn9878(m, b+640, b+376, b+360)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a2
	if l == 0 {
		goto h
	}
	if l != 7 {
		goto t
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto h
	}
t:
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = Fn10113(m, aq+4257, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ar)
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	Fn9892(m, b+640, b+344, b+328)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
s:
	if E == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	ao = Fn10003(m, b+392)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto j
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(bO))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(ay)>>4) & 1)
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto f
c:
	Fn9120(m, b+640, 4)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	Fn10157(m, b+704, b+184, 376, 4367184)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	Fn9306(m, b+640, b+168, b+152)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -2251799813685248
	N = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn9895(m, b+688, b+136, b+120, b+104, 0, b+568)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	Fn9873(m, b+640, b+88, b+72, b+56)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	x = e + aE
	bP = *(*float64)(unsafe.Add(a, uint32(x)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bP
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(x)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	Fn9873(m, b+640, b+40, b+24, b+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2848
	return
o:
	if L == 0 {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	az = Fn10003(m, b+200)
	a = m.M
	if az == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn4682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, af, n, d, e, ag, f, i, ah, o int32
	var p, q, ai, aj, ak, al, r, am, an, ao, ap, aq, ar, as, s, g int32
	var at, h, j, au, t, u, v, av, aw, ax, w, ay, az, aA, aB int32
	var c, x, y, aC, aD, z, aE, aF, A, B, aG, aH, C, aI, aJ, aK int64
	var aL, aM, aN, D, E, aO, aP, F, G, aQ, aR, H, aS, aT, I, aU int64
	var aV, aW, J, K, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, k, l, L, N, O, P int64
	var bj, bk, Q, bl, bm, bn, R, S, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz int64
	var T, U, V, W, bA, bB, X, Y, bC, bD, bE, bF float64
	Z = m.G0
	b = Z - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aa-(b+896)) < 131073 {
		goto e
	}
	Fn8678(m, b+896)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	c = 0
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
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	y = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	Fn9906(m, b+784, b+576, b+560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(z+-1) {
		goto k
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+784))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto b
	}
c:
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aK == 7 {
		goto l
	}
	e = n
m:
	if e == 0 {
		f = n
		goto n
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = ag
n:
	if f == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(i)>>16) != f {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + ah
	p = i & 65535
	q = p << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	bB = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bB
o:
	D = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	Fn9881(m, b+880, b+464, b+448)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	G = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	Fn9906(m, b+704, b+432, b+416)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(H+-1) {
		goto p
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto g
	}
h:
	s = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf == 7 {
		goto q
	}
	g = s
r:
	if g == 0 {
		h = s
		goto s
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = at
s:
	if h == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[30])))
	if int32(uint32(j)>>16) != h {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	t = d + au
	u = j & 65535
	v = u << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bg
	bE = *(*float64)(unsafe.Add(a, uint32(t+v+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bE
j:
	k = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = L
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	O = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9876(m, b+720, b+192, b+176, b+160, b+144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ax + l1
	bF = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bF
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	Fn10157(m, b+816, b+128, 376, 3611256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	Fn8763(m, b+608, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	S = 4688802465464713216
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	Fn9218(m, b+800, b+96, b+80, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
t:
	m.G0 = b + 2944
	return
a:
	return
b:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	B = 4632374429215621120
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = B
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	Fn9906(m, b+752, b+528, b+512)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(C+-1) {
		goto u
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+752))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto c
	}
	goto d
k:
	if z == 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	ad = Fn10003(m, b+544)
	a = m.M
	if ad != 0 {
		goto c
	}
	goto b
u:
	if C == 0 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	af = Fn10003(m, b+496)
	a = m.M
	if af == 0 {
		goto d
	}
	goto c
l:
	e = base.I32_trunc_sat_f64_u(bA)
	goto m
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	Fn9162(m, b+720, b+480, 308680, 3610968)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto o
g:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	r = d + l1
	bC = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bC
	I = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	aU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	Fn10157(m, b+816, b+384, 376, 3611040)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	Fn8763(m, b+672, b+368)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	K = 4688802465464713216
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	Fn9218(m, b+800, b+352, b+336, b+320)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	Fn9876(m, b+848, b+304, b+288, b+272, b+256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aq == 0 {
		goto v
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	Fn9166(m, b+864, b+240, 127936, b+224, 3611112, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto t
p:
	if H == 0 {
		goto h
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	al = Fn10003(m, b+400)
	a = m.M
	if al == 0 {
		goto h
	}
	goto g
v:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = base.I32_trunc_sat_f64_u(bD)
	goto r
i:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	Fn9162(m, b+720, b+208, 227976, 3611184)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, ab, b, u, i, j, v, ac, ad, c, w, n, x, e, y, ae int32
	var af, ag, ah, ai, aj, ak, al, am, z, A, an, ao, B, o, p, h int32
	var C, ap, aq, D, ar, E, as, F, G, d, f, H, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, I, J, q, K, L int32
	var aI, r, aJ, aK, aL, aM, aN int32
	var g, N, aO, aP, aQ, aR, aS, O, P, aT, aU, aV, aW, aX, aY, Q int64
	var R, aZ, a0, S, a1, a2, T, U, a3, a4, a5, a6, a7, s, a8, a9 int64
	var k, ba, bb, bc, bd, t, be, bf, bg, bh, bi, V, bj, bk, bl, bm int64
	var bn, W, X, bo, bp, Y, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, Z, aa, bJ, bK float64
	_, _, _, _, _ = am, ao, ap, aE, aM
	l = 0
	ab = m.G0
	b = ab - 2784
	m.G0 = b
	u = -1
	i = l
	j = l
	v = l
j:
	if u == 1 {
		d = i
		f = j
		H = v
		goto d
	}
	if 33030144 <= uint32(b+720) {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+720)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = j
	Fn8678(m, b+720)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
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
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = i
	c = Fn10114(m, l1, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = c
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	n = w + c
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(x)
	e = b + 712
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	y = w + x
	N = int64(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	bI = *(*float64)(unsafe.Add(a, uint32(y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = N
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	Fn10157(m, b+672, b+392, 521192, 4452576)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if af != 9 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	Fn9603(m, b+656, b+312, b+296)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = c
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	Fn9878(m, b+704, b+280, b+264)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(S+-1) {
		goto m
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto b
	}
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a7
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	Fn10056(m, c)
	a = m.M
n:
	am = 0
	z = *(*int32)(unsafe.Add(a, _consts[31]))
	A = z + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = A
	an = *(*int32)(unsafe.Add(a, _consts[32]))
	if z < an {
		E = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	ao = 0
	B = *(*int32)(unsafe.Add(a, _consts[31]))
	o = *(*int32)(unsafe.Add(a, _consts[32]))
	if B <= o {
		C = o
		goto o
	}
	p = o
p:
	if p != 0 {
		goto q
	}
	h = 8
r:
	if h < B {
		p = h
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = h
	C = h
o:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[33]))
	D = Fn8674(m, aq, C*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[33])) = D
	if D != 0 {
		goto s
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aN + -1
	m.G0 = b + 2784
	return
u:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto h
c:
	goto u
a:
	aH = int32(m.ExcTag)
	bF = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aH == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
d:
	if H != 0 {
		goto x
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a9
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = d
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	Fn9870(m, b+528, b+152, b+136, b+120)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l2))) = be
	if t == 0 {
		goto c
	}
	if t != 7 {
		goto y
	}
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto c
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = d
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	Fn10157(m, b+496, b+104, 123640, 4452648)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bi
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av != 6 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw != 32 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = Fn10113(m, ax+4654, d)
	a = m.M
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = d
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	Fn8941(m, b+480, b+24, b+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bn
A:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto h
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Fn10157(m, b+592, b+376, 45176, 6252288)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	Fn9870(m, b+656, b+360, b+344, b+328)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
b:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	U = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = c
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn9878(m, b+560, b+232, b+216)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	goto f
m:
	if S == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = e
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	ak = Fn10003(m, b+248)
	a = m.M
	if ak != 0 {
		goto f
	}
	goto b
g:
	as = *(*int32)(unsafe.Add(a, _consts[33]))
	F = as + E*164 + -164
	G = b + 412
	if G == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	d = c
	f = e
	H = 0
	goto d
s:
	ar = *(*int32)(unsafe.Add(a, _consts[31]))
	E = ar
	goto g
q:
	h = p << 1
	goto r
B:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = d
	bz = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	Fn4832(m, b, d, b+200, b+184, b+168)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto t
z:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn10157(m, b+464, b+88, 123640, 6252360)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = d
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = Fn10113(m, aB+4654, d)
	a = m.M
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2780)) = d
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn9870(m, b+448, b+72, b+56, b+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bw
	goto A
v:
	I = int32(bF)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 412
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if L == 0 {
		goto i
	}
	if K == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if aI == K {
		goto C
	}
	r = 0
D:
	if r != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+2780))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+2776))
		u = r
		i = aJ
		j = aK
		v = J
		goto j
	}
	Fn66(m, q, J)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	r = L
	goto D
}
func Fn5082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, am, an, w, c, e, ao, f, p, ap, x, y, z, aq, ar int32
	var A, g, as, h, q, at, B, C, D, au, av, aw, ax, E, i, ay int32
	var j, r, az, F, G, H, aA, aB, aC, aD, aE, I, k, aF, l, s int32
	var aG, J, K, L, aH, aI, aJ, aK, N, n, aL, o, t, aM, O, P int32
	var Q, aN, aO, aP, aQ int32
	var d, aR, aS, aT, aU, R, S, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, u, v, T, U, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, V int64
	var W, bf, bg, X, bh, bi, Y, Z, bj, bk, aa, bl, bm, bn, bo, bp int64
	var bq, br, bs, ab, ac, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, ad, ae, af, ag, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, ah, ai, aj, ak, bP, bQ, bR, bS float64
	al = m.G0
	b = al - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(am-(b+608)) < 131073 {
		goto d
	}
	Fn8678(m, b+608)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aR == 7 {
		goto l
	}
	e = w
m:
	if e == 0 {
		f = w
		goto n
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ao
n:
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[36])))
	if int32(uint32(p)>>16) != f {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	x = c + ap
	y = p & 65535
	z = y << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	bK = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bK
o:
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	Fn9881(m, b+592, b+384, b+368)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	A = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 7 {
		goto p
	}
	g = A
q:
	if g == 0 {
		h = A
		goto r
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = as
r:
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[37])))
	if int32(uint32(q)>>16) != h {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	B = c + at
	C = q & 65535
	D = C << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	bM = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bM
s:
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	Fn9870(m, b+512, b+336, b+320, b+304)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aw == 0 {
		goto t
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	Fn9166(m, b+496, b+288, 171392, b+272, 3495624, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto u
	}
	i = E
v:
	if i == 0 {
		j = E
		goto w
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ay
w:
	if j == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[38])))
	if int32(uint32(r)>>16) != j {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	F = c + az
	G = r & 65535
	H = G << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bO = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bO
x:
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	Fn9881(m, b+464, b+240, b+224)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(X+-1) {
		goto y
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto c
	}
b:
	N = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 7 {
		goto z
	}
	n = N
A:
	if n == 0 {
		o = N
		goto B
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aL
B:
	if o == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[39])))
	if int32(uint32(t)>>16) != o {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	O = c + aM
	P = t & 65535
	Q = P << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	bS = *(*float64)(unsafe.Add(a, uint32(O+Q+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bS
i:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	ag = 4682298304430604288
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		m.G0 = b + 2656
		return
	}
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(bJ)
	goto m
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	Fn9162(m, b+560, b+400, 244960, 3495480)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(bL)
	goto q
f:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	Fn9162(m, b+496, b+352, 305600, 3495552)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto s
C:
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	i = base.I32_trunc_sat_f64_u(bN)
	goto v
g:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	Fn9162(m, b+496, b+256, 267976, 3495696)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto x
c:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	Z = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	Fn9906(m, b+448, b+192, b+176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(aa+-1) {
		goto D
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto j
	}
	goto b
y:
	if X == 0 {
		goto c
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	aC = Fn10003(m, b+208)
	a = m.M
	if aC != 0 {
		goto b
	}
	goto c
j:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	I = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto E
	}
	k = I
F:
	if k == 0 {
		l = I
		goto G
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aF
G:
	if l == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(s)>>16) != l {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	J = c + aG
	K = s & 65535
	L = K << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	bQ = *(*float64)(unsafe.Add(a, uint32(J+L+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bQ
H:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn9881(m, b+528, b+128, b+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if aJ == 0 {
		goto C
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	Fn9166(m, b+496, b+96, 127936, b+80, 3495840, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	goto b
D:
	if aa == 0 {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	aE = Fn10003(m, b+160)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto j
E:
	k = base.I32_trunc_sat_f64_u(bP)
	goto F
k:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	Fn9162(m, b+496, b+144, 305624, 3495768)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto H
z:
	n = base.I32_trunc_sat_f64_u(bR)
	goto A
h:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	Fn9162(m, b+496, b+64, 245008, 3495912)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, C, D, E, F, G, H, h, g int32
	var I, J, K, L, N, O, i, e, P, Q, j, R, S, T, U, V int32
	var W, k, f, X, Y, l, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var c, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, n, o, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, p, q, aS, aT, aU, aV, aW, aX, r int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, s int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, d, bw, bx, by, bz, bA, bB, bC, bD int64
	var t, u, bE, bF float64
	_ = ag
	v = m.G0
	b = v - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(w-(b+752)) < 131073 {
		goto e
	}
	Fn8678(m, b+752)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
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
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	Fn10157(m, b+736, b+544, 139696, 5015472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = al
	z = Fn10129(m, b+528, 666912, 4)
	a = m.M
	if z == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
b:
	m.G0 = b + 2800
	return
a:
	return
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	Fn10157(m, b+720, b+512, 139696, 5015544)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	B = Fn10129(m, b+496, 666912, 4)
	a = m.M
	if B != 0 {
		as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
		at = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = at
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	Fn10157(m, b+704, b+480, 139696, 5015616)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	D = Fn10129(m, b+464, 666976, 5)
	a = m.M
	if D == 0 {
		goto g
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = az
	Fn10157(m, b+688, b+448, 139696, 5015688)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	F = Fn10129(m, b+432, 666976, 5)
	a = m.M
	if F == 0 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
	Fn10157(m, b+672, b+416, 666864, 5015760)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	Fn10157(m, b+640, b+400, 666864, 5015832)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+672))
	n = *(*int64)(unsafe.Add(a, uint32(b)+648))
	u = *(*float64)(unsafe.Add(a, uint32(b)+640))
	o = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if o != 1 {
		goto h
	}
	if n != 1 {
		goto c
	}
	if base.F64_eq(t, u) != 0 {
		goto d
	}
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	Fn10157(m, b+624, b+320, 139696, 5015904)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	L = Fn10129(m, b+304, 666992, 8)
	a = m.M
	if L != 0 {
		goto i
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	Fn10157(m, b+656, b+288, 139696, 5015976)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	O = Fn10129(m, b+272, 666976, 5)
	a = m.M
	if O == 0 {
		goto j
	}
i:
	Fn9120(m, b+624, 2)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aX
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+656))
	e = i + base.I32_trunc_sat_f64_u(bE)
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693975942551306240
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Q)
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	if j != 0 {
		goto k
	}
	R = Fn10115(m, 667008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(R)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	Fn9394(m, b+624, b+256, 2423184, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto b
d:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	Fn10157(m, b+688, b+224, 139696, 5016048)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	U = Fn10129(m, b+208, 666976, 5)
	a = m.M
	if U == 0 {
		goto m
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn10157(m, b+672, b+192, 139696, 5016120)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	W = Fn10129(m, b+176, 666992, 8)
	a = m.M
	if W == 0 {
		goto n
	}
	Fn9120(m, b+656, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+656))
	f = k + base.I32_trunc_sat_f64_u(bF)
	X = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693975942551306240
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Y)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	if l != 0 {
		goto o
	}
	Z = Fn10115(m, 667032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(Z)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	Fn9394(m, b+624, b+160, 2423256, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
p:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto b
h:
	h = base.I32_wrap_i64(n)
	g = base.I32_wrap_i64(o)
	if g&-129 != 67 {
		goto q
	}
	if h&-129 == 67 {
		goto r
	}
q:
	if g != h {
		goto c
	}
	if g != 4 {
		goto s
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	I = Fn10146(m, b+384, b+368)
	a = m.M
	if I == 0 {
		goto d
	}
	goto c
s:
	if base.I32_trunc_sat_f64_u(t) == base.I32_trunc_sat_f64_u(u) {
		goto d
	}
	goto c
r:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	J = Fn10130(m, b+352, b+336)
	a = m.M
	if J == 0 {
		goto c
	}
	goto d
j:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto b
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto l
m:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	Fn10157(m, b+672, b+128, 139696, 5016192)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	ac = Fn10129(m, b+112, 666992, 8)
	a = m.M
	if ac == 0 {
		goto t
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
n:
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	goto b
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto p
t:
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	Fn10157(m, b+656, b+96, 139696, 5016264)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	ae = Fn10129(m, b+80, 666992, 8)
	a = m.M
	if ae != 0 {
		bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
		bv = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = bv
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = Fn10113(m, af+8377, l1)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn5602(m, l0, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var R, b, S, T, v, i, U, l, n, V, c, W, j, w, X, o int32
	var Y, p, q, x, f, y, r, Z, aa, ab, z, ac, ad, ae, af, ag int32
	var ah, ai, aj, A, ak, al, am, an, ao, ap int32
	var d, aq, ar, B, as, at, au, C, k, D, g, av, s, E, aw, ax int64
	var t, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, F, aS, aT, aU, G, H, I, J, K, aV, e int64
	var L, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be int64
	var bf, N, O, bg, P, h, bh, Q, bi, u, bj, bk, bl float64
	_ = am
	R = m.G0
	b = R - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(S-(b+736)) < 131073 {
		goto f
	}
	Fn8678(m, b+736)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	l = Fn10049(m, U, 72)
	a = m.M
	n = i + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	Fn10109(m, l, v, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	Fn9185(m, b+720, b+432, b+416, b+400, b+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = i + l1
	bf = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(c)+520)) = bf
	C = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(c)+528)) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto j
	}
	Fn10056(m, l1)
	a = m.M
j:
	N = base.F64_convert_i32_u(l1)
	W = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4683533605744410624
	Fn10056(m, l1)
	a = m.M
	j = 0
	w = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+w))) = j
	O = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = O
	*(*float64)(unsafe.Add(a, uint32(c)+616)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+624)) = uint8(X)
	Fn10056(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+640)) = uint8(j)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+592)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = k
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+608)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = k
k:
	Fn5920(m, b+672, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(c)+584)) = bg
	D = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(c)+592)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto l
	}
	Fn10056(m, l1)
	a = m.M
l:
	P = *(*float64)(unsafe.Add(a, uint32(c)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = P
	h = *(*float64)(unsafe.Add(a, uint32(c)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = h
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+752)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(q) & 255
	if p != 72 {
		goto m
	}
	if q&255 != 1 {
		goto c
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto g
	}
	f = base.I32_trunc_sat_f64_u(h)
n:
	if 2147483646 < uint32(f) {
		goto h
	}
	if base.F64_ne(h, base.F64_convert_i32_u(f)) != 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(P)
	r = i + y
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(Z) <= uint32(f) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aa) <= uint32(f) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+ab+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto o
	}
	t = 1
	u = base.F64_reinterpret_i64(g)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = u
d:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	Fn9881(m, b+560, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	bj = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	Fn10157(m, b+704, b+224, 97528, 4488720)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	ai = Fn10129(m, b+208, 249552, 3)
	a = m.M
	if ai == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = N
	aj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aj != 6 {
		goto p
	}
	A = b + 560
	Fn9120(m, A, 2)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	bk = *(*float64)(unsafe.Add(a, uint32(c)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bk
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	Fn9432(m, A, b+160, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = Fn10113(m, al+4908, l1)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn5919(m, b+688, b+112, l1, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto q
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2784
	return
a:
	return
c:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn9878(m, b+560, b+336, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aN
	goto d
m:
	if p&127 != 67 {
		goto c
	}
	if q&255 != 1 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	Fn9060(m, b+560, b+368, b+352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aH
	goto d
g:
	if base.F64_gt(h, float64(0)) != 0 {
		goto r
	}
	x = 0
s:
	f = x
	goto n
r:
	x = -1
	goto s
h:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	Fn9878(m, b+640, b+304, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(y)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	Fn9424(m, b+560, b+272, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+560))
	t = ax
	u = bi
	goto i
o:
	if g&4398046511104 == 0 {
		goto t
	}
	z = b + 560
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+560))
	s = av
	Q = bh
u:
	if base.I32_wrap_i64(s) != 0 {
		t = s
		u = Q
		goto i
	}
	goto b
t:
	s = int64(uint64(g)>>43) & 255
	Q = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto u
p:
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a8
	bl = *(*float64)(unsafe.Add(a, uint32(c)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bl
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto v
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	Fn10004(m, l0, b+192, b+176)
	a = m.M
	goto e
q:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto e
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto e
}
func Fn5948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, c, R, S, T, g, U, h, V, W, X, Y int32
	var Z, aa, ab, ac, i, ad, ae, af, j, f, ag, l, ah, ai, aj, ak int32
	var n, al int32
	var d, o, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, p, q, aG, aH, aI, aJ, aK, r, s, t int64
	var aL, u, v, w, aM, aN, aO, x, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, y, z, k, e, a1, A, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, B, C, ba, bb int64
	var bc, D, E, bd, be, bf, bg, bh, F, bi, G, H, I, bj, bk, J float64
	var K, bl, L, bm float64
	N = m.G0
	b = N - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(O-(b+688)) < 131073 {
		goto f
	}
	Fn8678(m, b+688)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Q + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	bc = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	am = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	R = Fn10129(m, b+448, 111648, 1)
	a = m.M
	if R != 0 {
		goto l
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	S = Fn10129(m, b+368, 450568, 1)
	a = m.M
	if S != 0 {
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	T = Fn10129(m, b+352, 56016, 1)
	a = m.M
	if T == 0 {
		goto n
	}
m:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	D = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = base.I64_extend_i32_u(g)
	Fn5922(m, b+624, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if g&127 != 67 {
		goto o
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if ar&4294967167 != 67 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn10122(m, b+608, b+304, b+288)
	a = m.M
g:
	bg = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = bg
	r = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto p
	}
	Fn10056(m, l1)
	a = m.M
p:
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693147666698207232
	Fn10056(m, l1)
	a = m.M
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
c:
	m.G0 = b + 2736
	return
a:
	return
n:
	bh = *(*float64)(unsafe.Add(a, uint32(c)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bh
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	aL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	Fn10157(m, b+640, b+272, 569672, 4489224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = F
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	bi = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bi
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	Fn9870(m, b+544, b+256, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(x+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+544))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto h
	}
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	J = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(j) & 255
	K = *(*float64)(unsafe.Add(a, uint32(c)+424))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	if k&127 != 67 {
		goto r
	}
	f = -32
s:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	if ag != base.I32_trunc_sat_f64_u(K) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))) = 0
t:
	l = f + 4
	if l != 0 {
		f = l
		goto s
	}
r:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	Fn9068(m, b+608, b+128, b+112, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if j&255 == 4 {
		goto u
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if A&4294967295 != 4 {
		goto v
	}
u:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn9070(m, b+592, 2, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
w:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	C = 4693146704625532928
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn5923(m, l0, l1, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
b:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	Fn9559(m, b+608, b+336, b+320)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
o:
	if g != 1 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if aG != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	bf = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(D, bf)
	goto g
l:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	E = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = base.I64_extend_i32_u(h)
	Fn5922(m, b+624, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h&127 != 67 {
		goto x
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if aw&4294967167 != 67 {
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	Fn10122(m, b+608, b+400, b+384)
	a = m.M
j:
	be = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = be
	p = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto y
	}
	Fn10056(m, l1)
	a = m.M
y:
	X = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693147529259253760
	Fn10056(m, l1)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto c
d:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	Fn9559(m, b+608, b+432, b+416)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
x:
	if h != 1 {
		goto d
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if aB != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	bd = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(E, bd)
	goto j
h:
	I = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = I
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_extend_i32_u(i)
	Fn5922(m, b+560, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i&127 != 67 {
		goto z
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aR&4294967167 != 67 {
		goto e
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	Fn10122(m, b+528, b+160, b+144)
	a = m.M
A:
	bk = *(*float64)(unsafe.Add(a, uint32(b)+528))
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = bk
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto k
	}
	Fn10056(m, l1)
	a = m.M
k:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
q:
	if x == 0 {
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	ac = Fn10003(m, b+208)
	a = m.M
	if ac == 0 {
		goto i
	}
	goto h
e:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	Fn9559(m, b+528, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto A
z:
	if i != 1 {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aW != 1 {
		goto e
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(ae)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(I, bj)
	goto k
v:
	if j&255 == 1 {
		L = J
		goto B
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	Fn9067(m, b+528, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+528))
	L = bl
B:
	if A == 1 {
		n = b + 608
		goto C
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	Fn9067(m, b+480, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = b + 480
C:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	bm = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_mul(L, bm)
	goto w
}
func Fn6024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, g, e, ae, af, ag, ah, ai, aj, x, ak, p, q int32
	var al, am, y, r, d, z, A, an, ao, B, ap, aq, ar, as, at, C int32
	var au, k, av, aw, ax, ay, az, aA, aB, l, n, D, aC, aD, aE, aF int32
	var c, E, aG, aH, aI, F, aJ, aK, aL, aM, G, H, aN, aO, aP, I int64
	var aQ, aR, aS, aT, aU, J, K, L, aV, aW, aX, aY, h, aZ, s, N int64
	var a0, a1, t, a2, a3, u, i, O, P, a4, a5, j, a6, f, a7, a8 int64
	var a9, ba, bb, bc, bd, Q, be, bf, R, bg, bh, bi, bj, bk, bl, bm int64
	var S, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, T int64
	var bA, U, V, bB, bC, W, bD, bE, X, bF, v, w, Y, Z, o, aa float64
	var bG float64
	_ = av
	ab = m.G0
	b = ab - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+704)) < 131073 {
		goto h
	}
	Fn8678(m, b+704)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l2
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	Fn9886(m, b+560, b+448, b+432)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(F+-1) {
		goto m
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+560))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto i
	}
j:
	bB = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bB
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	Fn9887(m, b+544, b+400, b+384)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bC
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	Fn9900(m, b+672, b+368, b+352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	Fn10157(m, b+544, b+336, 639000, 4810920)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	W = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = W
	x = 0
	L = K & 4294967295
	if L == 72 {
		p = x
		goto n
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	Fn9115(m, b+656, b+320)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	Fn10116(m, b+304)
	a = m.M
	bD = *(*float64)(unsafe.Add(a, uint32(b)+656))
	p = base.I32_trunc_sat_f64_u(bD)
n:
	q = g + p
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	y = base.I32_trunc_sat_f64_u(W)
	r = g + y
	d = x
	z = al
o:
	if L != 72 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A <= d {
		goto d
	}
	if uint32(A) <= uint32(d) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(an) <= uint32(d) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(g+ao+d<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto q
	}
	t = 1
	v = base.F64_reinterpret_i64(h)
k:
	j = t
	o = v
	k = d + 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a6
	if z&1 != 0 {
		goto r
	}
	av = Fn10113(m, am+7552, l2)
	a = m.M
r:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn6024(m, b+544, b+48, l2, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		d = k
		z = 1
		goto o
	}
a:
	return
c:
	m.G0 = b + 2752
	return
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag == 0 {
		goto s
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
m:
	if F == 0 {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	af = Fn10003(m, b+416)
	a = m.M
	if af == 0 {
		goto j
	}
	goto i
s:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto c
d:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if bb != 0 {
		goto t
	}
	if p == 0 {
		goto u
	}
t:
	Fn10117(m)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	Fn9116(m, b+544, b+256)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
u:
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	aa = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aa
	if Q != 72 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(aa))+12))
	if ay == 0 {
		goto w
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	Fn10157(m, b+544, b+176, 111680, 4810992)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bG
	R = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	Fn9870(m, b+640, b+160, b+144, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == 0 {
		goto x
	}
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto c
p:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	Fn9207(m, b+544, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+552))
	w = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ar) < 3 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(as) <= 2 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+at)+16))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(P+-1) {
		goto z
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		j = u
		o = w
		k = d
		goto e
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(y)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn9424(m, b+544, b+64, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+544))
	t = a1
	v = bF
	goto k
q:
	if h&4398046511104 == 0 {
		goto A
	}
	B = b + 544
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+544))
	s = aZ
	X = bE
B:
	if base.I32_wrap_i64(s) != 0 {
		t = s
		v = X
		goto k
	}
	goto b
A:
	s = int64(uint64(h)>>43) & 255
	X = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto B
f:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	goto g
y:
	if i&4398046511104 != 0 {
		C = b + 512
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
z:
	if P == 0 {
		j = u
		o = w
		k = d
		goto e
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	au = Fn10003(m, b+272)
	a = m.M
	if au != 0 {
		goto d
	}
	j = u
	o = w
	k = d
	goto e
v:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	Fn10157(m, b+576, b+240, 111680, 6273096)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	Fn9870(m, b+544, b+224, b+208, b+192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto l
w:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	l = Fn10049(m, aB, 72)
	a = m.M
	n = g + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn10109(m, l, D, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn9301(m, b+640, b+96, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto l
x:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto c
}
func Fn6908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, h, c, N, O, P, Q, R, S, T, U, V int32
	var k, e, W, l, X, Y, Z, aa, ab, n, f, ac, o, ad, ae, af int32
	var i, j, p, q, ag, ah, ai, aj, r, g, ak, s, al, am, an int32
	var d, ao, ap, aq, ar, t, as, at, au, av, aw, ax, ay, u, az, aA int64
	var aB, aC, v, aD, w, x, y, aE, aF, aG, aH, aI, z, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, A, aU, aV, aW, aX, aY, B, aZ int64
	var a0, a1, a2, a3, C, a4, a5, a6, a7, a8, a9, ba, D, bb, bc, bd int64
	var E, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var F, bp, G, H, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB float64
	var bC, bD, bE, bF float64
	I = m.G0
	b = I - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(J-(b+704)) < 131073 {
		goto d
	}
	Fn8678(m, b+704)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	Fn10157(m, b+672, b+416, 3152, 5618112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	ar = *(*int64)(unsafe.Add(a, uint32(b)+672))
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = F
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	as = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	Fn10157(m, b+640, b+400, 721928, 5618184)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	Fn10157(m, b+624, b+384, 473728, 5618256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	Fn9886(m, b+512, b+368, b+352)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(u+-1) {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+512))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto c
	}
b:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	m.G0 = b + 2752
	return
a:
	return
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	Fn10157(m, b+496, b+320, 710344, 5618328)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aD
	if base.I32_wrap_i64(v) != 72 {
		goto f
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+672))
	S = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bq))+12))
	if S == 0 {
		goto g
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	Fn10157(m, b+608, b+192, 111680, 5618400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = br
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	Fn10157(m, b+496, b+176, 473728, 5618472)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+496))
	bt = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	k = 4
	Fn9120(m, b+544, k)
	a = m.M
	bu = *(*float64)(unsafe.Add(a, uint32(b)+544))
	e = h + base.I32_trunc_sat_f64_u(bu)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bs
	W = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694544596221296640
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aH)
	bv = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bv
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bt
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	if l != 0 {
		goto h
	}
	X = Fn10115(m, 757248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(X)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn9394(m, b+496, b+160, 2503032, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
i:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn9870(m, b+496, b+128, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aT
	goto b
e:
	if u == 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	Q = Fn10003(m, b+336)
	a = m.M
	if Q != 0 {
		goto b
	}
	goto c
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	Fn10157(m, b+560, b+304, 111680, 6309168)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bB = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	Fn10157(m, b+496, b+288, 473728, 6309240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+496))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	r = 4
	Fn9120(m, b+528, r)
	a = m.M
	bF = *(*float64)(unsafe.Add(a, uint32(b)+528))
	g = h + base.I32_trunc_sat_f64_u(bF)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bd)
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bC
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694544596221296640
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bE
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = bD
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	if s != 0 {
		goto j
	}
	al = Fn10115(m, 908888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(al)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	Fn9394(m, b+496, b+272, 5618616, b+256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
k:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	Fn9870(m, b+656, b+240, b+224, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = F
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	Fn10157(m, b+592, b+80, 473728, 5618544)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	bx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	by = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	n = 4
	Fn9120(m, b+560, n)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+560))
	f = h + base.I32_trunc_sat_f64_u(bz)
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aY)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = by
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694544596221296640
	bA = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bA
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bx
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	if o != 0 {
		goto l
	}
	ad = Fn10115(m, 757296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ad)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	Fn9394(m, b+496, b+64, 2503104, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
m:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	i = Fn10049(m, af, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	p = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + p
	q = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	Fn10109(m, i, q, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn9301(m, b+496, b+p, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(l)
	goto i
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto m
j:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto k
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, y, c, d, ao, e, o, ap, z, A, B, aq, C int32
	var ar, as, at, au, D, f, av, g, p, aw, E, F, G, ax, ay, az int32
	var aA, H, h, aB, i, q, aC, I, J, K, aD, aE, L, j, aF, k int32
	var r, aG, N, O, P, aH, aI, Q, l, aJ, n, s, aK, R, S, T int32
	var aL, aM, aN, aO int32
	var U, aP, aQ, aR, aS, aT, aU, V, W, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, X, a5, a6, a7, a8, a9, ba, bb, bc, t, u, Y, Z int64
	var bd, be, bf, bg, v, bh, bi, bj, bk, bl, bm, bn, bo, bp, w, x int64
	var aa, ab, bq, br, bs, bt, bu, bv, ac, ad, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, ae, af, bI, bJ, bK, bL, bM, bN, ag int64
	var bO, bP, ah, ai, bQ, bR, aj, ak, bS, bT, bU, bV, bW, bX float64
	al = m.G0
	b = al - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(am-(b+512)) < 131073 {
		goto d
	}
	Fn8678(m, b+512)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aQ
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto l
	}
	d = y
m:
	if d == 0 {
		e = y
		goto n
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ao
n:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[48])))
	if int32(uint32(o)>>16) != e {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	z = c + ap
	A = o & 65535
	B = A << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	bP = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bP
o:
	V = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	C = 368
	Fn10157(m, b+448, b+C, C, 3936624)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	Fn9870(m, b+432, b+352, b+336, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	Fn10157(m, b+496, b+304, 128088, 3936696)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(X+-1) {
		goto p
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto f
	}
b:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	Fn10157(m, b+432, b+208, 368, 3936840)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	bh = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bh
	if 1 < uint64(v+-1) {
		goto q
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto g
	}
c:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	Q = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bA == 7 {
		goto r
	}
	l = Q
s:
	if l == 0 {
		n = Q
		goto t
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aJ
t:
	if n == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[49])))
	if int32(uint32(s)>>16) != n {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + aK
	S = s & 65535
	T = S << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
	bX = *(*float64)(unsafe.Add(a, uint32(R+T+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bX
u:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	Fn10157(m, b+432, b+48, 127912, 3937128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	bI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	Fn9870(m, b+432, b+32, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aO == 0 {
		goto v
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
w:
	m.G0 = b + 2560
	return
a:
	return
l:
	d = base.I32_trunc_sat_f64_u(bO)
	goto m
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	Fn9162(m, b+432, b+384, 443768, 3936552)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
f:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	D = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto x
	}
	f = D
y:
	if f == 0 {
		g = D
		goto z
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = av
z:
	if g == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[50])))
	if int32(uint32(p)>>16) != g {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	E = c + aw
	F = p & 65535
	G = F << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	bR = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bR
A:
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	Y = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Fn9870(m, b+432, b+256, b+240, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
p:
	if X == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	au = Fn10003(m, b+288)
	a = m.M
	if au == 0 {
		goto b
	}
	goto f
x:
	f = base.I32_trunc_sat_f64_u(bQ)
	goto y
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	Fn9162(m, b+432, b+272, 444056, 3936768)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto A
g:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	H = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto B
	}
	h = H
C:
	if h == 0 {
		i = H
		goto D
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aB
D:
	if i == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[51])))
	if int32(uint32(q)>>16) != i {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aC
	J = q & 65535
	K = J << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	bT = *(*float64)(unsafe.Add(a, uint32(I+K+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bT
E:
	w = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	aa = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn9870(m, b+432, b+160, b+144, b+128)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	L = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bs == 7 {
		goto F
	}
	j = L
G:
	if j == 0 {
		k = L
		goto H
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aF
H:
	if k == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[52])))
	if int32(uint32(r)>>16) != k {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + aG
	O = r & 65535
	P = O << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bV = *(*float64)(unsafe.Add(a, uint32(N+P+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bV
I:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	Fn9881(m, b+432, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
q:
	if v == 0 {
		goto c
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	aA = Fn10003(m, b+192)
	a = m.M
	if aA == 0 {
		goto c
	}
	goto g
B:
	h = base.I32_trunc_sat_f64_u(bS)
	goto C
j:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	Fn9162(m, b+432, b+176, 444056, 3936912)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto E
F:
	j = base.I32_trunc_sat_f64_u(bU)
	goto G
k:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	Fn9162(m, b+432, b+112, 444040, 3936984)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto I
r:
	l = base.I32_trunc_sat_f64_u(bW)
	goto s
h:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	Fn9162(m, b+432, b+64, 443768, 3937056)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto u
v:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto w
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, b, ah, ai, aj, ak, r, e, f, al, g, l, am, s, t, u int32
	var an, ao, ap, d, v, aq, ar, as, at, au, av, w, h, aw, i, n int32
	var ax, x, y, z, ay, A, j, az, k, o, aA, B, C, D, aB, aC int32
	var aD, aE, aF, aG int32
	var c, E, aH, aI, F, aJ, aK, aL, aM, aN, aO, aP, aQ, p, q, G int64
	var H, aR, aS, I, aT, aU, J, aV, aW, aX, K, L, aY, aZ, a0, a1 int64
	var a2, a3, N, a4, a5, O, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, P, Q, bn, bo, bp, bq, R, S, br int64
	var bs, bt, bu, T, bv, bw, bx, by, bz, bA, U int64
	var V, W, X, Y, bB, bC, Z, aa, bD, ab, ac, ad, bE, bF, bG, bH float64
	var ae, af float64
	ag = m.G0
	b = ag - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ah-(b+640)) < 131073 {
		goto g
	}
	Fn8678(m, b+640)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	c = 0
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
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(E+-1) {
		goto l
	}
	V = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto h
	}
d:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aM
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto m
	}
	f = r
n:
	if f == 0 {
		g = r
		goto o
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = al
o:
	if g == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[53])))
	if int32(uint32(l)>>16) != g {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	s = e + am
	t = l & 65535
	u = t << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	bC = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bC
p:
	p = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	G = 4637722453773123584
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	Fn9870(m, b+496, b+384, b+368, b+352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(I+-1) {
		goto q
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto b
	}
c:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2688
	return
a:
	return
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	v = d + l1
	bD = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bD
	J = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	Fn10157(m, b+592, b+320, 376, 3586488)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	Fn8763(m, b+464, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	L = 4688557274371719168
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	Fn9218(m, b+576, b+288, b+272, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	Fn10157(m, b+560, b+240, 135424, 3586560)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(N+-1) {
		goto s
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto e
	}
t:
	ad = float64(1024)
u:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ad
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn9924(m, b+512, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	w = 0
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto v
	}
	h = w
w:
	if h == 0 {
		i = w
		goto x
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aw
x:
	if i == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[54])))
	if int32(uint32(n)>>16) != i {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	x = d + ax
	y = n & 65535
	z = y << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	bF = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bF
y:
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	A = 0
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bn == 7 {
		goto z
	}
	j = A
A:
	if j == 0 {
		k = A
		goto B
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = az
B:
	if k == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[55])))
	if int32(uint32(o)>>16) != k {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	B = d + aA
	C = o & 65535
	D = C << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bo
	bH = *(*float64)(unsafe.Add(a, uint32(B+D+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bH
C:
	R = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	br = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	Fn9870(m, b+528, b+80, b+64, b+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(T+-1) {
		goto D
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+528))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto f
	}
	goto c
h:
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(F+-1) {
		goto E
	}
	X = *(*float64)(unsafe.Add(a, uint32(l5)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
	goto b
l:
	if E == 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	aj = Fn10003(m, b+432)
	a = m.M
	if aj == 0 {
		goto d
	}
	goto h
E:
	if F == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	ak = Fn10003(m, b+416)
	a = m.M
	if ak == 0 {
		goto b
	}
	goto d
m:
	f = base.I32_trunc_sat_f64_u(bB)
	goto n
i:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	Fn9162(m, b+512, b+400, 267832, 3586416)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto p
q:
	if I == 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	ap = Fn10003(m, b+336)
	a = m.M
	if ap != 0 {
		goto c
	}
	goto b
e:
	ad = float64(8331)
	goto u
s:
	if N == 0 {
		goto e
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	au = Fn10003(m, b+224)
	a = m.M
	if au != 0 {
		goto t
	}
	goto e
v:
	h = base.I32_trunc_sat_f64_u(bE)
	goto w
j:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn9162(m, b+512, b+112, 305904, 3586632)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto y
z:
	j = base.I32_trunc_sat_f64_u(bG)
	goto A
k:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	Fn9162(m, b+512, b+96, 304496, 3586704)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto C
f:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE == 0 {
		goto r
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn9166(m, b+624, b+16, 127936, b, 3586776, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
D:
	if T == 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	aD = Fn10003(m, b+32)
	a = m.M
	if aD == 0 {
		goto c
	}
	goto f
	goto f
}
func Fn8023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, am, z, c, e, an, f, q, ao, A, B, C, ap, aq int32
	var ar, D, g, as, h, r, at, E, F, G, au, av, aw, ax, H, i int32
	var ay, j, s, az, I, J, K, aA, aB, L, k, aC, l, t, aD, N int32
	var O, P, aE, aF, aG, aH int32
	var Q, aI, aJ, aK, aL, aM, aN, R, S, aO, aP, T, U, V, W, X int64
	var aQ, u, n, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, v int64
	var w, o, Y, Z, a3, a4, a5, a6, a7, a8, a9, ba, aa, bb, bc, bd int64
	var be, bf, bg, bh, bi, x, y, ab, ac, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, ad, ae, p, af, ag, bv, bw, bx, by, bz, bA int64
	var ah int64
	var bB, bC, d, bD, bE, ai, aj, bF, bG, bH, bI float64
	ak = m.G0
	b = ak - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(al-(b+608)) < 131073 {
		goto d
	}
	Fn8678(m, b+608)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aJ
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aK == 7 {
		goto k
	}
	e = z
l:
	if e == 0 {
		f = z
		goto m
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = an
m:
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[56])))
	if int32(uint32(q)>>16) != f {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + ao
	B = q & 65535
	C = B << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	bC = *(*float64)(unsafe.Add(a, uint32(A+C+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bC
n:
	R = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	Fn10157(m, b+544, b+352, 136208, 3838272)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	d = *(*float64)(unsafe.Add(a, uint32(b)+544))
	U = *(*int64)(unsafe.Add(a, uint32(b)+552))
	V = U + -1
	if 3 < uint64(V) {
		goto b
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	W = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(W) {
		goto p
	}
	X = W
q:
	u = X
f:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = -2234207627640831
	n = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	aR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	Fn9895(m, b+528, b+336, b+320, b+304, 6, b+464)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	D = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto r
	}
	g = D
s:
	if g == 0 {
		h = D
		goto t
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = as
t:
	if h == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[57])))
	if int32(uint32(r)>>16) != h {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + at
	F = r & 65535
	G = F << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	bE = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bE
u:
	v = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	Fn9933(m, b+528, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	Fn10157(m, b+592, b+192, 128088, 3838416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(aa+-1) {
		goto v
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto h
	}
c:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	L = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bn == 7 {
		goto w
	}
	k = L
x:
	if k == 0 {
		l = L
		goto y
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aC
y:
	if l == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[58])))
	if int32(uint32(t)>>16) != l {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aD
	O = t & 65535
	P = O << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bI = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bI
z:
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	Fn10157(m, b+528, b+80, 127912, 3838632)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn9933(m, b+528, b+64, b+48, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == 0 {
		goto A
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
B:
	m.G0 = b + 2656
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bB)
	goto l
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	Fn9162(m, b+528, b+368, 444960, 3838200)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto n
b:
	u = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
o:
	if base.F64_ge(d, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	aQ = Fn9997(m, d)
	a = m.M
	u = aQ
	goto f
p:
	X = 9221120237041090560
	goto q
r:
	g = base.I32_trunc_sat_f64_u(bD)
	goto s
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	Fn9162(m, b+528, b+288, 443768, 3838344)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto u
h:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = be
	H = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf == 7 {
		goto D
	}
	i = H
E:
	if i == 0 {
		j = H
		goto F
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ay
F:
	if j == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[59])))
	if int32(uint32(s)>>16) != j {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + az
	J = s & 65535
	K = J << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	bG = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bG
G:
	x = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	ab = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	Fn9870(m, b+528, b+144, b+128, b+112)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
v:
	if aa == 0 {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	ax = Fn10003(m, b+176)
	a = m.M
	if ax == 0 {
		goto c
	}
	goto h
D:
	i = base.I32_trunc_sat_f64_u(bF)
	goto E
j:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	Fn9162(m, b+528, b+160, 444056, 3838488)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto G
w:
	k = base.I32_trunc_sat_f64_u(bH)
	goto x
i:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	Fn9162(m, b+528, b+96, 443768, 3838560)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto z
A:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto B
}
func Fn8356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, d, k, A, e, B, C, D, E, f, F, l, G int32
	var H, I, J, K, L, N, O, P, Q int32
	var c, n, o, R, S, T, U, g, V, W, X, Y, p, Z, aa, h int64
	var q, r, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, i int64
	var ao, ap, aq, ar, as, at, au, s, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, j, aO, aP, aQ, aR int64
	var aS, aT, aU int64
	var aV, aW, t, u, aX, aY, aZ, v, w float64
	x = m.G0
	b = x - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(y-(b+784)) < 131073 {
		goto d
	}
	Fn8678(m, b+784)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	k = d + l1
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	e = d + A
	n = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	aV = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	o = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))))
	aW = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	Fn9876(m, b+736, b+496, b+480, b+464, b+448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	X = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	Fn9870(m, b+592, b+432, b+416, b+400)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(p+-1) {
		goto i
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+592))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	f = d + E
	aX = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aX
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	aY = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aY
	ab = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	Fn9876(m, b+688, b+368, b+352, b+336, b+320)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if l == 81 {
		goto j
	}
	if l != 72 {
		goto k
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	G = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aZ))+12))
	if G == 0 {
		goto l
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	Fn10157(m, b+640, b+160, 296120, 6045648)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn9870(m, b+656, b+144, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
m:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
g:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
n:
	m.G0 = b + 2832
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto n
i:
	if p == 0 {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	D = Fn10003(m, b+384)
	a = m.M
	if D == 0 {
		goto f
	}
	goto e
h:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aS
	goto g
b:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	aO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	Fn9626(m, b+656, b+208, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
k:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	Fn10157(m, b+624, b+48, 296120, 6321840)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn9870(m, b+672, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
j:
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	Fn8778(m, b+528, b+304)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(s+-1) {
		goto o
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+528))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto c
	}
	goto b
l:
	an = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	ao = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn8725(m, b+656, b+96, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
c:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	Fn10157(m, b+640, b+272, 296120, 6045720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	Fn9870(m, b+656, b+256, b+240, b+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
o:
	if s == 0 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	K = Fn10003(m, b+288)
	a = m.M
	if K == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, e, d, O, P, Q, R, r, s, S, f, t, T int32
	var g, h, U, V, u, v, W, X, Y, Z, aa, ab, ac, i, j, w int32
	var ad, ae, af, ag int32
	var c, ah, ai, aj, o, x, ak, al, am, an, ao, ap, y, aq, ar, as int64
	var at, au, p, av, aw, ax, ay, az, aA, aB, aC, aD, z, aE, aF, aG int64
	var aH, aI, k, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, q, A, l, aS int64
	var aT, aU, aV, B, aW, aX, aY, C, D, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, E, a7, a8, a9, ba, bb, bc, bd, be, bf, F, G, bg, bh, bi int64
	var bj, bk, bl, n, bm, bn, bo, bp, bq, br, bs, bt, H int64
	var bu, I, bv, bw, bx, by, J, bz float64
	K = m.G0
	b = K - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(L-(b+944)) < 131073 {
		goto b
	}
	Fn8678(m, b+944)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	bu = *(*float64)(unsafe.Add(a, uint32(d)+232))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bu
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aj
	I = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = I
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	bv = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	Fn9876(m, b+848, b+624, b+608, b+592, b+576)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if P != 72 {
		goto c
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Q = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bw))+12))
	if Q == 0 {
		goto d
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	Fn10157(m, b+784, b+496, 111680, 6128448)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	s = Fn10106(m, r, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+s))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(s)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	aq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	Fn9870(m, b+816, b+480, b+464, b+448)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aB
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	aL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	Fn9933(m, b+688, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bx
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aR
	by = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = by
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q
	J = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = J
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	aS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	aV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	Fn9876(m, b+688, b+304, b+288, b+272, b+256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	aW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aW
	if base.I32_wrap_i64(B) != 72 {
		goto g
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Z = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bz))+12))
	if Z == 0 {
		goto h
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	Fn10157(m, b+688, b+176, 111680, 6128520)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	Fn9870(m, b+688, b+160, b+144, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a4
i:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bd
j:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	bm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn9933(m, b+688, b+64, b+48, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
		*(*int64)(unsafe.Add(a, uint32(l0))) = H
		m.G0 = b + 2992
		return
	}
a:
	return
c:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	Fn10157(m, b+768, b+560, 111680, 6324936)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = 0
	v = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+v))) = u
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(v)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	aE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	Fn9870(m, b+832, b+544, b+528, b+512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
d:
	f = 0
	t = Fn10106(m, f, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+t))) = f
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(t)
	T = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	g = Fn10049(m, T, 72)
	a = m.M
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	Fn10109(m, g, f, b+432)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	ax = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	Fn9301(m, b+816, b+416, b+400)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
g:
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	Fn10157(m, b+688, b+240, 111680, 6325008)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	Fn9870(m, b+688, b+224, b+208, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bl
	goto j
h:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	i = Fn10049(m, ac, 72)
	a = m.M
	j = e + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	Fn10109(m, i, w, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(i)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn9301(m, b+688, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bb
	goto i
}
func Fn8855(m *base.Module, l0 int32) {
	a := m.M
	var cD, e, aN, b, n, aO, C, aP, cE, aQ, aR, aS, o, D, aT, aU int32
	var cF, aV, aW, aX, aY, p, cG, aZ, q, E, f, cH, cI, cJ, cK, cL int32
	var cM, cN, i, a0, a1, cO, a2, a3, F, cP, a4, cQ, a5, a6, a7, a8 int32
	var G, cR, H, a9, I, ba, cS, J, K, bb, bc, L, j, bd, be, N int32
	var O, P, Q, R, bf, bg, cT, S, T, bh, bi, U, V, W, X, bj int32
	var bk, cU, Y, bl, r, bm, Z, aa, ab, bn, bo, cV, bp, c, d, ac int32
	var s, cW, bq, ad, ae, af, ag, ah, br, bs, bt, bu, bv, bw, bx, cX int32
	var by, bz, t, bA, cY, bB, k, bC, bD, ai, u, bE, aj, v, bF, ak int32
	var al, bG, am, an, ao, bH, cZ, ap, aq, w, bI, ar, as, at, au, bJ int32
	var bK, c0, av, bL, bM, bN, aw, ax, ay, bO, bP, c1, bQ, bR, g, az int32
	var bS, x, c2, bT, c3, bU, bV, bW, bX, y, bY, z, c4, c5, bZ, b0 int32
	var c6, c7, c8, b1, b2, b3, c9, b4, da, b5, b6, b7, aA, b8, aB, b9 int32
	var db, ca, aC, aD, l, cb, cc, dc, aE, aF, cd, ce, dd, aG, cf, cg int32
	var A, ch, aH, ci, de, aI, aJ, df, dg, dh, h, cj, ck, cl, cm, aK int32
	var aL, cn, co, cp, cq, cr, cs, di, ct, cu, B, cv, cw, cx, cy, cz int32
	var cA int32
	var dj, dk, dl, aM, dm, cB, dn, do float64
	var dp, dq, cC int64
	_, _, _, _ = cO, cW, cX, di
	cD = m.G0
	e = cD - 16
	m.G0 = e
	dj = *(*float64)(unsafe.Add(a, _consts[68]))
	if base.F64_ne(dj, float64(0)) != 0 {
	} else {
		aN = 0
		*(*int32)(unsafe.Add(a, _consts[69])) = 7652
		b = *(*int32)(unsafe.Add(a, _consts[0]))
		n = 7653
		aO = aN
		C = aN
		for {
			aP = int32(*(*int8)(unsafe.Add(a, uint32(b+n+-1))))
			cE = 0
			*(*int32)(unsafe.Add(a, _consts[69])) = n
			aQ = n + 1
			aR = int32(int64(aP&127<<(uint(C)%32)) | int64(aO))
			if aP < cE {
				n = aQ
				aO = aR
				C = C + 7
				continue
			}
			break
			break
		}
		aS = 0
		o = aQ
		D = aS
		aT = aS
		for {
			aU = int32(*(*int8)(unsafe.Add(a, uint32(b+o+-1))))
			cF = 0
			*(*int32)(unsafe.Add(a, _consts[69])) = o
			aV = int32(int64(aU&127<<(uint(D)%32)) | int64(aT))
			if aU < cF {
				o = o + 1
				D = D + 7
				aT = aV
				continue
			}
			break
			break
		}
		aW = aR << 9
		aX = aV << 2
		aY = aW + aX
		p = aY + 9472
		if uint32(p) < 8193 {
			aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aY+9479)>>3))+uint32(_consts[70]))))
			q = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[71]))))
			E = aZ * 12
			f = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
			cH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
			if uint32(cH) <= uint32(f) {
				cN = Fn10019(m, q, 0)
				a = m.M
				i = cN
			} else {
				*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72]))) = f + q
				cI = 0
				cJ = *(*int32)(unsafe.Add(a, _consts[74]))
				cK = 254
				*(*uint8)(unsafe.Add(a, uint32(cJ+int32(uint32(f)>>4)))) = uint8(cK)
				if q == cI {
					i = f
				} else {
					cL = 0
					cM = *(*int32)(unsafe.Add(a, _consts[0]))
					base.MemoryFill(m, cM+f, cL, q)
					i = f
				}
			}
		} else {
			cG = Fn10019(m, p, 0)
			a = m.M
			i = cG
		}
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
		a0 = 2147483647
		if uint32(i) < uint32(a0) {
			a1 = i
		} else {
			a1 = a0
		}
		*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(a1)
		cO = 0
		dp = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, _consts[68])) = dp
		dq = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, _consts[75])) = dq
		dk = *(*float64)(unsafe.Add(a, _consts[68]))
		a2 = base.I32_trunc_sat_f64_u(dk)
		a3 = 2147483647
		if uint32(a2) < uint32(a3) {
			F = a2
		} else {
			F = a3
		}
		if p == 0 {
		} else {
			base.MemoryFill(m, b+F, int32(0), p)
		}
		cP = 0
		a4 = aW + F + 1280
		*(*int32)(unsafe.Add(a, _consts[76])) = a4
		*(*int32)(unsafe.Add(a, _consts[77])) = a4 + aX
		cQ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
		a5 = Fn10049(m, cQ, cP)
		a = m.M
		a6 = 2147483647
		if uint32(a5) < uint32(a6) {
			a7 = a5
		} else {
			a7 = a6
		}
		a8 = b + a7
		G = 0
		base.MemoryFill(m, a8, G, int32(72))
		cR = *(*int32)(unsafe.Add(a, _consts[69]))
		H = cR
		a9 = G
		I = G
		for {
			ba = int32(*(*int8)(unsafe.Add(a, uint32(b+H))))
			cS = 0
			J = H + 1
			*(*int32)(unsafe.Add(a, _consts[69])) = J
			K = int32(int64(ba&127<<(uint(I)%32)) | int64(a9))
			if ba < cS {
				H = J
				a9 = K
				I = I + 7
				continue
			}
			break
			break
		}
		bb = 1
		if K < bb {
			b5 = J
			b6 = bb
		} else {
			bc = b + 2
			L = K
			j = 1
			bd = 0
			for {
				be = 0
				N = *(*int32)(unsafe.Add(a, _consts[69]))
				O = N
				P = bc + N
				Q = be
				R = N + 3
				bf = be
				for {
					bg = int32(*(*int8)(unsafe.Add(a, uint32(b+O))))
					cT = 0
					S = 1
					T = O + S
					*(*int32)(unsafe.Add(a, _consts[69])) = T
					bh = int32(int64(bg&127<<(uint(Q)%32)) | int64(bf))
					if bg < cT {
						O = T
						P = P + S
						Q = Q + 7
						R = R + S
						bf = bh
						continue
					}
					break
					break
				}
				bi = 0
				U = T
				V = bi
				W = P
				X = R
				bj = bi
				for {
					bk = int32(*(*int8)(unsafe.Add(a, uint32(b+U))))
					cU = 0
					Y = 1
					bl = U + Y
					*(*int32)(unsafe.Add(a, _consts[69])) = bl
					r = int32(int64(bk&127<<(uint(V)%32)) | int64(bj))
					if bk < cU {
						U = bl
						V = V + 7
						W = W + Y
						X = X + Y
						bj = r
						continue
					}
					break
					break
				}
				bm = 0
				Z = bm
				aa = W
				ab = X
				bn = bm
				for {
					bo = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
					cV = 0
					*(*int32)(unsafe.Add(a, _consts[69])) = ab
					bp = 1
					c = int32(int64(bo&127<<(uint(Z)%32)) | int64(bn))
					if bo < cV {
						Z = Z + 7
						aa = aa + bp
						ab = ab + bp
						bn = c
						continue
					}
					break
					break
				}
				d = r >> 2
				ac = c + 1
				s = bh + bd
				cW = base.B2i32(c < 0)
				if c < 0 {
				} else {
					bq = 8
					ad = 2
					dl = *(*float64)(unsafe.Add(a, _consts[68]))
					ae = s << 1
					af = j
					ag = b + j<<(uint(ad)%32)
					ah = s
					br = ac
					aM = dl
					for {
						bs = base.I32_trunc_sat_f64_u(aM)
						bt = 2147483647
						if uint32(bs) < uint32(bt) {
							bu = bs
						} else {
							bu = bt
						}
						bv = b + bu
						bw = bv + ah>>8
						bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
						if bx != 0 {
							bA = bx
							cB = aM
						} else {
							cX = 0
							by = *(*int32)(unsafe.Add(a, _consts[79]))
							bz = by + 1
							if bz < by {
								t = 2147483647
							} else {
								t = bz
							}
							*(*int32)(unsafe.Add(a, _consts[79])) = t
							*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(t)
							dm = *(*float64)(unsafe.Add(a, _consts[68]))
							bA = t
							cB = dm
						}
						cY = *(*int32)(unsafe.Add(a, _consts[76]))
						*(*int32)(unsafe.Add(a, uint32(ag+cY))) = d<<10 | r<<(uint(bq)%32)&768 + 1024
						*(*uint16)(unsafe.Add(a, uint32(bv+bA<<9+ae&510+768))) = uint16(af)
						bB = br + -1
						if bB != 0 {
							ae = ae + 2
							af = af + (d + ad)
							ag = ag + (d<<(uint(ad)%32) + bq)
							ah = ah + 1
							br = bB
							aM = cB
							continue
						}
						break
						break
					}
				}
				if d < 0 {
				} else {
					k = 0
					for {
						bC = a8 + k<<2
						bD = *(*int32)(unsafe.Add(a, uint32(bC)))
						if c < 0 {
							bT = bD
						} else {
							ai = 0
							u = ai
							bE = ai
							aj = bD
							v = ai
							for {
								if v < 1 {
									bF = 0
									ak = *(*int32)(unsafe.Add(a, _consts[69]))
									al = ak
									bG = bF
									am = bF
									an = bc + ak
									ao = ak + 3
									for {
										bH = int32(*(*int8)(unsafe.Add(a, uint32(b+al))))
										cZ = 0
										ap = 1
										aq = al + ap
										*(*int32)(unsafe.Add(a, _consts[69])) = aq
										w = int32(int64(bH&127<<(uint(am)%32)) | int64(bG))
										if bH < cZ {
											al = aq
											bG = w
											am = am + 7
											an = an + ap
											ao = ao + ap
											continue
										}
										break
										break
									}
									if w != 1 {
										g = w - base.B2i32(0 < w)
										az = v
									} else {
										bI = 0
										ar = aq
										as = bI
										at = an
										au = ao
										bJ = bI
										for {
											bK = int32(*(*int8)(unsafe.Add(a, uint32(b+ar))))
											c0 = 0
											av = 1
											bL = ar + av
											*(*int32)(unsafe.Add(a, _consts[69])) = bL
											bM = int32(int64(bK&127<<(uint(as)%32)) | int64(bJ))
											if bK < c0 {
												ar = bL
												as = as + 7
												at = at + av
												au = au + av
												bJ = bM
												continue
											}
											break
											break
										}
										bN = 0
										aw = bN
										ax = at
										ay = au
										bO = bN
										for {
											bP = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
											c1 = 0
											*(*int32)(unsafe.Add(a, _consts[69])) = ay
											bQ = 1
											bR = int32(int64(bP&127<<(uint(aw)%32)) | int64(bO))
											if bP < c1 {
												aw = aw + 7
												ax = ax + bQ
												ay = ay + bQ
												bO = bR
												continue
											}
											break
											break
										}
										g = bM
										az = bR + 2
									}
								} else {
									g = bE
									az = v + -1
								}
								if g&1 == 0 {
									x = g>>1 + aj
								} else {
									bS = 1
									x = aj - (g+bS)>>(uint(bS)%32)
								}
								c2 = *(*int32)(unsafe.Add(a, _consts[76]))
								*(*int32)(unsafe.Add(a, uint32(b+c2+(k+j+u*(d+2))<<2)+4)) = x
								if u != c {
									u = u + 1
									bE = g
									aj = x
									v = az
									continue
								}
								break
								break
							}
							bT = x
						}
						*(*int32)(unsafe.Add(a, uint32(bC))) = bT
						if k != d {
							k = k + 1
							continue
						}
						break
						break
					}
				}
				if r&3 != 0 {
				} else {
					if c < 0 {
					} else {
						c3 = 0
						dn = *(*float64)(unsafe.Add(a, _consts[68]))
						bU = base.I32_trunc_sat_f64_u(dn)
						bV = 2147483647
						if uint32(bU) < uint32(bV) {
							bW = bU
						} else {
							bW = bV
						}
						bX = b + bW
						y = c3
						for {
							bY = *(*int32)(unsafe.Add(a, _consts[76]))
							z = y + s
							if 196607 < z {
								bZ = bY
							} else {
								c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bX+z>>8))))
								c5 = int32(*(*uint16)(unsafe.Add(a, uint32(bX+768+c4<<9+z<<1&510))))
								bZ = c5<<2 + bY
							}
							b0 = b + bZ
							c6 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
							c7 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
							c8 = *(*int32)(unsafe.Add(a, _consts[77]))
							b1 = c6*3 + c7*67
							for {
								b2 = b1 & 2047
								b3 = b + c8 + b2<<2
								c9 = *(*int32)(unsafe.Add(a, uint32(b3)))
								if c9 != 0 {
									b1 = b2 + 1
									continue
								}
								break
								break
							}
							*(*int32)(unsafe.Add(a, uint32(b3))) = z
							if y != c {
								y = y + 1
								continue
							}
							break
							break
						}
					}
				}
				b4 = ac*(d+2) + j
				if 1 < L {
					L = L + -1
					j = b4
					bd = ac + s
					continue
				}
				break
				break
			}
			da = *(*int32)(unsafe.Add(a, _consts[69]))
			b5 = da
			b6 = b4
		}
		b7 = 0
		aA = b5
		b8 = b7
		aB = b7
		for {
			b9 = int32(*(*int8)(unsafe.Add(a, uint32(b+aA))))
			db = 0
			ca = aA + 1
			*(*int32)(unsafe.Add(a, _consts[69])) = ca
			aC = int32(int64(b9&127<<(uint(aB)%32)) | int64(b8))
			if b9 < db {
				aA = ca
				b8 = aC
				aB = aB + 7
				continue
			}
			break
			break
		}
		if aC < 1 {
		} else {
			aD = aC
			l = b6
			cb = 0
			for {
				cc = 0
				dc = *(*int32)(unsafe.Add(a, _consts[69]))
				aE = dc
				aF = cc
				cd = cc
				for {
					ce = int32(*(*int8)(unsafe.Add(a, uint32(b+aE))))
					dd = 0
					aG = aE + 1
					*(*int32)(unsafe.Add(a, _consts[69])) = aG
					cf = int32(int64(ce&127<<(uint(aF)%32)) | int64(cd))
					if ce < dd {
						aE = aG
						aF = aF + 7
						cd = cf
						continue
					}
					break
					break
				}
				cg = 0
				A = aG
				ch = cg
				aH = cg
				for {
					ci = int32(*(*int8)(unsafe.Add(a, uint32(b+A))))
					de = 0
					aI = A + 1
					*(*int32)(unsafe.Add(a, _consts[69])) = aI
					aJ = int32(int64(ci&127<<(uint(aH)%32)) | int64(ch))
					if ci < de {
						A = aI
						ch = aJ
						aH = aH + 7
						continue
					}
					break
					break
				}
				df = int32(*(*uint8)(unsafe.Add(a, uint32(b+aI))))
				dg = 0
				cA = 2
				*(*int32)(unsafe.Add(a, _consts[69])) = A + cA
				dh = *(*int32)(unsafe.Add(a, _consts[76]))
				*(*int32)(unsafe.Add(a, uint32(b+dh+l<<(uint(cA)%32)))) = df | 512
				h = cf + cb
				if aJ < dg {
					cx = h
				} else {
					cj = aJ + h
					if h < cj {
						ck = cj
					} else {
						ck = h
					}
					cl = 1
					cm = ck + cl
					aK = h << (uint(cl) % 32)
					aL = h
					for {
						do = *(*float64)(unsafe.Add(a, _consts[68]))
						cn = base.I32_trunc_sat_f64_u(do)
						co = 2147483647
						if uint32(cn) < uint32(co) {
							cp = cn
						} else {
							cp = co
						}
						cq = b + cp
						cr = cq + aL>>8
						cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
						if cs != 0 {
							cv = cs
						} else {
							di = 0
							ct = *(*int32)(unsafe.Add(a, _consts[79]))
							cu = ct + 1
							if cu < ct {
								B = 2147483647
							} else {
								B = cu
							}
							*(*int32)(unsafe.Add(a, _consts[79])) = B
							*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(B)
							cv = B
						}
						*(*uint16)(unsafe.Add(a, uint32(cq+cv<<9+aK&510+768))) = uint16(l)
						cw = aL + 1
						if cm != cw {
							aK = aK + 2
							aL = cw
							continue
						}
						break
						break
					}
					cx = cm
				}
				cy = l + 1
				if cy < l {
					cz = 2147483647
				} else {
					cz = cy
				}
				if 1 < aD {
					aD = aD + -1
					l = cz
					cb = cx
					continue
				}
				break
				break
			}
		}
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
	m.G0 = e + 16
	return
}
func Fn9359(m *base.Module) int32 {
	b := m.M
	var al, a, f, am, an, ao, c, e, g, h, i, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, j int32
	var k, l, n, o, p, d, aH, q, r, s, t, aI, aJ, u, v, w int64
	var x, aK, aL, y, z, A, B, aM, aN, C, D, E, F, aO, aP, G int64
	var H, I, J, aQ, aR, K, L, N, O, aS, aT, P, Q, R, S, aU int64
	var aV, T, U, V, W, aW, aX, X, Y, Z, aa, aY, aZ, ab, ac, ad int64
	var ae, a0, a1, af, ag, a2, a3, a4, a5, ah, ai, a6, a7, a8, a9, aj int64
	var ak, ba, bb, bc, bd int64
	_ = aC
	al = m.G0
	a = al - 1152
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[80]))
	if f != 0 {
		j = f
		goto b
	}
	am = 0
	an = *(*int32)(unsafe.Add(b, _consts[0]))
	ao = int32(*(*uint8)(unsafe.Add(b, _consts[81])))
	c = Fn10049(m, ao, 7)
	b = m.M
	e = an + c
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = am
	*(*int64)(unsafe.Add(b, uint32(e))) = 281474978283520
	g = c + 16
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(b, _consts[80])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(c)
	k = 4678197675814813696
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = k
	l = 4680849697861009408
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = p
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = d
	Fn9341(m, a+1072, a+672, a+656, a+640, a+624, 3)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = 4678206471907835904
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = r
	s = 4680848048593567744
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = t
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aJ
	Fn9338(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	u = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = v
	w = 4680847498837753856
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aL
	Fn9338(m, a+1072, a+560, a+544, a+528, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = z
	A = 4680849148105195520
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = B
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aN
	Fn9338(m, a+1072, a+512, a+496, a+480, 10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 4679383499105370112
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = D
	E = 4680845849570312192
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = F
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aP
	Fn9338(m, a+1072, a+464, a+448, a+432, 10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = 4679384598616997888
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = H
	I = 4680845299814498304
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = J
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aR
	Fn9338(m, a+1072, a+416, a+400, a+384, 10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = 4679358760093745152
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = L
	N = 4680846949081939968
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aT
	Fn9338(m, a+1072, a+368, a+352, a+336, 10)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	P = 4678213068977602560
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = Q
	R = 4680848598349381632
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = S
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aV
	Fn9338(m, a+1072, a+320, a+304, a+288, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = 4679241662105387008
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = U
	V = 4680850797372637184
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = W
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aX
	Fn9338(m, a+1072, a+272, a+256, a+240, 10)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	X = 4679242761617014784
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Y
	Z = 4680846399326126080
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aZ
	Fn9338(m, a+1072, a+224, a+208, a+192, 10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ab = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ac
	ad = 4680850247616823296
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ae
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a1
	Fn9338(m, a+1072, a+176, a+160, a+144, 10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	af = 4680844750058684416
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = af
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ag
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a3
	a4 = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a4
	a5 = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a5
	Fn9338(m, a+1072, a+128, a+112, a+96, 10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = 4635329916471083008
	aB = *(*int32)(unsafe.Add(b, _consts[84]))
	if aB != 0 {
		goto e
	}
	aC = Fn9358(m)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ah
	ai = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ai
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ah
	Fn9338(m, a+1072, a+80, a+64, a+48, 10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aj = 4676865067721949184
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ak
	*(*int64)(unsafe.Add(b, uint32(a))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ak
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	bc = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bc
	bd = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bd
	Fn9338(m, a+1072, a+32, a+16, a, 2)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(b, _consts[80]))
	j = aG
b:
	m.G0 = a + 1152
	return j
c:
	i = g
	goto d
a:
	return 0
}
func Fn9646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, R, S, l, g, T, U, V, W, X, Y, h, Z int32
	var aa, ab, ac, ad, n, i, ae, af, j, ag, ah, ai, aj, ak, c, k int32
	var al, am, an, ao int32
	var d, ap, aq, ar, as, o, p, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, r, aO, aP int64
	var s, aQ, aR, t, u, aS, aT, v, aU, aV, w, aW, aX, x, aY, aZ int64
	var y, a0, a1, a2, a3, a4, a5, z, e, A, B, a6, a7, a8, a9, ba int64
	var bb, C, D, bc, bd, be, bf, E, bg, bh, F, G, f, H, I, bi int64
	var bj, bk, bl int64
	var bm, J, K, L, N, bn, bo, bp, bq, br, bs, bt float64
	O = m.G0
	b = O - 4992
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(P-(b+880)) < 131073 {
		goto g
	}
	Fn8678(m, b+880)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	d = 0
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
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	Fn9878(m, b+864, b+544, b+528)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if S != 0 {
		goto h
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(bm) != 0 {
		goto h
	}
	J = *(*float64)(unsafe.Add(a, uint32(l5)))
	o = *(*int64)(unsafe.Add(a, _consts[87]))
	K = *(*float64)(unsafe.Add(a, _consts[88]))
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if p != 1 {
		goto m
	}
	if o != 1 {
		c = l5
		goto b
	}
	if base.F64_eq(J, K) != 0 {
		goto c
	}
	c = l5
b:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	m.G0 = b + 4992
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k < 6 {
		goto d
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bt) == 0) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	D = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn9293(m, b+848, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
n:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	bg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	F = 4697652400196943872
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn9233(m, b+832, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	I = 4680773281802878976
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	Fn9122(m, b+736, b+64, b+48, b+32, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	Fn10015(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if base.I32_trunc_sat_f64_u(J) == base.I32_trunc_sat_f64_u(K) {
		goto c
	}
	c = l5
	goto b
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	X = Fn10129(m, b+512, 1141256, 7)
	a = m.M
	if X == 0 {
		goto p
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(q+-1) {
		goto q
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	N = float64(0)
	h = base.F64_gt(L, N) | base.F64_lt(L, N)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(h)
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aa != 0 {
		goto j
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bn) != 0 {
		goto j
	}
	c = b + 864
	goto b
m:
	l = base.I32_wrap_i64(o)
	g = base.I32_wrap_i64(p)
	if g&-129 != 67 {
		goto s
	}
	if l&-129 == 67 {
		goto t
	}
s:
	if g != l {
		c = l5
		goto b
	}
	if g != 4 {
		goto o
	}
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	T = 0
	av = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	U = Fn10146(m, b+192, b+176)
	a = m.M
	if U == T {
		goto c
	}
	c = l5
	goto b
t:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	V = 0
	az = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	W = Fn10130(m, b+160, b+144)
	a = m.M
	if W == V {
		c = l5
		goto b
	}
	goto c
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	Fn9672(m, b+2944, b+480)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aI
	goto r
q:
	if base.B2i32(q == 0) != 0 {
		h = 0
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	Y = Fn10003(m, b+496)
	a = m.M
	h = Y
	goto i
j:
	if 33030144 <= uint32(b+2944) {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ab-(b+2944)) < 131073 {
		goto k
	}
	Fn8678(m, b+2944)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	Fn9674(m, b+2928, b+464, b+448)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = b + 864
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if aN != 1 {
		c = n
		goto b
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.F64_ne(bo, float64(-1)) != 0 {
		c = n
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if i < 6 {
		goto e
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bp) == 0) != 0 {
		goto e
	}
	if i|128 == 195 {
		goto e
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	aO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	s = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	Fn9293(m, b+848, b+432, b+416)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
u:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	u = 4697652537635897344
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	Fn9233(m, b+832, b+400, b+384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if j < 6 {
		goto f
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bq) == 0) != 0 {
		goto f
	}
	if j|128 == 195 {
		goto f
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	aU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	w = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	Fn9293(m, b+816, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
v:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	aY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	y = 4697652606355374080
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	Fn9233(m, b+800, b+336, b+320)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if a0 != 1 {
		goto l
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a1 != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	br = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(br, bs)
w:
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	B = 4680773281802878976
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	Fn9122(m, b+608, b+272, b+256, b+240, b+224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	Fn10015(m, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aR
	goto u
f:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aX
	goto v
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	Fn9558(m, b+784, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto w
d:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bf
	goto n
}
