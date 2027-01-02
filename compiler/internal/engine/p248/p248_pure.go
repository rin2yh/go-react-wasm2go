package p248

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p247"
	"unsafe"
)

func Fn239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, e, q, f, h, Q, r, R, S, T, U, V, W int32
	var X, Y, d, s, t, Z, aa, ab, ac, ad, ae, af, ag, u, ah, ai int32
	var aj, ak, al, v, g, w, am, an, ao, ap, aq, ar, as int32
	var c, x, at, au, av, y, z, aw, ax, ay, az, l, i, j, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, A, k, aK, B, aL, aM, n, aN int64
	var aO, aP, aQ, aR, aS, aT, C, D, o, p, E, F, aU, aV, G, aW int64
	var aX, aY, aZ, a0, a1, H, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, I, bd, be, bf, bg, bh, bi, bj, J int64
	var bk, bl, bm, K, L, bn, bo, bp, bq float64
	N = m.G0
	b = N - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(O-(b+672)) < 131073 {
		goto c
	}
	Fn8678(m, b+672)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	e = Fn10114(m, l1, 3)
	a = m.M
	q = 2
	Fn9120(m, b+640, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+640))
	h = f + base.I32_trunc_sat_f64_u(bk)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	if r != 0 {
		goto e
	}
	R = Fn10115(m, 585552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(R)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	at = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	Fn9394(m, b+656, b+432, 2342760, b+416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	z = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	Fn9304(m, b+656, b+400, b+384, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = l
	if base.I32_wrap_i64(i) == 0 {
		goto g
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	Fn9166(m, b+608, b+352, 585576, b+336, 4503840, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if V == 0 {
		goto h
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	Fn9166(m, b+592, b+320, 97168, b+304, 4503912, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if X == 0 {
		goto i
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	Fn9166(m, b+496, b+288, 6328, b+272, 4503984, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	d = f + e
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(s)
	t = f + s
	A = int64(*(*uint8)(unsafe.Add(a, uint32(t)+880)))
	bl = *(*float64)(unsafe.Add(a, uint32(t)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	Fn9881(m, b+496, b+256, b+240)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+496))
	B = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bm
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	aL = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn10157(m, b+656, b+224, 585592, 4504056)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aN
	if 1 < uint64(n+-1) {
		goto k
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+656))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto b
	}
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn10157(m, b+496, b+176, 123720, 4504200)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	E = 4693277683948191744
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	Fn9870(m, b+496, b+160, b+144, b+128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+496))
	G = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bn
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	af = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4676634170280116224
	Fn10056(m, e)
	a = m.M
	ag = 0
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = Fn10113(m, u+5059, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai == ag {
		goto m
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	Fn9166(m, b+496, b+112, 585576, b+96, 4504920, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a1
	ak = Fn10113(m, u+5060, e)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ak)
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9166(m, b+496, b+80, 97168, b+64, 4505064, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a8
	v = 2
	Fn9120(m, b+496, v)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ba
	bo = *(*float64)(unsafe.Add(a, uint32(b)+624))
	g = f + base.I32_trunc_sat_f64_u(bo)
	bp = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bp
	bb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bb)
	bq = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bq
	bc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bc)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	if w != 0 {
		goto n
	}
	am = Fn10115(m, 585920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(am)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	Fn9394(m, b+496, b+48, 2342832, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn9166(m, b+496, b+16, 6328, b, 4505136, 1)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		m.G0 = b + 2720
		return
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto f
m:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	Fn10157(m, b+624, b+192, 48336, 4504128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aT
	goto d
k:
	if n == 0 {
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	ab = Fn10003(m, b+208)
	a = m.M
	if ab != 0 {
		goto d
	}
	goto b
n:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(w)
	goto o
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, ac, d, h, c, ad, ae, af, i, ag, ah int32
	var ai, j, aj, ak, al, k, am, an, ao, l, n, ap, aq, ar, o, p int32
	var as, at, au, av, aw, q, ax, ay, az, r, aA, aB, aC, aD int32
	var e, s, aE, aF, t, u, aG, aH, aI, aJ, v, aK, aL, w, x, aM int64
	var aN, y, z, aO, aP, A, B, aQ, aR, C, D, aS, aT, E, F, aU int64
	var aV, G, H, aW, aX, I, J, aY, aZ, K, L, a0, a1, N, O, a2 int64
	var a3, P, Q, R, a4, f, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, S, T, bj, bk int64
	var U, V, bl, bm, g, W, bn float64
	X = m.G0
	b = X - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Y-(b+800)) < 131073 {
		goto f
	}
	Fn8678(m, b+800)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(s+-1) {
		goto g
	}
	U = *(*float64)(unsafe.Add(a, uint32(l4)))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto e
	}
h:
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	Fn10157(m, b+784, b+496, 97528, 2640840)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+784))
	c = h + base.I32_trunc_sat_f64_u(bl)
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ad + -17 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	case 8:
		goto n
	}
a:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto o
	}
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2848
	return
d:
	return
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto p
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if s == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	aa = Fn10003(m, b+512)
	a = m.M
	if aa != 0 {
		goto h
	}
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(Q == 0) == 0 {
		goto q
	}
	g = float64(1)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	W = float64(0)
	if base.F64_gt(g, W)|base.F64_lt(g, W) != 0 {
		goto s
	}
	r = h + l1
	bn = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bn
	R = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn10157(m, b+752, b+160, 6328, 2640912)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	Fn9876(m, b+544, b+144, b+128, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bc
s:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto t
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
u:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	P = 4681670483291144192
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	az = Fn10130(m, b+320, b+304)
	a = m.M
	if az == 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto v
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = av
w:
	switch q&65535 + -84 {
	case 0:
		goto x
	default:
		goto a
	case 2:
		goto y
	}
l:
	if d != 195 {
		goto z
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = aq
A:
	p = o & 65535
	if p == 83 {
		goto B
	}
	if p != 78 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	E = 4681821116384149504
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	as = Fn10130(m, b+352, b+336)
	a = m.M
	if as == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto C
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = an
D:
	n = l & 65535
	if n == 69 {
		goto u
	}
	if n != 77 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	C = 4681806272977174528
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	ap = Fn10130(m, b+288, b+272)
	a = m.M
	if ap == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto E
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = ak
F:
	if k != 78 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	aO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	A = 4681813419802755072
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	am = Fn10130(m, b+256, b+240)
	a = m.M
	if am == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto G
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = ah
H:
	if j != 66 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	y = 4681525897512091648
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	aj = Fn10130(m, b+224, b+208)
	a = m.M
	if aj == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto I
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = ae
J:
	if i != 65 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	aK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	w = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	ag = Fn10130(m, b+192, b+176)
	a = m.M
	if ag == 0 {
		goto a
	}
	goto b
I:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = af
	goto J
G:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = ai
	goto H
E:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = al
	goto F
C:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ao
	goto D
z:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = ar
	goto A
B:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = F
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	G = 4681824414919032832
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	at = Fn10130(m, b+416, b+400)
	a = m.M
	if at != 0 {
		goto b
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	I = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	au = Fn10130(m, b+384, b+368)
	a = m.M
	if au == 0 {
		goto a
	}
	goto b
v:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aw
	goto w
y:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	N = 4681859049535307776
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	ay = Fn10130(m, b+480, b+464)
	a = m.M
	if ay != 0 {
		goto b
	}
	goto a
x:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	aY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	K = 4681857400267866112
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	ax = Fn10130(m, b+448, b+432)
	a = m.M
	if ax == 0 {
		goto a
	}
	goto b
q:
	bm = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(Q == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bm) == 0))
	goto r
t:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, w, c, k, aj, l, p, ak, x, y, z, al, am int32
	var A, n, B, C, q, D, i, r, E, an, ao, F, ap, aq, ar, as int32
	var at, o, s, au, G, H, I, av, J, K, f, L, t, aw, ax, ay int32
	var N, az, aA, aB, aC, aD, aE, aF, aG, O, P int32
	var d, aH, aI, aJ, aK, Q, R, aL, g, aM, u, S, aN, aO, j, aP int64
	var aQ, aR, aS, T, U, aT, aU, aV, aW, V, aX, aY, aZ, a0, a1, W int64
	var a2, h, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, X, Y, bl, Z, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, v, bv, bw, bx int64
	var by, bz, bA, bB, bC, aa, bD, e, ab, ac, bE, bF, ad, ae, af float64
	ag = m.G0
	b = ag - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ah-(b+464)) < 131073 {
		goto h
	}
	Fn8678(m, b+464)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH == 7 {
		goto p
	}
	k = w
q:
	if k == 0 {
		l = w
		goto r
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aj
r:
	if l == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(p)>>16) != l {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	x = c + ak
	y = p & 65535
	z = y << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	bz = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bz
s:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	Fn9551(m, b+368, b+288)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+368))
	A = base.I32_trunc_sat_f64_u(bA)
	n = c + A
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B < 1 {
		goto j
	}
	C = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto t
	}
	q = C
u:
	D = c + q
	i = C
	r = c
	E = B
v:
	if uint32(E) <= uint32(i) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(an) <= uint32(i) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(r+ao)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto w
	}
	j = 1
	e = base.F64_reinterpret_i64(g)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn10157(m, b+400, b+256, 435008, 4067160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	Fn9870(m, b+336, b+240, b+224, b+208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(V+-1) {
		goto x
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto b
	}
y:
	if q != 0 {
		goto z
	}
	o = 0
A:
	if o == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+4067232+o<<2&28)))
	if int32(uint32(s)>>16) != o {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(D)+12))
	G = c + au
	H = s & 65535
	I = H << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	bE = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bE
B:
	W = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	J = base.I32_wrap_i64(W)
	if J != 72 {
		goto C
	}
	if j != 1 {
		goto d
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(e)
D:
	if 2147483646 < uint32(f) {
		goto n
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto n
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	L = base.I32_trunc_sat_f64_u(bF)
	t = c + L
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aw) <= uint32(f) {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(ax) <= uint32(f) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+ay+f<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	bl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	if base.I32_wrap_i64(Y) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(L)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	Fn9424(m, b+384, b+64, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
F:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
g:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	Fn10157(m, b+416, b+48, 139696, 4067304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	aE = Fn10129(m, b+32, 132904, 5)
	a = m.M
	if aE == 0 {
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	Fn10157(m, b+368, b+16, 431160, 4067376)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	bv = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	if 1 < uint64(v+-1) {
		goto G
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto b
	}
o:
	af = float64(1)
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 2512
	return
a:
	return
p:
	k = base.I32_trunc_sat_f64_u(by)
	goto q
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	Fn9162(m, b+368, b+304, 430656, 4067088)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto s
j:
	af = float64(0)
	goto H
t:
	q = base.I32_trunc_sat_f64_u(bB)
	goto u
c:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(A)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	Fn9424(m, b+368, b+272, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+368))
	j = aO
	e = bD
	goto k
w:
	if g&4398046511104 == 0 {
		goto I
	}
	F = b + 368
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+368))
	u = aM
	aa = bC
J:
	if base.I32_wrap_i64(u) != 0 {
		j = u
		e = aa
		goto k
	}
	goto c
I:
	u = int64(uint64(g)>>43) & 255
	aa = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto J
b:
	O = i + 1
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if O < P {
		i = O
		r = r + 8
		E = P
		goto v
	}
	goto j
x:
	if V == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	as = Fn10003(m, b+192)
	a = m.M
	if as == 0 {
		goto b
	}
	goto y
z:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	o = at
	goto A
l:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	Fn9162(m, b+368, b+176, 430656, 4067232)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto B
e:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	goto f
d:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	Fn9878(m, b+368, b+128, b+112)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	goto g
C:
	if J&-129 != 67 {
		goto d
	}
	if j != 1 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	Fn9060(m, b+368, b+160, b+144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	goto g
m:
	if base.F64_gt(e, float64(0)) != 0 {
		goto K
	}
	K = 0
L:
	f = K
	goto D
K:
	K = -1
	goto L
n:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn9878(m, b+368, b+96, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	goto g
E:
	if h&4398046511104 != 0 {
		N = b + 368
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
G:
	if v == 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	aG = Fn10003(m, b)
	a = m.M
	if aG == 0 {
		goto b
	}
	goto o
	goto o
}
func Fn1245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, ar, z, c, f, as, g, s, at, A, B, C, au, av int32
	var aw, D, h, ax, i, t, ay, E, F, G, az, aA, aB, H, j, aC int32
	var k, u, aD, I, J, K, aE, aF, aG, aH, L, l, aI, n, v, aJ int32
	var N, O, P, aK, aL, Q, o, aM, p, w, aN, R, S, T, aO, aP int32
	var aQ, U, V, x, q, aR, aS, aT, aU, e, W, aV, r, aW int32
	var d, aX, aY, aZ, a0, y, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, X, Y, Z, bc, bd, be, bf, bg, bh, aa, ab, bi, bj, bk, bl int64
	var ac, bm, bn, bo, bp, bq, br, ad, ae, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, af, ag, bC, bD, bE, bF, bG, bH, ah, bI, bJ, bK, bL int64
	var bM, ai int64
	var bN, bO, aj, ak, bP, bQ, al, am, bR, bS, an, ao, bT, bU, bV, bW float64
	ap = m.G0
	b = ap - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aq-(b+496)) < 131073 {
		goto e
	}
	Fn8678(m, b+496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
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
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto m
	}
	f = z
n:
	if f == 0 {
		g = z
		goto o
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = as
o:
	if g == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[8])))
	if int32(uint32(s)>>16) != g {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + at
	B = s & 65535
	C = B << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	bO = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bO
p:
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	if 1 < uint64(y+-1) {
		goto q
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto c
	}
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2544
	return
a:
	return
m:
	f = base.I32_trunc_sat_f64_u(bN)
	goto n
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	Fn9162(m, b+384, b+352, 264104, 3064704)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
c:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	Fn10157(m, b+480, b+320, 45288, 3064776)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	D = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto r
	}
	h = D
s:
	if h == 0 {
		i = D
		goto t
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ax
t:
	if i == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[9])))
	if int32(uint32(t)>>16) != i {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + ay
	F = t & 65535
	G = F << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a9
	bQ = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bQ
u:
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Fn10157(m, b+448, b+288, 124552, 3064920)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(Z+-1) {
		goto v
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+448))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto h
	}
b:
	Q = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if by == 7 {
		goto w
	}
	o = Q
x:
	if o == 0 {
		p = Q
		goto y
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aM
y:
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[10])))
	if int32(uint32(w)>>16) != p {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	R = c + aN
	S = w & 65535
	T = S << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	bW = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bW
z:
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn10157(m, b+384, b+80, 263288, 3065280)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
	aQ = 2
	U = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[12]))))
	x = U * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	if uint32(aR) <= uint32(q) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13]))) = q + V
	aS = *(*int32)(unsafe.Add(a, _consts[15]))
	aT = 72
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(q)>>4)))) = uint8(aT)
	e = q
B:
	W = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aV + e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	Fn10109(m, e, 0, b+64)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn10109(m, e, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(e)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	bI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	Fn9901(m, b+384, b+32, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
q:
	if y == 0 {
		goto c
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a3
	av = Fn10003(m, b+336)
	a = m.M
	if av != 0 {
		goto d
	}
	goto c
r:
	h = base.I32_trunc_sat_f64_u(bP)
	goto s
g:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	Fn9162(m, b+384, b+304, 245536, 3064848)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto u
h:
	H = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if be == 7 {
		goto C
	}
	j = H
D:
	if j == 0 {
		k = H
		goto E
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aC
E:
	if k == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[16])))
	if int32(uint32(u)>>16) != k {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + aD
	J = u & 65535
	K = J << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bS = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bS
F:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	Fn10157(m, b+416, b+240, 263288, 3065064)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn9886(m, b+368, b+224, b+208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(ac+-1) {
		goto G
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto b
	}
k:
	L = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == 7 {
		goto H
	}
	l = L
I:
	if l == 0 {
		n = L
		goto J
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aI
J:
	if n == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[17])))
	if int32(uint32(v)>>16) != n {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + aJ
	O = v & 65535
	P = O << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	bU = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bU
K:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	Fn9876(m, b+384, b+160, b+144, b+128, b+112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
v:
	if Z == 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	aB = Fn10003(m, b+272)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto h
C:
	j = base.I32_trunc_sat_f64_u(bR)
	goto D
j:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	Fn9162(m, b+384, b+256, 245536, 3064992)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto F
G:
	if ac == 0 {
		goto k
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	aH = Fn10003(m, b+192)
	a = m.M
	if aH != 0 {
		goto b
	}
	goto k
H:
	l = base.I32_trunc_sat_f64_u(bT)
	goto I
l:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	Fn9162(m, b+384, b+176, 245448, 3065136)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto K
w:
	o = base.I32_trunc_sat_f64_u(bV)
	goto x
i:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	Fn9162(m, b+384, b+96, 245536, 3065208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
A:
	aU = Fn10019(m, V, 72)
	a = m.M
	e = aU
	goto B
}
func Fn1699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, v, ah, ai, w, aj, e, x, f, ak, g, o, al int32
	var y, z, A, am, an, c, B, h, ao, i, p, ap, C, D, E, aq int32
	var ar, as, F, j, at, k, q, au, G, H, I, av, aw, r, ax, ay int32
	var az, J, l, aA, n, s, aB, K, L, N, aC, aD, aE, aF int32
	var d, O, aG, aH, aI, aJ, aK, aL, aM, aN, t, u, P, Q, aO, aP int64
	var aQ, aR, aS, aT, R, S, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, T, ba, bb, bc, bd, U, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, V, bz, bA, W, bB, bC, bD, bE, bF, bG, bH int64
	var X, Y, bI, bJ, bK, bL, bM, bN, Z, aa, bO, bP, ab, ac, ad float64
	ae = m.G0
	b = ae - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(af-(b+544)) < 131073 {
		goto d
	}
	Fn8678(m, b+544)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(O+-1) {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		e = v
		goto e
	}
	c = v
c:
	B = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 7 {
		goto l
	}
	h = B
m:
	if h == 0 {
		i = B
		goto n
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ao
n:
	if i == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[18])))
	if int32(uint32(p)>>16) != i {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + ap
	D = p & 65535
	E = D << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	bL = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bL
o:
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	Fn9881(m, b+480, b+288, b+272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	Fn9907(m, b+416, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	F = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto p
	}
	j = F
q:
	if j == 0 {
		k = F
		goto r
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = at
r:
	if k == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(q)>>16) != k {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + au
	H = q & 65535
	I = H << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	bN = *(*float64)(unsafe.Add(a, uint32(G+I+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bN
s:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(T+-1) {
		goto t
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = float64(0)
	r = base.F64_gt(Z, aa) | base.F64_lt(Z, aa) ^ 1
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(r)
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	Fn9924(m, b+432, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ay == 0 {
		goto u
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	Fn9166(m, b+416, b+112, 130952, b+96, 3351192, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	J = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto v
	}
	l = J
w:
	if l == 0 {
		n = J
		goto x
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aA
x:
	if n == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[20])))
	if int32(uint32(s)>>16) != n {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aB
	L = s & 65535
	N = L << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	bP = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bP
y:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(V+-1) {
		goto z
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l3)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto b
	}
A:
	ad = float64(101816)
B:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		m.G0 = b + 2592
		return
	}
a:
	return
e:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aJ
	x = 0
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK == 7 {
		goto C
	}
	f = x
D:
	if f == 0 {
		g = x
		goto E
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = ak
E:
	if g == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(o)>>16) != g {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	y = e + al
	z = o & 65535
	A = z << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	bJ = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bJ
F:
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	P = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	Fn9870(m, b+416, b+352, b+336, b+320)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = e
	goto c
k:
	if O == 0 {
		ah = *(*int32)(unsafe.Add(a, _consts[0]))
		c = ah
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	ai = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = Fn10003(m, b+384)
	a = m.M
	if aj == ai {
		c = w
		goto c
	}
	e = w
	goto e
C:
	f = base.I32_trunc_sat_f64_u(bI)
	goto D
j:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	Fn9162(m, b+416, b+368, 265360, 3350976)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto F
l:
	h = base.I32_trunc_sat_f64_u(bK)
	goto m
f:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	Fn9162(m, b+416, b+304, 244960, 3351048)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
p:
	j = base.I32_trunc_sat_f64_u(bM)
	goto q
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	Fn9162(m, b+416, b+240, 291952, 3351120)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto s
t:
	if base.B2i32(T == 0) != 0 {
		r = 1
		goto h
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	aw = Fn10003(m, b+224)
	a = m.M
	r = base.B2i32(aw == 0)
	goto h
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	l = base.I32_trunc_sat_f64_u(bO)
	goto w
i:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	Fn9162(m, b+416, b+80, 245008, 3351264)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto y
b:
	ad = float64(97696)
	goto B
z:
	if V == 0 {
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	aD = Fn10003(m, b+64)
	a = m.M
	if aD != 0 {
		goto A
	}
	goto b
	goto b
}
func Fn1867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ae, b, af, ag, ah, k, g, l, ai, c, u, aj, ak, al, am, an int32
	var ao, ap, h, n, aq, d, v, ar, as, at, au, w, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF int32
	var e, x, aG, aH, aI, aJ, aK, y, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var z, A, B, C, aT, p, o, D, E, F, aU, q, G, H, aV, aW int64
	var I, aX, aY, aZ, a0, a1, J, a2, a3, a4, a5, a6, a7, K, L, a8 int64
	var a9, N, O, P, Q, ba, r, R, S, T, bb, s, U, V, bc, bd int64
	var be, bf, W, X, bg, bh, bi, bj, t, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, Y, Z, i, f, bF, bG, aa, ab, j, ac, ad float64
	ae = m.G0
	b = ae - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(af-(b+608)) < 131073 {
		goto g
	}
	Fn8678(m, b+608)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ah + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	bD = *(*float64)(unsafe.Add(a, uint32(k)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aG
	g = b + 496
	l = b + 416
	ai = m.G0
	c = ai - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if u == 6 {
		goto s
	}
	if u != 33 {
		goto t
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aI
	Fn8721(m, c+32, c+16)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aK
	Fn8779(m, g, c)
	a = m.M
h:
	m.G0 = c + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(y+-1) {
		goto u
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+496))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(bE))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[22]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(al)>>4) & 1)
	goto h
t:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto h
i:
	Fn9120(m, b+560, 8)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	Fn10157(m, b+544, b+384, 376, 4216416)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	Fn9306(m, b+480, b+368, b+352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto b
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto v
	}
	B = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(B) {
		goto w
	}
	C = B
x:
	p = C
k:
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	f = *(*float64)(unsafe.Add(a, uint32(l6)))
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	D = o + -1
	if 3 < uint64(D) {
		goto c
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto y
	}
	E = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(E) {
		goto z
	}
	F = E
A:
	q = F
l:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	Fn9895(m, b+592, b+336, b+320, b+304, 2, b+464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	bF = *(*float64)(unsafe.Add(a, uint32(k)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	h = b + 448
	n = b + 288
	aq = m.G0
	d = aq - 48
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if v == 6 {
		goto B
	}
	if v != 33 {
		goto C
	}
	aY = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aZ
	Fn8721(m, d+32, d+16)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a1
	Fn8779(m, h, d)
	a = m.M
m:
	m.G0 = d + 48
	J = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(J+-1) {
		goto D
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto n
	}
o:
	Fn10017(m, 42, 243456)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if y == 0 {
		goto j
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	am = Fn10003(m, b+400)
	a = m.M
	if am == 0 {
		goto j
	}
	goto i
b:
	p = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto k
v:
	if base.F64_ge(i, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
E:
	aT = Fn9997(m, i)
	a = m.M
	p = aT
	goto k
w:
	C = 9221120237041090560
	goto x
c:
	q = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
F:
	aU = Fn9997(m, f)
	a = m.M
	q = aU
	goto l
z:
	F = 9221120237041090560
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(n)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(bG))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[22]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(at)>>4) & 1)
	goto m
C:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto m
n:
	w = b + 480
	Fn9120(m, w, 8)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	Fn10157(m, w, b+256, 376, 4216488)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = L
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn9306(m, b+480, b+240, b+224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	O = N + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto G
	}
	P = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(P) {
		goto H
	}
	Q = P
I:
	r = Q
p:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	R = o + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	S = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(S) {
		goto K
	}
	T = S
L:
	s = T
q:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	U = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn9895(m, b+528, b+208, b+192, b+176, 2, b+432)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	Fn10157(m, b+576, b+160, 468088, 4216560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn9870(m, b+480, b+144, b+128, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	if 1 < uint64(t+-1) {
		goto M
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto f
	}
r:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto N
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn10004(m, l0, b+16, b)
	a = m.M
O:
	m.G0 = b + 2656
	return
D:
	if J == 0 {
		goto o
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	au = Fn10003(m, b+272)
	a = m.M
	if au == 0 {
		goto o
	}
	goto n
d:
	r = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto p
G:
	if base.F64_ge(j, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
P:
	ba = Fn9997(m, j)
	a = m.M
	r = ba
	goto p
H:
	Q = 9221120237041090560
	goto I
e:
	s = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
J:
	if base.F64_ge(f, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
Q:
	bb = Fn9997(m, f)
	a = m.M
	s = bb
	goto q
K:
	T = 9221120237041090560
	goto L
f:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	Fn10157(m, b+512, b+80, 468184, 4216632)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	Fn9870(m, b+480, b+64, b+48, b+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	goto r
M:
	if t == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	aA = Fn10003(m, b+96)
	a = m.M
	if aA != 0 {
		goto r
	}
	goto f
N:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto O
}
func Fn2347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, X, Y, x, Z, aa, ab, y, ac, ad, z, ae, af, ag, ah, A int64
	var i, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, B, au, av int64
	var aw, C, ax, ay, D, az, aA, aB, aC, j, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, n, E, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, F int64
	var a6, b, G, d, o, e, a7, H, I, a8, a9, ba, bb, bc, p, bd int32
	var J, be, bf, bg, q, bh, k, bi, bj, r, bk, bl, bm, f, bn, bo int32
	var g, K, bp, bq, L, br, bs, bt, bu, bv, s, bw, N, bx, by, bz int32
	var l, bA, bB, bC, bD, bE, t, u, O, bF, P, bG, v, w, h, bH int32
	var Q, bI, R, S, bJ, bK int32
	var bL, T, U, bM, bN, bO, bP, V, W, bQ, bR, bS, bT float64
	_ = bj
	c = 0
	a6 = m.G0
	b = a6 - 656
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	G = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if G != 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	e = d + o
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(d+a7)))
	I = d + H
	bL = *(*float64)(unsafe.Add(a, uint32(I)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	X = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(H)
	x = int64(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	Fn10157(m, b+576, b+176, 758112, 5645040)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn10157(m, b+560, b+160, 45304, 5645112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(y+-1) {
		goto j
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+560))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto e
	}
f:
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	t = d
	u = o
	O = e + 8
	n = aV
k:
	bS = *(*float64)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bS
	bF = *(*int32)(unsafe.Add(a, uint32(t+u)))
	P = t + bF
	bT = *(*float64)(unsafe.Add(a, uint32(P)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	E = int64(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	Fn9044(m, b+432, b+32, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = a1
	v = 2
	w = u
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = v
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = a3
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = w
	h = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if h == 0 {
		goto b
	}
	bH = 0
	Q = *(*int32)(unsafe.Add(a, _consts[24]))
	if Q == bH {
		goto b
	}
	if uint32(h) < uint32(Q) {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, _consts[25]))
	R = int32(uint32(h) >> 5)
	S = bI + R&134217472 + R&224
	a4 = *(*int64)(unsafe.Add(a, uint32(S)))
	a5 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if a4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(a5^-1) == 0 {
		goto b
	}
l:
	bJ = *(*int32)(unsafe.Add(a, _consts[26]))
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(h)>>9)))) = uint8(bK)
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
h:
	m.G0 = b + 656
	return
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	q = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	switch G + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	bh = m.G0
	k = bh - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(k))) = 33554836
	bi = *(*int32)(unsafe.Add(a, _consts[27]))
	bj = Fn9991(m, bi, 33554854, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(d+bb)))
	p = d + bc
	z = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	J = d + bd
	bM = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[29]))))
	bN = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn10157(m, b+480, b+128, 758112, 5645184)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn10157(m, b+464, b+112, 45304, 5645256)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bO
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	ai = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9876(m, b+432, b+96, b+80, b+64, b+48)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = ao
	v = 1
	w = o
	goto g
j:
	if y == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ba = Fn10003(m, b+144)
	a = m.M
	if ba == 0 {
		goto f
	}
	goto e
c:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aR = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	Fn10015(m, b+368)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	Fn10015(m, b+352)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aN = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	Fn10015(m, b+192)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	l = l1 + 64
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bA != 0 {
		goto p
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bB
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	f = l1 + 64
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bn != 0 {
		goto q
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bo
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	K = g + q
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	bq = *(*int32)(unsafe.Add(a, uint32(g+bp)))
	L = g + bq
	bP = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bP
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	B = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	Fn10157(m, b+576, b+336, 758112, 5645328)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	Fn10157(m, b+560, b+320, 513560, 5645400)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(C+-1) {
		goto s
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+560))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto d
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	r = l1 + 64
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bk != 0 {
		goto r
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bl
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	t = bm
	u = q
	O = r
	n = ar
	goto k
d:
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	bv = *(*int32)(unsafe.Add(a, uint32(g+bu)))
	s = g + bv
	bQ = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bQ
	D = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	N = g + bw
	az = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	bR = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bR
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	Fn10157(m, b+496, b+288, 758112, 5645472)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	Fn10157(m, b+480, b+272, 513560, 5645544)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	Fn9876(m, b+400, b+256, b+240, b+224, b+208)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(f))) = aK
	v = 3
	w = q
	goto g
s:
	if C == 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	bt = Fn10003(m, b+304)
	a = m.M
	if bt == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, k, h, l, e, f, n, J, K, L, o, d, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, i, p, q, ai, aj, ak, al int32
	var c, am, an, r, ao, ap, aq, s, t, ar, as, at, au, av, aw, ax int64
	var ay, u, az, aA, aB, aC, aD, v, aE, aF, aG, aH, aI, w, aJ, aK int64
	var aL, aM, aN, x, aO, aP, aQ, aR, aS, y, aT, aU, aV, aW, aX, z int64
	var aY, aZ, a0, a1, a2, A, a3, a4, a5, a6, a7, B, a8, a9, ba, bb int64
	var bc, C, bd, be, bf, D, g, bg, E, bh, bi, j, bj, F int64
	var bk, bl, bm, bn float64
	G = m.G0
	b = G - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	k = 1
	h = Fn10114(m, l1, k)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	l = 2
	Fn9120(m, b+688, l)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+688))
	f = e + base.I32_trunc_sat_f64_u(bk)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(k)
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if n != 0 {
		goto d
	}
	J = Fn10115(m, 453152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	Fn9394(m, b+480, b+432, 2268096, b+416)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	t = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	at = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	Fn9304(m, b+480, b+400, b+384, b+368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	N = Fn10113(m, d+3431, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(N)
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O == o {
		goto f
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	Fn9166(m, b+704, b+352, 296120, b+336, 4033392, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn10113(m, d+3430, 0)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(Q)
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	Fn9166(m, b+480, b+320, 453176, b+304, 4033536, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aD
	S = Fn10113(m, d+3438, 0)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(S)
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	Fn9166(m, b+480, b+288, 453192, b+272, 4033680, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aI
	U = Fn10113(m, d+3436, 0)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(U)
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	Fn9166(m, b+480, b+256, 453208, b+240, 4033968, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aN
	W = Fn10113(m, d+3434, h)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(W)
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	Fn9166(m, b+480, b+224, 453272, b+208, 4034688, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aS
	Y = Fn10113(m, d+3432, 0)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(Y)
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	Fn9166(m, b+480, b+192, 433000, b+176, 4035048, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aX
	aa = Fn10113(m, d+3433, 0)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aa)
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	Fn9166(m, b+480, b+160, 453328, b+144, 4035552, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	ac = Fn10113(m, d+3442, 0)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ac)
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn9166(m, b+480, b+128, 263400, b+112, 4035840, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	ae = Fn10113(m, d+3439, 0)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ae)
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn9166(m, b+480, b+96, 453424, b+80, 4035984, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bc
	ag = Fn10113(m, d+3440, 0)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ag)
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn9166(m, b+480, b+64, 453440, b+48, 4036128, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	i = e + h
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(p)
	q = e + p
	D = int64(*(*uint8)(unsafe.Add(a, uint32(q)+576)))
	bl = *(*float64)(unsafe.Add(a, uint32(q)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bl
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	Fn9881(m, b+512, b+32, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if E == 0 {
		goto c
	}
	if E != 7 {
		goto g
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto c
	}
g:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn10157(m, b+480, b, 128408, 4036200)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
	bn = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bn
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto h
	}
	Fn10056(m, h)
	a = m.M
h:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2768
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(n)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, o, p, d, q, T, U, V, g, j int32
	var W, X, r, k, Y, Z, i, aa, ab, l, n, ac, e, ad, ae, s int32
	var af, ag, t, f, ah, ai, u, aj, ak, al, am int32
	var c, an, ao, ap, aq, v, w, h, x, ar, as, at, au, av, y, aw int64
	var ax, ay, z, A, az, aA, aB, aC, B, aD, aE, aF, aG, C, D, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, E, F int64
	var G, H, aW, I, aX, aY, aZ, a0, a1, J, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, K, L, bq, br, bs, bt float64
	N = m.G0
	b = N - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(O-(b+768)) < 131073 {
		goto c
	}
	Fn8678(m, b+768)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	Fn9900(m, b+752, b+448, b+432)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if R != 0 {
		goto d
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(bj) != 0 {
		goto d
	}
	v = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	Fn9121(m, b+608, b+144, b+128, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = at
	bl = *(*float64)(unsafe.Add(a, uint32(l7)))
	au = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	o = 3
	Fn9120(m, b+720, o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	d = p + base.I32_trunc_sat_f64_u(bm)
	av = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bk
	bn = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bn
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bl
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	if q != 0 {
		goto e
	}
	T = Fn10115(m, 896544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(T)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	Fn9394(m, b+608, b+96, 2614632, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	az = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn9901(m, b+608, b+64, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto h
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2816
	return
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	j = g + l1
	bo = *(*float64)(unsafe.Add(a, uint32(j)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bo
	B = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
	Fn10157(m, b+608, b+416, 487464, 6127872)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	bp = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bp
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aG
	Fn10157(m, b+704, b+400, 593160, 6127944)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(l5)))
	C = *(*int64)(unsafe.Add(a, uint32(b)+712))
	L = *(*float64)(unsafe.Add(a, uint32(b)+704))
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if D != 1 {
		goto j
	}
	i = base.B2i32(C == 1) & base.F64_eq(K, L)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(i)
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	Fn5507(m, b+672, l1, b+320)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if aR&4294967167 != 67 {
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aT
l:
	E = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4693659077044076544
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H
	l = 3
	Fn10143(m, b+608, l, b+496)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+608))
	n = Fn10106(m, 0, 2)
	a = m.M
	br = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))))
	Fn9120(m, b+640, l)
	a = m.M
	bs = *(*float64)(unsafe.Add(a, uint32(b)+640))
	e = g + base.I32_trunc_sat_f64_u(bs)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ac)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ad)
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = br
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = H
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(l)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if s != 0 {
		goto m
	}
	af = Fn10115(m, 896656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(af)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	Fn9394(m, b+608, b+288, 2614704, b+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	Fn10112(m, n, 0, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+n))) = 1
	t = 3
	Fn9120(m, b+624, t)
	a = m.M
	bt = *(*float64)(unsafe.Add(a, uint32(b)+624))
	f = g + base.I32_trunc_sat_f64_u(bt)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aW)
	ah = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ah)
	ai = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695948810008920064
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bq
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	if u != 0 {
		goto o
	}
	aj = Fn10115(m, 896696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(aj)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9394(m, b+608, b+240, 2614776, b+224)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	Fn9876(m, b+608, b+208, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto f
j:
	r = base.I32_wrap_i64(C)
	k = base.I32_wrap_i64(D)
	if k&-129 != 67 {
		goto q
	}
	if r&-129 == 67 {
		aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
		aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
		Y = Fn10130(m, b+352, b+336)
		a = m.M
		i = Y
		goto b
	}
q:
	if k != r {
		i = 0
		goto b
	}
	if k == 4 {
		aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(b)+712))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
		Z = Fn10146(m, b+384, b+368)
		a = m.M
		i = base.B2i32(Z == 0)
		goto b
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(K) == base.I32_trunc_sat_f64_u(L))
	goto b
k:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	Fn9072(m, b+608, b+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto p
h:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto i
}
func Fn3074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, b, ah, ai, aj, s, ak, al, t, am, c, u, e, an, f, o int32
	var ao, v, w, x, ap, aq, y, g, ar, h, p, as, z, A, B, at int32
	var au, C, i, av, j, q, aw, D, E, F, ax, ay, az, aA, G, k int32
	var aB, l, r, aC, H, I, J, aD, aE, n, K, aF, aG, aH, aI, aJ int32
	var aK, aL int32
	var d, L, N, aM, aN, O, aO, aP, aQ, aR, aS, aT, P, Q, aU, aV int64
	var aW, aX, aY, aZ, R, a0, S, T, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, U, V, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, W, bl int64
	var bm, bn, bo, bp, bq, br, X, bs, Y, Z, aa, ab, bt, bu, bv, bw int64
	var ac, ad, bx, by, bz, bA, bB, bC int64
	var ae, af, bD, bE, bF, bG, bH, bI, bJ, bK, bL float64
	ag = m.G0
	b = ag - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ah-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	L = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	Fn9906(m, b+480, b+384, b+368)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(O+-1) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+480))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		c = s
		goto d
	}
	n = s
b:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	K = n + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	bL = *(*float64)(unsafe.Add(a, uint32(K)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	Fn10157(m, b+448, b+128, 376, 3216120)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn8763(m, b+416, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	ab = 4688568956682764288
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	bt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	Fn9218(m, b+448, b+96, b+80, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		m.G0 = b + 2624
		return
	}
a:
	return
k:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto n
	}
	e = u
o:
	if e == 0 {
		f = u
		goto p
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = an
p:
	if f == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[36])))
	if int32(uint32(o)>>16) != f {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ao
	w = o & 65535
	x = w << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	bE = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bE
q:
	P = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	Fn10157(m, b+528, b+320, 263416, 3215616)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	y = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto r
	}
	g = y
s:
	if g == 0 {
		h = y
		goto t
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ar
t:
	if h == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[37])))
	if int32(uint32(p)>>16) != h {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + as
	A = p & 65535
	B = A << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aX
	bG = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bG
u:
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	if base.I32_wrap_i64(R) == 0 {
		goto m
	}
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn9166(m, b+448, b+288, 263416, b+272, 3215760, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	C = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto v
	}
	i = C
w:
	if i == 0 {
		j = C
		goto x
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = av
x:
	if j == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[38])))
	if int32(uint32(q)>>16) != j {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aw
	E = q & 65535
	F = E << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	bI = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bI
y:
	U = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	Fn9881(m, b+512, b+240, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if az == 0 {
		goto l
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	Fn9166(m, b+496, b+208, 127960, b+192, 3215904, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	G = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bh == 7 {
		goto z
	}
	k = G
A:
	if k == 0 {
		l = G
		goto B
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aB
B:
	if l == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[39])))
	if int32(uint32(r)>>16) != l {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + aC
	I = r & 65535
	J = I << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bi
	bK = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bK
i:
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	bl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	if base.I32_wrap_i64(W) == 0 {
		goto k
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	Fn9166(m, b+448, b+160, 263416, b+144, 3216048, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	n = c
	goto b
j:
	if O == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[0]))
		n = ak
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	al = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	am = Fn10003(m, b+352)
	a = m.M
	if am == al {
		n = t
		goto b
	}
	c = t
	goto d
n:
	e = base.I32_trunc_sat_f64_u(bD)
	goto o
e:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	Fn9162(m, b+448, b+336, 245536, 3215544)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
r:
	g = base.I32_trunc_sat_f64_u(bF)
	goto s
f:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	Fn9162(m, b+448, b+304, 245536, 3215688)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto u
v:
	i = base.I32_trunc_sat_f64_u(bH)
	goto w
g:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	Fn9162(m, b+448, b+256, 277704, 3215832)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto y
z:
	k = base.I32_trunc_sat_f64_u(bJ)
	goto A
h:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	Fn9162(m, b+448, b+176, 245536, 3215976)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, L, g, N, O, P, i, Q, j, k, l, R, S, d int32
	var n, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var c, ah, ai, o, p, e, aj, ak, al, am, an, ao, ap, aq, ar, f int64
	var q, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, r int64
	var s, aG, aH, aI, aJ, t, u, aK, aL, aM, aN, aO, aP, v, aQ, aR int64
	var aS, aT, aU, aV, w, x, aW, aX, aY, aZ, a0, a1, y, z, a2, a3 int64
	var a4, a5, A, B, a6, a7, a8, a9, ba, bb, bc, bd, be, C, D, h int64
	var E, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, F, G, bo, bp, bq, H, I float64
	J = m.G0
	b = J - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(K-(b+848)) < 131073 {
		goto e
	}
	Fn8678(m, b+848)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if g != 72 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l5)))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(bn))))
	G = base.F64_convert_i32_u(O)
j:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.F64_ne(G, float64(0)) != 0 {
		d = i
		goto b
	}
	k = i
k:
	l = k + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+128)))
	bo = *(*float64)(unsafe.Add(a, uint32(l)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bo
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn9870(m, b+800, b+64, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2896
	return
a:
	return
b:
	n = d + l1
	bp = *(*float64)(unsafe.Add(a, uint32(n)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bp
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	q = int64(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	as = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	Fn9870(m, b+816, b+464, b+448, b+432)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if av&4294967167 != 67 {
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
n:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aB
	if g == 81 {
		goto o
	}
	if g != 72 {
		goto p
	}
	bq = *(*float64)(unsafe.Add(a, uint32(l5)))
	V = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bq))+12))
	if V == 0 {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	Fn10157(m, b+736, b+272, 97264, 4392456)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	s = 4692497924045668352
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = s
	aG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	Fn9870(m, b+768, b+256, b+240, b+224)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
r:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aN
f:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if ba&4294967167 != 67 {
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bc
t:
	C = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	bf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4692497924045668352
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	Fn10143(m, b+752, 5, b+496)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto u
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn10004(m, l0, b+96, b+80)
	a = m.M
	goto c
v:
	if base.I32_wrap_i64(o) == 1 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Q
	goto b
i:
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	Fn9872(m, b+704, b+480)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+704))
	o = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if o != 1 {
		goto v
	}
	G = F
	goto j
w:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.I32_trunc_sat_f64_u(F) != 0 {
		d = j
		goto b
	}
	k = j
	goto k
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto c
m:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	Fn9072(m, b+704, b+416)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a9
	goto f
d:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	B = 4692497924045668352
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	Fn9179(m, b+768, b+304, b+288)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto g
p:
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	Fn10157(m, b+720, b+176, 97264, 6247968)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	z = 4692497924045668352
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	Fn9870(m, b+784, b+160, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
o:
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	Fn8778(m, b+624, b+400)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(v+-1) {
		goto x
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+624))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto h
	}
	goto d
q:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	u = 4692497924045668352
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	Fn9192(m, b+768, b+208, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto r
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	Fn10157(m, b+736, b+368, 97264, 4392528)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	x = 4692497924045668352
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	aW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	Fn9870(m, b+768, b+352, b+336, b+320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
x:
	if v == 0 {
		goto d
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	Z = Fn10003(m, b+384)
	a = m.M
	if Z == 0 {
		goto d
	}
	goto h
s:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	Fn9072(m, b+704, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto t
u:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	goto c
}
func Fn3548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, T, d, o, U, V, p, e, W, f, k, X, q int32
	var r, s, Y, Z, aa, ab, g, ac, h, l, ad, t, u, v, ae, af int32
	var ag, w, i, ah, j, n, ai, x, y, z, aj, ak, al, am int32
	var c, A, an, ao, B, ap, aq, ar, as, at, au, av, aw, ax, ay, C int64
	var az, D, aA, aB, E, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, F int64
	var G, aM, aN, aO, aP, H, aQ, I, aR, aS, J, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, K, a7, L, a8, a9, N, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, O, P, br, bs, bt, bu, bv, bw, bx, by, bz float64
	Q = m.G0
	b = Q - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(R-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	S = m.ExcPending
	if S != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	T = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	o = d + l1
	bq = *(*float64)(unsafe.Add(a, uint32(o)+120))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bq
	if A != 6 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn8778(m, b+528, b+304)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(B+-1) {
		goto i
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+528))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto c
	}
d:
	w = 0
	bx = *(*float64)(unsafe.Add(a, uint32(l3)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a3 == 7 {
		goto j
	}
	i = w
k:
	if i == 0 {
		j = w
		goto l
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ah
l:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[40])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	x = d + ai
	y = n & 65535
	z = y << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	by = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
m:
	K = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a7
	if K != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	bz = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_add(bz, float64(1))
o:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	Fn9876(m, b+656, b+80, b+64, b+48, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
p:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bj
q:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto r
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn10004(m, l0, b+16, b)
	a = m.M
s:
	m.G0 = b + 2752
	return
a:
	return
h:
	F = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	Fn10157(m, b+576, b+448, 96720, 6229968)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l3)))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aM == 7 {
		goto t
	}
	g = 0
u:
	if g == 0 {
		h = T
		goto v
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ac
v:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[41])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	t = d + ad
	u = l & 65535
	v = u << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	bv = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bv
w:
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	if H != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	bw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_add(bw, float64(1))
y:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	Fn9933(m, b+672, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
c:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	Fn10157(m, b+640, b+272, 96720, 4070976)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	p = 0
	br = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if av == 7 {
		goto z
	}
	e = p
A:
	if e == 0 {
		f = p
		goto B
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = W
B:
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[42])))
	if int32(uint32(k)>>16) != f {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	q = d + X
	r = k & 65535
	s = r << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	bs = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bs
C:
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	if C != 1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	bt = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(bt, float64(1))
E:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	Fn9933(m, b+656, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto p
i:
	if B == 0 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	U = Fn10003(m, b+288)
	a = m.M
	if U == 0 {
		goto d
	}
	goto c
z:
	e = base.I32_trunc_sat_f64_u(br)
	goto A
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	Fn9162(m, b+560, b+256, 130592, 4071048)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto C
D:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	aA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	Fn9558(m, b+592, b+240, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto E
t:
	g = base.I32_trunc_sat_f64_u(bu)
	goto u
f:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	Fn9162(m, b+480, b+432, 130592, 6230040)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto w
x:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	Fn9558(m, b+544, b+416, b+400)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto y
j:
	i = base.I32_trunc_sat_f64_u(bx)
	goto k
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	Fn9162(m, b+560, b+128, 130592, 4071120)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto m
n:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn9558(m, b+624, b+112, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto o
r:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto s
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, f, d, c, W, o, X, Y, Z, aa, ab, ac, ad int32
	var p, ae, g, af, ag, q, ah, ai, aj, h, ak, r, al, am, an, s int32
	var ao, ap, aq, ar, t, u, as, at, au, av, aw, ax int32
	var e, v, w, x, ay, y, z, az, aA, aB, aC, aD, aE, A, B, aF int64
	var aG, C, aH, aI, k, aJ, aK, aL, aM, l, aN, aO, aP, D, aQ, aR int64
	var aS, E, F, aT, aU, aV, aW, aX, G, i, aY, aZ, a0, H, a1, a2 int64
	var a3, I, J, K, j, L, N, a4, a5, a6, a7, a8, a9, ba, O, bb int64
	var bc, P, bd, be, bf, bg, Q int64
	var bh, bi, bj, bk, n, R, bl, S, bm, bn, bo, bp, bq, br, bs float64
	T = m.G0
	b = T - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(U-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 7)
	a = m.M
	c = f + d
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bh
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	bi = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bi
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	o = f + W
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[43]))))
	bj = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	Fn10157(m, b+592, b+432, 127168, 5590536)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	Fn9876(m, b+2672, b+416, b+400, b+384, b+368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	B = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	Fn9305(m, b+560, b+352, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if C == 0 {
		goto b
	}
	if C != 7 {
		goto g
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bk) == 0 {
		goto b
	}
g:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	Fn10157(m, b+608, b+320, 3120, 5590608)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+608))
	k = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = n
	if 1 < uint64(k+-1) {
		goto h
	}
	R = float64(0)
	if base.F64_gt(n, R)|base.F64_lt(n, R) == 1 {
		goto d
	}
b:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	Fn10157(m, b+2672, b+288, 710072, 5590680)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	bl = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bl
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aP
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = Fn10113(m, p+6247, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	S = base.F64_convert_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = S
	Fn9120(m, b+576, 2)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = f + base.I32_trunc_sat_f64_u(bm)
	af = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = S
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ag)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	if q != 0 {
		goto j
	}
	ah = Fn10115(m, 753816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ah)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	Fn9394(m, b+2672, b+272, 2499288, b+256)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	F = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	Fn9304(m, b+2672, b+240, b+224, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = p
l:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f + ak
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	bn = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bn
	al = Fn10113(m, h+6248, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(al)
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	Fn9870(m, b+2672, b+192, b+176, b+160)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	H = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bo
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	s = f + an
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	bp = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bp
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn10157(m, b+2672, b+144, 721928, 5591112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	ap = Fn10113(m, h+6249, d)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	L = 4694723747897147392
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	Fn9933(m, b+2672, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	t = f + ar
	bq = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bq
	if uint32(u) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn10157(m, b+2672, b+48, 724624, 5591472)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	O = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = br
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn10157(m, b+2672, b+32, 721928, 5591544)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bs
	av = Fn10113(m, h+6250, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(av)
	if base.I32_wrap_i64(P) != 0 {
		goto p
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	h = ac
	goto l
h:
	if k == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	ab = Fn10003(m, b+304)
	a = m.M
	if ab == 0 {
		goto b
	}
	goto d
j:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(q)
	goto k
p:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn9166(m, b+2672, b+16, 244040, b, 5593704, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2688
	return
}
func Fn4181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var L, a, N, O, P, Q, h, d, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var c, ao, ap, i, j, e, aq, k, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, l, n, aF, aG, o, p, f, g, aH, aI int64
	var aJ, aK, aL, aM, q, r, aN, aO, s, aP, aQ, aR, aS, t, u, v int64
	var aT, aU, aV, aW, w, x, y, z, A, B, aX, aY, C, D, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, E int64
	var F, G, H, I, J, K float64
	L = m.G0
	a = L - 2800
	m.G0 = a
	if 33030144 <= uint32(a+752) {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(N-(a+752)) < 131073 {
		goto f
	}
	Fn8678(m, a+752)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	ao = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ap
	Fn10157(m, a+720, a+544, 268120, 3708600)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = i
	Fn10157(m, a+576, a+528, 430584, 3708672)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = e
	aq = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aq
	k = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	F = *(*float64)(unsafe.Add(b, uint32(l2)))
	G = *(*float64)(unsafe.Add(b, uint32(a)+720))
	if e != 1 {
		goto h
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(G, F) != 0 {
		goto d
	}
b:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aE
	Fn10157(m, a+576, a+432, 433096, 3708816)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = l
	aF = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aG
	Fn9881(m, a+688, a+416, a+400)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = o
	Fn10157(m, a+576, a+384, 433072, 3708888)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f
	aH = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aK
	Fn9870(m, a+576, a+368, a+352, a+336)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aM
	Fn10157(m, a+576, a+320, 99080, 3708960)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = q
	aN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aO
	Fn9881(m, a+560, a+304, a+288)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if 1 < uint64(s+-1) {
		goto i
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+560))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto g
	}
c:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
	m.G0 = a + 2800
	return
a:
	return
d:
	az = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aA
	Fn10157(m, a+704, a+448, 317016, 3708744)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aC
	goto b
h:
	h = base.I32_wrap_i64(k)
	d = base.I32_wrap_i64(e)
	if d&-129 != 67 {
		goto j
	}
	if h&-129 == 67 {
		goto k
	}
j:
	if d != h {
		goto b
	}
	if d != 4 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = au
	R = Fn10146(m, a+512, a+496)
	b = m.M
	if R == 0 {
		goto d
	}
	goto b
k:
	av = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ay
	S = Fn10130(m, a+480, a+464)
	b = m.M
	if S == 0 {
		goto b
	}
	goto d
l:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(F) {
		goto d
	}
	goto b
g:
	aR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aS
	Fn10157(m, a+576, a+256, 214592, 3709032)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = t
	Fn10157(m, a+672, a+240, 111736, 3709104)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if 1 < uint64(v+-1) {
		goto m
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+672))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
	goto c
i:
	if s == 0 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aQ
	aa = Fn10003(m, a+272)
	b = m.M
	if aa == 0 {
		goto c
	}
	goto g
e:
	aV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aW
	Fn10157(m, a+576, a+208, 214592, 3709176)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = w
	Fn10157(m, a+576, a+192, 111736, 3709248)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	Fn10157(m, a+576, a+176, 368, 3709320)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = A
	aX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aY
	Fn10157(m, a+576, a+160, 268120, 3709392)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	Fn10157(m, a+576, a+144, 430656, 3709464)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a2
	Fn10157(m, a+640, a+128, 268120, 3709536)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a4
	Fn10157(m, a+624, a+112, 317016, 3709608)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a6
	Fn10157(m, a+608, a+96, 433120, 3709680)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bc
	Fn9870(m, a+592, a+80, a+64, a+48)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bi
	Fn9873(m, a+576, a+32, a+16, a)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
m:
	if v == 0 {
		goto c
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aU
	ad = Fn10003(m, a+224)
	b = m.M
	if ad == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, k, d, f, N, g, h, O, l, n, o, P int32
	var Q, R, S, T, U, i, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag int32
	var c, j, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, p, q, as int64
	var at, r, s, t, au, av, aw, ax, ay, az, aA, u, aB, aC, aD, aE int64
	var aF, aG, aH, aI, v, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, w, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, x, bf, bg, y, z, A, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, B, C int64
	var D, E, br, bs, bt, bu, bv, F, e, bw, G, H, bx float64
	I = m.G0
	b = I - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(J-(b+688)) < 131073 {
		goto c
	}
	Fn8678(m, b+688)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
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
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ah
	if 1 < uint64(j+-1) {
		goto i
	}
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto b
	}
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l4))) = an
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	f = k
k:
	if f == 0 {
		g = k
		goto l
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = N
l:
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[52])))
	if int32(uint32(h)>>16) != g {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	l = d + O
	n = h & 65535
	o = n << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	bs = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bs
m:
	p = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	bt = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bt))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(R)
	i = b + 672
f:
	bv = *(*float64)(unsafe.Add(a, uint32(i)))
	F = base.F64_add(bv, float64(-1))
o:
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	e = F
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if V != 7 {
		goto q
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bw) == 0 {
		goto r
	}
q:
	if ay != 6 {
		goto s
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	Fn8778(m, b+496, b+256)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(u+-1) {
		goto t
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+496))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
h:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	Fn10157(m, b+528, b+96, 3152, 4357176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = e
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	bl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	Fn9933(m, b+528, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
u:
	bx = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bx
v:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn10157(m, b+528, b, 487968, 4357248)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		B = *(*int64)(unsafe.Add(a, uint32(b)+536))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+528))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
		e = base.F64_add(e, float64(-1))
		goto p
	}
a:
	return
b:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	goto d
i:
	if j == 0 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aj
	L = Fn10003(m, b+480)
	a = m.M
	if L != 0 {
		goto d
	}
	goto b
j:
	f = base.I32_trunc_sat_f64_u(br)
	goto k
e:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	Fn9162(m, b+528, b+464, 151160, 4356960)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
n:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	Fn9872(m, b+672, b+448)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if base.I32_wrap_i64(r) != 4 {
		goto w
	}
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	au = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	Fn9070(m, b+528, 1, b+416, b+400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+528))
	F = bu
	goto o
w:
	if r == 1 {
		i = b + 672
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	Fn9067(m, b+528, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = b + 528
	goto f
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad == 0 {
		goto x
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
y:
	m.G0 = b + 2736
	return
s:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	Fn10157(m, b+576, b+384, 96720, 6245304)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	Fn10157(m, b+560, b+368, 3152, 6245376)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = e
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	Fn9924(m, b+528, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	goto v
g:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	Fn10157(m, b+640, b+224, 96720, 4357032)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	Fn10157(m, b+608, b+208, 3152, 4357104)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	Fn9924(m, b+528, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto u
t:
	if u == 0 {
		goto h
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	W = Fn10003(m, b+240)
	a = m.M
	if W == 0 {
		goto h
	}
	goto g
x:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto y
}
func Fn4591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, an, ao, c, e, ap, aq, ar, p, as, v, f, at, g, q int32
	var au, w, x, y, av, aw, ax, z, ay, A, h, az, i, r, aA, B int32
	var C, D, aB, aC, j, aD, aE, E, aF, aG, aH, F, k, aI, l, s int32
	var aJ, G, H, I, aK, aL, J, n, aM, o, t, aN, K, L, N, aO int32
	var aP int32
	var d, O, aQ, P, Q, R, aR, S, aS, aT, aU, aV, T, aW, aX, aY int64
	var aZ, a0, U, a1, V, a2, a3, a4, W, X, Y, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, Z, bi, bj, bk, aa, ab, bl, bm int64
	var ac, bn, bo, bp, ad, ae, bq, br int64
	var bs, bt, af, ag, u, ah, ai, bu, bv, aj, bw, bx, ak, by, al, bz float64
	am = m.G0
	b = am - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(an-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	bs = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	Fn9907(m, b+2624, b+336)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bt
	P = 4634978072750194688
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	Fn9906(m, b+400, b+320, b+304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(S+-1) {
		goto l
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto d
	}
e:
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	al = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = al
	J = 0
	if ac == 7 {
		goto m
	}
	n = J
n:
	if n == 0 {
		o = J
		goto o
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aM
o:
	if o == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[53])))
	if int32(uint32(t)>>16) != o {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	K = c + aN
	L = t & 65535
	N = L << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bn
	bz = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bz
g:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	bq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn9881(m, l0, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
p:
	m.G0 = b + 2640
	return
a:
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	u = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto q
	}
	ah = float64(0)
	if base.F64_gt(u, ah)|base.F64_lt(u, ah) == 1 {
		goto h
	}
b:
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	ak = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ak
	F = 0
	if Z == 7 {
		goto r
	}
	k = F
s:
	if k == 0 {
		l = F
		goto t
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aI
t:
	if l == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[54])))
	if int32(uint32(s)>>16) != l {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	G = c + aJ
	H = s & 65535
	I = H << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bi
	by = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = by
u:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	Fn9881(m, l0, b+64, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto p
l:
	if S == 0 {
		goto e
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	ar = Fn10003(m, b+288)
	a = m.M
	if ar == 0 {
		goto e
	}
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	ai = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ai
	v = 0
	if T == 7 {
		goto v
	}
	f = v
w:
	if f == 0 {
		g = v
		goto x
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = at
x:
	if g == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[55])))
	if int32(uint32(q)>>16) != g {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	w = c + au
	x = q & 65535
	y = x << 3
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aW
	bu = *(*float64)(unsafe.Add(a, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bu
y:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+aw)))
	z = c + ax
	bv = *(*float64)(unsafe.Add(a, uint32(z)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bv
	U = int64(*(*uint8)(unsafe.Add(a, uint32(z)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	Fn10157(m, b+464, b+240, 237584, 3566256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = aj
	A = 0
	if V == 7 {
		goto z
	}
	h = A
A:
	if h == 0 {
		i = A
		goto B
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = az
B:
	if i == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[56])))
	if int32(uint32(r)>>16) != i {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + aA
	C = r & 65535
	D = C << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	bw = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bw
C:
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Fn10157(m, b+432, b+208, 262944, 3566400)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9120(m, b+416, 2)
	a = m.M
	bx = *(*float64)(unsafe.Add(a, uint32(b)+416))
	j = c + base.I32_trunc_sat_f64_u(bx)
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4683242784918863872
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aE)
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if E != 0 {
		goto D
	}
	aF = Fn10115(m, 308944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(aF)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	Fn9394(m, b+2624, b+192, 2224536, b+176)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
E:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	Fn9933(m, b+2624, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	if p&255 == 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	as = Fn10003(m, b+272)
	a = m.M
	if as == 0 {
		goto b
	}
	goto h
v:
	f = base.I32_trunc_sat_f64_u(ai)
	goto w
j:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	Fn9162(m, b+2624, b+256, 245448, 3566184)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto y
z:
	h = base.I32_trunc_sat_f64_u(aj)
	goto A
k:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	Fn9162(m, b+368, b+224, 245536, 3566328)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(E)
	goto E
r:
	k = base.I32_trunc_sat_f64_u(ak)
	goto s
i:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	Fn9162(m, b+2624, b+80, 305688, 3566472)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto u
m:
	n = base.I32_trunc_sat_f64_u(al)
	goto n
f:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	Fn9162(m, b+2624, b+32, 306640, 3566544)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, ax, ay, D, c, g, az, h, v, aA, E, F, G, aB, H int32
	var i, aC, j, w, aD, I, J, K, aE, aF, aG, L, e, aH, k, x int32
	var aI, N, O, P, Q, aJ, aK, R, l, aL, n, y, aM, S, T, U int32
	var aN, aO, V, o, aP, p, z, aQ, W, X, Y, aR, aS, Z, q, aT int32
	var r, A, aU, aa, ab, ac, aV, aW, ad, s, aX, t, B, aY, ae, af int32
	var ag, aZ, ah, f, a0, u, C, a1, ai, aj, ak, al, a2, a3, a4 int32
	var d, a5, a6, a7, a8, am, an, a9, ba, bb, bc, bd, be, ao, ap, bf int64
	var bg, bh, bi, bj, aq, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, ar, as, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, at int64
	var au, bI, av, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 float64
	aw = m.G0
	b = aw - 2432
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ax-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	D = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto m
	}
	g = D
n:
	if g == 0 {
		h = D
		goto o
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = az
o:
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[58])))
	if int32(uint32(v)>>16) != h {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + aA
	F = v & 65535
	G = F << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a6
	bO = *(*float64)(unsafe.Add(a, uint32(E+G+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = bO
p:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	H = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto q
	}
	i = H
r:
	if i == 0 {
		j = H
		goto s
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aC
s:
	if j == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[59])))
	if int32(uint32(w)>>16) != j {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + aD
	J = w & 65535
	K = J << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bc
	bQ = *(*float64)(unsafe.Add(a, uint32(I+K+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = bQ
t:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	Fn9870(m, b+272, b+224, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aG == 0 {
		goto u
	}
	L = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bj == 7 {
		goto v
	}
	e = L
w:
	if e == 0 {
		k = L
		goto x
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	k = aH
x:
	if k == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[60])))
	if int32(uint32(x)>>16) != k {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	aI = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	N = c + aI
	O = x & 65535
	P = 3
	Q = O << (uint(P) % 32)
	bS = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(N+Q+x&65528)+8)) = bS
	*(*uint8)(unsafe.Add(a, uint32(N+O+Q&524224))) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < uint32(P) {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aK == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4607182418800017408
	R = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == 7 {
		goto z
	}
	l = R
A:
	if l == 0 {
		n = R
		goto B
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aL
B:
	if n == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[61])))
	if int32(uint32(y)>>16) != n {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	S = c + aM
	T = y & 65535
	U = T << 3
	*(*int64)(unsafe.Add(a, uint32(S+U+y&65528)+8)) = 4607182418800017408
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))) = uint8(aN)
C:
	V = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto D
	}
	o = V
E:
	if o == 0 {
		p = V
		goto F
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aP
F:
	if p == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[62])))
	if int32(uint32(z)>>16) != p {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	W = c + aQ
	X = z & 65535
	Y = X << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bu
	bV = *(*float64)(unsafe.Add(a, uint32(W+Y+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = bV
G:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	Fn9881(m, b+2416, b+96, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 0
	Z = 0
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto H
	}
	q = Z
I:
	if q == 0 {
		r = Z
		goto J
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = aT
J:
	if r == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[63])))
	if int32(uint32(A)>>16) != r {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aa = c + aU
	ab = A & 65535
	ac = ab << 3
	*(*int64)(unsafe.Add(a, uint32(aa+ac+A&65528)+8)) = 0
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))) = uint8(aV)
K:
	ad = 0
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bE == 7 {
		goto L
	}
	s = ad
M:
	if s == 0 {
		t = ad
		goto N
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = aX
N:
	if t == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[64])))
	if int32(uint32(B)>>16) != t {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ae = c + aY
	af = B & 65535
	ag = af << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bF
	bY = *(*float64)(unsafe.Add(a, uint32(ae+ag+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = bY
O:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	ah = 0
	bZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bI == 7 {
		goto P
	}
	f = ah
Q:
	if f == 0 {
		u = ah
		goto R
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	u = a0
R:
	if u == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[65])))
	if int32(uint32(C)>>16) != u {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+328))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ai = c + a1
	aj = C & 65535
	ak = 3
	al = aj << (uint(ak) % 32)
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(ai+al+C&65528)+8)) = b0
	*(*uint8)(unsafe.Add(a, uint32(ai+aj+al&524224))) = uint8(av)
	if uint32(base.I32_wrap_i64(av)) < uint32(ak) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	m.G0 = b + 2432
	return
a:
	return
m:
	g = base.I32_trunc_sat_f64_u(bN)
	goto n
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	Fn9162(m, b+2416, b+256, 245536, 3011640)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(bP)
	goto r
e:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	Fn9162(m, b+2416, b+240, 264568, 3011712)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto t
y:
	Fn10017(m, 42, 96824)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	e = base.I32_trunc_sat_f64_u(bR)
	goto w
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	Fn9166(m, b+2416, b+176, 245536, b+160, 3011784, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto g
z:
	l = base.I32_trunc_sat_f64_u(bT)
	goto A
h:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	Fn9166(m, b+2416, b+144, 264104, b+128, 3011856, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto C
D:
	o = base.I32_trunc_sat_f64_u(bU)
	goto E
i:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	Fn9162(m, b+2416, b+112, 264528, 3011928)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto G
H:
	q = base.I32_trunc_sat_f64_u(bW)
	goto I
j:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	Fn9166(m, b+2416, b+64, 264104, b+48, 3012000, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto K
L:
	s = base.I32_trunc_sat_f64_u(bX)
	goto M
k:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	Fn9162(m, b+2416, b+32, 245536, 3012072)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto O
P:
	f = base.I32_trunc_sat_f64_u(bZ)
	goto Q
l:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	Fn9166(m, b+2416, b+16, 245536, b, 3012144, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, s, c, ah, ai, aj, ak, al, am, an, j, ao, ap int32
	var aq, t, ar, k, u, v, w, g, i, as, e, x, at, au, av, aw int32
	var ax, ay, az, aA, aB int32
	var d, y, aC, aD, z, aE, aF, aG, aH, A, B, aI, aJ, aK, aL, C int64
	var D, E, F, aM, aN, aO, aP, aQ, aR, aS, aT, l, aU, aV, aW, aX int64
	var G, aY, H, I, aZ, a0, a1, a2, J, K, n, L, a3, a4, a5, a6 int64
	var a7, N, a8, a9, ba, bb, bc, bd, be, bf, O, P, bg, o, Q, R int64
	var bh, p, S, T, bi, bj, U, bk, bl, V int64
	var bm, W, X, q, Y, r, Z, bn, bo, aa, ab, bp, f, bq, h, br float64
	var ac, ad, bs float64
	ae = m.G0
	b = ae - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(af-(b+576)) < 131073 {
		goto e
	}
	Fn8678(m, b+576)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	c = s + l1
	bm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bm
	if y != 9 {
		goto o
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	Fn8778(m, b+448, b+336)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(z+-1) {
		goto p
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+448))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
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
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	q = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = l
	if 1 < uint64(l+-1) {
		goto q
	}
	Y = float64(0)
	if base.F64_gt(q, Y)|base.F64_lt(q, Y) == 1 {
		goto i
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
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
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	Fn10157(m, b+512, b+400, 97168, 6240912)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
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
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto h
f:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	Fn10157(m, b+544, b+304, 97168, 4235424)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	Fn9870(m, b+2624, b+288, b+272, b+256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
p:
	if z == 0 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	ah = Fn10003(m, b+320)
	a = m.M
	if ah == 0 {
		goto g
	}
	goto f
d:
	Fn10017(m, 42, 243456)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto t
	}
	Z = float64(0)
	if base.F64_gt(r, Z)|base.F64_lt(r, Z) == 1 {
		goto j
	}
c:
	aa = base.F64_convert_i32_u(l1)
	ab = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ab
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(K)
	t = base.I32_wrap_i64(K)
	if uint32(t) < 3 {
		k = t
		f = ab
		goto u
	}
	Fn10056(m, l1)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bp = *(*float64)(unsafe.Add(a, uint32(c)+24))
	k = ar
	f = bp
u:
	n = 37
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(u)
	v = s + u
	L = int64(*(*uint8)(unsafe.Add(a, uint32(v)+64)))
	bq = *(*float64)(unsafe.Add(a, uint32(v)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	h = *(*float64)(unsafe.Add(a, uint32(c)+56))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	g = b + 432
	i = b + 112
	as = m.G0
	e = as - 48
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if x == 6 {
		goto v
	}
	if x != 33 {
		goto w
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a5
	Fn8721(m, e+32, e+16)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = a7
	Fn8779(m, g, e)
	a = m.M
k:
	m.G0 = e + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(N+-1) {
		goto x
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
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
	an = Fn10003(m, b+208)
	a = m.M
	if an == 0 {
		goto b
	}
	goto i
j:
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bn = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn10157(m, b+528, b+176, 468088, 4235496)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	Fn9870(m, b+496, b+160, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if J == 1 {
		goto y
	}
	if base.I32_wrap_i64(J) == 1 {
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
	ao = Fn10003(m, b+192)
	a = m.M
	if ao == 0 {
		goto c
	}
	goto j
y:
	bo = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_ne(bo, float64(-1)) != 0 {
		goto b
	}
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*float64)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(br))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[22]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(av)>>4) & 1)
	goto k
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto k
l:
	Fn9120(m, b+480, 8)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	Fn10157(m, b+464, b+80, 376, 4235568)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	Fn9306(m, b+2624, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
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
	o = base.I64_extend_i32_u(k)&255<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
m:
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	switch w + -1 {
	case 0:
		goto C
	default:
	case 3:
		goto D
	}
E:
	p = base.I64_extend_i32_u(w)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
n:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	S = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	bi = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9895(m, b+2624, b+32, b+16, b, 2, b+416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	U = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bs
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto b
	}
	Fn10056(m, l1)
	a = m.M
	goto b
x:
	if N == 0 {
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	aw = Fn10003(m, b+96)
	a = m.M
	if aw == 0 {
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
	o = bg
	goto m
z:
	O = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(O) {
		goto G
	}
	P = O
H:
	o = P
	goto m
G:
	P = 9221120237041090560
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
	p = bh
	goto n
C:
	Q = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Q) {
		goto J
	}
	R = Q
K:
	p = R
	goto n
J:
	R = 9221120237041090560
	goto K
r:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto s
}
func Fn5152(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var I, a, J, K, i, d, L, n, N, o, O, p, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, q, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak int32
	var c, r, al, j, s, t, am, an, ao, ap, aq, ar, e, as, at, au int64
	var av, aw, ax, u, ay, az, v, w, aA, aB, aC, aD, aE, aF, aG, aH int64
	var x, y, aI, aJ, aK, aL, f, aM, aN, aO, aP, k, aQ, aR, z, aS int64
	var g, aT, aU, aV, aW, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, A, B, C, D, bg, bh, E int64
	var bi, bj, F, G, l, H, bk, bl float64
	I = m.G0
	a = I - 2912
	m.G0 = a
	if 33030144 <= uint32(a+848) {
		goto d
	}
	J = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(J-(a+848)) < 131073 {
		goto d
	}
	Fn8678(m, a+848)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	d = i + l1
	r = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	bi = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = r
	al = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = al
	Fn10157(m, a+816, a+576, 149184, 5596728)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if j == 0 {
		goto e
	}
	bj = *(*float64)(unsafe.Add(b, uint32(a)+816))
	n = base.I32_trunc_sat_f64_u(bj)
	if j != 7 {
		goto k
	}
	if n == 0 {
		goto e
	}
k:
	N = 0
	o = *(*int32)(unsafe.Add(b, _consts[5]))
	O = Fn10113(m, o+6270, N)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(O)
	p = base.I32_wrap_i64(j)
	if p == 81 {
		goto l
	}
	if p != 72 {
		goto m
	}
	P = *(*int32)(unsafe.Add(b, uint32(i+n)+12))
	if P == 0 {
		goto n
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = s
	Fn10157(m, a+768, a+416, 269488, 5596944)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ar
	Fn9870(m, a+2896, a+400, a+384, a+368)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	k = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	l = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = k
	if 1 < uint64(k+-1) {
		goto o
	}
	H = float64(0)
	if base.F64_gt(l, H)|base.F64_lt(l, H) == 1 {
		goto f
	}
g:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
p:
	m.G0 = a + 2912
	return
a:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f
	aM = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = f
	Fn9051(m, a+2896, a+464, a+448, a+432)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
e:
	Fn10017(m, 42, 97192)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aH
	Fn10157(m, a+752, a+304, 269488, 6305424)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = x
	aI = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aL
	Fn9870(m, a+2896, a+288, a+272, a+256)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
l:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ax
	Fn8778(m, a+656, a+560)
	b = m.M
	u = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(u+-1) {
		goto q
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+656))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto h
	}
	goto c
n:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = e
	as = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	Fn9187(m, a+2896, a+352, a+336, a+320)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
h:
	v = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = v
	Fn10157(m, a+768, a+528, 269488, 5597016)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aF
	Fn9870(m, a+2896, a+512, a+496, a+480)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
q:
	if u == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = az
	T = Fn10003(m, a+544)
	b = m.M
	if T == 0 {
		goto c
	}
	goto h
f:
	bk = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = bk
	z = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = z
	aS = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aS
	Fn10157(m, a+2896, a+224, 149184, 5597088)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = g
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aT
	if g == 0 {
		goto i
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+768))
	q = base.I32_trunc_sat_f64_u(bl)
	if g != 7 {
		goto r
	}
	if q == 0 {
		goto i
	}
r:
	ac = Fn10113(m, o+6271, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(ac)
	if base.I32_wrap_i64(g) != 72 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(b, uint32(i+q)+12))
	if ad == 0 {
		goto t
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aV
	Fn10157(m, a+704, a+144, 755128, 5597304)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a1
	Fn9870(m, a+720, a+128, a+112, a+96)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a7
u:
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = A
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = B
	C = 7
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = C
	D = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	bg = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a))) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bh
	Fn8869(m, l0, a+32, a+16, a)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto p
o:
	if k == 0 {
		goto g
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aR
	aa = Fn10003(m, a+240)
	b = m.M
	if aa == 0 {
		goto g
	}
	goto f
i:
	Fn10017(m, 42, 97192)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a9
	Fn10157(m, a+688, a+208, 755128, 6305496)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bf
	Fn9870(m, a+736, a+192, a+176, a+160)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto u
t:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = h
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	Fn8729(m, a+720, a+80, a+64, a+48)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, N, p, O, g, j, P, d, q, Q, R, S, T int32
	var U, V, W, r, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao int32
	var c, ap, aq, ar, as, at, s, au, av, aw, ax, t, ay, az, aA, aB int64
	var aC, aD, aE, aF, u, v, w, aG, n, x, y, aH, aI, f, z, A int64
	var B, C, aJ, o, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, k, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, D, E, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, l, bj, bk, bl, bm, bn int64
	var F, e, bo, bp, bq, br, bs, G int64
	var bt, h, bu, H, I, i, bv, bw float64
	J = m.G0
	b = J - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(K-(b+848)) < 131073 {
		goto d
	}
	Fn8678(m, b+848)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 37
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	p = N + l1
	bt = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bt
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	Fn10157(m, b+672, b+528, 316048, 4791840)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = at
	s = *(*int64)(unsafe.Add(a, uint32(b)+680))
	h = *(*float64)(unsafe.Add(a, uint32(b)+672))
	g = b + 656
	j = b + 512
	P = m.G0
	d = P - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	Fn8721(m, d+32, d+16)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	Fn8779(m, g, d)
	a = m.M
e:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(t+-1) {
		goto l
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+656))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+base.I32_trunc_sat_f64_u(bu))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[22]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(S)>>4) & 1)
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto e
f:
	Fn9120(m, b+784, 4)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	Fn10157(m, b+768, b+480, 376, 4791912)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	Fn9306(m, b+672, b+464, b+448)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
h:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	x = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	aH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	Fn9895(m, b+832, b+432, b+416, b+400, 1, b+648)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto c
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto p
	}
	B = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(B) {
		goto q
	}
	C = B
r:
	o = C
i:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	Fn9927(m, b+816, 2, r+8325, b+384, l1, b+368, b+352, 1, b+592)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	Fn9115(m, b+800, b+336)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	Fn10116(m, b+320)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	Z = Fn9956(m, b+304, b+288, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto s
	}
t:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	Fn9957(m, b+672, b+272)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	ac = Fn9958(m, b+256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto u
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	Fn9477(m, b+672, b+240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a5
u:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	bv = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bv
	D = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	Fn10157(m, b+736, b+224, 638904, 4807464)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	Fn10157(m, b+720, b+208, 127160, 4807536)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn10157(m, b+704, b+192, 131176, 4807608)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	Fn9876(m, b+672, b+176, b+160, b+144, b+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	aj = Fn9956(m, b+112, b+96, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto t
	}
s:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bl != 0 {
		goto v
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(bw) == 0 {
		goto w
	}
v:
	Fn10117(m)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	Fn9116(m, b+672, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
w:
	am = Fn10113(m, r+8323, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(am)
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	Fn5734(m, b+672, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2896
	return
l:
	if t == 0 {
		goto g
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	T = Fn10003(m, b+496)
	a = m.M
	if T == 0 {
		goto g
	}
	goto f
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto h
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	aG = Fn9997(m, h)
	a = m.M
	n = aG
	goto h
n:
	w = 9221120237041090560
	goto o
c:
	o = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto i
p:
	if base.F64_ge(i, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
y:
	aJ = Fn9997(m, i)
	a = m.M
	o = aJ
	goto i
q:
	C = 9221120237041090560
	goto r
}
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, h, F, d, e, G, H, l, I, J, n, K, L int32
	var o, N, O, P, Q, f, i, p, R, S, T, U, V, W, X, Y int32
	var Z, g, j, q, aa, ab int32
	var c, r, ac, ad, s, ae, af, t, u, ag, v, w, ah, ai, k, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, x, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, z, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, A, B float64
	C = m.G0
	b = C - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(D-(b+800)) < 131073 {
		goto d
	}
	Fn8678(m, b+800)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	h = Fn10114(m, l1, 2)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r == c {
		goto e
	}
	if r != 7 {
		goto i
	}
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto e
	}
i:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	Fn10157(m, b+624, b+560, 471856, 4307784)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+624))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + h
	s = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bo
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto j
	}
	Fn10056(m, h)
	a = m.M
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = af
	Fn10157(m, b+784, b+544, 225600, 4307856)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+784))
	t = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bp
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto k
	}
	Fn10056(m, h)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	l = d + H
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l)+144)))
	bq = *(*float64)(unsafe.Add(a, uint32(l)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ag
	Fn10157(m, b+768, b+528, 128816, 4307928)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	Fn10157(m, b+736, b+512, 182800, 4308000)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ai
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	br = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = base.I32_trunc_sat_f64_u(br)
	if k != 7 {
		goto l
	}
	if n == 0 {
		goto f
	}
l:
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = Fn10113(m, K+3998, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(L)
	o = base.I32_wrap_i64(k)
	if o == 81 {
		goto m
	}
	if o != 72 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	if N == 0 {
		goto o
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	Fn10157(m, b+656, b+288, 221528, 4308288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	Fn9876(m, b+672, b+272, b+256, b+240, b+224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
g:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		m.G0 = b + 2848
		return
	}
a:
	return
h:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	goto g
b:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	g = Fn10049(m, Z, 72)
	a = m.M
	j = d + g
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g + 16
	q = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	Fn10109(m, g, q, b+384)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	Fn10109(m, g, 1, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(g)
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	Fn8959(m, b+672, b+352, b+336, b+320, b+304)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	Fn10157(m, b+640, b+112, 221528, 6242784)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	Fn9876(m, b+688, b+96, b+80, b+64, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
m:
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn8778(m, b+592, b+496)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(y+-1) {
		goto q
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+592))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto c
	}
	goto b
o:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	f = Fn10049(m, Q, 72)
	a = m.M
	i = d + f
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	at = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	Fn10109(m, f, p, b+208)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn10109(m, f, 1, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(f)
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	az = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn9194(m, b+672, b+176, b+160, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto p
c:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	Fn10157(m, b+656, b+464, 221528, 4308360)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	Fn9876(m, b+672, b+448, b+432, b+416, b+400)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
q:
	if y == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	S = Fn10003(m, b+480)
	a = m.M
	if S == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, v, c, d, am, e, o, an, w, x, y, ao, ap int32
	var aq, ar, as, z, f, at, g, p, au, A, B, C, av, aw, D, h int32
	var ax, i, q, ay, E, F, G, az, aA, H, j, aB, k, r, aC, I int32
	var J, K, aD, aE, aF, L, l, aG, n, s, aH, N, O, P, aI, aJ int32
	var aK int32
	var Q, aL, aM, aN, aO, aP, aQ, R, S, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, T, a1, a2, a3, a4, a5, a6, a7, a8, t, u, U, V int64
	var a9, ba, bb, bc, bd, be, bf, bg, W, X, Y, Z, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, aa, ab, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, ac, ad, ae, af, bD, bE, bF, bG, ag int64
	var bH, bI, ah, ai, bJ, bK, bL, bM, bN, bO, bP, bQ float64
	aj = m.G0
	b = aj - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ak-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto j
	}
	d = v
k:
	if d == 0 {
		e = v
		goto l
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = am
l:
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[68])))
	if int32(uint32(o)>>16) != e {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	w = c + an
	x = o & 65535
	y = x << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	bI = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bI
m:
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	Fn10157(m, b+448, b+352, 163968, 3947352)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	Fn9870(m, b+432, b+336, b+320, b+304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	Fn10157(m, b+496, b+288, 128088, 3947424)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(T+-1) {
		goto n
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto e
	}
b:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	D = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto o
	}
	h = D
p:
	if h == 0 {
		i = D
		goto q
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ax
q:
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[69])))
	if int32(uint32(q)>>16) != i {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + ay
	F = q & 65535
	G = F << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bM = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bM
r:
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	Y = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	Fn9870(m, b+432, b+176, b+160, b+144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	H = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto s
	}
	j = H
t:
	if j == 0 {
		k = H
		goto u
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aB
u:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[70])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + aC
	J = r & 65535
	K = J << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bm
	bO = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bO
v:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	Fn10157(m, b+432, b+112, 163984, 3947712)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	bt = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	Fn9870(m, b+432, b+96, b+80, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	L = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto w
	}
	l = L
x:
	if l == 0 {
		n = L
		goto y
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aG
y:
	if n == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[71])))
	if int32(uint32(s)>>16) != n {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + aH
	O = s & 65535
	P = O << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	bQ = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bQ
z:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	ae = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	Fn9870(m, b+432, b+32, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aK == 0 {
		goto A
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
B:
	m.G0 = b + 2560
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(bH)
	goto k
d:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	Fn9162(m, b+432, b+368, 443768, 3947280)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	z = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto C
	}
	f = z
D:
	if f == 0 {
		g = z
		goto E
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = at
E:
	if g == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[72])))
	if int32(uint32(p)>>16) != g {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + au
	B = p & 65535
	C = B << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	bK = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bK
F:
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	U = 4687716422854377472
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	Fn9870(m, b+432, b+240, b+224, b+208)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
n:
	if T == 0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	as = Fn10003(m, b+272)
	a = m.M
	if as == 0 {
		goto b
	}
	goto e
C:
	f = base.I32_trunc_sat_f64_u(bJ)
	goto D
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	Fn9162(m, b+432, b+256, 241168, 3947496)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto F
o:
	h = base.I32_trunc_sat_f64_u(bL)
	goto p
f:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	Fn9162(m, b+432, b+192, 444056, 3947568)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto r
s:
	j = base.I32_trunc_sat_f64_u(bN)
	goto t
g:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	Fn9162(m, b+432, b+128, 443768, 3947640)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto v
w:
	l = base.I32_trunc_sat_f64_u(bP)
	goto x
h:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	Fn9162(m, b+432, b+48, 444056, 3947784)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto z
A:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto B
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, x, d, e, al, f, r, am, y, z, A, an, B int32
	var g, ao, h, s, ap, C, D, E, aq, ar, F, i, as, j, t, at int32
	var G, H, I, au, av, J, k, aw, l, u, ax, K, L, N, ay, az int32
	var O, n, aA, o, v, aB, P, Q, R, aC, aD, aE, aF, S, p, aG int32
	var q, w, aH, T, U, V, aI, aJ, aK, aL int32
	var c, aM, aN, aO, aP, W, X, aQ, aR, aS, aT, Y, Z, aU, aV, aW int64
	var aX, aa, ab, aY, aZ, a0, a1, ac, ad, a2, a3, a4, a5, ae, af, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, ag, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, ah, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH float64
	ai = m.G0
	b = ai - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aj-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aM == 7 {
		goto k
	}
	e = x
l:
	if e == 0 {
		f = x
		goto m
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = al
m:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[73])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	y = d + am
	z = r & 65535
	A = z << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	bw = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bw
n:
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	B = 0
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto o
	}
	g = B
p:
	if g == 0 {
		h = B
		goto q
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ao
q:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[74])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	C = d + ap
	D = s & 65535
	E = D << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	by = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = by
r:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Fn10157(m, b+432, b+256, 125312, 3058728)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = 0
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto s
	}
	i = F
t:
	if i == 0 {
		j = F
		goto u
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = as
u:
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[75])))
	if int32(uint32(t)>>16) != j {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	G = d + at
	H = t & 65535
	I = H << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	bA = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bA
v:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn10157(m, b+400, b+224, 125880, 3058872)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	J = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto w
	}
	k = J
x:
	if k == 0 {
		l = J
		goto y
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aw
y:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[76])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	K = d + ax
	L = u & 65535
	N = L << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	bC = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bC
z:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn10157(m, b+368, b+192, 125896, 3059016)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto A
	}
	n = O
B:
	if n == 0 {
		o = O
		goto C
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aA
C:
	if o == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[77])))
	if int32(uint32(v)>>16) != o {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	P = d + aB
	Q = v & 65535
	R = Q << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	bE = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bE
D:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	Fn6988(m, b+496, l1, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if ag == 0 {
		goto h
	}
	if ag != 7 {
		goto E
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		goto h
	}
E:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn10157(m, b+336, b+64, 125304, 3059160)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	Fn10157(m, b+320, b+48, 125312, 3059232)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = 0
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto F
	}
	p = S
G:
	if p == 0 {
		q = S
		goto H
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = aG
H:
	if q == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[78])))
	if int32(uint32(w)>>16) != q {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	T = d + aH
	U = w & 65535
	V = U << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bH = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bH
j:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	bq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	if base.I32_wrap_i64(ah) == 0 {
		goto I
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn9166(m, b+464, b+16, 125312, b, 3059376, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		m.G0 = b + 2560
		return
	}
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bv)
	goto l
c:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	Fn9162(m, b+304, b+288, 45304, 3058584)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bx)
	goto p
d:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	Fn9162(m, b+304, b+272, 245536, 3058656)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(bz)
	goto t
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	Fn9162(m, b+304, b+240, 245536, 3058800)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto v
w:
	k = base.I32_trunc_sat_f64_u(bB)
	goto x
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	Fn9162(m, b+304, b+208, 245536, 3058944)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto z
A:
	n = base.I32_trunc_sat_f64_u(bD)
	goto B
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	Fn9162(m, b+304, b+176, 264232, 3059088)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto D
I:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	p = base.I32_trunc_sat_f64_u(bG)
	goto G
i:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	Fn9162(m, b+304, b+32, 245536, 3059304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, t, f, g, ag, h, ah, i, o, ai, u int32
	var v, w, aj, ak, al, x, am, an, ao, ap, aq, e, c, p, ar, y int32
	var j, as, k, q, at, z, A, B, au, av, aw, C, ax, ay, az, D int32
	var l, aA, n, r, aB, E, F, G, aC, aD, aE, H, aF, aG, aH, aI int32
	var d, aJ, aK, I, aL, aM, J, aN, K, aO, aP, aQ, aR, aS, L, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, N, a8 int64
	var a9, ba, bb, bc, O, bd, be, bf, bg, bh, bi, bj, bk, bl, P, bm int64
	var Q, bn, bo, bp, bq, br, R, bs, S, T, bt, bu, bv, bw, bx, by int64
	var U int64
	var V, W, bz, X, bA, bB, s, Y, Z, bC, bD, bE, aa, bF, bG float64
	ab = m.G0
	b = ab - 2608
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	Fn7719(m, b+2592, b+384)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(I+-1) {
		goto l
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto d
	}
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	Fn10157(m, b+528, b+240, 97528, 3128712)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	aq = Fn10129(m, b+224, 99800, 20)
	a = m.M
	if aq == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto m
	}
	Y = float64(0)
	if base.F64_gt(s, Y)|base.F64_lt(s, Y) == 1 {
		goto g
	}
b:
	bE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bE
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	bm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	az = Fn10129(m, b+96, 157104, 2)
	a = m.M
	if az == 0 {
		goto n
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	aa = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aa
	D = 0
	if Q == 7 {
		goto o
	}
	l = D
p:
	if l == 0 {
		n = D
		goto q
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = aA
q:
	if n == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[79])))
	if int32(uint32(r)>>16) != n {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	E = e + aB
	F = r & 65535
	G = F << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bn
	bF = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = bF
i:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(e+aD)))
	H = e + aE
	R = int64(*(*uint8)(unsafe.Add(a, uint32(H)+944)))
	bG = *(*float64)(unsafe.Add(a, uint32(H)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	bs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	Fn10157(m, b+2592, b+64, 274784, 3129000)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	bt = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn9876(m, b+2592, b+48, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
n:
	aH = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4684637515418697728
	Fn10056(m, l1)
	a = m.M
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
f:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2608
	return
a:
	return
d:
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	bz = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bz
	J = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	ag = Fn10129(m, b+352, 157088, 8)
	a = m.M
	if ag == t {
		goto r
	}
	K = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	X = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = X
	if K == 7 {
		goto s
	}
	h = 0
t:
	if h == 0 {
		i = t
		goto u
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	i = ah
u:
	if i == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+i<<2&28)+uint32(_consts[80])))
	if int32(uint32(o)>>16) != i {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	u = f + ai
	v = o & 65535
	w = v << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aO
	bA = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = bA
v:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(f+ak)))
	x = f + al
	bB = *(*float64)(unsafe.Add(a, uint32(x)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bB
	L = int64(*(*uint8)(unsafe.Add(a, uint32(x)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	Fn10157(m, b+448, b+320, 274784, 3128640)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	Fn9876(m, b+2592, b+304, b+288, b+272, b+256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
r:
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4684638065174511616
	Fn10056(m, l1)
	a = m.M
	goto f
l:
	if I == 0 {
		goto e
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	af = Fn10003(m, b+368)
	a = m.M
	if af == 0 {
		goto e
	}
	goto d
s:
	h = base.I32_trunc_sat_f64_u(X)
	goto t
j:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	Fn9162(m, b+2592, b+336, 245448, 3128568)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto v
g:
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	Z = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = Z
	y = 0
	if N == 7 {
		goto w
	}
	j = y
x:
	if j == 0 {
		k = y
		goto y
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = as
y:
	if k == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[81])))
	if int32(uint32(q)>>16) != k {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	z = e + at
	A = q & 65535
	B = A << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a8
	bC = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = bC
z:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bc
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(e+av)))
	C = e + aw
	O = int64(*(*uint8)(unsafe.Add(a, uint32(C)+944)))
	bD = *(*float64)(unsafe.Add(a, uint32(C)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	bd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	Fn10157(m, b+432, b+176, 274896, 3128856)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	Fn9876(m, b+2592, b+160, b+144, b+128, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
m:
	if p&255 == 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto b
	}
	goto g
w:
	j = base.I32_trunc_sat_f64_u(Z)
	goto x
k:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn9162(m, b+2592, b+192, 245448, 3128784)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
o:
	l = base.I32_trunc_sat_f64_u(aa)
	goto p
h:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn9162(m, b+2592, b+80, 245448, 3128928)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn8592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, n, c, Q, R, S, T, U, V, W, X, Y, Z int32
	var p, d, q, aa, ab, ac, ad, ae, af int32
	var e, r, s, ag, ah, ai, aj, t, h, u, ak, al, am, an, ao, ap int64
	var i, aq, ar, as, j, v, w, at, au, av, aw, x, ax, ay, az, aA int64
	var y, aB, aC, aD, aE, z, A, k, aF, aG, aH, aI, o, aJ, B, C int64
	var f, D, E, F, g, G, aK, aL, H, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, I, l, J, aV, aW, aX, aY, aZ, a0, K int64
	var a1, a2, a3, a4, a5, a6, a7, a8, L, a9, ba, bb, bc, bd, be, bf float64
	var bg, bh, bi float64
	N = m.G0
	b = N - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(O-(b+944)) < 131073 {
		goto b
	}
	Fn8678(m, b+944)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = a1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = r
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	ag = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	Fn9876(m, b+928, b+592, b+576, b+560, b+544)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = a3
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	an = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	Fn9933(m, b+880, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	Fn9881(m, b+880, b+448, b+432)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+888))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = a6
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = a7
	at = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	Fn9876(m, b+880, b+416, b+400, b+384, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if x == 0 {
		goto c
	}
	if x != 7 {
		goto e
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(a8) == 0 {
		goto c
	}
e:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	Fn10157(m, b+864, b+352, 111736, 5860248)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	y = *(*int64)(unsafe.Add(a, uint32(b)+872))
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn10157(m, b+848, b+336, 139696, 5860320)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Fn10157(m, b+752, b+320, 622176, 5860392)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bb = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bb
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	bc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	aF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	aI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	Fn9876(m, b+752, b+304, b+288, b+272, b+256)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aJ
	if o == 0 {
		goto d
	}
	if o != 7 {
		goto f
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(bd) == 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = L
	B = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	Fn8869(m, b+752, b+240, b+224, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	be = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	Fn8869(m, b+752, b+192, b+176, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	p = 6
	Fn9120(m, b+832, p)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+832))
	d = n + base.I32_trunc_sat_f64_u(bg)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a9
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ba
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = a5
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = be
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = bf
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	if q != 0 {
		goto g
	}
	aa = Fn10115(m, 842384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aa)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn9394(m, b+752, b+144, 2538960, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn9901(m, b+752, b+112, b+96, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bh
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	bi = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	aV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	aY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn9933(m, b+752, b+64, b+48, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
		*(*int64)(unsafe.Add(a, uint32(l0))) = K
		m.G0 = b + 2992
		return
	}
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto h
}
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, w, x, y, z, am, an, A, ao, ap, B, C, aq, ar, as, at int64
	var au, av, D, E, aw, ax, n, F, ay, G, H, az, aA, aB, aC, aD int64
	var f, aE, aF, g, I, J, aG, aH, aI, aJ, aK, K, aL, aM, aN, aO int64
	var j, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, L, a0, a1, N int64
	var O, a2, a3, a4, a5, a6, a7 int64
	var a8, b, P, o, a9, ba, Q, bb, R, bc, bd, k, be, S, d, bf int32
	var T, U, bg, V, W, bh, bi, bj, X, bk, bl, p, bm, bn, bo, q int32
	var bp, bq, Y, br, bs, bt, bu, r, Z, bv, bw, aa, bx, s, l, t int32
	var u, e, ab, by, bz, ac, bA, bB, bC, bD, ad, bE, bF, h, bG, bH int32
	var bI, bJ, bK, bL, bM, v, ae, bN int32
	var af, bO, i, bP, ag, bQ, bR, bS, ah, bT, bU, ai, aj, ak, al, bV float64
	var bW float64
	c = 0
	a8 = m.G0
	b = a8 - 544
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if w == c {
		goto p
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	P = b + 528
	af = float64(0)
	o = Fn10106(m, 0, 4)
	a = m.M
	bO = *(*float64)(unsafe.Add(a, uint32(b+352)))
	if base.F64_eq(bO, af) != 0 {
		i = af
		goto q
	}
	a9 = Fn10106(m, 0, 4)
	a = m.M
	i = base.F64_convert_i32_u(a9)
q:
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	Q = Fn10049(m, ba, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(Q)
	if -1 < o {
		R = o
		goto r
	}
	bb = Fn10005(m, base.F64_convert_i32_u(o))
	a = m.M
	R = bb
r:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	k = bd + Q
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if base.F64_gt(i, float64(-2.147483649e+09)) == bc {
		goto m
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto m
	}
	S = base.I32_trunc_sat_f64_s(i)
s:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 11
	bP = *(*float64)(unsafe.Add(a, uint32(b)+528))
	d = base.I32_trunc_sat_f64_u(bP)
	ag = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ag
	if d == 0 {
		goto b
	}
	bf = 0
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	if T == bf {
		goto b
	}
	U = int32(uint32(d) >> 4)
	if uint32(d) < uint32(T) {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, _consts[25]))
	V = int32(uint32(d) >> 5)
	W = bg + V&134217472 + V&224
	am = *(*int64)(unsafe.Add(a, uint32(W)))
	an = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if am&(int64(1)<<(uint(base.I64_extend_i32_u(U))%64))&(an^-1) == 0 {
		goto u
	}
t:
	bh = *(*int32)(unsafe.Add(a, _consts[26]))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(d)>>9)))) = uint8(bi)
u:
	bj = *(*int32)(unsafe.Add(a, _consts[15]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bj+U))))
	if X == 11 {
		goto b
	}
	if X == 246 {
		goto b
	}
	bk = 11
	bl = *(*int32)(unsafe.Add(a, _consts[88]))
	p = int32(uint32(d) >> 13)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+p))))
	switch bm + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
b:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if A == 0 {
		goto d
	}
	if A != 7 {
		goto x
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bQ) == 0 {
		goto d
	}
x:
	if w != 6 {
		goto y
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bR) == 87872 {
		goto e
	}
y:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	B = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	Fn9303(m, b+528, b+336, b+320, 132808088)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if r&-129 == 67 {
		goto e
	}
	if r < 6 {
		goto e
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Z = 0
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bS) != Z) == Z {
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn9306(m, b+496, b+304, b+288)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
e:
	D = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	Fn9290(m, b+528, b+272, b+256)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_wrap_i64(n) != 6 {
		goto z
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+528))
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	aa = 0
	H = F & 4294967295
	if H == 72 {
		s = aa
		goto A
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	Fn9115(m, b+464, b+240)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	Fn10116(m, b+224)
	a = m.M
	bT = *(*float64)(unsafe.Add(a, uint32(b)+464))
	s = base.I32_trunc_sat_f64_u(bT)
A:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	t = l + s
	bU = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = l + base.I32_trunc_sat_f64_u(bU)
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+488)))
	e = aa
n:
	if H != 72 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab <= e {
		goto f
	}
	if uint32(ab) <= uint32(e) {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(by) <= uint32(e) {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+bz+e<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
h:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	h = e + 1
i:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	if base.I32_trunc_sat_f64_u(ah) != 94808 {
		goto D
	}
	if aD != 11 {
		goto E
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn8823(m, b+512, b+112, b+96, b+80)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	e = h
	goto n
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*float64)(unsafe.Add(a, uint32(l0))) = ag
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto F
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto j
	}
c:
	m.G0 = b + 544
	return
p:
	Fn10017(m, 42, 45672)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = Fn10005(m, i)
	a = m.M
	S = be
	goto s
o:
	bt = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(d)>>4)))) = uint8(bk)
	goto b
w:
	if d&8191 != 0 {
		goto b
	}
	goto o
v:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[89]))
	q = bo + p*12
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if bp&8 == bn {
		Y = p
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Y = bq
G:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	bs = base.I32_rem_u_s(d-Y<<13, br)
	if bs == 0 {
		goto o
	}
	goto b
a:
	return
z:
	Fn10017(m, 42, 45720)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 45760)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	goto h
f:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aI != 0 {
		goto H
	}
	if s == 0 {
		goto d
	}
H:
	Fn10117(m)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn9116(m, b+528, b+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
B:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	Fn9207(m, b+432, b+208)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(bB) < 3 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(bC) <= 2 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(l+bD)+16))
	if g == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(g) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(J+-1) {
		goto J
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		h = e
		goto i
	}
	goto f
C:
	if f&4398046511104 != 0 {
		ac = b + 528
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
k:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	goto l
I:
	if g&4398046511104 != 0 {
		ad = b + 368
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
J:
	if J == 0 {
		h = e
		goto i
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	bE = Fn10003(m, b+192)
	a = m.M
	if bE == 0 {
		h = e
		goto i
	}
	goto f
D:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	Fn9870(m, b+528, b+160, b+144, b+128)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	e = h
	goto n
j:
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bV) == 87872 {
		goto c
	}
	N = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn9303(m, b+528, b+48, b+32, 132808088)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if v&-129 == 67 {
		goto c
	}
	if v < 6 {
		goto c
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ae = 0
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bW) != ae) == ae {
		goto c
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn9306(m, b+496, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
F:
	if L == 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	bL = Fn10003(m, b+64)
	a = m.M
	if bL == 0 {
		goto c
	}
	goto j
	goto j
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, q, ak, al, r, s, am, an, ao, ap, aq, ar, as, at, t int64
	var u, v, w, x, au, av, aw, y, ax, ay, z, A, az, aA, aB, aC int64
	var aD, aE, B, C, D, E, aF, aG, F, aH, aI, G, H, aJ, aK, aL int64
	var aM, aN, aO, I, J, aP, aQ, aR, aS, K, aT, aU, aV, aW, aX, aY int64
	var L, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, b, a8, a9, ba, k, l, N, O, P, Q, bb, d, bc, n, R int32
	var bd, S, T, be, bf, g, h, bg, U, bh, e, bi, o, V, bj, bk int32
	var W, bl, f, bm, p, X, bn, bo, Y, bp, Z, bq, br, bs, c int32
	var bt, aa, ab, bu, bv, ac, ad, bw, bx, ae, af, by, bz, ag, ah, bA float64
	var ai, aj, bB float64
	i = 0
	a7 = m.G0
	b = a7 - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j == i {
		goto h
	}
	if j != 7 {
		goto d
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bt) != 0 {
		goto d
	}
h:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	k = Fn10049(m, ba, 7)
	a = m.M
	l = a9 + k
	*(*int64)(unsafe.Add(a, uint32(l))) = 281474976710656
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	N = k + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto i
	}
	P = O
j:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(k)
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(q+-1) {
		goto k
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto e
	}
	c = b + 624
a:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	m.G0 = b + 688
	return
d:
	S = base.I32_wrap_i64(j)
	if S&-129 != 67 {
		goto l
	}
	T = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	g = Fn10049(m, bf, 72)
	a = m.M
	h = be + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	Fn10109(m, g, T, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	t = 4680775480826134528
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(g)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	Fn9185(m, b+624, b+208, b+192, b+176, b+160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(y+-1) {
		goto m
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto f
	}
	c = b + 624
	goto a
i:
	P = N
	goto j
e:
	d = b + 624
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bu) == 87824 {
		c = d
		goto a
	}
	r = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9303(m, b+672, b+48, b+32, 132808088)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if n&-129 == 67 {
		c = d
		goto a
	}
	if n < 6 {
		c = d
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+672))
	R = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bv) != R) == R {
		c = d
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9306(m, b+640, b+16, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	c = d
	goto a
k:
	Q = b + 624
	if q == 0 {
		c = Q
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	bb = Fn10003(m, b+64)
	a = m.M
	if bb == 0 {
		c = Q
		goto a
	}
	goto e
b:
	return
l:
	switch S + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto p
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto c
	}
	c = l3
	goto a
f:
	e = b + 624
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bw) == 87824 {
		c = e
		goto a
	}
	z = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	Fn9303(m, b+672, b+128, b+112, 132808088)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if o&-129 == 67 {
		c = e
		goto a
	}
	if o < 6 {
		c = e
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+672))
	V = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != V) == V {
		c = e
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn9306(m, b+640, b+96, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	c = e
	goto a
m:
	U = b + 624
	if y == 0 {
		c = U
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	bh = Fn10003(m, b+144)
	a = m.M
	if bh == 0 {
		c = U
		goto a
	}
	goto f
o:
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	J = 4680767784244740096
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	Fn8967(m, b+624, b+496, b+480, b+464)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(K+-1) {
		goto q
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto g
	}
	c = b + 624
	goto a
n:
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	D = 4680771082779623424
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	Fn9068(m, b+624, b+400, b+384, b+368)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(F+-1) {
		goto r
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		c = b + 624
		goto a
	}
s:
	f = b + 624
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(by) == 87824 {
		c = f
		goto a
	}
	G = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	Fn9303(m, b+672, b+336, b+320, 132808088)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if p&-129 == 67 {
		c = f
		goto a
	}
	if p < 6 {
		c = f
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+672))
	X = 0
	if base.B2i32(p != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != X) == X {
		c = f
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	Fn9306(m, b+640, b+304, b+288)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	c = f
	goto a
r:
	W = b + 624
	if F == 0 {
		c = W
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	bl = Fn10003(m, b+352)
	a = m.M
	if bl == 0 {
		c = W
		goto a
	}
	goto s
g:
	Z = b + 624
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bA) == 87824 {
		c = Z
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	Fn9117(m, b+672, b+432, b+416)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	c = Z
	goto a
q:
	Y = b + 624
	if K == 0 {
		c = Y
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aU
	bp = Fn10003(m, b+448)
	a = m.M
	if bp == 0 {
		c = Y
		goto a
	}
	goto g
c:
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bB) == 87824 {
		c = l3
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	Fn9117(m, b+672, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	c = l3
	goto a
p:
	if L == 0 {
		c = l3
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	br = Fn10003(m, b+272)
	a = m.M
	if br == 0 {
		c = l3
		goto a
	}
	goto c
	goto c
}
func Fn9890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, g, y, k, z, A, B, C, D, E, l, n, F int32
	var G, H, I, J, K, L, N, o, p, O, P, Q, R, S, T, q int32
	var r, U, V, W, h, X, Y, Z, i, aa, ab, ac, j, ad, ae, af int32
	var c, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, s, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, e, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, f, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, t, u, bG, bH float64
	_, _, _ = Y, ab, ae
	v = m.G0
	b = v - 2896
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(w-(b+816)) < 131073 {
		goto d
	}
	Fn8678(m, b+816)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < g {
		goto i
	}
	if g == 67 {
		goto j
	}
	if g != 72 {
		goto e
	}
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bE))+12))
	if z == y {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	Fn10157(m, b+784, b+400, 1236496, 6352808)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if B == 6 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9875(m, b+720, b+384, b+368, b+352, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
m:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
b:
	m.G0 = b + 2896
	return
a:
	return
f:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
c:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bB
	Fn9627(m, b+768, b+496, b+480, b+464)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
o:
	ac = m.G0
	j = ac - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(j))) = 33554836
	ad = *(*int32)(unsafe.Add(a, _consts[27]))
	ae = Fn9991(m, ad, 33554854, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = m.G0
	i = Z - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	aa = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = Fn9991(m, aa, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(h))) = 33554836
	X = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = Fn9991(m, X, 33554854, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	Fn10157(m, b+752, b+144, 1236496, 6359000)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if R == 6 {
		goto r
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	Fn9875(m, b+720, b+128, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	goto b
s:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aT
	Fn8778(m, b+704, b+688)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(s+-1) {
		goto t
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+704))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto h
	}
	goto c
k:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	Fn9191(m, b+800, b+240, b+224, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto n
l:
	bF = *(*float64)(unsafe.Add(a, uint32(b)+784))
	l = base.I32_trunc_sat_f64_u(bF)
	n = *(*int32)(unsafe.Add(a, uint32(k+l)))
	if 10033 <= uint32(n) {
		goto q
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	F = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[90])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+720, base.I64_extend_i32_u(l)|8589934592, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
j:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9230(m, l0, b+192, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	if g == 81 {
		goto s
	}
	if g != 195 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	Fn9200(m, l0, b+448, b+432, b+416)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	Fn10157(m, b+736, b+656, 1236496, 6358928)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if K == 6 {
		goto u
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	Fn9875(m, b+720, b+640, b+624, b+608, b+592)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
v:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bd
	goto f
t:
	if s == 0 {
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	I = Fn10003(m, b+672)
	a = m.M
	if I == 0 {
		goto c
	}
	goto h
u:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+736))
	o = base.I32_trunc_sat_f64_u(bG)
	p = *(*int32)(unsafe.Add(a, uint32(N+o)))
	if 10033 <= uint32(p) {
		goto p
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	O = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[90])))
	m.T0[O].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+720, base.I64_extend_i32_u(o)|8589934592, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto v
r:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = base.I32_trunc_sat_f64_u(bH)
	r = *(*int32)(unsafe.Add(a, uint32(T+q)))
	if 10033 <= uint32(r) {
		goto o
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = f
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	U = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[90])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+720, base.I64_extend_i32_u(q)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn9949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, g, y, k, z, A, B, C, D, E, l, n, F int32
	var G, H, I, J, K, L, N, o, p, O, P, Q, R, S, T, q int32
	var r, U, V, W, h, X, Y, Z, i, aa, ab, ac, j, ad, ae, af int32
	var c, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, s, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, e, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, f, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, t, u, bG, bH float64
	_, _, _ = Y, ab, ae
	v = m.G0
	b = v - 2864
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(w-(b+784)) < 131073 {
		goto d
	}
	Fn8678(m, b+784)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < g {
		goto i
	}
	if g == 67 {
		goto j
	}
	if g != 72 {
		goto e
	}
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(bE))+12))
	if z == y {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	Fn10157(m, b+752, b+400, 1236512, 6357272)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if B == 6 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9875(m, b+720, b+384, b+368, b+352, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
m:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aJ
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
b:
	m.G0 = b + 2864
	return
a:
	return
f:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
c:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bB
	Fn9178(m, b+768, b+496, b+480, b+464)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
o:
	ac = m.G0
	j = ac - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(j))) = 33554836
	ad = *(*int32)(unsafe.Add(a, _consts[27]))
	ae = Fn9991(m, ad, 33554854, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = m.G0
	i = Z - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	aa = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = Fn9991(m, aa, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(h))) = 33554836
	X = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = Fn9991(m, X, 33554854, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	Fn10157(m, b+736, b+144, 1236512, 6363104)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if R == 6 {
		goto r
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	Fn9875(m, b+720, b+128, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	goto b
s:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aT
	Fn8778(m, b+704, b+688)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(s+-1) {
		goto t
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+704))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto h
	}
	goto c
k:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	Fn8730(m, b+768, b+240, b+224, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto n
l:
	bF = *(*float64)(unsafe.Add(a, uint32(b)+752))
	l = base.I32_trunc_sat_f64_u(bF)
	n = *(*int32)(unsafe.Add(a, uint32(k+l)))
	if 10033 <= uint32(n) {
		goto q
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	F = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[90])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+720, base.I64_extend_i32_u(l)|8589934592, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
j:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9229(m, l0, b+192, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	if g == 81 {
		goto s
	}
	if g != 195 {
		goto e
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	Fn9198(m, l0, b+448, b+432, b+416)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	Fn10157(m, b+752, b+656, 1236512, 6357344)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if K == 6 {
		goto u
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	Fn9875(m, b+720, b+640, b+624, b+608, b+592)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
v:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bd
	goto f
t:
	if s == 0 {
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	I = Fn10003(m, b+672)
	a = m.M
	if I == 0 {
		goto c
	}
	goto h
u:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+752))
	o = base.I32_trunc_sat_f64_u(bG)
	p = *(*int32)(unsafe.Add(a, uint32(N+o)))
	if 10033 <= uint32(p) {
		goto p
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	O = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[90])))
	m.T0[O].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+720, base.I64_extend_i32_u(o)|8589934592, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto v
r:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+736))
	q = base.I32_trunc_sat_f64_u(bH)
	r = *(*int32)(unsafe.Add(a, uint32(T+q)))
	if 10033 <= uint32(r) {
		goto o
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = f
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	U = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[90])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+720, base.I64_extend_i32_u(q)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn10024(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[88]))
	b = int32(uint32(l0) >> 13)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+b))))
	switch f + -1 {
	case 0:
		goto a
	case 1:
		goto b
	default:
		c = d
	}
c:
	return c
b:
	i = *(*int32)(unsafe.Add(a, _consts[89]))
	j = *(*int32)(unsafe.Add(a, uint32(i+b*12)+8))
	c = j << 13
	goto c
a:
	g = *(*int32)(unsafe.Add(a, _consts[89]))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g+b*12))))
	return h
}
