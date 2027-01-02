package p235

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p234"
	"unsafe"
)

func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, h, i, f, d, I, g, j, J, k, e, l, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at int32
	var c, au, av, n, aw, ax, ay, o, p, az, aA, aB, aC, aD, aE, aF int64
	var aG, q, aH, aI, aJ, aK, aL, r, aM, aN, aO, aP, aQ, s, aR, aS int64
	var aT, aU, aV, t, aW, aX, aY, aZ, a0, u, a1, a2, a3, a4, a5, v int64
	var a6, a7, a8, a9, ba, w, bb, bc, bd, be, bf, x, bg, bh, bi, bj int64
	var bk, y, bl, bm, bn, bo, bp, z, bq, br, bs, bt, bu, A, bv, bw int64
	var bx, by, bz, B, bA, bB, bC, bD, bE, C, bF, bG, bH, bI, bJ, D int64
	var bK, bL, bM, E int64
	var bN float64
	F = m.G0
	b = F - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+880)) < 131073 {
		goto b
	}
	Fn8678(m, b+880)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	h = 0
	i = 1
	f = Fn10114(m, h, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	I = Fn10113(m, d+3300, h)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	j = f + g
	J = 6
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_convert_i32_u(I)
	Fn10056(m, f)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = av
	k = 2
	Fn9120(m, b+848, k)
	a = m.M
	bN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	e = g + base.I32_trunc_sat_f64_u(bN)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	if l != 0 {
		goto c
	}
	K = Fn10115(m, 448712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(K)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	aw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	Fn9394(m, b+576, b+544, 2263992, b+528)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	aB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	Fn9304(m, b+576, b+512, b+496, b+480)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn10113(m, d+3291, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(O)
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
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
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(l)
	goto d
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	Fn9166(m, b+864, b+464, 104256, b+448, 3971688, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn10113(m, d+3302, 0)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(S)
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	Fn9166(m, b+576, b+432, 104272, b+416, 3972264, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aL
	U = Fn10113(m, d+3306, 0)
	a = m.M
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(U)
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	Fn9166(m, b+576, b+400, 104392, b+384, 3972624, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aQ
	W = Fn10113(m, d+3299, 0)
	a = m.M
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(W)
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	Fn9166(m, b+576, b+368, 102224, b+352, 3973344, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aV
	Y = Fn10113(m, d+3303, 0)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(Y)
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	Fn9166(m, b+576, b+336, 105000, b+320, 3973488, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a0
	aa = Fn10113(m, d+3296, 0)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aa)
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	Fn9166(m, b+576, b+304, 104320, b+288, 3973848, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a5
	ac = Fn10113(m, d+3304, 0)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ac)
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	Fn9166(m, b+576, b+272, 102328, b+256, 3974496, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ba
	ae = Fn10113(m, d+3292, 0)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ae)
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn9166(m, b+576, b+240, 105048, b+224, 3974712, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bf
	ag = Fn10113(m, d+3294, 0)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ag)
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	Fn9166(m, b+576, b+208, 105072, b+192, 3975144, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bk
	ai = Fn10113(m, d+3293, 0)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ai)
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	Fn9166(m, b+576, b+176, 104976, b+160, 3975576, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bp
	ak = Fn10113(m, d+3301, f)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(ak)
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn9166(m, b+576, b+144, 104296, b+128, 3977160, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bu
	am = Fn10113(m, d+3305, 0)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(am)
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn9166(m, b+576, b+112, 104368, b+96, 3977520, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bz
	ao = Fn10113(m, d+3295, 0)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(ao)
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn9166(m, b+576, b+80, 105024, b+64, 3977952, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bE
	aq = Fn10113(m, d+3297, 0)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aq)
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn9166(m, b+576, b+48, 104232, b+32, 3978384, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bJ
	as = Fn10113(m, d+3298, 0)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(as)
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn9166(m, b+576, b+16, 104352, b, 3978744, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2928
	return
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, h, d, Z, r, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, l, s, e, al, am, t, an, ao, ap, aq, ar, as, at int32
	var n, u, f, au, av, v, aw, ax, ay, i, j, w, x, az, aA, aB int32
	var aC, aD, aE, o, y, g, aF, aG, z, aH, aI, aJ int32
	var c, aK, aL, aM, k, aN, aO, aP, aQ, A, aR, aS, aT, aU, B, C int64
	var aV, aW, aX, aY, D, aZ, E, a0, a1, F, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, G, bd, H, be, p, bf, bg, I, bh, bi, bj int64
	var bk, bl, J, bm, bn, bo, bp, bq, br, bs, bt, K, bu, L, bv, bw int64
	var N, bx, by, bz, bA, bB, bC, bD, bE, bF, O int64
	var bG, P, Q, bH, bI, bJ, bK, bL, R, S, bM, bN, bO, bP, q, T float64
	var bQ, bR, bS, bT, U, V, bU float64
	W = m.G0
	b = W - 2848
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(X-(b+784)) < 131073 {
		goto d
	}
	Fn8678(m, b+784)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	d = h + l1
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	r = h + Z
	bG = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bG
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	Fn10157(m, b+736, b+496, 3152, 5577504)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	aN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	Fn9870(m, b+592, b+480, b+464, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(A+-1) {
		goto h
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+592))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto c
	}
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2848
	return
a:
	return
c:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	Fn10157(m, b+768, b+416, 710344, 5577576)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if ae != 72 {
		goto i
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+768))
	af = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bH))+12))
	if af == 0 {
		goto j
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	Fn10157(m, b+2832, b+256, 111680, 5577648)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aV
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bI
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	Fn10157(m, b+2832, b+240, 3152, 5577720)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	Fn10157(m, b+672, b+224, 721672, 5577792)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(E+-1) {
		goto k
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+672))
	S = float64(0)
	l = base.F64_gt(R, S) | base.F64_lt(R, S) ^ 1
e:
	s = 5
	Fn9120(m, b+656, s)
	a = m.M
	bM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	e = h + base.I32_trunc_sat_f64_u(bM)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ai)
	al = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aY)
	am = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4692700783940993024
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bJ
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bK
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	if t != 0 {
		goto l
	}
	an = Fn10115(m, 752344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(an)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	Fn9394(m, b+2832, b+192, 2497056, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
m:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	Fn9870(m, b+752, b+160, b+144, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
h:
	if A == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	ac = Fn10003(m, b+432)
	a = m.M
	if ac != 0 {
		goto b
	}
	goto c
i:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	Fn10157(m, b+656, b+400, 111680, 6302400)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn10157(m, b+2832, b+384, 3152, 6302472)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	bS = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bS
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	Fn10157(m, b+624, b+368, 721672, 6302544)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(L+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = float64(0)
	o = base.F64_gt(U, V) | base.F64_lt(U, V) ^ 1
f:
	y = 5
	Fn9120(m, b+608, y)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(b)+608))
	g = h + base.I32_trunc_sat_f64_u(bU)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aC)
	aF = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aF)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bt)
	aG = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4692700783940993024
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bR
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = bT
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = base.F64_convert_i32_u(o)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if z != 0 {
		goto o
	}
	aH = Fn10115(m, 907712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aH)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	bx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	Fn9394(m, b+2832, b+336, 5578008, b+320)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
p:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn9870(m, b+2832, b+304, b+288, b+272)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
j:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn10157(m, b+2832, b+112, 3152, 5577864)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bd
	bN = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bN
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bP = *(*float64)(unsafe.Add(a, uint32(b)+736))
	Fn10157(m, b+2832, b+96, 721672, 5577936)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = q
	if 1 < uint64(p+-1) {
		goto q
	}
	T = float64(0)
	n = base.F64_gt(q, T) | base.F64_lt(q, T) ^ 1
g:
	u = 5
	Fn9120(m, b+688, u)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	f = h + base.I32_trunc_sat_f64_u(bQ)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ar)
	au = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(au)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(G)
	av = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4692700783940993024
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bP
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bO
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	if v != 0 {
		goto r
	}
	aw = Fn10115(m, 752400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aw)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	Fn9394(m, b+2832, b+64, 2497128, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
s:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	i = Fn10049(m, ay, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	w = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	Fn10109(m, i, x, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(i)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn9301(m, b+752, b+w, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
k:
	if base.B2i32(E == 0) != 0 {
		l = 1
		goto e
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	ak = Fn10003(m, b+208)
	a = m.M
	l = base.B2i32(ak == 0)
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto m
q:
	if base.B2i32(p == 0) != 0 {
		n = 1
		goto g
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	at = Fn10003(m, b+80)
	a = m.M
	n = base.B2i32(at == 0)
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto s
n:
	if base.B2i32(L == 0) != 0 {
		o = 1
		goto f
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	aE = Fn10003(m, b+352)
	a = m.M
	o = base.B2i32(aE == 0)
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(z)
	goto p
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ao, b, ap, aq, D, r, d, ar, E, as, at, e, au, av, aw, ax int32
	var ay, az, aA, aB int32
	var n, aC, aD, s, t, aE, F, aF, aG, aH, aI, aJ, G, aK, H, aL int64
	var aM, o, I, J, K, L, aN, u, f, N, O, P, aO, v, Q, R int64
	var S, aP, w, aQ, aR, aS, aT, aU, aV, aW, aX, aY, p, T, U, V int64
	var W, aZ, x, X, Y, Z, a0, y, aa, ab, ac, ad, a1, z, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, q, ae, af, ag, ah, bb, A, ai, aj int64
	var ak, bc, B, al, am, an, bd, C, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp int64
	var g, h, bq, br, bs, bt, bu, i, c, bv, j, k, bw, l float64
	ao = m.G0
	b = ao - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ap-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aD
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = 4
	Fn9120(m, b+544, D)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = r + base.I32_trunc_sat_f64_u(bq)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aE)
	ar = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681570977488830464
	br = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = br
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	if E != 0 {
		goto u
	}
	as = Fn10115(m, 180424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(as)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	Fn9394(m, b+496, b+264, 2166432, b+248)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
v:
	e = r + l1
	bs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bs
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn10157(m, b+496, b+232, 99456, 2771232)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bt
	H = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	bu = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	Fn10157(m, b+496, b+216, 97168, 2771304)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	J = I + -1
	if 3 < uint64(J) {
		goto b
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto w
	}
	K = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(K) {
		goto x
	}
	L = K
y:
	u = L
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = *(*int64)(unsafe.Add(a, uint32(b)+584))
	N = f + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	O = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(O) {
		goto A
	}
	P = O
B:
	v = P
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674257520
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	Q = t + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	R = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(R) {
		goto D
	}
	S = R
E:
	w = S
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	bv = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bv
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn10157(m, b+496, b+152, 127032, 2771376)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	T = *(*int64)(unsafe.Add(a, uint32(b)+504))
	U = T + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	x = W
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	X = f + -1
	if 3 < uint64(X) {
		goto f
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto I
	}
	Y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Y) {
		goto J
	}
	Z = Y
K:
	y = Z
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674227656
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ab = aa + -1
	if 3 < uint64(ab) {
		goto g
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto L
	}
	ac = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ac) {
		goto M
	}
	ad = ac
N:
	z = ad
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	bw = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	Fn10157(m, b+496, b+88, 127056, 2771448)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	af = ae + -1
	if 3 < uint64(af) {
		goto h
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto O
	}
	ag = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ag) {
		goto P
	}
	ah = ag
Q:
	A = ah
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	ai = f + -1
	if 3 < uint64(ai) {
		goto i
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto R
	}
	aj = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aj) {
		goto S
	}
	ak = aj
T:
	B = ak
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674227632
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	al = s + -1
	if 3 < uint64(al) {
		goto j
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto U
	}
	am = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(am) {
		goto V
	}
	an = am
W:
	C = an
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto X
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	Fn10004(m, l0, b+24, b+8)
	a = m.M
Y:
	m.G0 = b + 2640
	return
a:
	return
u:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(E)
	goto v
b:
	u = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
w:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
Z:
	aN = Fn9997(m, i)
	a = m.M
	u = aN
	goto l
x:
	L = 9221120237041090560
	goto y
c:
	v = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
z:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
aa:
	aO = Fn9997(m, c)
	a = m.M
	v = aO
	goto m
A:
	P = 9221120237041090560
	goto B
d:
	w = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
C:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
ab:
	aP = Fn9997(m, h)
	a = m.M
	w = aP
	goto n
D:
	S = 9221120237041090560
	goto E
e:
	x = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
F:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
ac:
	aZ = Fn9997(m, j)
	a = m.M
	x = aZ
	goto o
G:
	W = 9221120237041090560
	goto H
f:
	y = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ad:
	a0 = Fn9997(m, c)
	a = m.M
	y = a0
	goto p
J:
	Z = 9221120237041090560
	goto K
g:
	z = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto q
L:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
ae:
	a1 = Fn9997(m, k)
	a = m.M
	z = a1
	goto q
M:
	ad = 9221120237041090560
	goto N
h:
	A = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
af:
	bb = Fn9997(m, l)
	a = m.M
	A = bb
	goto r
P:
	ah = 9221120237041090560
	goto Q
i:
	B = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ag:
	bc = Fn9997(m, c)
	a = m.M
	B = bc
	goto s
S:
	ak = 9221120237041090560
	goto T
j:
	C = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
U:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
ah:
	bd = Fn9997(m, g)
	a = m.M
	C = bd
	goto t
V:
	an = 9221120237041090560
	goto W
X:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto Y
}
func Fn1645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, ah, ai, aj, d, n, ak, al, am, u, v int32
	var an, ao, ap, aq, ar, as, at, au, w, f, x, h, av, aw, ax, ay int32
	var az, aA, i, aB, aC, aD, aE, aF, aG, aH, y, z, o, p, aI, q int32
	var j, g, r, aJ, aK, aL, A, B, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var C, aU, aV, aW, aX, aY int32
	var c, D, E, aZ, a0, a1, a2, a3, a4, F, a5, a6, G, H, a7, a8 int64
	var I, k, a9, ba, bb, J, bc, bd, K, L, be, bf, bg, bh, N, bi int64
	var bj, bk, bl, bm, l, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, O int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, P, bH, s, bI, bJ, bK int64
	var bL, bM, bN, e, Q, R, bO, bP, bQ, bR, bS, bT, S, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, T int64
	var U, V, t, b6, b7, b8, W, X, b9, Y, Z, aa, ab float64
	_, _ = ax, aE
	ac = m.G0
	b = ac - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ad-(b+816)) < 131073 {
		goto i
	}
	Fn8678(m, b+816)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	c = 0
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
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	Fn9878(m, b+800, b+512, b+496)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	Fn10157(m, b+784, b+480, 725912, 5802360)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	Fn10157(m, b+768, b+464, 837736, 5802432)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(F+-1) {
		goto m
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+768))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto d
	}
j:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2864
	return
a:
	return
k:
	Fn10017(m, 42, 96968)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	Fn9878(m, b+752, b+432, b+416)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = t
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	n = d + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	b6 = *(*float64)(unsafe.Add(a, uint32(n)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = b6
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bb
	Fn9870(m, b+736, b+400, b+384, b+368)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if J == 0 {
		goto k
	}
	if J != 7 {
		goto q
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto k
	}
q:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	Fn10157(m, b+576, b+352, 433968, 5802504)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	Fn10157(m, b+688, b+336, 837488, 5802576)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bh
	N = 37
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(u)
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
	v = d + u
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1616)))
	b8 = *(*float64)(unsafe.Add(a, uint32(v)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bk
	Fn9120(m, b+672, 2)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	Fn10157(m, b+656, b+320, 725912, 5802648)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	Fn9876(m, b+640, b+304, b+288, b+272, b+256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if ap == 0 {
		goto n
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	Fn9166(m, b+576, b+240, 722080, b+224, 5802720, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(O+-1) {
		goto r
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+704))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto l
	}
e:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	Fn10157(m, b+576, b+160, 725912, 5802864)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	bH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bH
	w = 0
	s = P & 4294967295
	if s != 7 {
		i = w
		goto f
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f = base.I32_trunc_sat_f64_u(b9)
	x = d + f
	h = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if h == 0 {
		i = f
		goto f
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	av = Fn9094(m, b+144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		i = f
		goto f
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ay+az+h*24)+22)))
	if aA == 0 {
		goto s
	}
	i = f
f:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	Fn8826(m, b+576, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bN
	Y = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aC = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(Y))))
	y = w
	z = i
	Z = Y
	o = aC
	p = 65536
t:
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	if o == 0 {
		goto u
	}
	q = d + base.I32_trunc_sat_f64_u(Z)
	j = 0
	g = y + d + 4
	r = d
v:
	if p != 65536 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aJ) <= uint32(j) {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aK) <= uint32(j) {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = *(*int64)(unsafe.Add(a, uint32(r+aL)))
	if e == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(e) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
h:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bP
y:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d+z)+6)))
	if p == aO {
		goto b
	}
	if s != 7 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	if aP == aI {
		goto b
	}
z:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn9434(m, b+544, b+112, b+96)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(S+-1) {
		goto A
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto b
	}
c:
	C = j + 1
	if o != C {
		j = C
		g = g + 12
		r = r + 8
		goto v
	}
u:
	if s == 0 {
		goto p
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	Fn9166(m, b+576, b+16, 837736, b, 5802936, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto j
m:
	if F == 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a6
	ai = Fn10003(m, b+448)
	a = m.M
	if ai != 0 {
		goto j
	}
	goto d
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if as == 0 {
		goto o
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bC
	Fn9166(m, b+576, b+192, 837488, b+176, 5802792, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bE
	goto e
r:
	if O == 0 {
		goto e
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto e
	}
	goto l
s:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	aH = *(*int32)(unsafe.Add(a, uint32(aF+aG+h*24)+8))
	y = aH + 8
	z = f
	Z = t
	o = aD
	p = h
	goto t
g:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	goto h
w:
	B = 4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g+B))))
	if aM&B == 0 {
		goto c
	}
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if Q == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aN)
	goto y
x:
	if e&4398046511104 != 0 {
		A = b + 576
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto h
b:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	Fn9074(m, b+528, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	Fn8736(m, b+576, b+48, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
A:
	if S == 0 {
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	aR = Fn10003(m, b+80)
	a = m.M
	if aR == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, n, o, ab, e, i, ac, c, p, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var q, ax, ay, az, aA, r, aB, aC, aD, aE, aF, aG, aH int32
	var d, aI, aJ, aK, s, aL, aM, aN, aO, aP, aQ, aR, aS, t, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, u, v, w, a1, j, x, y, z, A, a2 int64
	var k, B, C, D, E, a3, l, F, G, a4, a5, a6, a7, a8, a9, ba int64
	var bb, H, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, I, bs, bt, bu, J, K, L, bv, bw, bx, by, bz, bA, bB int64
	var bC, N, O, P, bD, bE, bF, bG, bH, bI, bJ, Q, R, S, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, T int64
	var bW, f, bX, U, V, g, h, W, X, bY, bZ, b0, b1, b2, b3 float64
	Y = m.G0
	b = Y - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Z-(b+704)) < 131073 {
		goto f
	}
	Fn8678(m, b+704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + l1
	bW = *(*float64)(unsafe.Add(a, uint32(o)+24))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bW
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	Fn10157(m, b+640, b+448, 487888, 4353936)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	e = b + 576
	i = b + 432
	ac = m.G0
	c = ac - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto p
	}
	if p != 33 {
		goto q
	}
	aP = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	Fn8721(m, c+32, c+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aS
	Fn8779(m, e, c)
	a = m.M
g:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(t+-1) {
		goto r
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto h
	}
i:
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
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*float64)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(bX))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[13]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(af)>>4) & 1)
	goto g
q:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto g
h:
	Fn9120(m, b+624, 4)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	Fn10157(m, b+608, b+400, 376, 4354008)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	Fn9306(m, b+560, b+384, b+368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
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
		goto s
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto t
	}
	w = v
u:
	j = w
j:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	g = *(*float64)(unsafe.Add(a, uint32(b)+640))
	x = *(*int64)(unsafe.Add(a, uint32(b)+648))
	y = x + -1
	if 3 < uint64(y) {
		goto c
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto w
	}
	A = z
x:
	k = A
k:
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	D = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(D) {
		goto z
	}
	E = D
A:
	l = E
l:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	Fn9895(m, b+592, b+352, b+336, b+320, 4, b+528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ak == 0 {
		goto B
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	Fn9166(m, b+560, b+304, 487888, b+288, 4354080, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	Fn10157(m, b+688, b+272, 151160, 4354152)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(H+-1) {
		goto C
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto e
	}
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(bY))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(as)
E:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	Fn9067(m, b+560, b+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bs
	if base.I32_wrap_i64(I) != 72 {
		goto F
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	av = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if av != 4 {
		goto G
	}
	J = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn9085(m, b+560, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	q = base.B2i32(L == 1)
H:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bw != 1 {
		goto n
	}
	if q == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(b0, b1)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bZ))
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	Fn9083(m, b+560, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
J:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2752
	return
r:
	if t == 0 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	ag = Fn10003(m, b+416)
	a = m.M
	if ag == 0 {
		goto i
	}
	goto h
b:
	j = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
s:
	if base.F64_ge(f, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	a1 = Fn9997(m, f)
	a = m.M
	j = a1
	goto j
t:
	w = 9221120237041090560
	goto u
c:
	k = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
v:
	if base.F64_ge(g, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	a2 = Fn9997(m, g)
	a = m.M
	k = a2
	goto k
w:
	A = 9221120237041090560
	goto x
d:
	l = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
y:
	if base.F64_ge(h, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	a3 = Fn9997(m, h)
	a = m.M
	l = a3
	goto l
z:
	E = 9221120237041090560
	goto A
N:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	Fn10157(m, b+656, b+240, 487888, 4354224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if ap == 0 {
		goto O
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn9166(m, b+560, b+224, 151160, b+208, 4354296, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto m
C:
	if H == 0 {
		goto e
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	an = Fn10003(m, b+256)
	a = m.M
	if an != 0 {
		goto m
	}
	goto e
D:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	Fn9872(m, b+672, b+192)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto E
F:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	az = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if az != 4 {
		goto P
	}
	Q = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9085(m, b+560, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	bK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bK
	r = base.B2i32(S == 1)
Q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bL != 1 {
		goto o
	}
	if r == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(b2, b3)
R:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aC == 0 {
		goto N
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	Fn9166(m, b+560, b+112, 352, b+96, 4354368, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto J
G:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4607182418800017408
	q = 1
	goto H
n:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	Fn9558(m, b+560, b+64, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	goto I
P:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4607182418800017408
	r = 1
	goto Q
o:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	Fn9558(m, b+560, b+144, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	goto R
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, ap, aq, ar, u, c, i, as, j, l, at, v, w, x, au int32
	var av, aw, ax, ay, n, y, z, az, k, o, aA, A, B, C, aB, D int32
	var E, f, F, p, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var H, I, J, K, aN, aO, aP, aQ, aR int32
	var d, L, aS, aT, aU, aV, aW, aX, aY, aZ, N, a0, a1, a2, O, P int64
	var Q, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, R, bd, g, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, S, T int64
	var bu, U, bv, bw, bx, by, bz, V, W, bA, bB, q, bC, X, Y, bD int64
	var bE, bF, bG, bH, bI, Z, bJ, aa, ab, ac, ad, bK, bL, bM, bN, ae int64
	var af, bO, bP, bQ, bR, ag int64
	var bS, bT, bU, bV, bW, bX, bY, ah, ai, r, bZ, e, b0, b1, b2, h float64
	var aj, s, ak, al, t, am, an, b3 float64
	ao = m.G0
	b = ao - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ap-(b+640)) < 131073 {
		goto e
	}
	Fn8678(m, b+640)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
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
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L == d {
		goto f
	}
	if L != 7 {
		goto k
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto f
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	Fn10157(m, b+608, b+432, 368, 3275736)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aV
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto l
	}
	i = u
m:
	if i == 0 {
		j = u
		goto n
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = as
n:
	if j == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[14])))
	if int32(uint32(l)>>16) != j {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	v = c + at
	w = l & 65535
	x = w << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aX
	bU = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bU
o:
	N = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	if base.I32_wrap_i64(N) != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	bV = *(*float64)(unsafe.Add(a, uint32(b)+608))
	av = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bV))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(av)
q:
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if base.I32_wrap_i64(O) != 4 {
		goto r
	}
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	Fn9070(m, b+528, 1, b+368, b+352)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a6
	bW = *(*float64)(unsafe.Add(a, uint32(b)+608))
	r = bW
s:
	if base.F64_ge(r, float64(0)) == 0 {
		goto t
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto u
	}
	n = 0
v:
	y = c + n
	e = r
w:
	z = 0
	if n == z {
		k = z
		goto x
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	k = az
x:
	if k == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+3275880+k<<2&28)))
	if int32(uint32(o)>>16) != k {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = c + aA
	B = o & 65535
	C = B << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	b0 = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = b0
y:
	R = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = e
	D = base.I32_wrap_i64(R)
	if D != 72 {
		goto z
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto i
	}
	f = base.I32_trunc_sat_f64_u(e)
A:
	if 2147483646 < uint32(f) {
		goto j
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto j
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	F = base.I32_trunc_sat_f64_u(b1)
	p = c + F
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aC) <= uint32(f) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aD) <= uint32(f) {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aE+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
c:
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bu
	if base.I32_wrap_i64(T) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(F)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	bv = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	Fn9424(m, b+560, b+224, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
C:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
d:
	by = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bz
	Fn10157(m, b+528, b+208, 289520, 3275952)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	bA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	Fn9900(m, b+544, b+192, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	bC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	if base.I32_wrap_i64(q) != 4 {
		goto D
	}
	X = 4632092954238910464
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	bD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn9070(m, b+528, 6, b+144, b+128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bG
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	t = b2
E:
	am = float64(0)
	if base.F64_gt(t, am)|base.F64_lt(t, am) != 0 {
		goto F
	}
	an = base.F64_add(e, float64(-1))
	if base.F64_ge(an, float64(0)) != 0 {
		e = an
		goto w
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(l1)
	K = c + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1056)))
	b3 = *(*float64)(unsafe.Add(a, uint32(K)+1048))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	Fn10157(m, b+528, b+112, 376, 3276024)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn8763(m, b+464, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	ad = 4688238141121757184
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	bK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	Fn9218(m, b+528, b+80, b+64, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	Fn9870(m, b+528, b+32, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
F:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2688
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = base.I32_trunc_sat_f64_u(bT)
	goto m
g:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	Fn9162(m, b+528, b+416, 261336, 3275808)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto o
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a2
	Fn9872(m, b+592, b+400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto q
r:
	if O != 1 {
		goto G
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ah = bX
H:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	ai = base.F64_add(ah, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ai
	r = ai
	goto s
G:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	Fn9067(m, b+528, b+384)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ah = bY
	goto H
u:
	n = base.I32_trunc_sat_f64_u(bZ)
	goto v
h:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	Fn9162(m, b+528, b+336, 261336, 3275880)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto y
b:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	goto c
z:
	if D&-129 != 67 {
		goto I
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	Fn9060(m, b+528, b+288, b+272)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bn
	goto d
i:
	if base.F64_gt(e, float64(0)) != 0 {
		goto J
	}
	E = 0
K:
	f = E
	goto A
J:
	E = -1
	goto K
j:
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	Fn9878(m, b+576, b+256, b+240)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
B:
	if g&4398046511104 != 0 {
		G = b + 528
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
I:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	Fn9878(m, b+528, b+320, b+304)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	goto d
D:
	if q == 1 {
		H = b + 608
		goto L
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	Fn9067(m, b+528, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	H = b + 528
L:
	h = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
N:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	al = base.F64_convert_i32_u(J & 49)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = al
	t = al
	goto E
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		I = 0
		goto O
	}
	aj = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aj)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto P
	}
	ak = s
Q:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
O:
	J = I
	goto N
P:
	ak = base.F64_add(s, aj)
	goto Q
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, b, al, am, an, c, r, ao, ap, aq, ar, as, at, au, d, av int32
	var e, n, aw, s, t, u, ax, ay, az, v, f, aA, g, o, aB, w int32
	var x, y, aC, aD, aE, aF, aG, z, h, aH, i, p, aI, A, B, C int32
	var aJ, aK, aL, aM, aN, D, j, aO, k, q, aP, E, F, G, aQ, aR int32
	var aS, aT, aU int32
	var l, H, aV, aW, aX, I, J, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, K, L, bk int64
	var bl, N, bm, bn, bo, bp, bq, br, bs, bt, O, P, Q, R, bu, bv int64
	var S, bw, bx, T, U, by, bz, bA, bB, bC, bD, bE, bF, V, W, bG int64
	var bH, X, bI, bJ, bK, bL, Y, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, Z, aa, bZ, b0, ab, ac, b1, b2, b3, b4, ad int64
	var b5, b6, b7, ae, af, b8, b9, ag, ah, ca, cb, ai, aj, cc, cd float64
	ak = m.G0
	b = ak - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(al-(b+752)) < 131073 {
		goto e
	}
	Fn8678(m, b+752)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	an = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	r = c + l1
	H = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	b5 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	aV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	Fn10157(m, b+704, b+544, 376, 3593472)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	Fn8763(m, b+656, b+528)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	J = 4688568681804857344
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	Fn9218(m, b+688, b+512, b+496, b+480)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	Fn9876(m, b+624, b+464, b+448, b+432, b+416)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	Fn10157(m, b+736, b+400, 111736, 3593544)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	Fn10157(m, b+720, b+384, 97528, 3593616)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	au = Fn10129(m, b+368, 102208, 10)
	a = m.M
	if au == 0 {
		goto b
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bg == 7 {
		goto m
	}
	d = 0
n:
	if d == 0 {
		e = an
		goto o
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = av
o:
	if e == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[15])))
	if int32(uint32(n)>>16) != e {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	s = c + aw
	t = n & 65535
	u = t << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	b7 = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b7
p:
	K = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bl
	Fn9881(m, b+608, b+336, b+320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(N+-1) {
		goto q
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+608))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto c
	}
b:
	z = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto r
	}
	h = z
s:
	if h == 0 {
		i = z
		goto t
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aH
t:
	if i == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[16])))
	if int32(uint32(p)>>16) != i {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	A = c + aI
	B = p & 65535
	C = B << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	cb = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cb
u:
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	Fn9881(m, b+672, b+160, b+144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(X+-1) {
		goto v
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto h
	}
d:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 2800
	return
a:
	return
w:
	Fn10017(m, 42, 96824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = base.I32_trunc_sat_f64_u(b6)
	goto n
f:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	Fn9162(m, b+624, b+352, 267976, 3593688)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto p
c:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bp
	v = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto y
	}
	f = v
z:
	if f == 0 {
		g = v
		goto A
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aA
A:
	if g == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[17])))
	if int32(uint32(o)>>16) != g {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	w = c + aB
	x = o & 65535
	y = x << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	b9 = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b9
B:
	O = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	R = 4630122629401935872
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	Fn9870(m, b+592, b+272, b+256, b+240)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(S+-1) {
		goto C
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto j
	}
	goto b
q:
	if N == 0 {
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	az = Fn10003(m, b+304)
	a = m.M
	if az != 0 {
		goto b
	}
	goto c
y:
	f = base.I32_trunc_sat_f64_u(b8)
	goto z
i:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	Fn9162(m, b+624, b+288, 264544, 3593760)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto B
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == 0 {
		goto x
	}
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	Fn9166(m, b+624, b+208, 143928, b+192, 3593832, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bB
	goto b
C:
	if S == 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	aE = Fn10003(m, b+224)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto j
r:
	h = base.I32_trunc_sat_f64_u(ca)
	goto s
g:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	Fn9162(m, b+624, b+176, 306272, 3593904)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto u
h:
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	Fn10157(m, b+624, b+112, 111736, 3593976)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Y
	bM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
	if base.I32_wrap_i64(Y) == 0 {
		goto w
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	Fn9166(m, b+624, b+96, 127912, b+80, 3594048, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	D = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bV == 7 {
		goto D
	}
	j = D
E:
	if j == 0 {
		k = D
		goto F
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aO
F:
	if k == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[18])))
	if int32(uint32(q)>>16) != k {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	E = c + aP
	F = q & 65535
	G = F << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	cd = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cd
l:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	Fn10157(m, b+624, b+48, 111736, 3594192)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	Fn9870(m, b+624, b+32, b+16, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto d
v:
	if X == 0 {
		goto d
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	aL = Fn10003(m, b+128)
	a = m.M
	if aL == 0 {
		goto d
	}
	goto h
D:
	j = base.I32_trunc_sat_f64_u(cc)
	goto E
k:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	Fn9162(m, b+624, b+64, 245744, 3594120)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn2361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ao, b, ap, aq, D, r, d, ar, E, as, at, e, au, av, aw, ax int32
	var ay, az, aA, aB int32
	var n, aC, aD, s, t, aE, F, aF, aG, aH, aI, aJ, G, aK, H, aL int64
	var aM, o, I, J, K, L, aN, u, f, N, O, P, aO, v, Q, R int64
	var S, aP, w, aQ, aR, aS, aT, aU, aV, aW, aX, aY, p, T, U, V int64
	var W, aZ, x, X, Y, Z, a0, y, aa, ab, ac, ad, a1, z, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, q, ae, af, ag, ah, bb, A, ai, aj int64
	var ak, bc, B, al, am, an, bd, C, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp int64
	var g, h, bq, br, bs, bt, bu, i, c, bv, j, k, bw, l float64
	ao = m.G0
	b = ao - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ap-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aD
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = 4
	Fn9120(m, b+544, D)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = r + base.I32_trunc_sat_f64_u(bq)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aE)
	ar = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681768339826016256
	br = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = br
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	if E != 0 {
		goto u
	}
	as = Fn10115(m, 185024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(as)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	Fn9394(m, b+496, b+264, 2171472, b+248)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
v:
	e = r + l1
	bs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bs
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn10157(m, b+496, b+232, 102328, 2790528)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bt
	H = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	bu = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	Fn10157(m, b+496, b+216, 166336, 2790600)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	J = I + -1
	if 3 < uint64(J) {
		goto b
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto w
	}
	K = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(K) {
		goto x
	}
	L = K
y:
	u = L
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = *(*int64)(unsafe.Add(a, uint32(b)+584))
	N = f + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	O = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(O) {
		goto A
	}
	P = O
B:
	v = P
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674188352
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	Q = t + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	R = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(R) {
		goto D
	}
	S = R
E:
	w = S
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	bv = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bv
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn10157(m, b+496, b+152, 166360, 2790672)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	T = *(*int64)(unsafe.Add(a, uint32(b)+504))
	U = T + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	x = W
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	X = f + -1
	if 3 < uint64(X) {
		goto f
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto I
	}
	Y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Y) {
		goto J
	}
	Z = Y
K:
	y = Z
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674188328
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ab = aa + -1
	if 3 < uint64(ab) {
		goto g
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto L
	}
	ac = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ac) {
		goto M
	}
	ad = ac
N:
	z = ad
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	bw = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	Fn10157(m, b+496, b+88, 164720, 2790744)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	af = ae + -1
	if 3 < uint64(af) {
		goto h
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto O
	}
	ag = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ag) {
		goto P
	}
	ah = ag
Q:
	A = ah
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	ai = f + -1
	if 3 < uint64(ai) {
		goto i
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto R
	}
	aj = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aj) {
		goto S
	}
	ak = aj
T:
	B = ak
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674189968
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	al = s + -1
	if 3 < uint64(al) {
		goto j
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto U
	}
	am = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(am) {
		goto V
	}
	an = am
W:
	C = an
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto X
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	Fn10004(m, l0, b+24, b+8)
	a = m.M
Y:
	m.G0 = b + 2640
	return
a:
	return
u:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(E)
	goto v
b:
	u = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
w:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
Z:
	aN = Fn9997(m, i)
	a = m.M
	u = aN
	goto l
x:
	L = 9221120237041090560
	goto y
c:
	v = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
z:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
aa:
	aO = Fn9997(m, c)
	a = m.M
	v = aO
	goto m
A:
	P = 9221120237041090560
	goto B
d:
	w = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
C:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
ab:
	aP = Fn9997(m, h)
	a = m.M
	w = aP
	goto n
D:
	S = 9221120237041090560
	goto E
e:
	x = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
F:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
ac:
	aZ = Fn9997(m, j)
	a = m.M
	x = aZ
	goto o
G:
	W = 9221120237041090560
	goto H
f:
	y = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ad:
	a0 = Fn9997(m, c)
	a = m.M
	y = a0
	goto p
J:
	Z = 9221120237041090560
	goto K
g:
	z = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto q
L:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
ae:
	a1 = Fn9997(m, k)
	a = m.M
	z = a1
	goto q
M:
	ad = 9221120237041090560
	goto N
h:
	A = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
af:
	bb = Fn9997(m, l)
	a = m.M
	A = bb
	goto r
P:
	ah = 9221120237041090560
	goto Q
i:
	B = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ag:
	bc = Fn9997(m, c)
	a = m.M
	B = bc
	goto s
S:
	ak = 9221120237041090560
	goto T
j:
	C = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
U:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
ah:
	bd = Fn9997(m, g)
	a = m.M
	C = bd
	goto t
V:
	an = 9221120237041090560
	goto W
X:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto Y
}
func Fn3116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ao, b, ap, aq, D, r, d, ar, E, as, at, e, au, av, aw, ax int32
	var ay, az, aA, aB int32
	var n, aC, aD, s, t, aE, F, aF, aG, aH, aI, aJ, G, aK, H, aL int64
	var aM, o, I, J, K, L, aN, u, f, N, O, P, aO, v, Q, R int64
	var S, aP, w, aQ, aR, aS, aT, aU, aV, aW, aX, aY, p, T, U, V int64
	var W, aZ, x, X, Y, Z, a0, y, aa, ab, ac, ad, a1, z, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, q, ae, af, ag, ah, bb, A, ai, aj int64
	var ak, bc, B, al, am, an, bd, C, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp int64
	var g, h, bq, br, bs, bt, bu, i, c, bv, j, k, bw, l float64
	ao = m.G0
	b = ao - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ap-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aD
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	D = 4
	Fn9120(m, b+544, D)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = r + base.I32_trunc_sat_f64_u(bq)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aE)
	ar = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681495111186513920
	br = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = br
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	if E != 0 {
		goto u
	}
	as = Fn10115(m, 182936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(as)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	Fn9394(m, b+496, b+264, 2169312, b+248)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
v:
	e = r + l1
	bs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bs
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn10157(m, b+496, b+232, 98352, 2781456)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bt
	H = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	bu = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	Fn10157(m, b+496, b+216, 127160, 2781528)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	J = I + -1
	if 3 < uint64(J) {
		goto b
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto w
	}
	K = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(K) {
		goto x
	}
	L = K
y:
	u = L
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = *(*int64)(unsafe.Add(a, uint32(b)+584))
	N = f + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	O = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(O) {
		goto A
	}
	P = O
B:
	v = P
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674227528
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = v
	Q = t + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	R = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(R) {
		goto D
	}
	S = R
E:
	w = S
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	bv = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bv
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	Fn10157(m, b+496, b+152, 131176, 2781600)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	T = *(*int64)(unsafe.Add(a, uint32(b)+504))
	U = T + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	x = W
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	X = f + -1
	if 3 < uint64(X) {
		goto f
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto I
	}
	Y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Y) {
		goto J
	}
	Z = Y
K:
	y = Z
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674223512
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ab = aa + -1
	if 3 < uint64(ab) {
		goto g
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto L
	}
	ac = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ac) {
		goto M
	}
	ad = ac
N:
	z = ad
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	bw = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	Fn10157(m, b+496, b+88, 127048, 2781672)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	af = ae + -1
	if 3 < uint64(af) {
		goto h
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto O
	}
	ag = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ag) {
		goto P
	}
	ah = ag
Q:
	A = ah
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	ai = f + -1
	if 3 < uint64(ai) {
		goto i
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto R
	}
	aj = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aj) {
		goto S
	}
	ak = aj
T:
	B = ak
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	al = s + -1
	if 3 < uint64(al) {
		goto j
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto U
	}
	am = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(am) {
		goto V
	}
	an = am
W:
	C = an
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto X
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	Fn10004(m, l0, b+24, b+8)
	a = m.M
Y:
	m.G0 = b + 2640
	return
a:
	return
u:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(E)
	goto v
b:
	u = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
w:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
Z:
	aN = Fn9997(m, i)
	a = m.M
	u = aN
	goto l
x:
	L = 9221120237041090560
	goto y
c:
	v = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
z:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
aa:
	aO = Fn9997(m, c)
	a = m.M
	v = aO
	goto m
A:
	P = 9221120237041090560
	goto B
d:
	w = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
C:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
ab:
	aP = Fn9997(m, h)
	a = m.M
	w = aP
	goto n
D:
	S = 9221120237041090560
	goto E
e:
	x = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
F:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
ac:
	aZ = Fn9997(m, j)
	a = m.M
	x = aZ
	goto o
G:
	W = 9221120237041090560
	goto H
f:
	y = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ad:
	a0 = Fn9997(m, c)
	a = m.M
	y = a0
	goto p
J:
	Z = 9221120237041090560
	goto K
g:
	z = aa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto q
L:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
ae:
	a1 = Fn9997(m, k)
	a = m.M
	z = a1
	goto q
M:
	ad = 9221120237041090560
	goto N
h:
	A = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
af:
	bb = Fn9997(m, l)
	a = m.M
	A = bb
	goto r
P:
	ah = 9221120237041090560
	goto Q
i:
	B = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ag:
	bc = Fn9997(m, c)
	a = m.M
	B = bc
	goto s
S:
	ak = 9221120237041090560
	goto T
j:
	C = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
U:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
ah:
	bd = Fn9997(m, g)
	a = m.M
	C = bd
	goto t
V:
	an = 9221120237041090560
	goto W
X:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto Y
}
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, h, d, Z, r, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, l, s, e, al, am, t, an, ao, ap, aq, ar, as, at int32
	var n, u, f, au, av, v, aw, ax, ay, i, j, w, x, az, aA, aB int32
	var aC, aD, aE, o, y, g, aF, aG, z, aH, aI, aJ int32
	var c, aK, aL, aM, k, aN, aO, aP, aQ, A, aR, aS, aT, aU, B, C int64
	var aV, aW, aX, aY, D, aZ, E, a0, a1, F, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, G, bd, H, be, p, bf, bg, I, bh, bi, bj int64
	var bk, bl, J, bm, bn, bo, bp, bq, br, bs, bt, K, bu, L, bv, bw int64
	var N, bx, by, bz, bA, bB, bC, bD, bE, bF, O int64
	var bG, P, Q, bH, bI, bJ, bK, bL, R, S, bM, bN, bO, bP, q, T float64
	var bQ, bR, bS, bT, U, V, bU float64
	W = m.G0
	b = W - 2848
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(X-(b+784)) < 131073 {
		goto d
	}
	Fn8678(m, b+784)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	d = h + l1
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	r = h + Z
	bG = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bG
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	Fn10157(m, b+736, b+496, 3152, 5578872)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	aN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	Fn9870(m, b+592, b+480, b+464, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(A+-1) {
		goto h
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+592))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto c
	}
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2848
	return
a:
	return
c:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	Fn10157(m, b+768, b+416, 710344, 5578944)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if ae != 72 {
		goto i
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+768))
	af = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bH))+12))
	if af == 0 {
		goto j
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	Fn10157(m, b+2832, b+256, 111680, 5579016)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aV
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bI
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	Fn10157(m, b+2832, b+240, 3152, 5579088)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	Fn10157(m, b+672, b+224, 721672, 5579160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(E+-1) {
		goto k
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+672))
	S = float64(0)
	l = base.F64_gt(R, S) | base.F64_lt(R, S) ^ 1
e:
	s = 5
	Fn9120(m, b+656, s)
	a = m.M
	bM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	e = h + base.I32_trunc_sat_f64_u(bM)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ai)
	al = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aY)
	am = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4678082227093897216
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bJ
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bK
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	if t != 0 {
		goto l
	}
	an = Fn10115(m, 752456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(an)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	Fn9394(m, b+2832, b+192, 2497200, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
m:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	Fn9870(m, b+752, b+160, b+144, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
h:
	if A == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	ac = Fn10003(m, b+432)
	a = m.M
	if ac != 0 {
		goto b
	}
	goto c
i:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	Fn10157(m, b+656, b+400, 111680, 6302688)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn10157(m, b+2832, b+384, 3152, 6302760)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	bS = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bS
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	Fn10157(m, b+624, b+368, 721672, 6302832)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(L+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = float64(0)
	o = base.F64_gt(U, V) | base.F64_lt(U, V) ^ 1
f:
	y = 5
	Fn9120(m, b+608, y)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(b)+608))
	g = h + base.I32_trunc_sat_f64_u(bU)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aC)
	aF = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aF)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bt)
	aG = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4678082227093897216
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bR
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = bT
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = base.F64_convert_i32_u(o)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	if z != 0 {
		goto o
	}
	aH = Fn10115(m, 907768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aH)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	bx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	Fn9394(m, b+2832, b+336, 5579376, b+320)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
p:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn9870(m, b+2832, b+304, b+288, b+272)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
j:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	Fn10157(m, b+2832, b+112, 3152, 5579232)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bd
	bN = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bN
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bO = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bP = *(*float64)(unsafe.Add(a, uint32(b)+736))
	Fn10157(m, b+2832, b+96, 721672, 5579304)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = q
	if 1 < uint64(p+-1) {
		goto q
	}
	T = float64(0)
	n = base.F64_gt(q, T) | base.F64_lt(q, T) ^ 1
g:
	u = 5
	Fn9120(m, b+688, u)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	f = h + base.I32_trunc_sat_f64_u(bQ)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ar)
	au = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(au)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(G)
	av = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4678082227093897216
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bP
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bO
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	if v != 0 {
		goto r
	}
	aw = Fn10115(m, 752512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aw)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	Fn9394(m, b+2832, b+64, 2497272, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
s:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	i = Fn10049(m, ay, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	w = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	Fn10109(m, i, x, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(i)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn9301(m, b+752, b+w, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
k:
	if base.B2i32(E == 0) != 0 {
		l = 1
		goto e
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	ak = Fn10003(m, b+208)
	a = m.M
	l = base.B2i32(ak == 0)
	goto e
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto m
q:
	if base.B2i32(p == 0) != 0 {
		n = 1
		goto g
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	at = Fn10003(m, b+80)
	a = m.M
	n = base.B2i32(at == 0)
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto s
n:
	if base.B2i32(L == 0) != 0 {
		o = 1
		goto f
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	aE = Fn10003(m, b+352)
	a = m.M
	o = base.B2i32(aE == 0)
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(z)
	goto p
}
func Fn3826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, p, d, e, ag, f, l, ah, q, r, s, ai, aj int32
	var ak, al, am, an, t, ao, ap, aq, u, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, v, g, aC, h, n, aD, w, x, y, aE, z, aF int32
	var aG, aH, aI int32
	var c, aJ, aK, aL, aM, A, B, aN, aO, aP, aQ, C, aR, aS, aT, aU int64
	var aV, aW, D, aX, aY, i, aZ, a0, a1, E, F, a2, a3, a4, a5, j int64
	var a6, a7, a8, a9, ba, bb, bc, bd, G, be, bf, H, I, J, K, bg int64
	var bh, bi, bj, L, N, O, P, bk, bl, bm, bn, k, bo, bp, bq, br int64
	var bs, bt, o, Q, bu, bv, bw, bx, R, S, T, by, U, V, bz, bA int64
	var W, X, bB, bC, bD, bE, bF, bG, bH, bI, Y int64
	var bJ, bK, Z, aa, bL, bM, ab, ac, bN, bO, bP, bQ float64
	ad = m.G0
	b = ad - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ae-(b+832)) < 131073 {
		goto d
	}
	Fn8678(m, b+832)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 7 {
		goto m
	}
	e = p
n:
	if e == 0 {
		f = p
		goto o
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = ag
o:
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(l)>>16) != f {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	q = d + ah
	r = l & 65535
	s = r << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	bK = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bK
p:
	A = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	Fn9870(m, b+624, b+544, b+528, b+512)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(C+-1) {
		goto q
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto f
	}
b:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2880
	return
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(bJ)
	goto n
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	Fn9162(m, b+640, b+560, 296088, 3468696)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	Fn10157(m, b+800, b+480, 97528, 3468768)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
	am = Fn10129(m, b+464, 99776, 20)
	a = m.M
	if am != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if D == 0 {
		goto g
	}
	if D != 7 {
		goto r
	}
	bL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bL) == 0 {
		goto g
	}
r:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	Fn10157(m, b+640, b+448, 146936, 3468840)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aZ
	if i == 0 {
		goto b
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+800))
	t = base.I32_trunc_sat_f64_u(bM)
	if i != 7 {
		goto s
	}
	if t == 0 {
		goto b
	}
s:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn10113(m, ap+2169, ao)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aq)
	u = base.I32_wrap_i64(i)
	if u == 81 {
		goto t
	}
	if u != 72 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	if ar == 0 {
		goto v
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	Fn10157(m, b+720, b+288, 296120, 3469416)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	Fn9870(m, b+736, b+272, b+256, b+240)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
w:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bb
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = o
	if base.I32_wrap_i64(o) != 0 {
		goto x
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto b
	}
x:
	v = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu == 7 {
		goto y
	}
	g = v
z:
	if g == 0 {
		h = v
		goto A
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aC
A:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[27])))
	if int32(uint32(n)>>16) != h {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	w = d + aD
	x = n & 65535
	y = x << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bv
	bP = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bP
j:
	R = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	z = d + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(z)+144)))
	bQ = *(*float64)(unsafe.Add(a, uint32(z)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	Fn10157(m, b+640, b+96, 235304, 3469560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	Fn10157(m, b+640, b+80, 128032, 3469632)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn10157(m, b+656, b+64, 128016, 3469704)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	Fn9876(m, b+640, b+48, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
q:
	if C == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	ak = Fn10003(m, b+496)
	a = m.M
	if ak == 0 {
		goto b
	}
	goto f
k:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bt
	goto h
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	Fn9626(m, b+704, b+336, b+320, b+304)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto k
g:
	Fn10017(m, 42, 96968)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	L = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn10157(m, b+688, b+176, 296120, 6206640)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	bk = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	Fn9870(m, b+752, b+160, b+144, b+128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
t:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	Fn8778(m, b+592, b+432)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(G+-1) {
		goto B
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto l
	}
	goto c
v:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn8725(m, b+736, b+224, b+208, b+192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto w
l:
	H = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	Fn10157(m, b+672, b+400, 296120, 6206568)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	bg = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	Fn9870(m, b+704, b+384, b+368, b+352)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto k
B:
	if G == 0 {
		goto c
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	av = Fn10003(m, b+416)
	a = m.M
	if av == 0 {
		goto c
	}
	goto l
y:
	g = base.I32_trunc_sat_f64_u(bO)
	goto z
i:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	Fn9162(m, b+640, b+112, 245448, 3469488)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, b, am, an, d, c, u, v, j, ao, w, ap, aq, ar, as, at int32
	var x, g, au, av, y, aw, ax, z, ay, A, B, e, az, C, aA, aB int32
	var aC, aD, D, E, i, aE, F, aF, aG, aH, aI, aJ, G, h, aK, aL int32
	var H, aM, aN, I, aO, J, K, f, aP, L, aQ, aR, aS, N, O, q int32
	var o, aT, aU, aV, aW, k, P, aX, p, Q, l, aY, R, aZ, a0 int32
	var n, a1, S, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, T int64
	var be, bf, bg, U, V, bh, W, bi, bj, bk, bl, bm, bn, X, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, Y, bA, bB, bC, Z, aa int64
	var bD, bE, bF, bG, bH, ab, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ac int64
	var bR, bS, bT int64
	var ad, bU, ae, r, bV, bW, bX, af, bY, s, ag, bZ, b0, b1, ah, ai float64
	var b2, b3, b4, aj, b5, t, ak, b6, b7, b8 float64
	al = m.G0
	b = al - 4720
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(am-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ad
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(u) & 255
	bU = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	v = 3
	Fn9120(m, b+560, v)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(b)+560))
	j = d + base.I32_trunc_sat_f64_u(ae)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(a1)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693353069214171136
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = bU
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = ad
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if w != 0 {
		goto d
	}
	ap = Fn10115(m, 644104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ap)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	Fn9394(m, b+2624, b+368, 2396472, b+352)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	r = base.F64_convert_i32_u(l1)
	bV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bV
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	Fn10157(m, b+2624, b+336, 621792, 4642224)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	Fn2992(m, b+4704, l1, b+320, b+304)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	bX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	x = 5
	Fn9120(m, b+480, x)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+480))
	g = d + base.I32_trunc_sat_f64_u(af)
	au = 49922
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(au)
	av = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bW
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = bX
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if y != 0 {
		goto f
	}
	aw = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(aw)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	be = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	Fn9394(m, b+4688, b+288, 2378112, b+272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+480))
	s = bY
g:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+488)))
	Fn3499(m, l0, l1, b+256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = r
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(A) & 255
	B = 5
	Fn9120(m, b+512, B)
	a = m.M
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	e = d + base.I32_trunc_sat_f64_u(bZ)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ae
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = s
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a5)
	b0 = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = b0
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	az = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ag
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if C != 0 {
		goto h
	}
	aA = Fn10115(m, 644144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aA)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	Fn9394(m, b+2624, b+240, 2396544, b+224)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	b1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 33030144 <= uint32(b+2624) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aC-(b+2624)) < 131073 {
		goto c
	}
	Fn8678(m, b+2624)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	ah = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = base.I64_extend_i32_u(D) & 255
	E = 4
	Fn9120(m, b+528, E)
	a = m.M
	ai = *(*float64)(unsafe.Add(a, uint32(b)+528))
	i = d + base.I32_trunc_sat_f64_u(ai)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(bn)
	aE = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693390796206899200
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = b1
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = ah
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if F != 0 {
		goto j
	}
	aF = Fn10115(m, 644200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(aF)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	bo = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	Fn9394(m, b+2624, b+208, 2396616, b+192)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
k:
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b2
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	Fn10157(m, b+2624, b+176, 621792, 4642224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn2992(m, b+4704, l1, b+160, b+144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	G = 5
	Fn9120(m, b+480, G)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = d + base.I32_trunc_sat_f64_u(aj)
	aK = 49922
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(aK)
	aL = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = b3
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = b4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if H != 0 {
		goto l
	}
	aM = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(aM)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	Fn9394(m, b+4688, b+128, 2378112, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	t = b5
m:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+488)))
	Fn3499(m, b+2624, l1, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = r
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	ak = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(J) & 255
	K = 5
	Fn9120(m, b+2624, K)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	f = d + base.I32_trunc_sat_f64_u(b6)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ai
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = t
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(br)
	b7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = b7
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aP = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = ak
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if L != 0 {
		goto n
	}
	aQ = Fn10115(m, 644248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aQ)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	bI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn9394(m, b+2624, b+80, 2396688, b+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	aS = 2
	N = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[39]))))
	q = N * 12
	o = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[41])))
	if uint32(aT) <= uint32(o) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40]))) = o + O
	aU = *(*int32)(unsafe.Add(a, _consts[42]))
	aV = 72
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(o)>>4)))) = uint8(aV)
	k = o
q:
	P = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	p = aX + k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	bL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	Fn10109(m, k, 0, b+48)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	Fn10109(m, k, 1, b+32)
	a = m.M
	Q = 2
	Fn9120(m, b+2624, Q)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	b8 = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = d + base.I32_trunc_sat_f64_u(b8)
	aY = 72
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = base.F64_convert_i32_u(k)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if R != 0 {
		goto r
	}
	aZ = Fn10115(m, 644320)
	a = m.M
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aZ)
	bR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9394(m, b+2624, b+16, 2396760, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
s:
	m.G0 = b + 4720
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(w)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(y)
	s = af
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(C)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(F)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(H)
	t = aj
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(L)
	goto o
p:
	aW = Fn10019(m, O, 72)
	a = m.M
	k = aW
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(R)
	goto s
}
func Fn4282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, al, q, am, h, g, r, i, j, c, s, an, ao int32
	var t, ap, aq, ar, as, u, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var v, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, aM int32
	var d, x, y, aN, aO, z, A, aP, B, aQ, aR, aS, aT, e, aU, aV int64
	var aW, aX, f, C, D, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, E, ba, bb, bc, bd, F, G, H, be, bf, bg, bh, I, J, K int64
	var L, N, bi, O, bj, bk, bl, bm, k, l, P, Q, bn, bo, bp, R int64
	var S, bq, br, bs, bt, bu, bv, bw, bx, T, U, n, by, V, bz, bA int64
	var W, X, bB, bC, o, p, Y, Z, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, aa, ab, ac, ad, ae, af, bL, ag, ah, bM, bN float64
	ai = m.G0
	b = ai - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aj-(b+816)) < 131073 {
		goto j
	}
	Fn8678(m, b+816)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	y = 4683884624831578112
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	Fn9900(m, b+800, b+544, b+528)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	aP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	q = 0
	B = A & 4294967295
	if B == 72 {
		h = q
		goto m
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	Fn9115(m, b+768, b+512)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	Fn10116(m, b+496)
	a = m.M
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	h = base.I32_trunc_sat_f64_u(bJ)
m:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+784))
	r = base.I32_trunc_sat_f64_u(bK)
	i = g + r
	j = g + h
	c = q
n:
	if B != 72 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s <= c {
		goto d
	}
	if uint32(s) <= uint32(c) {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(an) <= uint32(c) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+ao+c<<3)))
	if e == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = n
	by = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = by
	if base.I32_wrap_i64(n) != 0 {
		W = n
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(r)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	Fn9424(m, b+736, b+96, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	W = bA
q:
	X = W
	w = c + 1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	bN = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bN
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	Fn10157(m, b+672, b+80, 268120, 3709896)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn10157(m, b+704, b+64, 433048, 3709968)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = 4683806559506006016
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	Fn9876(m, b+672, b+48, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		c = w
		goto n
	}
a:
	return
e:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	goto f
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if a1 != 0 {
		goto s
	}
	if h == 0 {
		goto t
	}
s:
	Fn10117(m)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	Fn9116(m, b+672, b+448)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
t:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	Fn10157(m, b+784, b+432, 103960, 3710040)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	Fn9881(m, b+608, b+416, b+400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(E+-1) {
		goto u
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto k
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2864
	return
o:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	Fn9207(m, b+672, b+480)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aX
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aq) < 3 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ar) <= 2 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+as)+16))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
h:
	D = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(D+-1) {
		goto w
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto i
	}
	goto d
p:
	if e&4398046511104 != 0 {
		t = b + 672
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
g:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = C
	goto h
v:
	if f&4398046511104 != 0 {
		u = b + 640
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	X = a0
	w = c
	goto r
w:
	if D == 0 {
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	at = Fn10003(m, b+464)
	a = m.M
	if at != 0 {
		goto d
	}
	goto i
k:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	Fn10157(m, b+672, b+368, 214592, 3710112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	Fn10157(m, b+752, b+352, 111736, 3710184)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(H+-1) {
		goto x
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+752))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto l
	}
	goto b
u:
	if E == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	ax = Fn10003(m, b+384)
	a = m.M
	if ax == 0 {
		goto b
	}
	goto k
l:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	Fn10157(m, b+672, b+320, 214592, 3710256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	Fn10157(m, b+672, b+304, 111736, 3710328)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	v = g + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(v)+272)))
	bL = *(*float64)(unsafe.Add(a, uint32(v)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	Fn9878(m, b+592, b+288, b+272)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(O+-1) {
		goto y
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto c
	}
	goto b
x:
	if H == 0 {
		goto b
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	aA = Fn10003(m, b+336)
	a = m.M
	if aA == 0 {
		goto b
	}
	goto l
c:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	Fn10157(m, b+672, b+240, 268120, 3710400)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	Fn10157(m, b+672, b+224, 433048, 3710472)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bn
	bM = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bM
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	Fn9900(m, b+720, b+208, b+192)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	S = 4684309586075713536
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	Fn9933(m, b+672, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
y:
	if O == 0 {
		goto c
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	aE = Fn10003(m, b+256)
	a = m.M
	if aE != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, g, l, az, d, y, aA, aB, aC, aD, aE int32
	var n, z, A, s, aF, aG, aH, B, aI, C, t, aJ, aK, aL, aM, aN int32
	var aO, aP, D, c, h, aQ, o, u, aR, E, F, G, H, aS, I, i int32
	var aT, p, v, aU, J, K, L, N, aV, O, j, aW, q, w, aX, P int32
	var Q, R, S, aY, T, k, aZ, r, x, a0, U, V, W, X, a1, a2 int32
	var a3, a4, a5 int32
	var e, Y, a6, a7, Z, a8, a9, ba, bb, bc, bd, be, bf, aa, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, ab, ac, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, ad, ae, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, af, ag, f, ah, bS, bT, bU, ai int64
	var bV, bW, bX, bY, bZ, b0, b1, aj, b2, b3, b4, b5, b6, b7, b8, ak int64
	var b9, ca, cb, cc, cd, ce, cf, al, cg, ch, ci, cj int64
	var am, an, ck, ao, ap, cl, aq, ar, as, at, cm, cn, co, cp, cq, cr float64
	var cs, ct float64
	au = m.G0
	b = au - 2720
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(av-(b+656)) < 131073 {
		goto f
	}
	Fn8678(m, b+656)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(Y+-1) {
		goto s
	}
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 897632)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	Fn8752(m, b+640, b+472)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	g = b + 592
	l = b + 456
	az = m.G0
	d = az - 48
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if y == 6 {
		goto t
	}
	if y != 33 {
		goto u
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bd
	Fn8721(m, d+32, d+16)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bf
	Fn8779(m, g, d)
	a = m.M
i:
	m.G0 = d + 48
	aa = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(aa+-1) {
		goto v
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if Y == 0 {
		goto h
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	ax = Fn10003(m, b+488)
	a = m.M
	if ax == 0 {
		goto h
	}
	goto g
t:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	ck = *(*float64)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+base.I32_trunc_sat_f64_u(ck))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[13]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aC)>>4) & 1)
	goto i
u:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -2251799813685248
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	Fn9895(m, b+624, b+424, b+408, b+392, 0, b+584)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	n = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if n < 6 {
		goto b
	}
	if n&2147483519 == 67 {
		goto b
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+624))
	z = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cl) != z) == z {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if ac != 1 {
		goto w
	}
	if ab != 1 {
		goto c
	}
	if base.F64_ne(ar, aq) != 0 {
		goto c
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aN == 0 {
		goto x
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	af = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = af
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	Fn9121(m, b+2704, b+168, b+152, b+136)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bT
	aP = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aP == 0 {
		goto y
	}
	D = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cm = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bU == 7 {
		goto z
	}
	h = D
A:
	if h == 0 {
		o = D
		goto B
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	o = aQ
B:
	if o == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[44])))
	if int32(uint32(u)>>16) != o {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aR = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + aR
	F = u & 65535
	G = 3
	H = F << (uint(G) % 32)
	cn = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(E+H+u&65528)+8)) = cn
	*(*uint8)(unsafe.Add(a, uint32(E+F+H&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(G) {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b0
	I = 0
	co = *(*float64)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if b1 == 7 {
		goto C
	}
	i = I
D:
	if i == 0 {
		p = I
		goto E
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	p = aT
E:
	if p == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[45])))
	if int32(uint32(v)>>16) != p {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + aU
	K = v & 65535
	L = 3
	N = K << (uint(L) % 32)
	cp = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(J+N+v&65528)+8)) = cp
	*(*uint8)(unsafe.Add(a, uint32(J+K+N&524224))) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < uint32(L) {
		goto o
	}
	Fn10056(m, i)
	a = m.M
o:
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b7
	O = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if b8 == 7 {
		goto F
	}
	j = O
G:
	if j == 0 {
		q = O
		goto H
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	q = aW
H:
	if q == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[46])))
	if int32(uint32(w)>>16) != q {
		goto p
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	P = c + aX
	Q = w & 65535
	R = 3
	S = Q << (uint(R) % 32)
	cr = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(P+S+w&65528)+8)) = cr
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < uint32(R) {
		goto q
	}
	Fn10056(m, j)
	a = m.M
q:
	cd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ce
	T = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l0)))
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cf == 7 {
		goto I
	}
	k = T
J:
	if k == 0 {
		r = T
		goto K
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	r = aZ
K:
	if r == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[47])))
	if int32(uint32(x)>>16) != r {
		goto r
	}
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	U = c + a0
	V = x & 65535
	W = 3
	X = V << (uint(W) % 32)
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(U+X+x&65528)+8)) = ct
	*(*uint8)(unsafe.Add(a, uint32(U+V+X&524224))) = uint8(al)
	if uint32(base.I32_wrap_i64(al)) < uint32(W) {
		goto e
	}
	Fn10056(m, k)
	a = m.M
e:
	m.G0 = b + 2720
	return
v:
	if aa == 0 {
		goto k
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	aD = Fn10003(m, b+440)
	a = m.M
	if aD == 0 {
		goto k
	}
	goto j
c:
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	Fn10157(m, b+608, b+312, 376, 6138168)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	B = n + -6
	if 27 < uint32(B) {
		goto d
	}
	if int32(1)<<(uint(B)%32)&134217731 == 0 {
		goto d
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	Fn8763(m, b+568, b+296)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+568))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+616))
	at = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+576))
	if ae != 1 {
		goto L
	}
	if ad != 1 {
		goto b
	}
	if base.F64_eq(as, at) != 0 {
		goto d
	}
	goto b
w:
	A = base.I32_wrap_i64(ab)
	s = base.I32_wrap_i64(ac)
	if s&-129 != 67 {
		goto M
	}
	if A&-129 == 67 {
		goto N
	}
M:
	if s != A {
		goto c
	}
	if s != 4 {
		goto O
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	aF = Fn10146(m, b+376, b+360)
	a = m.M
	if aF != 0 {
		goto c
	}
	goto b
N:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	aG = Fn10130(m, b+344, b+328)
	a = m.M
	if aG != 0 {
		goto b
	}
	goto c
O:
	if base.I32_trunc_sat_f64_u(ar) != base.I32_trunc_sat_f64_u(aq) {
		goto c
	}
	goto b
d:
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bL
	Fn8763(m, b+552, b+216)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	Fn9299(m, b+2704, b+200, b+184)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
L:
	C = base.I32_wrap_i64(ad)
	t = base.I32_wrap_i64(ae)
	if t&-129 != 67 {
		goto P
	}
	if C&-129 == 67 {
		goto Q
	}
P:
	if t != C {
		goto b
	}
	if t != 4 {
		goto R
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	aJ = Fn10146(m, b+280, b+264)
	a = m.M
	if aJ == 0 {
		goto d
	}
	goto b
Q:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	aK = Fn10130(m, b+248, b+232)
	a = m.M
	if aK == 0 {
		goto b
	}
	goto d
R:
	if base.I32_trunc_sat_f64_u(as) == base.I32_trunc_sat_f64_u(at) {
		goto d
	}
	goto b
y:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 43, 262008)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	h = base.I32_trunc_sat_f64_u(cm)
	goto A
l:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	Fn9166(m, b+2704, b+120, 97256, b+104, 6138240, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto m
C:
	i = base.I32_trunc_sat_f64_u(co)
	goto D
n:
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	Fn9166(m, b+2704, b+88, 129680, b+72, 6138312, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto o
F:
	j = base.I32_trunc_sat_f64_u(cq)
	goto G
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	Fn9166(m, b+2704, b+56, 897424, b+40, 6138384, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto q
I:
	k = base.I32_trunc_sat_f64_u(cs)
	goto J
r:
	cg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	Fn9166(m, b+2704, b+24, 316048, b+8, 6138456, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, ac, v, d, f, ad, g, p, ae, w, x int32
	var y, af, ag, ah, z, ai, A, h, aj, i, q, ak, B, C, D, al int32
	var j, am, E, e, an, F, ao, ap, G, k, aq, l, r, ar, H, I int32
	var J, as, at, au, av, aw, K, ax, ay, az, aA int32
	var c, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, L, N, aR, aS, O, P, aT, aU, aV, aW, t, aX, aY, n int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, Q, R int64
	var S, bd, be, bf, bg, bh, bi, bj, T, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, U, V, W, bt, bu, bv, bw, bx, u, by, bz, o, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 float64
	var b4 float64
	X = m.G0
	b = X - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Y-(b+768)) < 131073 {
		goto b
	}
	Fn8678(m, b+768)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if s == c {
		goto c
	}
	if s != 7 {
		goto l
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto c
	}
l:
	if base.I32_wrap_i64(s) != 9 {
		goto m
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aC
	Fn8799(m, b+736, b+432)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
n:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	Fn10157(m, b+704, b+416, 641704, 6188712)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto o
	}
	f = v
p:
	if f == 0 {
		g = v
		goto q
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = ad
q:
	if g == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[48])))
	if int32(uint32(p)>>16) != g {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	w = d + ae
	x = p & 65535
	y = x << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	bQ = *(*float64)(unsafe.Add(a, uint32(w+y+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bQ
r:
	L = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	Fn9900(m, b+688, b+384, b+368)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if O == 0 {
		goto s
	}
	if O != 7 {
		goto e
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bR) != 0 {
		goto e
	}
s:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
t:
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	if t == 0 {
		goto f
	}
	if t != 7 {
		goto u
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto f
	}
u:
	z = d + l1
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(z)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	bT = *(*float64)(unsafe.Add(a, uint32(z)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bT
	Fn9120(m, b+624, 2)
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	Fn9876(m, l0, b+320, b+304, b+288, b+272)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
v:
	m.G0 = b + 2816
	return
a:
	return
g:
	Fn10017(m, 42, 97192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	Fn10157(m, b+512, b+448, 46288, 6188640)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	goto n
o:
	f = base.I32_trunc_sat_f64_u(bP)
	goto p
d:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	Fn9162(m, b+512, b+400, 471712, 6188784)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto r
e:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	Fn9900(m, b+640, b+352, b+336)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto t
f:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a6
	A = 0
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto w
	}
	h = A
x:
	if h == 0 {
		i = A
		goto y
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aj
y:
	if i == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[49])))
	if int32(uint32(q)>>16) != i {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	B = d + ak
	C = q & 65535
	D = C << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	bV = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bV
z:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bc
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Q == 0 {
		goto A
	}
	if Q != 7 {
		j = l4
		goto i
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bW) != 0 {
		j = l4
		goto i
	}
A:
	j = b + 704
i:
	R = *(*int64)(unsafe.Add(a, uint32(j)))
	S = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	Fn9870(m, b+576, b+240, b+224, b+208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+736))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+744))
	E = 4
	Fn9120(m, b+560, E)
	a = m.M
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	e = d + base.I32_trunc_sat_f64_u(bZ)
	an = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681932167058554880
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = b0
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bY
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bX
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if F != 0 {
		goto B
	}
	ao = Fn10115(m, 902248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ao)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	Fn9394(m, b+512, b+192, 2618952, b+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
C:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	G = 0
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto D
	}
	k = G
E:
	if k == 0 {
		l = G
		goto F
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aq
F:
	if l == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[51])))
	if int32(uint32(r)>>16) != l {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	H = d + ar
	I = r & 65535
	J = I << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	b2 = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b2
k:
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = Fn10113(m, au+8570, at)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(av)
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	Fn4508(m, b+512, b+144, b+128, b+112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	by = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	if u == 0 {
		goto g
	}
	if u != 7 {
		goto G
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto g
	}
G:
	K = d + l1
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bz
	b4 = *(*float64)(unsafe.Add(a, uint32(K)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b4
	Fn9120(m, b+544, 2)
	a = m.M
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	Fn9876(m, b+528, b+96, b+80, b+64, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn9901(m, b+512, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto v
w:
	h = base.I32_trunc_sat_f64_u(bU)
	goto x
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	Fn9162(m, b+512, b+256, 709416, 6188856)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto z
B:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(F)
	goto C
D:
	k = base.I32_trunc_sat_f64_u(b1)
	goto E
j:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	Fn9162(m, b+512, b+160, 471712, 6188928)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, aF, aG, aH, D, g, h, aI, i, r, aJ, E, F, G int32
	var aK, aL, aM, aN, aO, H, I, J, aP, aQ, K, L, N, O, j, k int32
	var aR, l, s, aS, P, Q, R, aT, aU, aV, aW, S, d, n, aX, o int32
	var t, aY, T, U, V, aZ, a0, a1, a2, a3, W, a4, X, u, Y, a5 int32
	var a6, a7, p, v, a8, Z, aa, ab, a9, ba int32
	var c, bb, bc, bd, be, ac, ad, ae, bf, bg, bh, bi, bj, w, bk, af int64
	var ag, bl, bm, bn, bo, ah, ai, aj, bp, bq, br, bs, bt, bu, bv, bw int64
	var ak, al, bx, by, am, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var an, ao, bK, bL, bM, bN, ap, aq, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, x, bX, ar, bY, bZ, b0, b1, b2, b3, b4, as, at, b5, b6, au int64
	var b7, b8, b9, ca, e, av, y, aw, ax, z, ay, cb, f, az, A, aA float64
	var aB, B, aC, cc, cd, ce, cf, cg, ch, ci, cj, C, ck, q, cl float64
	aD = m.G0
	b = aD - 2608
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aE-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH != 0 {
		goto m
	}
	D = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto n
	}
	h = D
o:
	if h == 0 {
		i = D
		goto p
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = aI
p:
	if i == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[52])))
	if int32(uint32(r)>>16) != i {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	E = g + aJ
	F = r & 65535
	G = F << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bc
	b8 = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = b8
q:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3))) = ad
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ae
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf != ae {
		goto r
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_le(b9, float64(0)) == 0 {
		goto e
	}
b:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 2608
	return
a:
	return
n:
	h = base.I32_trunc_sat_f64_u(b7)
	goto o
d:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	Fn9162(m, b+2592, b+416, 450824, 4003656)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto q
e:
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	if base.I32_wrap_i64(w) != 4 {
		goto s
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	ag = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	Fn9070(m, b+512, 6, b+352, b+336)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+512))
	z = ca
t:
	ay = float64(0)
	if base.F64_gt(z, ay)|base.F64_lt(z, ay) != 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(ah) != 4 {
		goto u
	}
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	aj = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aj
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	Fn9070(m, b+528, 6, b+304, b+288)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+528))
	B = cb
v:
	aC = float64(0)
	if base.F64_gt(B, aC)|base.F64_lt(B, aC) != 1 {
		goto w
	}
	O = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto x
	}
	k = O
y:
	if k == 0 {
		l = O
		goto z
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(j+k)+6)))
	l = aR
z:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+l<<2&28)+uint32(_consts[53])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j+k)+12))
	P = j + aS
	Q = s & 65535
	R = Q << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bu
	cd = *(*float64)(unsafe.Add(a, uint32(P+R+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cd
A:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	Fn9881(m, b+2592, b+256, b+240)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
r:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	aL = Fn10149(m, b+400, b+384)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 1 {
		goto b
	}
	goto e
s:
	if w == 1 {
		H = b + 528
		goto B
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	Fn9067(m, b+2592, b+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = b + 2592
B:
	e = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
D:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	ax = base.F64_convert_i32_u(J & 10)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ax
	z = ax
	goto t
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		I = 0
		goto E
	}
	av = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), av)), e)
	if base.F64_lt(y, float64(0)) != 0 {
		goto F
	}
	aw = y
G:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aw))
E:
	J = I
	goto D
F:
	aw = base.F64_add(y, av)
	goto G
u:
	if ah == 1 {
		K = l3
		goto H
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	Fn9067(m, b+2592, b+320)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = b + 2592
H:
	f = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
J:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	aB = base.F64_convert_i32_u(N & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aB
	B = aB
	goto v
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		L = 0
		goto K
	}
	az = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), az)), f)
	if base.F64_lt(A, float64(0)) != 0 {
		goto L
	}
	aA = A
M:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
K:
	N = L
	goto J
L:
	aA = base.F64_add(A, az)
	goto M
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4611686018427387904
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = am
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz != am {
		goto N
	}
	ce = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(ce, float64(2)) != 0 {
		goto g
	}
h:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	S = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG == 7 {
		goto O
	}
	n = S
P:
	if n == 0 {
		o = S
		goto Q
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aX
Q:
	if o == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[54])))
	if int32(uint32(t)>>16) != o {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	T = d + aY
	U = t & 65535
	V = U << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bH
	cg = *(*float64)(unsafe.Add(a, uint32(T+V+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cg
R:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	Fn10157(m, b+496, b+176, 442040, 4003872)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	Fn9881(m, b+480, b+160, b+144)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_wrap_i64(ap) == 4 {
		goto S
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aq&4294967295 != 4 {
		goto T
	}
S:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	Fn9070(m, b+2592, 1, b+96, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	x = bS
	C = ch
U:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l2))) = C
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bX == 7 {
		goto V
	}
	u = 0
W:
	Y = d + u
	q = float64(0)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = q
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ar
	if x != ar {
		goto Y
	}
	if base.F64_lt(q, C) == 0 {
		goto b
	}
Z:
	if u != 0 {
		goto aa
	}
	p = 0
ab:
	if p == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+4003944+p<<2&28)))
	if int32(uint32(v)>>16) != p {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = d + a8
	aa = v & 65535
	ab = aa << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = b2
	cl = *(*float64)(unsafe.Add(a, uint32(Z+ab+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cl
k:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn9881(m, b+2592, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = base.F64_add(q, float64(1))
	goto X
x:
	k = base.I32_trunc_sat_f64_u(cc)
	goto y
f:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	Fn9162(m, b+2592, b+272, 444040, 4003728)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto A
g:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4611686018427387904
	goto h
N:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	aV = Fn10149(m, b+224, b+208)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 1 {
		goto h
	}
	goto g
O:
	n = base.I32_trunc_sat_f64_u(cf)
	goto P
i:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	Fn9162(m, b+2592, b+192, 441472, 4003800)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto R
T:
	if ap == 1 {
		W = b + 528
		goto ac
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	Fn9067(m, b+2592, b+128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	W = b + 2592
ac:
	ci = *(*float64)(unsafe.Add(a, uint32(W)))
	if aq == 1 {
		X = b + 480
		goto ad
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	Fn9067(m, b+432, b+112)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	X = b + 432
ad:
	cj = *(*float64)(unsafe.Add(a, uint32(X)))
	x = 1
	C = base.F64_sub(ci, cj)
	goto U
V:
	u = base.I32_trunc_sat_f64_u(ck)
	goto W
Y:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	a5 = Fn10149(m, b+64, b+48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != -1 {
		goto b
	}
	goto Z
aa:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+6)))
	p = a7
	goto ab
j:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	Fn9162(m, b+2592, b+32, 448552, 4003944)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5749(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var am, a, an, ao, ap, aq, ar, as, h, x, p, d, y, at, au, z int32
	var av, q, aw, ax, ay, A, az, aA, i, j, aB, B, aC, aD, C, r int32
	var aE, aF, aG, D, aH, aI, aJ, E, aK, aL, aM, aN, aO, aP, F, aQ int32
	var aR, aS, aT, k, aU int32
	var c, aV, aW, aX, aY, G, H, aZ, a0, a1, a2, e, a3, a4, a5, a6 int64
	var f, I, J, a7, a8, K, L, a9, N, ba, bb, s, O, P, bc, bd int64
	var Q, R, t, S, be, bf, bg, bh, bi, l, g, u, T, bj, bk, U int64
	var V, W, bl, bm, bn, bo, X, Y, bp, Z, bq, br, bs, v, bt, aa int64
	var ab, bu, bv, bw, bx, ac, ad, ae, af, by, bz, bA, bB, bC, bD, ag int64
	var bE, bF, bG, bH, bI, bJ, n, bK, bL, bM, ah int64
	var bN, bO, w, ai, bP, bQ, bR, bS, aj, ak, o, bT, al float64
	am = m.G0
	a = am - 2768
	m.G0 = a
	if 33030144 <= uint32(a+720) {
		goto l
	}
	an = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(an-(a+720)) < 131073 {
		goto l
	}
	Fn8678(m, a+720)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
l:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	aV = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aW
	Fn10157(m, a+704, a+416, 127048, 4737336)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aY
	Fn10157(m, a+688, a+400, 622128, 4737408)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = G
	bN = *(*float64)(unsafe.Add(b, uint32(a)+688))
	H = int64(*(*uint32)(unsafe.Add(b, uint32(a)+696)))
	if H == 72 {
		goto p
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a0
	Fn9115(m, a+672, a+384)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a2
	Fn10116(m, a+368)
	b = m.M
p:
	as = 0
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	x = base.I32_trunc_sat_f64_u(bN)
	p = h + x
	d = as
m:
	if H != 72 {
		goto q
	}
	y = *(*int32)(unsafe.Add(b, uint32(p)))
	if y <= d {
		goto n
	}
	if uint32(y) <= uint32(d) {
		goto c
	}
	at = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(at) <= uint32(d) {
		goto c
	}
	au = *(*int32)(unsafe.Add(b, uint32(p)+4))
	e = *(*int64)(unsafe.Add(b, uint32(h+au+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
d:
	L = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = L
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a9
	if base.I32_wrap_i64(L) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(x)
	N = 72
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = N
	ba = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ba
	Fn9424(m, a+640, a+320, d)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
s:
	i = d + 1
e:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bb
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = s
	O = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = O
	j = base.I32_wrap_i64(O)
	if uint32(j+-80) < 12 {
		u = s
		goto o
	}
	bP = *(*float64)(unsafe.Add(b, uint32(a)+656))
	P = 0
	if j == 72 {
		l = P
		goto f
	}
	if j == 195 {
		l = P
		goto f
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bd
	Fn9115(m, a+512, a+304)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Q
	Fn10116(m, a+288)
	b = m.M
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+640))
	B = base.I32_trunc_sat_f64_u(bQ)
	t = *(*int64)(unsafe.Add(b, uint32(a)+648))
	S = t & 4294967295
	if S != 0 {
		goto t
	}
	if B == 0 {
		l = t
		goto f
	}
t:
	be = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bf
	Fn8912(m, a+512, a+256)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bh
	Fn9207(m, a+512, a+240)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+520))
	bR = *(*float64)(unsafe.Add(b, uint32(a)+512))
	E = base.B2i32(S == 0) | base.B2i32(B != 0)
	aj = bR
	aa = bi
	ab = t
u:
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aa
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aj
	if ab != 0 {
		goto v
	}
	if E == 0 {
		goto w
	}
v:
	Fn10117(m)
	b = m.M
	bu = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bv
	Fn9116(m, a+512, a+160)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
w:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bx
	Fn10157(m, a+512, a+144, 622144, 4737480)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ac
	Fn10157(m, a+512, a+128, 139696, 4737552)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ae
	aN = Fn10129(m, a+112, 5712, 6)
	b = m.M
	if aN == 0 {
		d = i
		goto m
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bz
	Fn10157(m, a+576, a+96, 622144, 4737624)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bB
	Fn10157(m, a+560, a+80, 613520, 4737696)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bD
	F = 1
	ak = float64(1)
	ag = 2
	aQ = Fn10129(m, a+64, 613864, 8)
	b = m.M
	if aQ != 0 {
		k = F
		o = ak
		n = ag
		goto g
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bF
	Fn10157(m, a+544, a+48, 622144, 4737768)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bH
	Fn10157(m, a+528, a+32, 613520, 4737840)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bJ
	aT = Fn10129(m, a+16, 613504, 8)
	b = m.M
	if aT == 0 {
		d = i
		goto m
	}
	k = F
	o = ak
	n = ag
g:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if bK != 0 {
		goto x
	}
	bT = *(*float64)(unsafe.Add(b, uint32(a)+672))
	if base.I32_trunc_sat_f64_u(bT) == 0 {
		goto y
	}
x:
	Fn10117(m)
	b = m.M
	bL = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a))) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bM
	Fn9116(m, a+512, a)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
y:
	if k != 0 {
		goto z
	}
	ah = 2
A:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ah
	if k != 0 {
		goto B
	}
	al = float64(0)
C:
	*(*float64)(unsafe.Add(b, uint32(l0))) = al
	m.G0 = a + 2768
	return
a:
	return
n:
	k = 0
	o = float64(0)
	n = 0
	goto g
c:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = K
	goto d
q:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a4
	Fn9207(m, a+512, a+352)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = a6
	bO = *(*float64)(unsafe.Add(b, uint32(a)+672))
	q = h + base.I32_trunc_sat_f64_u(bO)
	aw = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aw) < 3 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(ax) <= 2 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(b, uint32(q)+4))
	f = *(*int64)(unsafe.Add(b, uint32(h+ay)+16))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = f
i:
	J = *(*int64)(unsafe.Add(b, uint32(a)+488))
	if 1 < uint64(J+-1) {
		goto E
	}
	w = float64(0)
	ai = *(*float64)(unsafe.Add(b, uint32(a)+480))
	if base.F64_gt(ai, w)|base.F64_lt(ai, w) != 1 {
		i = d
		goto e
	}
	k = 0
	o = w
	n = 0
	goto g
r:
	if e&4398046511104 != 0 {
		z = a + 512
		*(*int64)(unsafe.Add(b, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
h:
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = I
	goto i
D:
	if f&4398046511104 != 0 {
		A = a + 480
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto i
E:
	if J == 0 {
		i = d
		goto e
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a8
	az = Fn10003(m, a+336)
	b = m.M
	if az != 0 {
		goto n
	}
	i = d
	goto e
j:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+616))
	bS = *(*float64)(unsafe.Add(b, uint32(a)+608))
	E = 0
	aj = bS
	aa = bt
	ab = v
	goto u
b:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Y
	bp = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bp
	if base.I32_wrap_i64(Y) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(C)
	Z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Z
	bq = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bq
	Fn9424(m, a+592, a+272, 1)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
F:
	br = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bs
	v = l
	goto j
k:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = X
	goto b
o:
	if j&-129 != 67 {
		goto G
	}
	T = 1
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = T
	bj = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bk
	U = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = T
	Fn9060(m, a+608, a+192, a+176)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	v = u
	goto j
f:
	if j != 72 {
		u = l
		goto o
	}
	C = base.I32_trunc_sat_f64_u(bP)
	r = h + C
	aE = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(aE) < 2 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(aF) <= 1 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(b, uint32(r)+4))
	g = *(*int64)(unsafe.Add(b, uint32(h+aG)+8))
	if g == 0 {
		goto k
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(b, uint32(a)+520)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+512)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		D = a + 512
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
G:
	V = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = W
	bl = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = W
	Fn9878(m, a+512, a+224, a+208)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bo
	v = u
	goto j
z:
	ah = n
	goto A
B:
	al = o
	goto C
}
func Fn7067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aa, a, ab, ac, ad, ae, af, ag, h, ah, ai, aj, i, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, j, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, k, d, aK, aL, aM, g, l, n, o, p, aN, aO, aP, aQ, e int64
	var aR, aS, aT, aU, aV, aW, aX, aY, q, aZ, a0, r, s, t, u, a1 int64
	var a2, a3, a4, v, w, x, y, a5, a6, a7, a8, f, a9, ba, bb, bc int64
	var bd, be, z, A, B, C, D, E, bf, bg, F, bh, bi, G, bj, bk int64
	var bl, bm, H, bn, bo, I, J, K, L, N, O, bp, bq, P, Q, R int64
	var S, br, bs, bt, bu, bv, bw, T, bx, by, U, bz, bA, bB, bC, bD int64
	var bE, bF, bG int64
	var V, bH, W, X, bI, Y, Z float64
	aa = m.G0
	a = aa - 3104
	m.G0 = a
	if 33030144 <= uint32(a+1056) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(ab-(a+1056)) < 131073 {
		goto d
	}
	Fn8678(m, a+1056)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	ad = *(*int32)(unsafe.Add(b, _consts[55]))
	if ad != 0 {
		V = float64(87744)
		goto l
	}
	ae = Fn9340(m)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	V = base.F64_convert_i32_u(ae)
l:
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = V
	k = 6
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = k
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = k
	aK = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	aM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = d
	Fn9128(m, a+1040, a+688, a+672, a+656, a+640)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if g == 0 {
		goto e
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	h = base.I32_trunc_sat_f64_u(bH)
	if g != 7 {
		goto m
	}
	if h == 0 {
		goto e
	}
m:
	ah = 0
	ai = *(*int32)(unsafe.Add(b, _consts[0]))
	aj = Fn10113(m, ai+5964, ah)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(aj)
	i = base.I32_wrap_i64(g)
	if i == 81 {
		goto n
	}
	if i != 72 {
		goto o
	}
	ak = 0
	al = *(*int32)(unsafe.Add(b, _consts[1]))
	am = *(*int32)(unsafe.Add(b, uint32(al+h)+12))
	if am == ak {
		goto p
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	Fn10157(m, a+960, a+480, 97256, 5517456)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aQ
	Fn9870(m, a+992, a+464, a+448, a+432)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aW
f:
	j = *(*int32)(unsafe.Add(b, uint32(a)+1016))
	if j == 81 {
		goto r
	}
	if j != 72 {
		goto s
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(b, _consts[1]))
	bI = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	az = *(*int32)(unsafe.Add(b, uint32(ay+base.I32_trunc_sat_f64_u(bI))+12))
	if az == ax {
		goto t
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	Fn10157(m, a+944, a+176, 97264, 5517600)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bg
	Fn9870(m, a+976, a+160, a+144, a+128)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
u:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bk
g:
	aJ = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aJ == 0 {
		goto v
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bE
	Fn10004(m, l0, a+16, a)
	b = m.M
w:
	m.G0 = a + 3104
	return
a:
	return
h:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = be
	goto f
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = f
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f
	Fn9106(m, a+992, a+528, a+512, a+496)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto h
e:
	Fn10017(m, 42, 97192)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	v = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = v
	Fn10157(m, a+928, a+368, 97256, 6293616)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = x
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a8
	Fn9870(m, a+1008, a+352, a+336, a+320)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
n:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aY
	Fn8778(m, a+832, a+624)
	b = m.M
	q = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if 1 < uint64(q+-1) {
		goto x
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+832))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto i
	}
	goto b
p:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = e
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	Fn8733(m, a+992, a+416, a+400, a+384)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
i:
	r = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	Fn10157(m, a+960, a+592, 97256, 5517528)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = t
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a4
	Fn9870(m, a+992, a+576, a+560, a+544)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
x:
	if q == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a0
	aq = Fn10003(m, a+608)
	b = m.M
	if aq == 0 {
		goto b
	}
	goto i
j:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bA
	goto g
c:
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = by
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = T
	Fn9179(m, a+976, a+208, a+192)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto j
s:
	P = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = P
	Fn10157(m, a+912, a+80, 97264, 6293688)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	br = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bu
	Fn9870(m, a+720, a+64, a+48, a+32)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bw
	goto g
r:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bm
	Fn8778(m, a+768, a+304)
	b = m.M
	H = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if 1 < uint64(H+-1) {
		goto y
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+768))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto k
	}
	goto c
t:
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = F
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bi
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = F
	Fn9192(m, a+976, a+112, a+96)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
k:
	I = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = I
	Fn10157(m, a+944, a+272, 97264, 5517672)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = N
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bq
	Fn9870(m, a+976, a+256, a+240, a+224)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
y:
	if H == 0 {
		goto c
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bo
	aD = Fn10003(m, a+288)
	b = m.M
	if aD == 0 {
		goto c
	}
	goto k
v:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bG
	goto w
}
func Fn7434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, ae, j, af, ag, ah, ai, aj, ak, al, am, an, e int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG int32
	var d, aH, aI, k, aJ, aK, l, aL, aM, aN, aO, aP, aQ, n, aR, aS int64
	var o, p, aT, aU, aV, aW, f, aX, aY, aZ, a0, a1, q, a2, a3, r int64
	var a4, a5, g, a6, c, a7, a8, a9, ba, bb, bc, s, bd, be, bf, bg int64
	var bh, bi, t, bj, bk, h, bl, bm, bn, bo, bp, bq, br, u, bs, bt int64
	var bu, bv, bw, bx, by, bz, v, bA, bB, bC, bD, w, bE, bF, bG, bH int64
	var x, bI, bJ, bK, bL, bM, bN, y, bO, bP, i, bQ int64
	var bR, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O float64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa float64
	_ = aq
	ab = m.G0
	b = ab - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ac-(b+752)) < 131073 {
		goto n
	}
	Fn8678(m, b+752)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	Fn7435(m, b+736, b+576)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+736))
	j = base.I32_trunc_sat_f64_u(bR)
	k = int64(*(*uint32)(unsafe.Add(a, uint32(b)+744)))
	if k != 7 {
		goto u
	}
	if j == 0 {
		goto v
	}
u:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	Fn7437(m, b+2800, b+560)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(l+-1) {
		goto w
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto o
	}
p:
	if k != 7 {
		goto x
	}
v:
	if j == 0 {
		goto d
	}
x:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn10113(m, ap+8534, l1)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	Fn7441(m, b+656, b+368, l1, b+352, b+336, b+320, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(s+-1) {
		goto y
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+656))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto q
	}
d:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bn
	Fn10157(m, b+720, b+224, 103960, 5397864)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	Fn9881(m, b+608, b+208, b+192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(u+-1) {
		goto z
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+608))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto e
	}
f:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	Fn7442(m, b+2800, b, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(w+-1) {
		goto A
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto g
	}
h:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	Fn7438(m, b+2800, l1, b+32, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(y+-1) {
		goto B
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto c
	}
C:
	i = 195
	aa = float64(637464)
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aa
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
i:
	m.G0 = b + 2816
	return
a:
	return
o:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	Fn7438(m, b+720, l1, b+528, b+512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(n+-1) {
		goto E
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+720))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto r
	}
j:
	f = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aX
	if 1 < uint64(f+-1) {
		goto F
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+720))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto s
	}
k:
	r = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(r+-1) {
		goto G
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+704))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto l
	}
H:
	g = 195
	J = float64(637464)
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = J
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	goto i
w:
	if l == 0 {
		goto p
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	ag = Fn10003(m, b+544)
	a = m.M
	if ag == 0 {
		goto p
	}
	goto o
r:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	p = 4683884624831578112
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	Fn9900(m, b+704, b+480, b+464)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	Fn7439(m, b+720, b, b+448)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto j
E:
	if n == 0 {
		goto j
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	ai = Fn10003(m, b+496)
	a = m.M
	if ai == 0 {
		goto j
	}
	goto r
s:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a1
	Fn7440(m, b+2800, l1, b+416)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(q+-1) {
		goto J
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	G = float64(0)
	e = base.F64_gt(F, G) | base.F64_lt(F, G) ^ 1
t:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(e)
	goto k
F:
	if f == 0 {
		goto k
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	al = Fn10003(m, b+432)
	a = m.M
	if al == 0 {
		goto k
	}
	goto s
J:
	if base.B2i32(q == 0) != 0 {
		e = 1
		goto t
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a3
	an = Fn10003(m, b+400)
	a = m.M
	e = base.B2i32(an == 0)
	goto t
l:
	g = 7
	J = float64(0)
	goto I
G:
	if r == 0 {
		goto l
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	ao = Fn10003(m, b+384)
	a = m.M
	if ao != 0 {
		goto H
	}
	goto l
q:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	Fn7438(m, b+2800, l1, b+272, b+256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(t+-1) {
		goto K
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto m
	}
L:
	h = 195
	P = float64(682288)
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = P
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	goto i
y:
	if s == 0 {
		goto d
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	as = Fn10003(m, b+288)
	a = m.M
	if as == 0 {
		goto d
	}
	goto q
m:
	h = 7
	P = float64(0)
	goto M
K:
	if t == 0 {
		goto m
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	au = Fn10003(m, b+240)
	a = m.M
	if au != 0 {
		goto L
	}
	goto m
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
e:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	Fn10157(m, b+704, b+160, 97816, 5397936)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	Fn9881(m, b+592, b+144, b+128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(v+-1) {
		goto N
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+592))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto f
	}
	goto b
z:
	if u == 0 {
		goto e
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	ax = Fn10003(m, b+176)
	a = m.M
	if ax != 0 {
		goto f
	}
	goto e
N:
	if v == 0 {
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	aA = Fn10003(m, b+112)
	a = m.M
	if aA == 0 {
		goto b
	}
	goto f
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	Fn7443(m, b+2800, b, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(x+-1) {
		goto O
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto b
	}
	goto h
A:
	if w == 0 {
		goto g
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	aC = Fn10003(m, b+80)
	a = m.M
	if aC != 0 {
		goto h
	}
	goto g
O:
	if x == 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	aE = Fn10003(m, b+48)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto h
c:
	i = 7
	aa = float64(0)
	goto D
B:
	if y == 0 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	aG = Fn10003(m, b)
	a = m.M
	if aG != 0 {
		goto C
	}
	goto c
	goto c
}
func Fn7481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var F, a, G, H, I, J, K, L, N, O, P, Q, R, S, i, T int32
	var U, V, W, X, Y, Z, aa, j, ab, ac, ad, ae, k, af, ag int32
	var c, f, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var g, aK, n, o, aL, aM, aN, p, aO, aP, q, aQ, aR, d, e, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, h, a6, r int64
	var s, a7, a8, a9, t, ba, bb, u, bc, bd, be, bf, v, w, x, bg int64
	var bh, bi, y, bj, bk, z, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, A, B, bH, bI, C, bJ, bK, D, bL, bM, E float64
	F = m.G0
	a = F - 5072
	m.G0 = a
	if 33030144 <= uint32(a+976) {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(G-(a+976)) < 131073 {
		goto c
	}
	Fn8678(m, a+976)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	f = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if f == c {
		goto d
	}
	if f != 7 {
		goto f
	}
	bF = *(*float64)(unsafe.Add(b, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		goto d
	}
f:
	ah = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ai
	Fn10157(m, a+944, a+624, 439696, 3764832)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ak
	if base.I32_wrap_i64(f) != 9 {
		goto g
	}
	al = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = am
	Fn8799(m, a+912, a+592)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = as
	Fn10157(m, a+880, a+576, 439712, 3764976)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aw
	Fn10157(m, a+3024, a+560, 368, 3765048)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ax
	bG = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = bG
	ay = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = az
	Fn10157(m, a+832, a+544, 439728, 3765120)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aB
	l = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if 1 < uint64(l+-1) {
		goto i
	}
	A = *(*float64)(unsafe.Add(b, uint32(a)+912))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto b
	}
j:
	if 33030144 <= uint32(a+3024) {
		goto e
	}
	W = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(W-(a+3024)) < 131073 {
		goto e
	}
	Fn8678(m, a+3024)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a5
	Fn10157(m, a+3024, a+512, 222232, 3765912)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = a6
	if base.I32_wrap_i64(h) != 4 {
		goto k
	}
	r = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = r
	s = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = s
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = s
	Fn9070(m, a+3024, 1, a+480, a+464)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	D = bJ
	u = a9
l:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = D
	bc = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bd
	Fn10157(m, a+816, a+448, 222240, 3765984)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bf
	Fn10157(m, a+800, a+432, 222232, 3766056)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if base.I32_wrap_i64(v) != 4 {
		goto m
	}
	w = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = x
	bg = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = x
	Fn9070(m, a+3024, 1, a+400, a+384)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	bL = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	z = bi
	E = bL
n:
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = E
	bl = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bm
	Fn10157(m, a+768, a+368, 222240, 3766128)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bq = *(*int64)(unsafe.Add(b, uint32(l3)))
	br = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bp
	bt = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bE
	Fn7474(m, l0, l1, a+352, a+336, a+320, a+304, a+288, a+272, a+256, a+240, a+224)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
o:
	m.G0 = a + 5072
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ao
	Fn10157(m, a+912, a+608, 46288, 3764904)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
b:
	aE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aJ
	Fn10157(m, a+3024, a+208, 222232, 3765768)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = g
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aK
	if base.I32_wrap_i64(g) != 4 {
		goto p
	}
	n = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = n
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = o
	aL = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	Fn9070(m, a+3024, 1, a+176, a+160)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	bH = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	C = bH
	q = aN
q:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = C
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aR
	Fn10157(m, a+816, a+144, 222240, 3765840)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = e
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	Fn7474(m, l0, l1, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto o
i:
	if l == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aD
	P = Fn10003(m, a+528)
	b = m.M
	if P != 0 {
		goto j
	}
	goto b
p:
	p = 1
	if g == p {
		i = a + 880
		goto r
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aP
	Fn9067(m, a+3024, a+192)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = a + 3024
r:
	bI = *(*float64)(unsafe.Add(b, uint32(i)))
	C = base.F64_add(bI, float64(-1))
	q = p
	goto q
k:
	t = 1
	if h == t {
		j = a + 880
		goto s
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bb
	Fn9067(m, a+3024, a+496)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = a + 3024
s:
	bK = *(*float64)(unsafe.Add(b, uint32(j)))
	D = base.F64_add(bK, float64(-1))
	u = t
	goto l
m:
	y = 1
	if v == y {
		k = a + 800
		goto t
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bk
	Fn9067(m, a+3024, a+416)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = a + 3024
t:
	bM = *(*float64)(unsafe.Add(b, uint32(k)))
	z = y
	E = base.F64_add(bM, float64(-1))
	goto n
}
func Fn7990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, al, b, G, n, o, w, x, H, am, an, f, ao, c, ap, aq int32
	var ar, as, l, u, z, I, at, J, au, av, aw, K, L, ax, ay, N int32
	var A, B, v, O, az, aA, P, aB, Q, aC, R, S, g, e, h, i int32
	var T, U, V, aD, aE, aF, aG, aH, W, X, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, Y, Z, C, aa, ab, aR, D, aS, aT, aU, aV, aW, aX int32
	var p, d, aY, aZ, ac, ad, a0, a1, a2, a3, a4, a5, a6, a7, q, ae int64
	var af, ag, a8, a9, ba, E, j, ah, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, F, bt, bu, bv, bw, bx int64
	var by, bz, y, bA, bB, bC, bD, bE, bF, ai, bG, bH, aj int64
	var r, bI, s, ak, bJ, bK, k, bL, bM float64
	_, _, _, _, _ = aw, ay, az, aG, aN
	t = 0
	al = m.G0
	b = al - 2688
	m.G0 = b
	G = -1
	p = 0
	n = t
	o = t
	r = float64(0)
	w = t
	x = t
	H = t
g:
	if G == 1 {
		j = p
		g = n
		e = o
		k = r
		h = w
		i = x
		T = H
		goto c
	}
	if 33030144 <= uint32(b+592) {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(am-(b+592)) < 131073 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = x
	Fn8678(m, b+592)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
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
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = x
	f = Fn10114(m, l1, 1)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	ao = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ap = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bI))+12))
	if ap == ao {
		goto h
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	ad = 4686542969069633536
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	Fn9303(m, b+544, b+344, b+328, 394662465)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn9881(m, b+560, b+312, b+296)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
i:
	s = *(*float64)(unsafe.Add(a, uint32(b)+560))
	l = c + f
	q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = s
	u = b + 568
	z = base.I32_wrap_i64(q)
	if 2 < uint32(z) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4607182418800017408
k:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = l
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(I)
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	af = 4692056195249209344
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = c
	at = *(*int32)(unsafe.Add(a, uint32(c+I)))
	J = c + at
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(J)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	bJ = *(*float64)(unsafe.Add(a, uint32(J)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	Fn7980(m, b+448, b+264, b+248)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	Fn10015(m, b+232)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2688
	return
l:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto m
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	goto b
n:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto b
a:
	aQ = int32(m.ExcTag)
	bE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aQ == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if T != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(U)
	V = h + U
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	bL = *(*float64)(unsafe.Add(a, uint32(V)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	if ah != 6 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = i
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	Fn8974(m, b+528, b+88, b+72, b+56)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
s:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aH + -1
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(W)
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = Fn10113(m, X+4082, i)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aI)
	aJ = Fn10113(m, X+4083, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(h+W)))
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = g
	bt = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn7985(m, b+368, aK, b+40, b+24, b+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM == 0 {
		goto n
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	Fn8734(m, b+560, b+280)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto i
t:
	aw = 0
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = L
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	bK = *(*float64)(unsafe.Add(a, uint32(b)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	ax = *(*int32)(unsafe.Add(a, _consts[57]))
	if K < ax {
		Q = L
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	ay = 0
	N = *(*int32)(unsafe.Add(a, _consts[56]))
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	if N <= A {
		O = A
		goto u
	}
	B = A
v:
	if B != 0 {
		goto w
	}
	v = 8
x:
	if v < N {
		B = v
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = v
	O = v
u:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[58]))
	P = Fn8674(m, aA, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = P
	if P != 0 {
		goto y
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = f
	Fn10056(m, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 2
	if z != 6 {
		goto z
	}
	ak = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ak
	if z == 6 {
		goto t
	}
	goto k
z:
	ak = float64(1)
	goto A
e:
	aC = *(*int32)(unsafe.Add(a, _consts[58]))
	R = aC + Q*164 + -164
	S = b + 364
	if S == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	j = q
	g = l
	e = u
	k = s
	h = c
	i = f
	T = 0
	goto c
y:
	aB = *(*int32)(unsafe.Add(a, _consts[56]))
	Q = aB
	goto e
w:
	v = B << 1
	goto x
B:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aO + -1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = k
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = k
	bA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	bC = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn9870(m, b+384, b+216, b+200, b+184)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto l
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = i
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	Fn10157(m, b+480, b+168, 26152, 6243936)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2652)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = i
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	Fn9876(m, b+528, b+152, b+136, b+120, b+104)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto s
o:
	Y = int32(bE)
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	C = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = b + 364
	ab = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ab == 0 {
		goto f
	}
	if aa == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR == aa {
		goto C
	}
	D = 0
D:
	if D != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+2684))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+2680))
		bM = *(*float64)(unsafe.Add(a, uint32(b)+2672))
		aU = *(*int32)(unsafe.Add(a, uint32(b)+2668))
		bF = *(*int64)(unsafe.Add(a, uint32(b)+2656))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+2652))
		G = D
		p = bF
		n = aV
		o = aU
		r = bM
		w = aT
		x = aS
		H = Z
		goto g
	}
	Fn66(m, C, Z)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	D = ab
	goto D
m:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto b
}
func Fn8091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, f, R, S, T, U, V, W, k int32
	var l, i, g, X, Y, Z, aa, e, n, ab, h, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, o, p, al, am, an, ao, ap, q, j, aq, ar, as int32
	var at, au int32
	var c, av, aw, r, s, ax, ay, az, aA, t, aB, aC, aD, aE, aF, aG int64
	var aH, u, v, aI, aJ, aK, aL, aM, aN, w, aO, aP, aQ, x, y, aR int64
	var aS, aT, aU, aV, aW, z, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, A, B, bc, bd, be, bf, bg, bh, C, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, D, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, E, d int64
	var bN, F, G, H, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, I, bW, bX float64
	J = m.G0
	b = J - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(K-(b+1168)) < 131073 {
		goto c
	}
	Fn8678(m, b+1168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	av = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
	N = Fn10129(m, b+768, 282008, 4)
	a = m.M
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto f
	}
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ay
	Fn10004(m, l0, b+752, b+736)
	a = m.M
b:
	m.G0 = b + 3216
	return
a:
	return
e:
	az = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	P = Fn10129(m, b+720, 473960, 14)
	a = m.M
	if P == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Q + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	bU = *(*float64)(unsafe.Add(a, uint32(f)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aB
	Fn10157(m, b+1136, b+704, 128816, 4319088)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aD
	Fn10157(m, b+1120, b+688, 179528, 4319160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aF
	Fn10157(m, b+1104, b+672, 430896, 4319232)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aH
	Fn10157(m, b+1088, b+656, 435528, 4319304)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = u
	v = 4689836418711683072
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aL
	Fn9870(m, b+1072, b+640, b+624, b+608)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 2
	k = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[39]))))
	i = k * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	if uint32(X) <= uint32(g) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40]))) = g + l
	Y = *(*int32)(unsafe.Add(a, _consts[42]))
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(g)>>4)))) = uint8(Z)
	e = g
i:
	n = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	h = ab + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	Fn10109(m, e, 0, b+592)
	a = m.M
	w = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	bV = *(*float64)(unsafe.Add(a, uint32(f)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aO
	Fn10157(m, b+1024, b+576, 128816, 4319376)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	Fn10157(m, b+1008, b+560, 179296, 4319448)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	Fn9870(m, b+928, b+544, b+528, b+512)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	Fn10112(m, e, 1, b+496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(e)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	Fn9876(m, b+976, b+480, b+464, b+448, b+432)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto j
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	Fn10004(m, l0, b+416, b+400)
	a = m.M
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	ah = Fn10129(m, b+384, 471840, 12)
	a = m.M
	if ah == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto l
	}
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	Fn10004(m, l0, b+368, b+352)
	a = m.M
	goto b
h:
	aa = Fn10019(m, l, 72)
	a = m.M
	e = aa
	goto i
j:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	goto b
k:
	be = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	aj = Fn10129(m, b+336, 6328, 7)
	a = m.M
	if aj == 0 {
		goto m
	}
	I = float64(354392)
n:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(p)+144)))
	bW = *(*float64)(unsafe.Add(a, uint32(p)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = C
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	Fn10157(m, b+1136, b+304, 128816, 4319520)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	Fn10157(m, b+1120, b+288, 179528, 4319592)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	Fn10157(m, b+1104, b+272, 430896, 4319664)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	Fn10157(m, b+1088, b+256, 435528, 4319736)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	Fn9870(m, b+1072, b+240, b+224, b+208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = 0
	j = Fn10106(m, q, 2)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	Fn10109(m, j, q, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(j)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	Fn9876(m, b+1040, b+176, b+160, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto o
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
o:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto b
p:
	bI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if bI&4294967167 != 67 {
		goto q
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bK
d:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bN
	bX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4691967409685266432
	Fn10143(m, b+1152, 3, b+848)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	H = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	Fn9118(m, b+832, b+64, b+48, b+32, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	Fn10015(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	ak = Fn10129(m, b+320, 165592, 9)
	a = m.M
	if ak == 0 {
		goto p
	}
	I = float64(354648)
	goto n
q:
	bL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	Fn9072(m, b+992, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, ae, c, n, o, e, af, f, p, ag, u, v, w int32
	var ah, ai, aj, ak, al, x, g, am, h, q, an, y, z, A, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, B, i, az, j, r, aA, C int32
	var D, E, aB, F, k, aC, l, s, aD, G, H, I, aE, J, aF, aG int32
	var aH, aI, aJ, K, aK, aL, aM, aN int32
	var d, L, aO, aP, aQ, aR, aS, aT, N, O, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, P, Q, R, ba, bb, bc int64
	var bd, be, bf, bg, S, T, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var U, V, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, t, W, X, bG, bH, bI, bJ, bK, Y, Z, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, aa, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch float64
	ab = m.G0
	b = ab - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ac-(b+800)) < 131073 {
		goto b
	}
	Fn8678(m, b+800)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	ae = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10114(m, l1, 1)
	a = m.M
	o = c + n
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = b8
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto h
	}
	Fn10056(m, n)
	a = m.M
h:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aP
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto i
	}
	e = 0
j:
	if e == 0 {
		f = ae
		goto k
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = af
k:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[61])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + ag
	v = p & 65535
	w = v << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aR
	ca = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ca
l:
	N = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aX
	Fn9870(m, b+784, b+560, b+544, b+528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aj == 0 {
		goto m
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	Fn9166(m, b+768, b+512, 111656, b+496, 3301296, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	Fn9907(m, b+656, b+480)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a5
	x = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto n
	}
	g = x
o:
	if g == 0 {
		h = x
		goto p
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = am
p:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[62])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + an
	z = q & 65535
	A = z << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	cc = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cc
q:
	P = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn10113(m, ap+1957, n)
	a = m.M
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = R
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aq)
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	Fn9870(m, b+720, b+448, b+432, b+416)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	Fn10157(m, b+656, b+400, 97528, 3301584)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	at = Fn10129(m, b+384, 102424, 5)
	a = m.M
	if at != 0 {
		goto e
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	Fn10157(m, b+752, b+368, 97528, 3301656)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	av = Fn10129(m, b+352, 102504, 6)
	a = m.M
	if av != 0 {
		goto e
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	Fn9166(m, b+656, b+224, 129200, b+208, 3301872, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bq
	ax = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ax == 0 {
		goto r
	}
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = U
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn9166(m, b+656, b+192, 211112, b+176, 3301944, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	B = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto s
	}
	i = B
t:
	if i == 0 {
		j = B
		goto u
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = az
u:
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[63])))
	if int32(uint32(r)>>16) != j {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + aA
	D = r & 65535
	E = D << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	ce = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ce
v:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bA
	F = 0
	cf = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bB == 7 {
		goto w
	}
	k = F
x:
	if k == 0 {
		l = F
		goto y
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aC
y:
	if l == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[64])))
	if int32(uint32(s)>>16) != l {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	G = c + aD
	H = s & 65535
	I = H << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	J = G + I + s&65528 + 8
	t = bC
z:
	cg = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	W = 4681484116070236160
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	Fn9876(m, b+672, b+128, b+112, b+96, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	bL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		m.G0 = b + 2848
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(b9)
	goto j
c:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aT
	Fn9162(m, b+656, b+576, 269176, 3301224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bW
	Fn10155(m, b+736, b+336, 245448, 3301728, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	K = c + aJ
	ch = *(*float64)(unsafe.Add(a, uint32(K)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ch
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(K)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	Fn10157(m, b+672, b+320, 242616, 3301800)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	Fn9876(m, b+640, b+304, b+288, b+272, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	Fn10015(m, b+240)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g = base.I32_trunc_sat_f64_u(cb)
	goto o
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	Fn9162(m, b+656, b+464, 290880, 3301368)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto q
s:
	i = base.I32_trunc_sat_f64_u(cd)
	goto t
f:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	Fn9162(m, b+656, b+160, 281096, 3302016)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto v
w:
	k = base.I32_trunc_sat_f64_u(cf)
	goto x
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	Fn9162(m, b+656, b+144, 245008, 3302088)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	J = b + 656
	t = bF
	goto z
}
func Fn8787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, av, aw, ax, ay, y, e, z, az, aA, A, B, aB, aC, k, C int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, l int64
	var aS, aT, aU, aV, aW, aX, D, E, aY, aZ, F, G, n, a0, a1, a2 int64
	var a3, H, a4, a5, a6, I, a7, a8, a9, ba, J, K, bb, bc, bd, L int64
	var N, be, bf, O, P, bg, bh, bi, Q, R, bj, bk, bl, bm, S, T int64
	var bn, bo, U, bp, bq int64
	var br, b, bs, V, bt, bu, c, W, o, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, X, Y, Z, bF, bG, p, aa, bH, bI, q, bJ, bK, bL int32
	var bM, bN, bO, ab, ac, ad, bP, bQ, bR, bS, ae, af, ag, bT, r, ah int32
	var ai, aj, ak, bU, al, am, an, bV, s, bW, bX, bY, bZ int32
	var b0, ao, t, u, v, f, w, d, b1, b2, ap, aq, b3, x, ar, b4 float64
	var b5, g, b6, h, as, at, au, i float64
	j = 0
	br = m.G0
	b = br - 800
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	Fn8720(m, b+752, b+544)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	V = b + 736
	bt = 0
	bu = m.G0
	c = bu - 16
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b+528)))
	o = W + base.I32_trunc_sat_f64_u(b0)
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if bv == bt {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bw != 0 {
		goto s
	}
r:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = y
b:
	az = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(V))) = aA
	m.G0 = c + 16
	A = 4679258154779803648
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	Fn9224(m, b+784, b+512, b+496)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+784))
	k = *(*int64)(unsafe.Add(a, uint32(b)+792))
	C = k & 4294967295
	if C != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn9304(m, b+784, b+32, b+16, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
t:
	i = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 800
	return
a:
	return
s:
	bx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(W+bx)))
	if e == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
		*(*int64)(unsafe.Add(a, uint32(c))) = z
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn9998(m, c, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
g:
	i = float64(0)
	goto c
u:
	Fn10017(m, 42, 70464)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 70376)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 70192)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 70120)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	J = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	Fn9303(m, b+784, b+272, b+256, 378559351)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+792)))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ad = base.I32_trunc_sat_f64_s(d)
x:
	if bd != 2 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(b4) != 1 {
		goto j
	}
	if ad&1 != 0 {
		goto v
	}
j:
	L = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	Fn9303(m, b+784, b+240, b+224, 378559351)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	O = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+792)))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Fn9303(m, b+720, b+208, b+192, 1217607948)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	R = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = R
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	Fn9303(m, b+688, b+176, b+160, 1217607948)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	Fn8788(m, b+784, b+144)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ag = base.I32_trunc_sat_f64_s(g)
y:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if bT != 2 {
		ak = 0
		goto z
	}
	r = 0
	if base.I32_trunc_sat_f64_u(b5) != 0 {
		goto A
	}
	ah = ag & 1
B:
	if bi != 2 {
		goto C
	}
	ai = ah
D:
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(b6) != 1 {
		goto E
	}
	aj = ai
F:
	ak = aj
z:
	S = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn8774(m, b+768, b+128, b+112)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	an = base.I32_trunc_sat_f64_s(h)
G:
	U = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(U+-1) {
		goto H
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+688))
	at = float64(0)
	s = base.F64_gt(as, at) | base.F64_lt(as, at) ^ 1
m:
	au = float64(1)
	if s == 0 {
		i = au
		goto c
	}
	if ak&an != 0 {
		goto u
	}
	i = au
	goto c
I:
	Fn10017(m, 42, 70272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if C != 6 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	Fn9933(m, b+784, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+784))
	l = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = t
	if 1 < uint64(l+-1) {
		goto J
	}
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		i = u
		goto c
	}
K:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	Fn9305(m, b+704, b+384, b+368)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	E = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	Fn9303(m, b+784, b+352, b+336, 378559351)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	F = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	n = *(*int64)(unsafe.Add(a, uint32(b)+792))
	v = *(*float64)(unsafe.Add(a, uint32(b)+784))
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	Fn8774(m, b+768, b+320, b+304)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto n
	}
	Z = base.I32_trunc_sat_f64_s(f)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	if 1 < uint64(n+-1) {
		goto M
	}
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto e
	}
	d = w
o:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bG != 0 {
		goto h
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(b1) != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if p&-129 == 67 {
		goto d
	}
	if p < 6 {
		goto d
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b2) == 0) != 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
	aa = base.I32_wrap_i64(H)
	if aa == 7 {
		goto p
	}
	if aa != 33 {
		goto N
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn8776(m, b+784, b+80)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(I+-1) {
		goto O
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aq = float64(0)
	q = base.F64_gt(ap, aq) | base.F64_lt(ap, aq) ^ 1
q:
	x = base.F64_convert_i32_u(q)
P:
	ar = float64(0)
	if base.F64_gt(x, ar)|base.F64_lt(x, ar) == 1 {
		goto d
	}
Q:
	if base.F64_ne(d, float64(0)) != 0 {
		goto I
	}
	goto t
J:
	if l == 0 {
		goto g
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	bB = Fn10003(m, b+400)
	a = m.M
	if bB == 0 {
		goto g
	}
	goto K
n:
	if base.F64_lt(f, float64(0)) != 0 {
		goto R
	}
	X = 2147483647
S:
	if base.F64_ne(f, f) != 0 {
		goto T
	}
	Y = X
U:
	Z = Y
	goto L
R:
	X = -2147483648
	goto S
T:
	Y = 0
	goto U
e:
	d = base.F64_convert_i32_u(Z & 1)
	goto o
M:
	if n == 0 {
		goto e
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	bF = Fn10003(m, b+288)
	a = m.M
	if bF != 0 {
		d = float64(0)
		goto o
	}
	goto e
p:
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+base.I32_trunc_sat_f64_u(b3))+4)))
	x = base.F64_convert_i32_u(bM & 1)
	goto P
N:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	Fn9295(m, b+768, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if bK != 7 {
		goto Q
	}
	goto p
O:
	if base.B2i32(I == 0) != 0 {
		q = 1
		goto q
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	bI = Fn10003(m, b+64)
	a = m.M
	q = base.B2i32(bI == 0)
	goto q
i:
	if base.F64_lt(d, float64(0)) != 0 {
		goto V
	}
	ab = 2147483647
W:
	if base.F64_ne(d, d) != 0 {
		goto X
	}
	ac = ab
Y:
	ad = ac
	goto x
V:
	ab = -2147483648
	goto W
X:
	ac = 0
	goto Y
k:
	if base.F64_lt(g, float64(0)) != 0 {
		goto Z
	}
	ae = 2147483647
aa:
	if base.F64_ne(g, g) != 0 {
		goto ab
	}
	af = ae
ac:
	ag = af
	goto y
Z:
	ae = -2147483648
	goto aa
ab:
	af = 0
	goto ac
A:
	ah = r
	goto B
C:
	ai = r
	goto D
E:
	aj = r
	goto F
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ad
	}
	al = 2147483647
ae:
	if base.F64_ne(h, h) != 0 {
		goto af
	}
	am = al
ag:
	an = am
	goto G
ad:
	al = -2147483648
	goto ae
af:
	am = 0
	goto ag
H:
	if base.B2i32(U == 0) != 0 {
		s = 1
		goto m
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	bV = Fn10003(m, b+96)
	a = m.M
	s = base.B2i32(bV == 0)
	goto m
}
func Fn9276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, e, f, r, s, t, k, l, u, v, w, x, y, z, n, g int32
	var h, S, o, T, U, b, V, A, p, W, B, c, X, Y, C, D int32
	var Z, aa, ab, E, F, G, H, ac, ad, I, i, J, K, j int32
	var ae, q, d, L, N, O, P float64
	var af, Q int64
	_, _, _, _ = T, Z, aa, ac
	R = m.G0
	e = R - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, _consts[65]))
	if l1 < 1 {
		j = f
		goto a
	}
	if l3 < 1 {
		j = f
		goto a
	}
	r = 0
	ae = *(*float64)(unsafe.Add(a, _consts[66]))
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = f
	q = ae
	k = r
	l = r
d:
	u = s + base.I32_trunc_sat_f64_u(q)
	v = 3
	w = u + (l+l0)<<(uint(v)%32)
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = u + (k+l2)<<(uint(v)%32)
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z < x {
		goto e
	}
	n = z
f:
	g = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int32)(unsafe.Add(a, uint32(y)+4))
	S = base.B2i32(g < h)
	if g < h {
		goto g
	}
	o = h
h:
	if o < n {
		i = t
		P = q
		goto i
	}
	T = 0
	U = m.G0
	b = U - 16
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	A = (V + 1) << 3
	p = *(*int32)(unsafe.Add(a, _consts[67]))
	if A <= p {
		goto j
	}
	if p != 0 {
		goto k
	}
	d = float64(4096)
l:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto b
	}
	B = base.I32_trunc_sat_f64_s(d)
m:
	c = B
n:
	if c < A {
		c = c << 1
		goto n
	}
	Fn8829(m, b, c)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	N = *(*float64)(unsafe.Add(a, _consts[66]))
	if base.F64_eq(N, float64(0)) != 0 {
		goto c
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[65]))
	C = Y << 3
	if C == X {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, D+base.I32_trunc_sat_f64_u(L), D+base.I32_trunc_sat_f64_u(N), C)
c:
	*(*int64)(unsafe.Add(a, _consts[68])) = af
	Z = 0
	*(*float64)(unsafe.Add(a, _consts[66])) = L
	*(*int32)(unsafe.Add(a, _consts[67])) = c
j:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	m.G0 = b + 16
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[65]))
	O = *(*float64)(unsafe.Add(a, _consts[66]))
	E = ab<<3 + base.I32_trunc_sat_f64_u(O)
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto o
	}
	G = F
p:
	H = s + G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
	I = ad + 1
	*(*int32)(unsafe.Add(a, _consts[65])) = I
	i = I
	P = O
i:
	J = l + S
	if l1 <= J {
		j = i
		goto a
	}
	K = k + base.B2i32(h <= g)
	if K < l3 {
		t = i
		q = P
		k = K
		l = J
		goto d
	}
	j = i
a:
	m.G0 = e + 16
	return j - f
e:
	n = x
	goto f
g:
	o = g
	goto h
b:
	W = Fn10005(m, d)
	a = m.M
	B = W
	goto m
k:
	d = base.F64_convert_i32_s(p)
	goto l
o:
	G = E
	goto p
}
