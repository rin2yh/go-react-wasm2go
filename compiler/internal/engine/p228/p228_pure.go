package p228

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p227"
	"unsafe"
)

func Fn122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, d, q, f, t, h, u, ad, v, ae, af, ag, w int32
	var ah, ai, aj, x, ak, al, am, an, ao, r, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, y, i, az, z, aA, aB, aC, aD, aE, aF, aG, aH int32
	var g, aI, aJ, aK, aL, aM int32
	var c, A, B, C, j, aN, k, D, aO, l, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, n, aX, aY, aZ, a0, a1, E, a2, F, a3, G, H, a4, a5 int64
	var I, a6, a7, J, K, a8, a9, L, o, ba, bb, bc, bd, be, N, O int64
	var bf, P, bg, bh, bi, Q, R, bj, bk, bl, bm, bn, bo, bp, bq, p int64
	var br, bs, bt, bu, bv, bw, bx, by, s, bz, bA, bB, S, T, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, U int64
	var bO, bP, bQ, bR, V, e, W, X, bS, bT, Y, Z float64
	aa = m.G0
	b = aa - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+912)) < 131073 {
		goto f
	}
	Fn8678(m, b+912)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10114(m, l1, 1)
	a = m.M
	f = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bO
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto k
	}
	Fn10056(m, q)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	h = d + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if uint32(u&251) < 3 {
		goto c
	}
	if u&127 == 67 {
		goto c
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if B == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(t)
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	v = d + ad
	C = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1952)))
	bP = *(*float64)(unsafe.Add(a, uint32(h)+24))
	bQ = *(*float64)(unsafe.Add(a, uint32(v)+1944))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	Fn9881(m, b+800, b+560, b+544)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+af)))
	w = d + ag
	bR = *(*float64)(unsafe.Add(a, uint32(w)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bR
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	D = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1968)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	aO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	Fn9881(m, b+752, b+528, b+512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	aR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	Fn9933(m, b+672, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	x = d + aj
	n = int64(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	V = *(*float64)(unsafe.Add(a, uint32(x)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	Fn123(m, b+832, b+416)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	Fn9166(m, b+816, b+400, 96504, b+384, 3764040, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL == 0 {
		goto m
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
n:
	m.G0 = b + 2960
	return
a:
	return
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = e
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	aq = Fn10129(m, b+352, 96600, 8)
	a = m.M
	if aq == 0 {
		goto d
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	H = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	Fn9239(m, b+848, b+336, 1230987464)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	Fn10157(m, b+832, b+320, 435792, 3764112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(I+-1) {
		goto p
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+832))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto h
	}
d:
	y = 2
	Fn9120(m, b+672, y)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	Fn9120(m, b+816, y)
	a = m.M
	bS = *(*float64)(unsafe.Add(a, uint32(b)+816))
	i = d + base.I32_trunc_sat_f64_u(bS)
	bT = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bT
	bf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bf)
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(az)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if z != 0 {
		goto q
	}
	aA = Fn10115(m, 439480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aA)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	Fn9394(m, b+672, b+208, 2258808, b+192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	Fn10157(m, b+672, b+176, 435856, 3764256)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn10157(m, b+784, b+160, 437512, 3764328)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	Fn9933(m, b+672, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	if aF == 0 {
		goto s
	}
	g = 35130656
e:
	bE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn123(m, b+832, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aJ == 0 {
		goto o
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn9166(m, b+672, b+16, 439504, b, 3764400, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
t:
	e = float64(96584)
	goto b
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = Fn9404(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(am)
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	Fn10157(m, b+880, b+368, 435776, 2258736)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+888))
	switch r {
	case 0:
		goto u
	case 1:
		e = float64(216)
		goto b
	case 2:
		goto t
	case 3:
		goto i
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
	}
	if r == 67 {
		goto y
	}
	if r != 195 {
		goto i
	}
y:
	e = float64(2856)
	goto b
i:
	e = float64(111656)
	goto b
v:
	e = float64(96632)
	goto b
w:
	e = float64(96616)
	goto b
x:
	e = float64(96600)
	goto b
u:
	e = float64(536)
	goto b
h:
	J = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	Fn9239(m, b+672, b+288, 1230987464)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a9
	av = Fn10115(m, 439440)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(av)
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = Fn10113(m, aw+2865, q)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ax)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	Fn9876(m, b+672, b+272, b+256, b+240, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto g
p:
	if I == 0 {
		goto d
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	at = Fn10003(m, b+304)
	a = m.M
	if at == 0 {
		goto d
	}
	goto h
q:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(z)
	goto r
s:
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	if 1 < uint64(s+-1) {
		goto z
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		g = b + 832
		goto e
	}
j:
	S = 4691231424089423872
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn9239(m, b+672, b+48, -1368812677)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	g = b + 832
	goto e
z:
	if s == 0 {
		goto j
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	aG = Fn10003(m, b+64)
	a = m.M
	if aG == 0 {
		goto j
	}
	g = b + 832
	goto e
m:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto n
}
func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ak, b, al, am, an, u, c, e, ao, f, q, ap, v, w, x, aq int32
	var ar, as, at, y, au, z, g, av, h, r, aw, A, B, C, ax, ay int32
	var az, aA, aB, D, i, aC, j, s, aD, E, F, G, aE, H, aF, aG int32
	var k, aH, I, aI, aJ, aK, J, l, aL, n, t, aM, K, L, N, aN int32
	var O, aO, aP, o, aQ, P, aR, aS, aT int32
	var d, aU, aV, aW, aX, Q, R, S, aY, aZ, T, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, U, V, p, ba, bb, bc, bd, be, bf, bg, bh int64
	var W, bi, bj, X, bk, bl, bm, bn, bo, bp, bq, br, Y, bs, bt, bu int64
	var bv, Z, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, aa, bR, bS, bT, bU, ab, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ac int64
	var b8, b9, ad, ae, af, ag, ca, cb, cc, cd, ah, ai, aj, ce, cf, cg float64
	var ch, ci, cj, ck, cl, cm, cn float64
	ak = m.G0
	b = ak - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(al-(b+720)) < 131073 {
		goto c
	}
	Fn8678(m, b+720)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	an = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if an != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
n:
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto o
	}
	e = u
p:
	if e == 0 {
		f = u
		goto q
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ao
q:
	if f == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[5])))
	if int32(uint32(q)>>16) != f {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ap
	w = q & 65535
	x = w << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aV
	b9 = *(*float64)(unsafe.Add(a, uint32(v+x+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = b9
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	Fn10157(m, b+688, b+496, 124552, 3114168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(S+-1) {
		goto s
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto e
	}
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 2768
	return
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(b8)
	goto p
d:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	Fn9162(m, b+576, b+512, 245536, 3114096)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
e:
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(T+-1) {
		goto t
	}
	af = *(*float64)(unsafe.Add(a, uint32(l5)))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto f
	}
g:
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	Fn10157(m, b+656, b+352, 368, 3114384)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	Fn450(m, b+672, l1, b+336)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
u:
	W = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(W+-1) {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto h
	}
	goto b
s:
	if S == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	as = Fn10003(m, b+480)
	a = m.M
	if as == 0 {
		goto b
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	y = c + l1
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(y)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	ca = *(*float64)(unsafe.Add(a, uint32(y)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ca
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	Fn10157(m, b+576, b+448, 368, 3114240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	cb = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cb
	z = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto w
	}
	g = z
x:
	if g == 0 {
		h = z
		goto y
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = av
y:
	if h == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(r)>>16) != h {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + aw
	B = r & 65535
	C = B << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	cd = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cd
z:
	U = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	Fn9876(m, b+672, b+416, b+400, b+384, b+368)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto u
t:
	if T == 0 {
		goto g
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	at = Fn10003(m, b+464)
	a = m.M
	if at == 0 {
		goto g
	}
	goto f
w:
	g = base.I32_trunc_sat_f64_u(cc)
	goto x
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	Fn9162(m, b+576, b+432, 261352, 3114312)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto z
h:
	aj = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X != 1 {
		goto A
	}
	if base.F64_eq(aj, float64(64)) != 0 {
		goto j
	}
k:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	J = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto B
	}
	l = J
C:
	if l == 0 {
		n = J
		goto D
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aL
D:
	if n == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[7])))
	if int32(uint32(t)>>16) != n {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aM
	L = t & 65535
	N = L << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bM
	ck = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ck
E:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bQ
	O = c + l1
	cl = *(*float64)(unsafe.Add(a, uint32(O)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cl
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(O)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	Fn10157(m, b+608, b+288, 240232, 3114744)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	Fn10157(m, b+576, b+272, 368, 3114816)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	Fn9120(m, b+592, 2)
	a = m.M
	cn = *(*float64)(unsafe.Add(a, uint32(b)+592))
	o = c + base.I32_trunc_sat_f64_u(cn)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bU)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = cm
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aQ)
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if P != 0 {
		goto F
	}
	aR = Fn10115(m, 270240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aR)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	bV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
	Fn9394(m, b+576, b+256, 2215320, b+240)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
G:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	Fn9933(m, b+576, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
v:
	if W == 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	aB = Fn10003(m, b+320)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto h
j:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	D = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto H
	}
	i = D
I:
	if i == 0 {
		j = D
		goto J
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aC
J:
	if j == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[9])))
	if int32(uint32(s)>>16) != j {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + aD
	F = s & 65535
	G = F << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bn
	cf = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cf
K:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = br
	H = c + l1
	cg = *(*float64)(unsafe.Add(a, uint32(H)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cg
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(H)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	Fn10157(m, b+608, b+128, 240208, 3114528)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	Fn10157(m, b+576, b+112, 368, 3114600)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	Fn9120(m, b+592, 2)
	a = m.M
	ci = *(*float64)(unsafe.Add(a, uint32(b)+592))
	k = c + base.I32_trunc_sat_f64_u(ci)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bv)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = ch
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aH)
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if I != 0 {
		goto L
	}
	aI = Fn10115(m, 270216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aI)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	Fn9394(m, b+576, b+96, 2215248, b+80)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
M:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	Fn9933(m, b+576, b+64, b+48, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
A:
	if base.I32_wrap_i64(X) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(aj) != 64 {
		goto k
	}
	goto j
H:
	i = base.I32_trunc_sat_f64_u(ce)
	goto I
m:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	Fn9162(m, b+576, b+144, 245448, 3114456)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto M
B:
	l = base.I32_trunc_sat_f64_u(cj)
	goto C
l:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bO
	Fn9162(m, b+576, b+304, 245448, 3114672)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(P)
	goto G
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var R, a, S, T, U, f, g, d, V, e, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, j, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az int32
	var c, o, aA, aB, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, p, q, aU, aV, aW, aX, aY, aZ, r int64
	var a0, a1, s, t, u, v, a2, a3, a4, a5, a6, a7, h, a8, a9, ba int64
	var bb, bc, bd, w, x, be, bf, y, bg, bh, z, A, l, n, bi, bj int64
	var bk, bl, bm, bn, B, C, bo, bp, bq, br, bs, bt, D, E, bu, bv int64
	var F, G, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, i, bG, bH, bI int64
	var bJ, bK, bL, H, I, bM, bN, bO, bP, bQ, bR, bS, bT, J int64
	var bU, bV, bW, K, L, bX, N, O, bY, P, Q, bZ float64
	_ = ad
	R = m.G0
	a = R - 2848
	m.G0 = a
	if 33030144 <= uint32(a+800) {
		goto d
	}
	S = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(S-(a+800)) < 131073 {
		goto d
	}
	Fn8678(m, a+800)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	U = 0
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	g = Fn10114(m, U, 2)
	b = m.M
	d = f + g
	bU = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = bU
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto k
	}
	Fn10056(m, g)
	b = m.M
k:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	aA = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aB
	Fn9880(m, a+784, a+592)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+792))
	e = base.I32_wrap_i64(k)
	if e != 72 {
		goto l
	}
	bV = *(*float64)(unsafe.Add(b, uint32(a)+784))
	W = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(bV))+12))
	if W == 0 {
		goto m
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aD
	Fn10157(m, a+736, a+528, 212544, 4231896)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aH
	Fn9881(m, a+752, a+512, a+496)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
n:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aN
o:
	bW = *(*float64)(unsafe.Add(b, uint32(a)+768))
	p = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(p)
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = bW
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto p
	}
	Fn10056(m, g)
	b = m.M
p:
	ac = *(*int32)(unsafe.Add(b, _consts[4]))
	ad = base.B2i32(e != 72)
e:
	q = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if 1 < uint64(q+-1) {
		goto q
	}
	K = *(*float64)(unsafe.Add(b, uint32(l0)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto f
	}
b:
	m.G0 = a + 2848
	return
a:
	return
l:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aP
	Fn10157(m, a+720, a+576, 212544, 6240120)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aT
	Fn9881(m, a+768, a+560, a+544)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto o
m:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aJ
	Fn8734(m, a+656, a+480)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aL
	goto n
f:
	if e != 72 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	bX = *(*float64)(unsafe.Add(b, uint32(a)+784))
	af = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(bX))))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(af)
s:
	r = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if 1 < uint64(r+-1) {
		goto t
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+768))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto b
	}
u:
	if k == 0 {
		goto g
	}
	bY = *(*float64)(unsafe.Add(b, uint32(a)+784))
	j = base.I32_trunc_sat_f64_u(bY)
	if k != 7 {
		goto v
	}
	if j == 0 {
		goto g
	}
v:
	ai = Fn10113(m, ac+3823, g)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(ai)
	if e == 81 {
		goto w
	}
	if e != 72 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(b, uint32(f+j)+12))
	if aj == 0 {
		goto y
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = s
	Fn10157(m, a+704, a+272, 269488, 4232040)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = u
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a5
	Fn9870(m, a+656, a+256, a+240, a+224)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a7
z:
	w = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(l0))) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = w
A:
	as = *(*int32)(unsafe.Add(b, uint32(f+j)+12))
	if as == 0 {
		goto B
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bv
	Fn10157(m, a+656, a+48, 212544, 4232184)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	bw = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bx
	Fn9881(m, a+656, a+32, a+16)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bz
C:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bF
D:
	bZ = *(*float64)(unsafe.Add(b, uint32(a)+768))
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = bZ
	J = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto e
	}
	Fn10056(m, g)
	b = m.M
	goto e
q:
	if q == 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aV
	ae = Fn10003(m, a+464)
	b = m.M
	if ae == 0 {
		goto b
	}
	goto f
r:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aX
	Fn9872(m, a+656, a+448)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aZ
	goto s
t:
	if r == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a1
	ah = Fn10003(m, a+432)
	b = m.M
	if ah == 0 {
		goto b
	}
	goto u
h:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bN
	Fn10157(m, a+688, a+96, 212544, 6240264)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bR
	Fn9881(m, a+656, a+80, a+64)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bT
	goto D
i:
	H = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(l0))) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = H
	goto h
c:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = i
	bG = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	Fn9051(m, a+656, a+320, a+304, a+288)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bL
	goto i
g:
	Fn10017(m, 42, 97192)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	B = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = B
	Fn10157(m, a+672, a+160, 269488, 6240192)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bt
	Fn9870(m, a+656, a+144, a+128, a+112)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = E
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
	if e != 72 {
		goto h
	}
	goto A
w:
	be = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bf
	Fn8778(m, a+624, a+416)
	b = m.M
	y = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(y+-1) {
		goto E
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+624))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto j
	}
	goto c
y:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = h
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	Fn9187(m, a+656, a+208, a+192, a+176)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bd
	goto z
j:
	z = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = z
	Fn10157(m, a+656, a+384, 269488, 4232112)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	bi = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bl
	Fn9870(m, a+656, a+368, a+352, a+336)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bn
	goto i
E:
	if y == 0 {
		goto c
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bh
	an = Fn10003(m, a+400)
	b = m.M
	if an == 0 {
		goto c
	}
	goto j
B:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a))) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bB
	Fn8734(m, a+656, a)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bD
	goto C
}
func Fn645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var U, b, V, W, X, Y, Z, c, k, aa, p, ab, q, e, ac, ad int32
	var r, ae, af, s, i, ag, ah, t, ai, aj, ak, al, am, an, ao, ap int32
	var u, f, aq, v, ar, as, at, au, av, w, g, aw, x, ax, ay, az int32
	var l, n, y, z, aA, aB, aC, aD, A, h, aE, B, aF, aG, aH, aI int32
	var d, aJ, aK, aL, aM, aN, aO, aP, aQ, j, C, aR, D, aS, aT, aU int64
	var aV, aW, E, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var F, ba, bb, bc, bd, be, G, H, I, J, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, K, bv, bw, bx, by, bz int64
	var L, bA, bB, bC, N, O, bD, bE, bF, bG, bH, P, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, Q int64
	var R, o, bT, S, bU, bV, bW, bX, T, bY, bZ, b0, b1, b2 float64
	U = m.G0
	b = U - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+880)) < 131073 {
		goto b
	}
	Fn8678(m, b+880)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	d = 0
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
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aK
	Fn10157(m, b+864, b+592, 678248, 5157600)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	Fn10157(m, b+848, b+576, 111736, 5157672)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	Fn9900(m, b+832, b+560, b+544)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	R = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = R
	o = *(*float64)(unsafe.Add(a, uint32(b)+832))
	j = *(*int64)(unsafe.Add(a, uint32(b)+840))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = c + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1120)))
	bT = *(*float64)(unsafe.Add(a, uint32(k)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	Fn10157(m, b+832, b+528, 487464, 5157744)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if base.B2i32(j == 0) == 0 {
		goto d
	}
	S = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = S
	p = Fn10106(m, 0, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	bU = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[12]))))
	q = 3
	Fn9120(m, b+784, q)
	a = m.M
	bV = *(*float64)(unsafe.Add(a, uint32(b)+784))
	e = c + base.I32_trunc_sat_f64_u(bV)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ab)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ac)
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if r != 0 {
		goto f
	}
	ae = Fn10115(m, 678536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	Fn9394(m, b+688, b+512, 2434992, b+496)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aW
	Fn10112(m, p, 0, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+p))) = 1
	s = 3
	Fn9120(m, b+768, s)
	a = m.M
	bW = *(*float64)(unsafe.Add(a, uint32(b)+768))
	i = c + base.I32_trunc_sat_f64_u(bW)
	ag = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ag)
	ah = 18439
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694075517073096704
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(p)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if t != 0 {
		goto h
	}
	ai = Fn10115(m, 678576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(ai)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	Fn9394(m, b+688, b+464, 2435064, b+448)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
i:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	Fn9876(m, b+688, b+432, b+416, b+400, b+384)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	Fn10157(m, b+688, b+368, 678264, 5157816)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	ba = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ba
	if base.I32_wrap_i64(F) != 72 {
		goto j
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+864))
	am = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bX))+12))
	if am == 0 {
		goto k
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	Fn10157(m, b+816, b+224, 111680, 5157888)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	Fn10157(m, b+688, b+208, 244576, 5157960)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	Fn10157(m, b+688, b+192, 128040, 5158032)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	T = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = T
	u = 3
	Fn9120(m, b+752, u)
	a = m.M
	bY = *(*float64)(unsafe.Add(a, uint32(b)+752))
	f = c + base.I32_trunc_sat_f64_u(bY)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(j)
	aq = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694076479145771008
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = T
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if v != 0 {
		goto l
	}
	ar = Fn10115(m, 678632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ar)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	bf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn9394(m, b+688, b+176, 2435136, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	Fn9870(m, b+688, b+144, b+128, b+112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI == 0 {
		goto n
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
o:
	m.G0 = b + 2928
	return
a:
	return
d:
	S = base.F64_convert_i32_u(base.B2i32(j != 7) | base.B2i32(base.I32_trunc_sat_f64_u(o) != 0))
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto i
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	Fn10157(m, b+752, b+352, 111680, 6280728)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	Fn10157(m, b+736, b+336, 244576, 6280800)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	Fn10157(m, b+688, b+320, 128040, 6280872)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	A = 3
	Fn9120(m, b+720, A)
	a = m.M
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	h = c + base.I32_trunc_sat_f64_u(b2)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(j)
	aE = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694076479145771008
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = b1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if B != 0 {
		goto p
	}
	aF = Fn10115(m, 906056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aF)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	bI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	Fn9394(m, b+688, b+304, 5158248, b+288)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	Fn9870(m, b+688, b+272, b+256, b+240)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
k:
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	Fn10157(m, b+816, b+96, 244576, 5158104)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	Fn10157(m, b+800, b+80, 128040, 5158176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	w = 3
	Fn9120(m, b+688, w)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	g = c + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(j)
	aw = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694076479145771008
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bZ
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if x != 0 {
		goto r
	}
	ax = Fn10115(m, 678672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(ax)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	Fn9394(m, b+688, b+64, 2435208, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
s:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	l = Fn10049(m, az, 72)
	a = m.M
	n = c + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	y = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	by = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	Fn10109(m, l, z, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	bA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	Fn9301(m, b+688, b+y, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto m
r:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto s
p:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(B)
	goto q
n:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto o
}
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, q, c, d, U, e, l, V, r, s, t, W, X int32
	var Y, u, f, Z, g, n, aa, v, w, x, ab, ac, y, h, ad, i int32
	var o, ae, z, A, B, af, ag, C, j, ah, k, p, ai, D, E, F int32
	var aj, ak, al, am int32
	var G, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, H, I, J, K, aH, aI, aJ, aK, aL, aM, L int64
	var N, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, O, P, aX, aY, aZ int64
	var a0, a1, a2, Q int64
	var a3, a4, a5, a6, a7, a8, a9, ba float64
	R = m.G0
	b = R - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if an == 7 {
		goto g
	}
	d = q
h:
	if d == 0 {
		e = q
		goto i
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = U
i:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[19])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + V
	s = l & 65535
	t = s << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	a4 = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a4
j:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn10157(m, b+304, b+240, 130592, 3894216)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn9870(m, b+336, b+224, b+208, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	u = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Z
m:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + aa
	w = n & 65535
	x = w << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	a6 = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a6
n:
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	J = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	Fn9870(m, b+288, b+160, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 7 {
		goto o
	}
	h = y
p:
	if h == 0 {
		i = y
		goto q
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ad
q:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[21])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ae
	A = o & 65535
	B = A << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	a8 = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a8
r:
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	Fn9881(m, b+288, b+96, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto s
	}
	j = C
t:
	if j == 0 {
		k = C
		goto u
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ah
u:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[22])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + ai
	E = p & 65535
	F = E << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	ba = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ba
v:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn10157(m, b+288, b+48, 3152, 3894504)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	Fn9870(m, b+288, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am == 0 {
		goto w
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
x:
	m.G0 = b + 2400
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(a3)
	goto h
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	Fn9162(m, b+336, b+256, 443768, 3894144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(a5)
	goto l
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	Fn9162(m, b+288, b+176, 444056, 3894288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(a7)
	goto p
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	Fn9162(m, b+288, b+112, 444040, 3894360)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto r
s:
	j = base.I32_trunc_sat_f64_u(a9)
	goto t
f:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn9162(m, b+288, b+64, 443768, 3894432)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto v
w:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto x
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, p, d, e, aa, f, k, ab, q, r, s, ac, ad int32
	var ae, af, t, g, ag, h, l, ah, u, v, w, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, x, ay, az, aA, aB int32
	var aC, aD, y, aE, aF, aG, aH, aI int32
	var c, aJ, aK, aL, aM, z, A, aN, aO, B, aP, aQ, aR, aS, C, aT int64
	var aU, aV, aW, n, o, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, D int64
	var a7, a8, a9, ba, bb, bc, E, bd, be, bf, bg, F, G, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, H, I, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, J, i, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, K, L, N, j, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, O, P, b5, b6, Q int64
	var b7, b8, R, S, b9, ca, T, U, V, W, cb, cc float64
	_ = aH
	X = m.G0
	b = X - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+816)) < 131073 {
		goto d
	}
	Fn8678(m, b+816)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	c = 0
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
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aJ == 7 {
		goto k
	}
	e = p
l:
	if e == 0 {
		f = p
		goto m
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = aa
m:
	if f == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(k)>>16) != f {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	q = d + ab
	r = k & 65535
	s = r << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	b8 = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b8
n:
	z = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aO
	Fn9881(m, b+672, b+608, b+592)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(B+-1) {
		goto o
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+672))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto c
	}
p:
	t = 0
	b9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aT == 7 {
		goto q
	}
	g = t
r:
	if g == 0 {
		h = t
		goto s
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ag
s:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	u = d + ah
	v = l & 65535
	w = v << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aU
	ca = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ca
t:
	n = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	Fn10157(m, b+752, b+544, 433120, 4037136)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	Fn10157(m, b+720, b+528, 368, 4037208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a6
	Fn9870(m, b+784, b+512, b+496, b+480)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(D+-1) {
		goto u
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+784))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto g
	}
h:
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	Fn10157(m, b+800, b+240, 368, 4041024)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bG
	ax = Fn10129(m, b+224, 536, 9)
	a = m.M
	if ax == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	x = d + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	cb = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cb
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	bH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	Fn9881(m, b+736, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto w
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	Fn10004(m, l0, b+176, b+160)
	a = m.M
b:
	m.G0 = b + 2864
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(b7)
	goto l
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aM
	Fn9162(m, b+688, b+624, 217712, 4036992)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
c:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto x
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
o:
	if B == 0 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	ae = Fn10003(m, b+576)
	a = m.M
	if ae != 0 {
		goto p
	}
	goto c
x:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto b
q:
	g = base.I32_trunc_sat_f64_u(b9)
	goto r
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aW
	Fn9162(m, b+688, b+560, 268120, 4037064)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
g:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	Fn10157(m, b+800, b+448, 183536, 4037280)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	Fn10157(m, b+768, b+432, 127912, 4037352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(E+-1) {
		goto y
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+768))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto i
	}
j:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	Fn10157(m, b+688, b+336, 368, 4040952)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = I
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	Fn2370(m, b+704, l1, b+320, b+304, b+288)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto z
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	Fn10004(m, l0, b+272, b+256)
	a = m.M
	goto b
u:
	if D == 0 {
		goto h
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	am = Fn10003(m, b+464)
	a = m.M
	if am == 0 {
		goto h
	}
	goto g
i:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	Fn10157(m, b+688, b+400, 183536, 4037424)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	Fn10157(m, b+736, b+384, 127912, 4037496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto A
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	Fn10004(m, l0, b+368, b+352)
	a = m.M
	goto b
y:
	if E == 0 {
		goto j
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	ap = Fn10003(m, b+416)
	a = m.M
	if ap == 0 {
		goto j
	}
	goto i
A:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	goto b
z:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto b
v:
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bP
	Fn10157(m, b+768, b+144, 368, 4041096)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	aB = Fn10129(m, b+128, 432352, 3)
	a = m.M
	if aB != 0 {
		goto B
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	Fn10157(m, b+688, b+112, 368, 4041168)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	aD = Fn10129(m, b+96, 432248, 8)
	a = m.M
	if aD == 0 {
		goto C
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(l1)
	y = d + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	cc = *(*float64)(unsafe.Add(a, uint32(y)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	Fn9881(m, b+688, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bW
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto D
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
w:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto b
C:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	Fn10157(m, b+688, b+16, 368, 4041240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	aH = Fn10129(m, b, 124488, 9)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI == 0 {
		goto E
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto b
D:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	goto b
E:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
}
func Fn2719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, d, q, f, t, h, u, ad, v, ae, af, ag, w int32
	var ah, ai, aj, x, ak, al, am, an, ao, r, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, y, i, az, z, aA, aB, aC, aD, aE, aF, aG, aH int32
	var g, aI, aJ, aK, aL, aM int32
	var c, A, B, C, j, aN, k, D, aO, l, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, n, aX, aY, aZ, a0, a1, E, a2, F, a3, G, H, a4, a5 int64
	var I, a6, a7, J, K, a8, a9, L, o, ba, bb, bc, bd, be, N, O int64
	var bf, P, bg, bh, bi, Q, R, bj, bk, bl, bm, bn, bo, bp, bq, p int64
	var br, bs, bt, bu, bv, bw, bx, by, s, bz, bA, bB, S, T, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, U int64
	var bO, bP, bQ, bR, V, e, W, X, bS, bT, Y, Z float64
	aa = m.G0
	b = aa - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+912)) < 131073 {
		goto f
	}
	Fn8678(m, b+912)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10114(m, l1, 1)
	a = m.M
	f = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bO
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto k
	}
	Fn10056(m, q)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	h = d + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if uint32(u&251) < 3 {
		goto c
	}
	if u&127 == 67 {
		goto c
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if B == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(t)
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	v = d + ad
	C = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1984)))
	bP = *(*float64)(unsafe.Add(a, uint32(h)+24))
	bQ = *(*float64)(unsafe.Add(a, uint32(v)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	Fn9881(m, b+800, b+560, b+544)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+af)))
	w = d + ag
	bR = *(*float64)(unsafe.Add(a, uint32(w)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bR
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	D = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1968)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	aO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	Fn9881(m, b+752, b+528, b+512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	aR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	Fn9933(m, b+672, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	x = d + aj
	n = int64(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	V = *(*float64)(unsafe.Add(a, uint32(x)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	Fn2720(m, b+832, b+416)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	Fn9166(m, b+816, b+400, 96504, b+384, 4458840, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL == 0 {
		goto m
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
n:
	m.G0 = b + 2960
	return
a:
	return
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = e
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	aq = Fn10129(m, b+352, 96600, 8)
	a = m.M
	if aq == 0 {
		goto d
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	H = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	Fn9239(m, b+848, b+336, 1230987464)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	Fn10157(m, b+832, b+320, 435792, 4458912)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(I+-1) {
		goto p
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+832))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto h
	}
d:
	y = 2
	Fn9120(m, b+672, y)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	Fn9120(m, b+816, y)
	a = m.M
	bS = *(*float64)(unsafe.Add(a, uint32(b)+816))
	i = d + base.I32_trunc_sat_f64_u(bS)
	bT = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bT
	bf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bf)
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(az)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if z != 0 {
		goto q
	}
	aA = Fn10115(m, 536072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aA)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	Fn9394(m, b+672, b+208, 2325552, b+192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	Fn10157(m, b+672, b+176, 439504, 4459056)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn10157(m, b+784, b+160, 437512, 4459128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	Fn9933(m, b+672, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	if aF == 0 {
		goto s
	}
	g = 35130656
e:
	bE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn2720(m, b+832, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aJ == 0 {
		goto o
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn9166(m, b+672, b+16, 536096, b, 4459200, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
t:
	e = float64(96584)
	goto b
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = Fn9404(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(am)
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	Fn10157(m, b+880, b+368, 435776, 2325480)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+888))
	switch r {
	case 0:
		goto u
	case 1:
		e = float64(216)
		goto b
	case 2:
		goto t
	case 3:
		goto i
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
	}
	if r == 67 {
		goto y
	}
	if r != 195 {
		goto i
	}
y:
	e = float64(2856)
	goto b
i:
	e = float64(111656)
	goto b
v:
	e = float64(96632)
	goto b
w:
	e = float64(96616)
	goto b
x:
	e = float64(96600)
	goto b
u:
	e = float64(536)
	goto b
h:
	J = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	Fn9239(m, b+672, b+288, 1230987464)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a9
	av = Fn10115(m, 536032)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(av)
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = Fn10113(m, aw+4706, q)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ax)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	Fn9876(m, b+672, b+272, b+256, b+240, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto g
p:
	if I == 0 {
		goto d
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	at = Fn10003(m, b+304)
	a = m.M
	if at == 0 {
		goto d
	}
	goto h
q:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(z)
	goto r
s:
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	if 1 < uint64(s+-1) {
		goto z
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		g = b + 832
		goto e
	}
j:
	S = 4691231424089423872
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn9239(m, b+672, b+48, -1368812677)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	g = b + 832
	goto e
z:
	if s == 0 {
		goto j
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	aG = Fn10003(m, b+64)
	a = m.M
	if aG == 0 {
		goto j
	}
	g = b + 832
	goto e
m:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto n
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var am, b, an, ao, D, c, g, ap, h, s, aq, E, F, G, ar, as int32
	var at, H, i, au, j, t, av, I, J, K, aw, L, k, ax, l, u int32
	var ay, N, O, P, az, aA, aB, aC, aD, v, aE, d, aF, aG, aH, aI int32
	var aJ, aK, w, aL, x, aM, Q, aN, aO, aP, aQ, R, f, aR, n, y int32
	var aS, S, T, U, V, aT, aU, aV int32
	var e, aW, aX, aY, aZ, z, A, W, X, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, Y, be, bf, bg, B, bh, Z, bi, bj int64
	var aa, bk, bl, bm, bn, bo, bp, bq, br, bs, ab, ac, ad, o, bt, bu int64
	var bv, bw, bx, by, ae, bz, bA, bB, C, bC, af, p, bD, bE, bF, bG int64
	var bH, ag, q, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, ah, bR, bS, r int64
	var bT, bU, bV, bW, bX, bY, ai, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aj, ak, al, cg, ch float64
	var ci, cj float64
	am = m.G0
	b = am - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+752)) < 131073 {
		goto c
	}
	Fn8678(m, b+752)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	D = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto j
	}
	g = D
k:
	if g == 0 {
		h = D
		goto l
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ap
l:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[26])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + aq
	F = s & 65535
	G = F << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aX
	b6 = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = b6
m:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	Fn10157(m, b+688, b+512, 433736, 4243344)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	Fn9870(m, b+736, b+496, b+480, b+464)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto n
	}
	i = H
o:
	if i == 0 {
		j = H
		goto p
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = au
p:
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(t)>>16) != j {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + av
	J = t & 65535
	K = J << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a5
	b8 = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = b8
q:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a9
	L = 0
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto r
	}
	k = L
s:
	if k == 0 {
		l = L
		goto t
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ax
t:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[28])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + ay
	O = u & 65535
	P = O << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bb
	ca = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = ca
u:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	be = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = be
	if base.I32_wrap_i64(Y) != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cb = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aA = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cb))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aA)
	v = b + 688
g:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	cc = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_add(cc, float64(-1))
w:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	Fn9878(m, b+656, b+352, b+336)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = c + l1
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	cd = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cd
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	Fn10157(m, b+2800, b+320, 97528, 4243560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	aG = Fn10129(m, b+304, 100008, 17)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(aG)
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	Fn9870(m, b+2800, b+288, b+272, b+256)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	ce = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ce
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	Fn10157(m, b+2800, b+240, 146936, 4243632)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	if base.I32_wrap_i64(ae) != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	cf = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aJ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cf))))
	aj = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aj
	al = aj
y:
	w = base.F64_eq(al, float64(0))
h:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(w)
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	bF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	Fn9870(m, b+2800, b+208, b+192, b+176)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	x = Fn10106(m, 0, 2)
	a = m.M
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	cg = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cg
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	bI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	Fn9870(m, b+576, b+160, b+144, b+128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	Q = 0
	Fn10112(m, x, Q, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+x))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(x)
	aN = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aN == Q {
		goto z
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	Fn9166(m, b+640, b+96, 146936, b+80, 4243704, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	ch = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ch
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	Fn9870(m, b+2800, b+64, b+48, b+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bX
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aQ == 0 {
		goto A
	}
	R = 0
	ci = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if bY == 7 {
		goto B
	}
	f = R
C:
	if f == 0 {
		n = R
		goto D
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	n = aR
D:
	if n == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[29])))
	if int32(uint32(y)>>16) != n {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+680))
	aS = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	S = c + aS
	T = y & 65535
	U = 3
	V = T << (uint(U) % 32)
	cj = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*float64)(unsafe.Add(a, uint32(S+V+y&65528)+8)) = cj
	*(*uint8)(unsafe.Add(a, uint32(S+T+V&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(U) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	m.G0 = b + 2816
	return
a:
	return
j:
	g = base.I32_trunc_sat_f64_u(b5)
	goto k
d:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
	Fn9162(m, b+2800, b+528, 469808, 4243272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto m
n:
	i = base.I32_trunc_sat_f64_u(b7)
	goto o
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	Fn9162(m, b+2800, b+448, 469752, 4243416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto q
r:
	k = base.I32_trunc_sat_f64_u(b9)
	goto s
f:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	Fn9162(m, b+2800, b+432, 469752, 4243488)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto u
v:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn9872(m, b+2800, b+416)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bh
	if base.I32_wrap_i64(B) != 4 {
		goto E
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	Fn9070(m, b+672, 1, b+384, b+368)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto w
E:
	if B == 1 {
		v = b + 688
		goto g
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	Fn9067(m, b+2800, b+400)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	v = b + 2800
	goto g
F:
	if base.I32_wrap_i64(C) != 1 {
		w = 0
		goto h
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(ak) == 0)
	goto h
x:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	Fn9872(m, b+2800, b+224)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bC
	ak = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if C != 1 {
		goto F
	}
	al = ak
	goto y
A:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	f = base.I32_trunc_sat_f64_u(ci)
	goto C
i:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	Fn9166(m, b+2800, b+16, 469768, b, 4243776, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, d, q, f, t, h, u, ad, v, ae, af, ag, w int32
	var ah, ai, aj, x, ak, al, am, an, ao, r, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, y, i, az, z, aA, aB, aC, aD, aE, aF, aG, aH int32
	var g, aI, aJ, aK, aL, aM int32
	var c, A, B, C, j, aN, k, D, aO, l, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, n, aX, aY, aZ, a0, a1, E, a2, F, a3, G, H, a4, a5 int64
	var I, a6, a7, J, K, a8, a9, L, o, ba, bb, bc, bd, be, N, O int64
	var bf, P, bg, bh, bi, Q, R, bj, bk, bl, bm, bn, bo, bp, bq, p int64
	var br, bs, bt, bu, bv, bw, bx, by, s, bz, bA, bB, S, T, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, U int64
	var bO, bP, bQ, bR, V, e, W, X, bS, bT, Y, Z float64
	aa = m.G0
	b = aa - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+912)) < 131073 {
		goto f
	}
	Fn8678(m, b+912)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10114(m, l1, 1)
	a = m.M
	f = d + q
	bO = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bO
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto k
	}
	Fn10056(m, q)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	h = d + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if uint32(u&251) < 3 {
		goto c
	}
	if u&127 == 67 {
		goto c
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if B == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(t)
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	v = d + ad
	C = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1936)))
	bP = *(*float64)(unsafe.Add(a, uint32(h)+24))
	bQ = *(*float64)(unsafe.Add(a, uint32(v)+1928))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	Fn9881(m, b+800, b+560, b+544)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+af)))
	w = d + ag
	bR = *(*float64)(unsafe.Add(a, uint32(w)+1944))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bR
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	D = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1952)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	aO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	Fn9881(m, b+752, b+528, b+512)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	aR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	Fn9933(m, b+672, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	x = d + aj
	n = int64(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	V = *(*float64)(unsafe.Add(a, uint32(x)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	aX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	Fn2854(m, b+832, b+416)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	Fn9166(m, b+816, b+400, 96504, b+384, 3754680, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL == 0 {
		goto m
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
n:
	m.G0 = b + 2960
	return
a:
	return
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = e
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	aq = Fn10129(m, b+352, 96600, 8)
	a = m.M
	if aq == 0 {
		goto d
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	H = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	Fn9239(m, b+848, b+336, 1230987464)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	Fn10157(m, b+832, b+320, 435792, 3754752)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(I+-1) {
		goto p
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+832))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto h
	}
d:
	y = 2
	Fn9120(m, b+672, y)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	Fn9120(m, b+816, y)
	a = m.M
	bS = *(*float64)(unsafe.Add(a, uint32(b)+816))
	i = d + base.I32_trunc_sat_f64_u(bS)
	bT = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bT
	bf = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bf)
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(az)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if z != 0 {
		goto q
	}
	aA = Fn10115(m, 437488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aA)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	Fn9394(m, b+672, b+208, 2257440, b+192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	Fn10157(m, b+672, b+176, 436832, 3754896)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn10157(m, b+784, b+160, 435856, 3754968)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	Fn9933(m, b+672, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	if aF == 0 {
		goto s
	}
	g = 35130656
e:
	bE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn2854(m, b+832, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aJ == 0 {
		goto o
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn9166(m, b+672, b+16, 437512, b, 3755040, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
t:
	e = float64(96584)
	goto b
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = Fn9404(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(am)
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	Fn10157(m, b+880, b+368, 435776, 2257368)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+888))
	switch r {
	case 0:
		goto u
	case 1:
		e = float64(216)
		goto b
	case 2:
		goto t
	case 3:
		goto i
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
	}
	if r == 67 {
		goto y
	}
	if r != 195 {
		goto i
	}
y:
	e = float64(2856)
	goto b
i:
	e = float64(111656)
	goto b
v:
	e = float64(96632)
	goto b
w:
	e = float64(96616)
	goto b
x:
	e = float64(96600)
	goto b
u:
	e = float64(536)
	goto b
h:
	J = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	Fn9239(m, b+672, b+288, 1230987464)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a9
	av = Fn10115(m, 437448)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(av)
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = Fn10113(m, aw+2792, q)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ax)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	Fn9876(m, b+672, b+272, b+256, b+240, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto g
p:
	if I == 0 {
		goto d
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	at = Fn10003(m, b+304)
	a = m.M
	if at == 0 {
		goto d
	}
	goto h
q:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(z)
	goto r
s:
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	if 1 < uint64(s+-1) {
		goto z
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		g = b + 832
		goto e
	}
j:
	S = 4691231424089423872
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn9239(m, b+672, b+48, -1368812677)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	g = b + 832
	goto e
z:
	if s == 0 {
		goto j
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	aG = Fn10003(m, b+64)
	a = m.M
	if aG == 0 {
		goto j
	}
	g = b + 832
	goto e
m:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto n
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, b, aA, aB, F, c, e, aC, f, t, aD, G, H, I, aE, aF int32
	var aG, J, aH, aI, aJ, K, g, aK, h, u, aL, L, N, O, aM, aN int32
	var P, i, aO, j, v, aP, Q, R, S, aQ, aR, T, k, aS, l, w int32
	var aT, U, V, W, aU, aV, X, n, aW, o, x, aX, Y, Z, aa, aY int32
	var aZ, a0, ab, p, a1, q, y, a2, ac, ad, ae, a3, a4, af, r, a5 int32
	var s, z, a6, ag, ah, ai, a7, a8, a9, ba int32
	var d, bb, bc, bd, be, bf, bg, A, B, aj, ak, bh, bi, bj, bk, C int64
	var bl, bm, al, bn, bo, bp, bq, br, bs, am, an, bt, bu, bv, bw, bx int64
	var by, bz, bA, D, E, ao, ap, bB, bC, bD, bE, bF, bG, aq, ar, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, as, at, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, au, av, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, aw int64
	var cl, cm, cn, ax, ay, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy float64
	var cz float64
	az = m.G0
	b = az - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+608)) < 131073 {
		goto c
	}
	Fn8678(m, b+608)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto l
	}
	e = F
m:
	if e == 0 {
		f = F
		goto n
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aC
n:
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[31])))
	if int32(uint32(t)>>16) != f {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	G = c + aD
	H = t & 65535
	I = H << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	cm = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cm
o:
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	aj = 4683276320023511040
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aj
	Fn9870(m, b+512, b+448, b+432, b+416)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	Fn10157(m, b+592, b+400, 123848, 3938640)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if C == 0 {
		goto b
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+592))
	J = base.I32_trunc_sat_f64_u(cn)
	if C != 7 {
		goto p
	}
	if J == 0 {
		goto b
	}
p:
	if base.I32_wrap_i64(C) != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	aH = *(*int32)(unsafe.Add(a, uint32(c+J)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aH)
r:
	al = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(al+-1) {
		goto s
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto e
	}
b:
	ab = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto t
	}
	p = ab
u:
	if p == 0 {
		q = ab
		goto v
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a1
v:
	if q == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[32])))
	if int32(uint32(y)>>16) != q {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ac = c + a2
	ad = y & 65535
	ae = ad << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bY
	cx = *(*float64)(unsafe.Add(a, uint32(ac+ae+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cx
w:
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	Fn9881(m, b+512, b+96, b+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b4
	af = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto x
	}
	r = af
y:
	if r == 0 {
		s = af
		goto z
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a5
z:
	if s == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[33])))
	if int32(uint32(z)>>16) != s {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ag = c + a6
	ah = z & 65535
	ai = ah << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b6
	cz = *(*float64)(unsafe.Add(a, uint32(ag+ai+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cz
A:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	Fn10157(m, b+544, b+48, 127048, 3939216)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	Fn9870(m, b+512, b+32, b+16, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ba == 0 {
		goto B
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
C:
	m.G0 = b + 2656
	return
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(cl)
	goto m
d:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	Fn9162(m, b+512, b+464, 444072, 3938568)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto o
q:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	Fn9872(m, b+576, b+384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto r
e:
	K = 0
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto D
	}
	g = K
E:
	if g == 0 {
		h = K
		goto F
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aK
F:
	if h == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[34])))
	if int32(uint32(u)>>16) != h {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + aL
	N = u & 65535
	O = N << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	cp = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cp
G:
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	Fn9881(m, b+512, b+336, b+320)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	P = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx == 7 {
		goto H
	}
	i = P
I:
	if i == 0 {
		j = P
		goto J
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aO
J:
	if j == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[35])))
	if int32(uint32(v)>>16) != j {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Q = c + aP
	R = v & 65535
	S = R << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	cr = *(*float64)(unsafe.Add(a, uint32(Q+S+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cr
K:
	D = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	ao = 4683247182965374976
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	Fn9870(m, b+512, b+288, b+272, b+256)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	T = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD == 7 {
		goto L
	}
	k = T
M:
	if k == 0 {
		l = T
		goto N
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aS
N:
	if l == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[36])))
	if int32(uint32(w)>>16) != l {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	U = c + aT
	V = w & 65535
	W = V << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	ct = *(*float64)(unsafe.Add(a, uint32(U+W+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ct
O:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	Fn9881(m, b+512, b+224, b+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bK
	X = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto P
	}
	n = X
Q:
	if n == 0 {
		o = X
		goto R
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aW
R:
	if o == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[37])))
	if int32(uint32(x)>>16) != o {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Y = c + aX
	Z = x & 65535
	aa = Z << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	cv = *(*float64)(unsafe.Add(a, uint32(Y+aa+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cv
S:
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	Fn10157(m, b+528, b+176, 123848, 3939000)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	Fn9870(m, b+512, b+160, b+144, b+128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
s:
	if al == 0 {
		goto b
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bo
	aJ = Fn10003(m, b+368)
	a = m.M
	if aJ == 0 {
		goto b
	}
	goto e
D:
	g = base.I32_trunc_sat_f64_u(co)
	goto E
h:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	Fn9162(m, b+512, b+352, 444040, 3938712)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto G
H:
	i = base.I32_trunc_sat_f64_u(cq)
	goto I
i:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	Fn9162(m, b+512, b+304, 444072, 3938784)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto K
L:
	k = base.I32_trunc_sat_f64_u(cs)
	goto M
j:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	Fn9162(m, b+512, b+240, 444040, 3938856)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto O
P:
	n = base.I32_trunc_sat_f64_u(cu)
	goto Q
k:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	Fn9162(m, b+512, b+192, 444120, 3938928)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto S
t:
	p = base.I32_trunc_sat_f64_u(cw)
	goto u
f:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	Fn9162(m, b+512, b+112, 444040, 3939072)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto w
x:
	r = base.I32_trunc_sat_f64_u(cy)
	goto y
g:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	Fn9162(m, b+512, b+64, 443768, 3939144)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto A
B:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto C
}
func Fn3312(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ab, a, ac, ad, ae, k, af, ag, ah, l, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, n, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI int32
	var c, o, aJ, aK, f, p, q, r, s, aL, aM, aN, aO, d, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, t, aX, aY, u, v, w, x, aZ, a0, a1 int64
	var a2, y, z, A, B, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc int64
	var C, D, g, h, E, F, bd, be, G, bf, bg, H, bh, bi, bj, bk int64
	var I, bl, bm, J, K, L, N, bn, bo, bp, bq, br, bs, O, P, i int64
	var j, Q, R, bt, bu, bv, bw, S, T, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, U, V, W int64
	var bI, bJ, X, Y, bK, Z, aa float64
	ab = m.G0
	a = ab - 3056
	m.G0 = a
	if 33030144 <= uint32(a+1008) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ac-(a+1008)) < 131073 {
		goto d
	}
	Fn8678(m, a+1008)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if o == c {
		goto e
	}
	if o != 7 {
		goto n
	}
	bI = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto e
	}
n:
	aJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aK
	Fn10157(m, a+992, a+624, 228608, 2956344)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if f == 0 {
		goto f
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+992))
	k = base.I32_trunc_sat_f64_u(bJ)
	if f != 7 {
		goto o
	}
	if k == 0 {
		goto f
	}
o:
	af = 0
	ag = *(*int32)(unsafe.Add(b, _consts[4]))
	ah = Fn10113(m, ag+1315, af)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(ah)
	l = base.I32_wrap_i64(f)
	if l == 81 {
		goto p
	}
	if l != 72 {
		goto q
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(b, _consts[0]))
	ak = *(*int32)(unsafe.Add(b, uint32(aj+k)+12))
	if ak == ai {
		goto r
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = p
	Fn10157(m, a+912, a+464, 97256, 2956416)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = r
	aL = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aO
	Fn9870(m, a+944, a+448, a+432, a+416)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
s:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aU
g:
	n = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if n == 81 {
		goto t
	}
	if n != 72 {
		goto u
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(b, _consts[0]))
	bK = *(*float64)(unsafe.Add(b, uint32(a)+960))
	ay = *(*int32)(unsafe.Add(b, uint32(ax+base.I32_trunc_sat_f64_u(bK))+12))
	if ay == aw {
		goto v
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	Fn10157(m, a+784, a+160, 97264, 2956488)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = h
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	F = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	bd = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = be
	Fn9870(m, a+928, a+144, a+128, a+112)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
w:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bi
h:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if bD&4294967167 != 67 {
		goto x
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bF
i:
	U = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4687098497319567360
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = 4682408805349195776
	Fn10143(m, l0, 3, a+640)
	b = m.M
	m.G0 = a + 3056
	return
a:
	return
j:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bc
	goto g
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = e
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	Fn9106(m, a+896, a+512, a+496, a+480)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
f:
	Fn10017(m, 42, 97192)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	y = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	Fn10157(m, a+880, a+352, 97256, 6196344)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = A
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a6
	Fn9870(m, a+960, a+336, a+320, a+304)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto g
p:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aW
	Fn8778(m, a+816, a+608)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(t+-1) {
		goto y
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+816))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto k
	}
	goto b
r:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d
	aP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	Fn8733(m, a+944, a+400, a+384, a+368)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto s
k:
	u = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = u
	Fn10157(m, a+864, a+576, 97256, 6196272)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = w
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a2
	Fn9870(m, a+896, a+560, a+544, a+528)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto j
y:
	if t == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aY
	ao = Fn10003(m, a+592)
	b = m.M
	if ao == 0 {
		goto b
	}
	goto k
l:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bC
	goto h
c:
	S = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = T
	bx = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = T
	Fn9179(m, a+784, a+192, a+176)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bA
	goto l
u:
	O = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	Fn10157(m, a+784, a+64, 97264, 6196488)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = i
	Q = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	bt = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bu
	Fn9870(m, a+784, a+48, a+32, a+16)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bw
	goto h
t:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bk
	Fn8778(m, a+736, a+288)
	b = m.M
	I = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(I+-1) {
		goto z
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+736))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto m
	}
	goto c
v:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = G
	bf = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bg
	H = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	Fn9192(m, a+928, a+96, a+80)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto w
m:
	J = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = J
	Fn10157(m, a+848, a+256, 97264, 6196416)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	bn = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bq
	Fn9870(m, a+784, a+240, a+224, a+208)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bs
	goto l
z:
	if I == 0 {
		goto c
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bm
	aC = Fn10003(m, a+272)
	b = m.M
	if aC == 0 {
		goto c
	}
	goto m
x:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a))) = bH
	Fn9072(m, a+784, a)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var az, b, aA, aB, c, C, aC, aD, D, e, aE, f, t, aF, E, F int32
	var G, aG, aH, H, g, aI, h, u, aJ, I, J, K, aK, aL, L, i int32
	var aM, j, v, aN, N, O, P, aO, aP, Q, k, aQ, l, w, aR, R int32
	var S, T, aS, aT, U, n, aU, o, x, aV, V, W, X, aW, aX, aY int32
	var Y, p, aZ, q, y, a0, Z, aa, ab, a1, a2, a3, a4, ac, r, a5 int32
	var s, z, a6, ad, ae, af, a7, a8, a9 int32
	var d, ag, ba, bb, bc, ah, bd, be, bf, bg, bh, bi, bj, bk, A, B int64
	var ai, aj, bl, bm, bn, bo, bp, bq, ak, al, br, bs, bt, bu, bv, bw int64
	var bx, by, am, an, ao, ap, bz, bA, bB, bC, bD, bE, aq, ar, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, as, at, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, au, av, cf, cg, ch, ci, aw int64
	var cj, ax, ay, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw float64
	var cx float64
	az = m.G0
	b = az - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+672)) < 131073 {
		goto c
	}
	Fn8678(m, b+672)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	C = c + l1
	cj = *(*float64)(unsafe.Add(a, uint32(C)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cj
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(C)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bc
	Fn9870(m, b+576, b+496, b+480, b+464)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(ah+-1) {
		goto l
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto b
	}
d:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bu
	L = 0
	co = *(*float64)(unsafe.Add(a, uint32(l3)))
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bv == 7 {
		goto m
	}
	i = L
n:
	if i == 0 {
		j = L
		goto o
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aM
o:
	if j == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[38])))
	if int32(uint32(v)>>16) != j {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	N = c + aN
	O = v & 65535
	P = O << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	cp = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cp
p:
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = an
	ao = 4683242235163049984
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	Fn9870(m, b+544, b+304, b+288, b+272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Q = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l3)))
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bB == 7 {
		goto q
	}
	k = Q
r:
	if k == 0 {
		l = Q
		goto s
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aQ
s:
	if l == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[39])))
	if int32(uint32(w)>>16) != l {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	R = c + aR
	S = w & 65535
	T = S << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	cr = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cr
t:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	Fn9881(m, b+544, b+240, b+224)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	U = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bH == 7 {
		goto u
	}
	n = U
v:
	if n == 0 {
		o = U
		goto w
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aU
w:
	if o == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[40])))
	if int32(uint32(x)>>16) != o {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	V = c + aV
	W = x & 65535
	X = W << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	ct = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ct
x:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	Fn10157(m, b+608, b+192, 111736, 3929712)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	Fn9870(m, b+544, b+176, b+160, b+144)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bW
	Y = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bX == 7 {
		goto y
	}
	p = Y
z:
	if p == 0 {
		q = Y
		goto A
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aZ
A:
	if q == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[41])))
	if int32(uint32(y)>>16) != q {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Z = c + a0
	aa = y & 65535
	ab = aa << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	cv = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cv
B:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	Fn10157(m, b+544, b+112, 111736, 3929856)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn10157(m, b+592, b+96, 127912, 3929928)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	Fn9870(m, b+544, b+80, b+64, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ac = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l3)))
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cb == 7 {
		goto C
	}
	r = ac
D:
	if r == 0 {
		s = ac
		goto E
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a5
E:
	if s == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[42])))
	if int32(uint32(z)>>16) != s {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ad = c + a6
	ae = z & 65535
	af = ae << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cc
	cx = *(*float64)(unsafe.Add(a, uint32(ad+af+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cx
F:
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	Fn9881(m, b+544, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 0 {
		goto G
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
H:
	m.G0 = b + 2720
	return
a:
	return
b:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	D = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l3)))
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bh == 7 {
		goto I
	}
	e = D
J:
	if e == 0 {
		f = D
		goto K
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aE
K:
	if f == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[43])))
	if int32(uint32(t)>>16) != f {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	E = c + aF
	F = t & 65535
	G = F << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	cl = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cl
L:
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	ai = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	Fn9870(m, b+544, b+416, b+400, b+384)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	H = 0
	cm = *(*float64)(unsafe.Add(a, uint32(l3)))
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bn == 7 {
		goto M
	}
	g = H
N:
	if g == 0 {
		h = H
		goto O
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aI
O:
	if h == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[44])))
	if int32(uint32(u)>>16) != h {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	I = c + aJ
	J = u & 65535
	K = J << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bo
	cn = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cn
P:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	Fn9881(m, b+544, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
l:
	if ah == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	aD = Fn10003(m, b+448)
	a = m.M
	if aD != 0 {
		goto d
	}
	goto b
I:
	e = base.I32_trunc_sat_f64_u(ck)
	goto J
j:
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	Fn9162(m, b+544, b+432, 444072, 3929352)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto L
M:
	g = base.I32_trunc_sat_f64_u(cm)
	goto N
k:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	Fn9162(m, b+544, b+368, 444040, 3929424)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto P
m:
	i = base.I32_trunc_sat_f64_u(co)
	goto n
e:
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	Fn9162(m, b+544, b+320, 444072, 3929496)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto p
q:
	k = base.I32_trunc_sat_f64_u(cq)
	goto r
f:
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	Fn9162(m, b+544, b+256, 444040, 3929568)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto t
u:
	n = base.I32_trunc_sat_f64_u(cs)
	goto v
g:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	Fn9162(m, b+544, b+208, 443768, 3929640)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto x
y:
	p = base.I32_trunc_sat_f64_u(cu)
	goto z
h:
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	Fn9162(m, b+544, b+128, 443768, 3929784)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto B
C:
	r = base.I32_trunc_sat_f64_u(cw)
	goto D
i:
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	Fn9162(m, b+544, b+32, 268064, 3930000)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto F
G:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto H
}
func Fn4415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aH, b, aI, aJ, E, c, f, aK, g, w, aL, F, G, H, aM, aN int32
	var x, h, aO, I, i, aP, j, y, aQ, J, K, L, N, k, aR, l int32
	var z, aS, O, P, Q, aT, aU, aV, R, n, aW, o, A, aX, S, T int32
	var U, aY, aZ, a0, a1, V, p, a2, q, B, a3, W, X, Y, a4, a5 int32
	var Z, r, a6, s, C, a7, aa, ab, ac, a8, a9, ba, bb, bc, ad, t int32
	var bd, u, D, be, ae, af, ag, bf, bg int32
	var d, bh, bi, bj, bk, ah, ai, aj, bl, bm, bn, bo, bp, bq, ak, al int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, am, an, e, ao int64
	var ap, aq, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, ar, as, at, au int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, av, aw, ax, ay, az, aA, bV, bW int64
	var bX, bY, aB, aC, aD, aE, bZ, b0, b1, b2, b3, b4, aF, aG, b5, b6 int64
	var b7, b8, v, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck float64
	_ = aO
	aH = m.G0
	b = aH - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aI-(b+720)) < 131073 {
		goto c
	}
	Fn8678(m, b+720)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
c:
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
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto q
	}
	f = E
r:
	if f == 0 {
		g = E
		goto s
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aK
s:
	if g == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[45])))
	if int32(uint32(w)>>16) != g {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	F = c + aL
	G = w & 65535
	H = G << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	b8 = *(*float64)(unsafe.Add(a, uint32(F+H+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = b8
t:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	Fn10157(m, b+608, b+464, 97528, 3105888)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if aj != 1 {
		goto u
	}
	if base.F64_eq(v, float64(0)) != 0 {
		goto e
	}
	if base.F64_eq(v, float64(5)) != 0 {
		goto f
	}
	if base.F64_eq(v, float64(88)) != 0 {
		goto g
	}
h:
	ad = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b1 == 7 {
		goto v
	}
	t = ad
w:
	if t == 0 {
		u = ad
		goto x
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bd
x:
	if u == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[46])))
	if int32(uint32(D)>>16) != u {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ae = c + be
	af = D & 65535
	ag = af << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b2
	ck = *(*float64)(unsafe.Add(a, uint32(ae+ag+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ck
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	Fn9881(m, l0, b+432, b+416)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
b:
	m.G0 = b + 2768
	return
a:
	return
q:
	f = base.I32_trunc_sat_f64_u(b7)
	goto r
d:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	Fn9162(m, b+608, b+480, 245536, 3105816)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto t
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aC
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bZ
	Fn9870(m, l0, b+384, b+368, b+352)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
l:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	Fn9162(m, b+608, b+400, 269696, 3106320)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto k
f:
	Z = 0
	ch = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bR == 7 {
		goto z
	}
	r = Z
A:
	if r == 0 {
		s = Z
		goto B
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a6
B:
	if s == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[47])))
	if int32(uint32(C)>>16) != s {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aa = c + a7
	ab = C & 65535
	ac = ab << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	ci = *(*float64)(unsafe.Add(a, uint32(aa+ac+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ci
C:
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	ay = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	aA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	Fn9876(m, l0, b+320, b+304, b+288, b+272)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
e:
	N = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn == 7 {
		goto D
	}
	k = N
E:
	if k == 0 {
		l = N
		goto F
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aR
F:
	if l == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[48])))
	if int32(uint32(z)>>16) != l {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + aS
	P = z & 65535
	Q = P << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	cc = *(*float64)(unsafe.Add(a, uint32(O+Q+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cc
G:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bs
	Fn9881(m, b+688, b+240, b+224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	Fn9907(m, b+608, b+208)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	R = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto H
	}
	n = R
I:
	if n == 0 {
		o = R
		goto J
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aW
J:
	if o == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[49])))
	if int32(uint32(A)>>16) != o {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	S = c + aX
	T = A & 65535
	U = T << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	ce = *(*float64)(unsafe.Add(a, uint32(S+U+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ce
K:
	am = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = an
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	ao = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ao
	ap = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	aq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	Fn9933(m, b+624, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a0 == 0 {
		goto y
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	Fn9166(m, b+608, b+96, 130952, b+80, 3106104, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	V = 0
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 7 {
		goto L
	}
	p = V
M:
	if p == 0 {
		q = V
		goto N
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a2
N:
	if q == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[50])))
	if int32(uint32(B)>>16) != q {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	W = c + a3
	X = B & 65535
	Y = X << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	cg = *(*float64)(unsafe.Add(a, uint32(W+Y+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cg
O:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	au = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
g:
	I = 0
	b9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto P
	}
	i = I
Q:
	if i == 0 {
		j = I
		goto R
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aP
R:
	if j == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[51])))
	if int32(uint32(y)>>16) != j {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + aQ
	K = y & 65535
	L = K << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	ca = *(*float64)(unsafe.Add(a, uint32(J+L+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ca
	goto k
u:
	x = base.I32_trunc_sat_f64_u(v)
	h = base.I32_wrap_i64(aj)
	aO = base.B2i32(h != 1)
	if h != 1 {
		goto S
	}
	if x == 0 {
		goto e
	}
S:
	if h != 1 {
		goto T
	}
	if x == 5 {
		goto f
	}
T:
	if h != 1 {
		goto h
	}
	if x != 88 {
		goto h
	}
	goto g
P:
	i = base.I32_trunc_sat_f64_u(b9)
	goto Q
D:
	k = base.I32_trunc_sat_f64_u(cb)
	goto E
n:
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	Fn9162(m, b+608, b+256, 244960, 3105960)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto G
H:
	n = base.I32_trunc_sat_f64_u(cd)
	goto I
o:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	Fn9162(m, b+608, b+192, 269648, 3106032)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto K
L:
	p = base.I32_trunc_sat_f64_u(cf)
	goto M
p:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	Fn9162(m, b+608, b+64, 245008, 3106176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto O
z:
	r = base.I32_trunc_sat_f64_u(ch)
	goto A
m:
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	Fn9162(m, b+608, b+336, 269672, 3106248)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto C
v:
	t = base.I32_trunc_sat_f64_u(cj)
	goto w
i:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	Fn9162(m, b+608, b+448, 269720, 3106392)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5022(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ab, a, ac, ad, ae, k, af, ag, ah, l, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, n, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI int32
	var c, o, aJ, aK, f, p, q, r, s, aL, aM, aN, aO, d, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, t, aX, aY, u, v, w, x, aZ, a0, a1 int64
	var a2, y, z, A, B, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc int64
	var C, D, g, h, E, F, bd, be, G, bf, bg, H, bh, bi, bj, bk int64
	var I, bl, bm, J, K, L, N, bn, bo, bp, bq, br, bs, O, P, i int64
	var j, Q, R, bt, bu, bv, bw, S, T, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, U, V, W int64
	var bI, bJ, X, Y, bK, Z, aa float64
	ab = m.G0
	a = ab - 3056
	m.G0 = a
	if 33030144 <= uint32(a+1008) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ac-(a+1008)) < 131073 {
		goto d
	}
	Fn8678(m, a+1008)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if o == c {
		goto e
	}
	if o != 7 {
		goto n
	}
	bI = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto e
	}
n:
	aJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aK
	Fn10157(m, a+992, a+624, 228608, 2956128)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if f == 0 {
		goto f
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+992))
	k = base.I32_trunc_sat_f64_u(bJ)
	if f != 7 {
		goto o
	}
	if k == 0 {
		goto f
	}
o:
	af = 0
	ag = *(*int32)(unsafe.Add(b, _consts[4]))
	ah = Fn10113(m, ag+1313, af)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(ah)
	l = base.I32_wrap_i64(f)
	if l == 81 {
		goto p
	}
	if l != 72 {
		goto q
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(b, _consts[0]))
	ak = *(*int32)(unsafe.Add(b, uint32(aj+k)+12))
	if ak == ai {
		goto r
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = p
	Fn10157(m, a+912, a+464, 97256, 2956200)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = r
	aL = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aO
	Fn9870(m, a+944, a+448, a+432, a+416)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
s:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aU
g:
	n = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if n == 81 {
		goto t
	}
	if n != 72 {
		goto u
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(b, _consts[0]))
	bK = *(*float64)(unsafe.Add(b, uint32(a)+960))
	ay = *(*int32)(unsafe.Add(b, uint32(ax+base.I32_trunc_sat_f64_u(bK))+12))
	if ay == aw {
		goto v
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	Fn10157(m, a+784, a+160, 97264, 2956272)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = h
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	F = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	bd = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = be
	Fn9870(m, a+928, a+144, a+128, a+112)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
w:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bi
h:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if bD&4294967167 != 67 {
		goto x
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bF
i:
	U = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4687095748540497920
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = 4682408805349195776
	Fn10143(m, l0, 3, a+640)
	b = m.M
	m.G0 = a + 3056
	return
a:
	return
j:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bc
	goto g
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = e
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	Fn9106(m, a+896, a+512, a+496, a+480)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
f:
	Fn10017(m, 42, 97192)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	y = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = y
	Fn10157(m, a+880, a+352, 97256, 6196056)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = A
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a6
	Fn9870(m, a+960, a+336, a+320, a+304)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto g
p:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aW
	Fn8778(m, a+816, a+608)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(t+-1) {
		goto y
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+816))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto k
	}
	goto b
r:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d
	aP = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	Fn8733(m, a+944, a+400, a+384, a+368)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto s
k:
	u = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = u
	Fn10157(m, a+864, a+576, 97256, 6195984)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = w
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a2
	Fn9870(m, a+896, a+560, a+544, a+528)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto j
y:
	if t == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aY
	ao = Fn10003(m, a+592)
	b = m.M
	if ao == 0 {
		goto b
	}
	goto k
l:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bC
	goto h
c:
	S = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = T
	bx = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = T
	Fn9179(m, a+784, a+192, a+176)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bA
	goto l
u:
	O = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	Fn10157(m, a+784, a+64, 97264, 6196200)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = i
	Q = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	bt = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bu
	Fn9870(m, a+784, a+48, a+32, a+16)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bw
	goto h
t:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bk
	Fn8778(m, a+736, a+288)
	b = m.M
	I = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(I+-1) {
		goto z
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+736))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto m
	}
	goto c
v:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = G
	bf = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bg
	H = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	Fn9192(m, a+928, a+96, a+80)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto w
m:
	J = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = J
	Fn10157(m, a+848, a+256, 97264, 6196128)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = N
	bn = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bq
	Fn9870(m, a+784, a+240, a+224, a+208)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bs
	goto l
z:
	if I == 0 {
		goto c
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bm
	aC = Fn10003(m, a+272)
	b = m.M
	if aC == 0 {
		goto c
	}
	goto m
x:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a))) = bH
	Fn9072(m, a+784, a)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, b, as, at, r, C, c, d, au, e, s, av, D, E, F, aw int32
	var G, f, ax, g, t, ay, H, I, J, az, aA, aB, K, h, aC, i int32
	var u, aD, L, N, O, aE, aF, P, j, aG, k, v, aH, Q, R, S int32
	var aI, aJ, aK, T, l, aL, n, w, aM, U, V, W, aN, aO, aP, aQ int32
	var aR, X, o, aS, p, x, aT, Y, Z, aa, aU, aV, aW, aX, aY, aZ int32
	var a0 int32
	var q, ab, a1, a2, a3, a4, a5, a6, a7, ac, ad, a8, a9, ba, bb, ae int64
	var af, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, ag, ah, ai int64
	var aj, bo, bp, bq, br, bs, bt, bu, ak, al, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, y, z, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, am, bY, bZ, b0, b1, b2, b3 int64
	var b4, A, B, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, an int64
	var ao, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, ap, aq, cr, cs float64
	ar = m.G0
	b = ar - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+672)) < 131073 {
		goto c
	}
	Fn8678(m, b+672)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab != 1 {
		goto m
	}
	r = base.F64_eq(ao, float64(19))
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a2
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 7 {
		goto n
	}
	d = C
o:
	if d == 0 {
		e = C
		goto p
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = au
p:
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[52])))
	if int32(uint32(s)>>16) != e {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	D = c + av
	E = s & 65535
	F = E << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	ci = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ci
q:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ac
	G = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto r
	}
	f = G
s:
	if f == 0 {
		g = G
		goto t
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ax
t:
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[53])))
	if int32(uint32(t)>>16) != g {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	H = c + ay
	I = t & 65535
	J = I << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	ck = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ck
u:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = af
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = be
	Fn9870(m, b+592, b+496, b+480, b+464)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if a4 == 0 {
		goto v
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	Fn9166(m, b+576, b+448, 127936, b+432, 3498864, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	K = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk == 7 {
		goto w
	}
	h = K
x:
	if h == 0 {
		i = K
		goto y
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aC
y:
	if i == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[54])))
	if int32(uint32(u)>>16) != i {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	L = c + aD
	N = u & 65535
	O = N << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	cm = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cm
z:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	ai = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	Fn9870(m, b+576, b+400, b+384, b+368)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4685090239331434496
	P = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 7 {
		goto A
	}
	j = P
B:
	if j == 0 {
		k = P
		goto C
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aG
C:
	br = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if k == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[55])))
	if int32(uint32(v)>>16) != k {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	Q = c + aH
	R = v & 65535
	S = R << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bs
	co = *(*float64)(unsafe.Add(a, uint32(Q+S+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = co
D:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	Fn9881(m, b+624, b+336, b+320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if br == 0 {
		goto E
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn9292(m, b+608, b+304, b+288, b+272)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if r == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4683526458918830080
	T = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD == 7 {
		goto G
	}
	l = T
H:
	if l == 0 {
		n = T
		goto I
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aL
I:
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[56])))
	if int32(uint32(w)>>16) != n {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	U = c + aM
	V = w & 65535
	W = V << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	cq = *(*float64)(unsafe.Add(a, uint32(U+W+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cq
J:
	y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	Fn9870(m, b+576, b+80, b+64, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bN
	if bE == 0 {
		goto K
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	Fn9292(m, b+576, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 2720
	return
a:
	return
m:
	if base.I32_wrap_i64(ab) != 1 {
		r = 0
		goto d
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(ao) == 19)
	goto d
n:
	d = base.I32_trunc_sat_f64_u(ch)
	goto o
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	Fn9162(m, b+576, b+528, 305904, 3498720)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto q
r:
	f = base.I32_trunc_sat_f64_u(cj)
	goto s
f:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	Fn9162(m, b+576, b+512, 304280, 3498792)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto u
L:
	Fn10017(m, 42, 96824)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = base.I32_trunc_sat_f64_u(cl)
	goto x
g:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	Fn9162(m, b+576, b+416, 268080, 3498936)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto z
A:
	j = base.I32_trunc_sat_f64_u(cn)
	goto B
h:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	Fn9162(m, b+576, b+352, 306016, 3499008)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto D
F:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bX
	Fn9906(m, b+544, b+256, b+240)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(am+-1) {
		goto M
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto j
	}
	goto b
G:
	l = base.I32_trunc_sat_f64_u(cp)
	goto H
i:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	Fn9162(m, b+576, b+96, 306056, 3499080)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4683526458918830080
	X = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b0 == 7 {
		goto N
	}
	o = X
O:
	if o == 0 {
		p = X
		goto P
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aS
P:
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if p == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[57])))
	if int32(uint32(x)>>16) != p {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Y = c + aT
	Z = x & 65535
	aa = Z << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b2
	cs = *(*float64)(unsafe.Add(a, uint32(Y+aa+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cs
l:
	A = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b8
	Fn9870(m, b+576, b+192, b+176, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ca
	if b1 == 0 {
		goto L
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	Fn9292(m, b+576, b+144, b+128, b+112)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
M:
	if am == 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	aR = Fn10003(m, b+224)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto j
N:
	o = base.I32_trunc_sat_f64_u(cr)
	goto O
k:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	Fn9162(m, b+576, b+208, 306056, 3499152)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn6038(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ae, a, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK int32
	var c, aL, aM, e, f, aN, aO, g, aP, aQ, aR, aS, h, i, aT, aU int64
	var j, aV, aW, aX, aY, k, l, aZ, a0, n, a1, a2, a3, a4, o, p int64
	var a5, a6, q, a7, a8, a9, ba, r, s, bb, bc, t, bd, be, bf, bg int64
	var u, v, bh, bi, w, bj, bk, bl, bm, x, y, bn, bo, z, bp, bq int64
	var br, bs, A, B, bt, bu, C, bv, bw, bx, by, D, E, bz, bA, F int64
	var bB, bC, bD, bE, G, H, bF, bG, I, bH, bI int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z float64
	var aa, ab, ac, ad, d float64
	ae = m.G0
	a = ae - 3168
	m.G0 = a
	if 33030144 <= uint32(a+1120) {
		goto m
	}
	af = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(af-(a+1120)) < 131073 {
		goto m
	}
	Fn8678(m, a+1120)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
m:
	c = 0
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
	aL = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aM
	Fn10157(m, a+1104, a+624, 592328, 4874712)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = e
	f = 4685274407529086976
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = e
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aO
	Fn9886(m, a+944, a+608, a+592)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(g+-1) {
		goto n
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+944))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto d
	}
o:
	d = float64(652000)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(b, uint32(l0))) = d
	m.G0 = a + 3168
	return
a:
	return
d:
	aR = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aS
	Fn10157(m, a+1088, a+560, 592328, 4874784)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = h
	i = 4693816925682139136
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = h
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aU
	Fn9886(m, a+912, a+544, a+528)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if 1 < uint64(j+-1) {
		goto p
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+912))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto e
	}
q:
	d = float64(652104)
	goto b
n:
	if g == 0 {
		goto d
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aQ
	aj = Fn10003(m, a+576)
	b = m.M
	if aj != 0 {
		goto o
	}
	goto d
e:
	aX = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aY
	Fn10157(m, a+1072, a+496, 592328, 4874856)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = k
	l = 4688265903790358528
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = k
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a0
	Fn9886(m, a+880, a+480, a+464)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+888))
	if 1 < uint64(n+-1) {
		goto r
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+880))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto f
	}
s:
	d = float64(652216)
	goto b
p:
	if j == 0 {
		goto e
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aW
	am = Fn10003(m, a+512)
	b = m.M
	if am != 0 {
		goto q
	}
	goto e
f:
	a3 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a4
	Fn10157(m, a+1056, a+432, 592328, 4874928)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = o
	p = 4693850323347832832
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = o
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a6
	Fn9886(m, a+848, a+416, a+400)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(q+-1) {
		goto t
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+848))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto g
	}
u:
	d = float64(652320)
	goto b
r:
	if n == 0 {
		goto f
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = a2
	ap = Fn10003(m, a+448)
	b = m.M
	if ap != 0 {
		goto s
	}
	goto f
g:
	a9 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ba
	Fn10157(m, a+1040, a+368, 592328, 4875000)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = r
	s = 4693791018439409664
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = r
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bc
	Fn9886(m, a+816, a+352, a+336)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(t+-1) {
		goto v
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+816))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto h
	}
w:
	d = float64(652408)
	goto b
t:
	if q == 0 {
		goto g
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a8
	as = Fn10003(m, a+384)
	b = m.M
	if as != 0 {
		goto u
	}
	goto g
h:
	bf = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bg
	Fn10157(m, a+1024, a+304, 592328, 4875072)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = u
	v = 4687676565557870592
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = u
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bi
	Fn9886(m, a+784, a+288, a+272)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if 1 < uint64(w+-1) {
		goto x
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+784))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto i
	}
y:
	d = float64(652512)
	goto b
v:
	if t == 0 {
		goto h
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = be
	av = Fn10003(m, a+320)
	b = m.M
	if av != 0 {
		goto w
	}
	goto h
i:
	bl = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bm
	Fn10157(m, a+1008, a+240, 592328, 4875144)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = x
	y = 4693853415724285952
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = x
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bo
	Fn9886(m, a+752, a+224, a+208)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if 1 < uint64(z+-1) {
		goto z
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+752))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto j
	}
A:
	d = float64(652672)
	goto b
x:
	if w == 0 {
		goto i
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bk
	ay = Fn10003(m, a+256)
	b = m.M
	if ay != 0 {
		goto y
	}
	goto i
j:
	br = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bs
	Fn10157(m, a+992, a+176, 592328, 4875216)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = A
	B = 4693342280256323584
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	bt = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bu
	Fn9886(m, a+720, a+160, a+144)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if 1 < uint64(C+-1) {
		goto B
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+720))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto k
	}
C:
	d = float64(652808)
	goto b
z:
	if z == 0 {
		goto j
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bq
	aB = Fn10003(m, a+192)
	b = m.M
	if aB != 0 {
		goto A
	}
	goto j
k:
	bx = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = by
	Fn10157(m, a+976, a+112, 592328, 4875288)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = D
	E = 4693845100667600896
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = D
	bz = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bA
	Fn9886(m, a+688, a+96, a+80)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if 1 < uint64(F+-1) {
		goto D
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+688))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto l
	}
E:
	d = float64(652976)
	goto b
B:
	if C == 0 {
		goto k
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bw
	aE = Fn10003(m, a+128)
	b = m.M
	if aE != 0 {
		goto C
	}
	goto k
l:
	bD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bE
	Fn10157(m, a+960, a+48, 592328, 4875360)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = G
	H = 4693857470173413376
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = G
	bF = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bG
	Fn9886(m, a+656, a+32, a+16)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(I+-1) {
		goto F
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+656))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto c
	}
G:
	d = float64(653136)
	goto b
D:
	if F == 0 {
		goto l
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bC
	aH = Fn10003(m, a+64)
	b = m.M
	if aH != 0 {
		goto E
	}
	goto l
c:
	d = float64(653272)
	goto b
F:
	if I == 0 {
		goto c
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a))) = bI
	aK = Fn10003(m, a)
	b = m.M
	if aK != 0 {
		goto G
	}
	goto c
	goto c
}
func Fn6789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, n, d, e, ag, f, g, ah, o, p, q int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, r int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, s, aJ, aK int32
	var c, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, h, i, aV, aW, aX int64
	var aY, t, aZ, a0, a1, a2, u, a3, a4, a5, a6, j, a7, a8, a9, ba int64
	var bb, bc, bd, k, l, v, w, be, bf, bg, bh, x, y, z, bi, bj int64
	var bk, bl, bm, bn, A, B, C, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, D, bz, bA, E, bB, bC, bD, bE, F, G, H, I, bF, bG int64
	var bH, bI, J, K, bJ, bK, bL, bM, bN, bO, bP, bQ, L, N, O, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, P, Q, R, S, T, U, V, W, b2, X, Y, Z, aa, b3 float64
	ab = m.G0
	b = ab - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+784)) < 131073 {
		goto h
	}
	Fn8678(m, b+784)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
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
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
	Fn10157(m, b+768, b+608, 97528, 3276240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	af = Fn10129(m, b+592, 107128, 13)
	a = m.M
	if af != 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aQ
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto o
	}
	e = n
p:
	if e == 0 {
		f = n
		goto q
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = ag
q:
	if f == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[58])))
	if int32(uint32(g)>>16) != f {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + ah
	p = g & 65535
	q = p << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aS
	b1 = *(*float64)(unsafe.Add(a, uint32(o+q+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b1
r:
	h = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	Fn9870(m, b+640, b+560, b+544, b+528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(t+-1) {
		goto s
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+640))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto d
	}
b:
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
e:
	m.G0 = b + 2832
	return
a:
	return
f:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	Fn10157(m, b+656, b+432, 130592, 3276528)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	Fn10157(m, b+656, b+416, 97528, 3276600)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	ar = Fn10129(m, b+400, 102208, 10)
	a = m.M
	if ar == 0 {
		goto t
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	Fn10157(m, b+736, b+384, 368, 3276672)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
u:
	x = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	au = Fn10129(m, b+352, 2752, 9)
	a = m.M
	if au == 0 {
		goto v
	}
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(z+-1) {
		goto w
	}
	V = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto j
	}
k:
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(D+-1) {
		goto x
	}
	X = *(*float64)(unsafe.Add(a, uint32(l5)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto l
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto e
o:
	e = base.I32_trunc_sat_f64_u(b0)
	goto p
i:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	Fn9162(m, b+656, b+576, 106192, 3276312)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	Fn10157(m, b+752, b+496, 130528, 3276384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(u+-1) {
		goto y
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+752))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto g
	}
	goto b
s:
	if t == 0 {
		goto d
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	ak = Fn10003(m, b+512)
	a = m.M
	if ak != 0 {
		goto b
	}
	goto d
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	Fn10157(m, b+656, b+464, 140296, 3276456)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a7
	if 1 < uint64(j+-1) {
		goto z
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+752))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto b
	}
	goto f
y:
	if u == 0 {
		goto g
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	am = Fn10003(m, b+480)
	a = m.M
	if am != 0 {
		goto b
	}
	goto g
z:
	if j == 0 {
		goto f
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a9
	ao = Fn10003(m, b+448)
	a = m.M
	if ao == 0 {
		goto f
	}
	goto b
t:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	Fn10157(m, b+736, b+368, 3152, 3276744)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto u
v:
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto e
j:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	Fn10155(m, b+656, b+320, 245448, 3276816, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	r = d + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(r)+144)))
	b2 = *(*float64)(unsafe.Add(a, uint32(r)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	Fn10157(m, b+672, b+304, 237032, 3276888)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	Fn9876(m, b+656, b+288, b+272, b+256, b+240)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto e
w:
	if z == 0 {
		goto k
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	av = Fn10003(m, b+336)
	a = m.M
	if av == 0 {
		goto k
	}
	goto j
l:
	E = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(E+-1) {
		goto A
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l6)))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto m
	}
n:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	Fn10155(m, b+656, b+80, 245448, 3277248, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	s = d + l1
	O = int64(*(*uint8)(unsafe.Add(a, uint32(s)+144)))
	b3 = *(*float64)(unsafe.Add(a, uint32(s)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	bR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	Fn10157(m, b+672, b+64, 234776, 3277320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	Fn9876(m, b+656, b+48, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
x:
	if D == 0 {
		goto c
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	az = Fn10003(m, b+224)
	a = m.M
	if az == 0 {
		goto c
	}
	goto l
m:
	bD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	Fn10157(m, b+656, b+192, 268720, 3276960)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = H
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	aC = Fn10154(m, b+176, b+160)
	a = m.M
	if aC == 0 {
		goto c
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	Fn10157(m, b+656, b+144, 128032, 3277032)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn10157(m, b+720, b+128, 128016, 3277104)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aF == 0 {
		goto B
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	Fn9166(m, b+688, b+112, 268720, b+96, 3277176, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
A:
	if E == 0 {
		goto n
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	aA = Fn10003(m, b+208)
	a = m.M
	if aA == 0 {
		goto n
	}
	goto m
B:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, an, ao, E, t, ap, aq, ar, as, u, v int32
	var g, l, at, w, au, av, aw, ax, F, d, ay, az, aA, G, aB, aC int32
	var aD, aE, n, aF, aG, aH, H, o, aI, aJ, aK, I, p, J, x, aL int32
	var aM, h, K, L, aN, aO, aP, N, O, P, Q, R, aQ, S, T, aR int32
	var aS, aT, aU, aV int32
	var c, y, aW, aX, z, aY, aZ, a0, q, U, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, V, a9, ba, bb, bc, W, bd, A, be, bf, X, bg, bh, bi int64
	var B, bj, bk, bl, bm, bn, r, bo, e, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, Y, Z, bF, aa, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, ab, cg, ch, ac, ci, cj, ck, cl, cm, cn int64
	var co, cp, s, ad, ae, af, cq, cr, C, cs, i, j, ct, cu, f, k float64
	var cv, ag, D, ah, cw float64
	_ = at
	ai = m.G0
	b = ai - 2784
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+720)) < 131073 {
		goto j
	}
	Fn8678(m, b+720)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	Fn7311(m, b+704, l1, b+576, b+560)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if z != 72 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int32)(unsafe.Add(a, uint32(am+base.I32_trunc_sat_f64_u(co))))
	q = y
	s = base.F64_convert_i32_u(an)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = s
	ad = *(*float64)(unsafe.Add(a, uint32(b)+704))
	U = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if U != 1 {
		goto v
	}
	if q != 1 {
		goto c
	}
	if base.F64_ne(ad, s) != 0 {
		goto c
	}
d:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	m.G0 = b + 2784
	return
a:
	return
t:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	Fn9872(m, b+2768, b+544)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	q = a0
	s = cp
	goto u
c:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(V+-1) {
		goto w
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto e
	}
	A = z
k:
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bf
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = base.I32_trunc_sat_f64_u(cq)
	g = u + v
	l = base.I32_wrap_i64(A)
	at = base.B2i32(l != 72)
	w = base.I32_wrap_i64(X)
x:
	if l != 72 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	B = 1
	C = base.F64_convert_i32_u(au)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bj != 1 {
		goto l
	}
	if B != 1 {
		goto l
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_lt(cs, C) != 0 {
		goto m
	}
	goto d
v:
	E = base.I32_wrap_i64(q)
	t = base.I32_wrap_i64(U)
	if t&-129 != 67 {
		goto A
	}
	if E&-129 == 67 {
		goto B
	}
A:
	if t != E {
		goto c
	}
	if t != 4 {
		goto C
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a4
	ap = Fn10146(m, b+528, b+512)
	a = m.M
	if ap != 0 {
		goto c
	}
	goto d
C:
	if base.I32_trunc_sat_f64_u(ad) == base.I32_trunc_sat_f64_u(s) {
		goto d
	}
	goto c
B:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	aq = Fn10130(m, b+496, b+480)
	a = m.M
	if aq != 0 {
		goto d
	}
	goto c
e:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	Fn9880(m, b+2768, b+448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = W
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bd
	A = W
	goto k
w:
	if V == 0 {
		goto e
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	ar = Fn10003(m, b+464)
	a = m.M
	if ar != 0 {
		A = z
		goto k
	}
	goto e
D:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	Fn9872(m, b+2768, b+432)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	B = bi
	C = cr
	goto z
m:
	r = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	bo = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bo
	if l != 72 {
		goto E
	}
	if r != 1 {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(i, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto n
	}
	d = base.I32_trunc_sat_f64_u(i)
F:
	if 2147483646 < uint32(d) {
		goto o
	}
	if base.F64_ne(i, base.F64_convert_i32_u(d)) != 0 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ay) <= uint32(d) {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(az) <= uint32(d) {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(u+aA+d<<3)))
	if e == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(e) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e
h:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	if base.I32_wrap_i64(Z) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(v)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	bG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	Fn9424(m, b+640, b+288, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
H:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bI
	n = 1
i:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	Fn7312(m, b+640, l1, b+272, b+256)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if aG != 1 {
		goto I
	}
	if w == 72 {
		goto J
	}
	if w == 81 {
		goto K
	}
	if w != 0 {
		goto L
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	aw = Fn10149(m, b+416, b+400)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != -1 {
		goto d
	}
	goto m
g:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Y
	goto h
f:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	Fn9878(m, b+2768, b+352, b+336)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bE
	n = base.B2i32(r == 1)
	goto i
E:
	if l&-129 != 67 {
		goto f
	}
	if r != 1 {
		goto f
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	Fn9060(m, b+2768, b+384, b+368)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = by
	n = 1
	goto i
n:
	if base.F64_gt(i, float64(0)) != 0 {
		goto M
	}
	F = 0
N:
	d = F
	goto F
M:
	F = -1
	goto N
o:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	Fn9878(m, b+656, b+320, b+304)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = 1
	goto i
G:
	if e&4398046511104 != 0 {
		G = b + 2768
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto h
b:
	if n == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	cw = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_add(cw, float64(1))
p:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn7311(m, b+688, l1, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto x
I:
	if X&4294967295 == 0 {
		goto D
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	Fn9292(m, b+2768, b+240, b+224, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
L:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	Fn9292(m, b+2768, b+96, b+80, b+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
K:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bV != 1 {
		goto P
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+640))
	f = ct
Q:
	k = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto q
	}
	p = base.I32_trunc_sat_f64_u(k)
R:
	if base.F64_ne(k, base.F64_convert_i32_u(p)) != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J != -1 {
		R = J
		goto S
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b1
	x = b + 176
	aL = 0
	aM = m.G0
	h = aM - 16
	m.G0 = h
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*float64)(unsafe.Add(a, uint32(x)))
	L = K + base.I32_trunc_sat_f64_u(cv)
	aN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(aN-aO+K)))
	if aP&2147483647 == 2147483646 {
		Q = aL
		goto T
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(h))) = b3
	N = Fn9061(m, h)
	a = m.M
	O = 0
	if O < N {
		goto U
	}
	P = O
V:
	Q = P
T:
	m.G0 = h + 16
	R = Q
S:
	if uint32(R) <= uint32(p) {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
X:
	*(*uint8)(unsafe.Add(a, uint32(u+aQ+p)+4)) = uint8(T)
	goto b
J:
	j = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto r
	}
	o = base.I32_trunc_sat_f64_u(j)
Y:
	if 2147483646 < uint32(o) {
		goto s
	}
	if base.F64_ne(j, base.F64_convert_i32_u(o)) != 0 {
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	Fn10112(m, v, o, b+112)
	a = m.M
	goto b
r:
	if base.F64_gt(j, float64(0)) != 0 {
		goto Z
	}
	H = 0
aa:
	o = H
	goto Y
Z:
	H = -1
	goto aa
s:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	Fn9292(m, b+2768, b+160, b+144, b+128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aJ != 1 {
		goto ab
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bX
ac:
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	f = cu
	goto Q
ab:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bZ
	Fn9062(m, b+2768, b+192)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto ac
q:
	if base.F64_gt(k, float64(0)) != 0 {
		goto ad
	}
	I = 0
ae:
	p = I
	goto R
ad:
	I = -1
	goto ae
U:
	P = N
	goto V
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		S = 0
		goto af
	}
	ag = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ag)), f)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ag
	}
	ah = D
ah:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
af:
	T = S
	goto X
ag:
	ah = base.F64_add(D, ag)
	goto ah
O:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ch
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn9558(m, b+672, b+48, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, e, d, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, f, g, k, ao, ap, aq, ar, l, as, at, au, av, aw int32
	var ax, ay, az, aA, aB int32
	var c, n, o, aC, aD, aE, aF, aG, aH, aI, aJ, p, q, aK, aL, aM int64
	var aN, r, s, t, aO, h, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, u, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, v, w, i, bh, bi, bj, bk, x, bl, y, z, A, B int64
	var C, D, bm, bn, bo, bp, E, F, bq, br, bs, bt, bu, bv, bw, bx int64
	var G, by, bz, H, I, J, K, L, N, bA, bB, bC, bD, bE, bF, O int64
	var P, Q, R, bG, bH, bI, bJ, S, T, bK, bL, bM, bN, bO, bP int64
	var bQ, j, bR, bS, U, V, bT, bU, bV, bW, bX, bY, W, X float64
	Y = m.G0
	b = Y - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+1040)) < 131073 {
		goto e
	}
	Fn8678(m, b+1040)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	bQ = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = j
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))))
	bR = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	aF = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	Fn9876(m, b+960, b+704, b+688, b+672, b+656)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aH
	Fn9952(m, b+1024, b+640)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if ad != 72 {
		goto i
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	ae = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bS))))
	V = base.F64_convert_i32_u(ae)
j:
	if base.F64_gt(V, float64(0)) != 0 {
		goto f
	}
b:
	bW = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bW
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = w
	bX = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bX
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	bk = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	Fn9876(m, b+3104, b+336, b+320, b+304, b+288)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = x
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bl
	l = base.I32_wrap_i64(x)
	if l == 81 {
		goto k
	}
	if l != 72 {
		goto l
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+960))
	as = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bY))+12))
	if as == 0 {
		goto m
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn10157(m, b+912, b+144, 97264, 5848512)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	C = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	bm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	Fn9870(m, b+3104, b+128, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bp
n:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
g:
	m.G0 = b + 3120
	return
a:
	return
f:
	bT = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bT
	r = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = t
	bU = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	aO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aO
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	aR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	Fn9876(m, l0, b+576, b+560, b+544, b+528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj != 72 {
		goto o
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bV))+12))
	if ak == 0 {
		goto p
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	Fn10157(m, b+896, b+448, 111680, 5848440)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	Fn9870(m, b+928, b+432, b+416, b+400)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
q:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a8
	goto b
r:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	ag = Fn10149(m, b+608, b+592)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 1 {
		goto b
	}
	goto f
i:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	Fn9872(m, b+3104, b+624)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	p = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 0
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = q
	if p != q {
		goto r
	}
	V = U
	goto j
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ba
	Fn10157(m, b+880, b+512, 111680, 6312408)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	Fn9870(m, b+944, b+496, b+480, b+464)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
p:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	f = Fn10049(m, an, 72)
	a = m.M
	g = e + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a3
	Fn10109(m, f, k, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(f)
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	Fn9301(m, b+928, b+368, b+352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto q
h:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto g
c:
	S = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	bK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn9179(m, b+3104, b+176, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bN
	goto h
l:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	Fn10157(m, b+3104, b+48, 97264, 6312480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = P
	Q = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	bG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	Fn9870(m, b+3104, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto g
k:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	Fn8778(m, b+768, b+272)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(G+-1) {
		goto s
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+768))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto d
	}
	goto c
m:
	E = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	bq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9192(m, b+3104, b+80, b+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bt
	goto n
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	Fn10157(m, b+912, b+240, 97264, 5848584)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = K
	L = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	Fn9870(m, b+3104, b+224, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bD
	goto h
s:
	if G == 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	aw = Fn10003(m, b+256)
	a = m.M
	if aw == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn8125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aW, b, aX, aY, H, c, j, aZ, k, s, a0, I, J, K, a1, L int32
	var a2, a3, a4, a5, a6, N, O, P, a7, a8, a9, Q, l, ba, n, t int32
	var bb, R, S, T, bc, bd, be, bf, bg, U, o, bh, p, u, bi, V int32
	var W, X, bj, Y, bk, bl, bm, bn, Z, aa, bo, ab, ac, ad, ae, af int32
	var bp, bq, ag, ah, ai, aj, ak, br, bs, al, am int32
	var d, bt, bu, bv, bw, an, bx, by, bz, bA, bB, bC, q, bD, ao, ap int64
	var bE, bF, aq, bG, bH, ar, bI, bJ, bK, bL, bM, as, at, au, bN, bO int64
	var bP, bQ, bR, bS, bT, v, bU, bV, bW, bX, av, bY, bZ, b0, b1, w int64
	var b2, b3, b4, b5, b6, b7, b8, b9, aw, ca, cb, cc, cd, ce, cf, x int64
	var ax, ay, cg, ch, ci, cj, ck, cl, az, aA, cm, cn, co, cp, aB, aC int64
	var cq, cr, cs, ct int64
	var cu, cv, y, cw, cx, h, aD, z, aE, aF, aG, cy, cz, aH, cA, cB float64
	var cC, A, cD, cE, B, cF, aI, r, cG, C, cH, aJ, e, aK, D, aL float64
	var aM, aN, aO, cI, i, aP, E, aQ, f, aR, F, aS, cJ, cK, g, aT float64
	var G, aU, aV float64
	aW = m.G0
	b = aW - 2656
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aX-(b+576)) < 131073 {
		goto e
	}
	Fn8678(m, b+576)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto k
	}
	j = H
l:
	if j == 0 {
		k = H
		goto m
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aZ
m:
	if k == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[63])))
	if int32(uint32(s)>>16) != k {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + a0
	J = s & 65535
	K = J << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bu
	cv = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cv
n:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bx
	if base.I32_wrap_i64(an) != 195 {
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by != 1 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(y, float64(0)) == 0 {
		goto b
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	L = c + base.I32_trunc_sat_f64_u(cw)
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(y, base.F64_convert_i32_s(a2)) == 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(y))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(a3)
o:
	q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	bD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	ao = q & 4294967295
	if ao != 4 {
		goto p
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	bE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	aq = 4679099275349590016
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	Fn9070(m, b+560, 6, b+336, b+320)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aG = cx
q:
	if base.F64_ne(aG, float64(55296)) != 0 {
		goto c
	}
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ar == 1 {
		as = ar
		goto r
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	Fn9067(m, b+2640, b+304)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bL
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	as = bM
r:
	if base.I32_wrap_i64(as) != 4 {
		goto s
	}
	at = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	Fn9085(m, b+480, b+288)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bQ
	Fn9070(m, b+2640, 0, b+272, b+256)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bS
t:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bT
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	Q = 0
	cz = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU == 7 {
		goto u
	}
	l = Q
v:
	if l == 0 {
		n = Q
		goto w
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = ba
w:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if n == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[64])))
	if int32(uint32(t)>>16) != n {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + bb
	S = t & 65535
	T = S << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bV
	cA = *(*float64)(unsafe.Add(a, uint32(R+T+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cA
x:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bY
	if base.I32_wrap_i64(av) != 72 {
		goto y
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cB))))
	w = 1
	A = base.F64_convert_i32_u(bd)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = v
	if v != 1 {
		goto h
	}
	if w != 1 {
		goto h
	}
	if base.F64_lt(aH, A) != 0 {
		goto i
	}
c:
	m.G0 = b + 2656
	return
a:
	return
k:
	j = base.I32_trunc_sat_f64_u(cu)
	goto l
f:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	Fn9162(m, b+2640, b+400, 45304, 3014016)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto n
b:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	Fn9869(m, b+544, b+384, b+368)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto o
p:
	if q == 1 {
		N = l0
		goto A
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	Fn9067(m, b+2640, b+352)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	N = b + 2640
A:
	h = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
C:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	aF = base.F64_convert_i32_u(P & 64512)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aF
	aG = aF
	goto q
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		O = 0
		goto D
	}
	aD = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aD)), h)
	if base.F64_lt(z, float64(0)) != 0 {
		goto E
	}
	aE = z
F:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
D:
	P = O
	goto C
E:
	aE = base.F64_add(z, aD)
	goto F
s:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_add(cy, float64(1))
	goto t
u:
	l = base.I32_trunc_sat_f64_u(cz)
	goto v
g:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
	Fn9162(m, b+2640, b+240, 45304, 3014088)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto x
y:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b0
	Fn9872(m, b+2640, b+224)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	w = b1
	A = cC
	goto z
i:
	U = 0
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b6 == 7 {
		goto G
	}
	o = U
H:
	if o == 0 {
		p = U
		goto I
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bh
I:
	if p == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[65])))
	if int32(uint32(u)>>16) != p {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + bi
	W = u & 65535
	X = W << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b7
	cE = *(*float64)(unsafe.Add(a, uint32(V+X+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cE
J:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ca
	if base.I32_wrap_i64(aw) != 195 {
		goto d
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb != 1 {
		goto d
	}
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(B, float64(0)) == 0 {
		goto d
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Y = c + base.I32_trunc_sat_f64_u(cF)
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.F64_lt(B, base.F64_convert_i32_s(bk)) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(B))+4)))
	aI = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	aa = 0
	C = aI
K:
	ab = aa
	aJ = C
	e = C
L:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
N:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	aM = base.F64_convert_i32_u(ad & 64512)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aM
	ae = ab
	af = 0
	aN = aJ
	aO = aM
O:
	if base.F64_ne(aO, float64(56320)) != 0 {
		goto c
	}
	if ao != 4 {
		goto P
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	aA = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	Fn9070(m, b+2640, 6, b+64, b+48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	f = cI
Q:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
S:
	if af == 0 {
		goto T
	}
	aB = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	cq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cr
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	Fn9070(m, b+2640, 6, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	aV = cJ
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_add(base.F64_convert_i32_s(ak<<10), float64(65536)), aV)
	goto c
h:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	bf = Fn10149(m, b+208, b+192)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != -1 {
		goto c
	}
	goto i
G:
	o = base.I32_trunc_sat_f64_u(cD)
	goto H
j:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b9
	Fn9162(m, b+2640, b+176, 45304, 3014160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto J
V:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cl
	Fn9067(m, b+2640, b+128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	ab = 1
	aJ = r
	e = cH
	goto L
d:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	Fn9869(m, b+2640, b+160, b+144)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	r = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = r
	if base.I32_wrap_i64(x) != 4 {
		goto W
	}
	ax = 4679099275349590016
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	cg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	Fn9070(m, b+2640, 6, b+112, b+96)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	Z = 1
	cG = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ae = Z
	af = Z
	aN = r
	aO = cG
	goto O
W:
	if x != 1 {
		goto V
	}
	aa = 0
	C = r
	goto K
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ac = 0
		goto X
	}
	aK = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aK)), e)
	if base.F64_lt(D, float64(0)) != 0 {
		goto Y
	}
	aL = D
Z:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
X:
	ad = ac
	goto N
Y:
	aL = base.F64_add(D, aK)
	goto Z
P:
	if q == 1 {
		ag = l0
		goto aa
	}
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	Fn9067(m, b+2640, b+80)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ag = b + 2640
aa:
	i = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ac:
	f = base.F64_convert_i32_u(ai & 1023)
	goto Q
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ah = 0
		goto ad
	}
	aP = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aP)), i)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ae
	}
	aQ = E
af:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aQ))
ad:
	ai = ah
	goto ac
ae:
	aQ = base.F64_add(E, aP)
	goto af
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aj = 0
		goto ag
	}
	aR = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aR)), f)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ah
	}
	aS = F
ai:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aS))
ag:
	ak = aj
	goto S
ah:
	aS = base.F64_add(F, aR)
	goto ai
T:
	if ae == 0 {
		g = aN
		goto aj
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	Fn9067(m, b+2640, b+32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	g = cK
aj:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
al:
	aV = base.F64_convert_i32_u(am & 1023)
	goto U
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		al = 0
		goto am
	}
	aT = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aT)), g)
	if base.F64_lt(G, float64(0)) != 0 {
		goto an
	}
	aU = G
ao:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
am:
	am = al
	goto al
an:
	aU = base.F64_add(G, aT)
	goto ao
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aa, a, ab, ac, ad, ae, d, e, af, ag, k, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, f, g, l, n, aG, aH, aI, aJ int32
	var c, o, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, p, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, q, a3, a4, a5, a6, a7, a8, r, s, t int64
	var u, v, w, a9, ba, x, bb, bc, y, z, A, B, bd, be, bf, bg int64
	var bh, bi, C, D, E, F, bj, bk, G, bl, bm, bn, bo, H, I, bp int64
	var bq, br, bs, J, bt, bu, bv, bw, h, K, bx, by, L, N, i, j int64
	var bz, bA, bB, bC, bD, bE, bF, bG, O, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, P int64
	var bU, bV, Q, R, S, T, U, V, W, X, Y, Z, bW float64
	aa = m.G0
	a = aa - 3008
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ab-(a+960)) < 131073 {
		goto e
	}
	Fn8678(m, a+960)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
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
	o = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if o == c {
		goto f
	}
	if o != 7 {
		goto l
	}
	bU = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		goto f
	}
l:
	aK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aL
	Fn10157(m, a+928, a+640, 458464, 4137792)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aR
	Fn10157(m, a+896, a+624, 428560, 4137864)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aT
	Fn9120(m, a+864, 2)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	bV = *(*float64)(unsafe.Add(b, uint32(a)+864))
	e = d + base.I32_trunc_sat_f64_u(bV)
	af = 195
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(af)
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 4683291163430486016
	ag = 1
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(ag)
	k = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[66])))
	if k != 0 {
		goto m
	}
	ah = Fn10115(m, 461192)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(ah)
	p = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	aU = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aW
	Fn9394(m, a+768, a+608, 2273208, a+592)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aZ
	Fn9870(m, a+752, a+576, a+560, a+544)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if 1 < uint64(q+-1) {
		goto o
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+752))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto g
	}
b:
	P = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(b, uint32(l0))) = P
	m.G0 = a + 3008
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(k)
	goto n
g:
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a6
	Fn10157(m, a+912, a+512, 268120, 4137936)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a8
h:
	r = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = r
	Fn10157(m, a+880, a+496, 435008, 4138080)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = 4683291163430486016
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = v
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ba
	Fn9870(m, a+736, a+480, a+464, a+448)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(x+-1) {
		goto p
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+736))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto i
	}
j:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bi
	Fn10157(m, a+768, a+352, 430584, 4138224)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = C
	Fn10157(m, a+768, a+336, 103912, 4138296)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = E
	bj = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bk
	Fn9881(m, a+688, a+320, a+304)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if 1 < uint64(G+-1) {
		goto q
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+688))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto k
	}
d:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bw
	Fn10157(m, a+768, a+192, 317016, 4138008)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = h
	K = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = h
	if 1 < uint64(h+-1) {
		goto r
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+912))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto h
	}
c:
	aB = *(*int32)(unsafe.Add(b, uint32(a)+952))
	if aB != 72 {
		goto s
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aC = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(bW))+12))
	if aC == 0 {
		goto t
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = L
	Fn10157(m, a+768, a+96, 111680, 4138512)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = i
	bz = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	bB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bC
	Fn9870(m, a+768, a+80, a+64, a+48)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bE
	goto b
o:
	if q == 0 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a4
	ak = Fn10003(m, a+528)
	b = m.M
	if ak == 0 {
		goto b
	}
	goto g
i:
	y = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = y
	Fn10157(m, a+816, a+416, 430568, 4138152)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = A
	B = 4683291163430486016
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = A
	bd = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bg
	Fn9870(m, a+768, a+400, a+384, a+368)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
p:
	if x == 0 {
		goto j
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bc
	ao = Fn10003(m, a+432)
	b = m.M
	if ao == 0 {
		goto j
	}
	goto i
k:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bo
	Fn10157(m, a+768, a+272, 430584, 4138368)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = H
	Fn10157(m, a+832, a+256, 97816, 4138440)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bs
	Fn9881(m, a+672, a+240, a+224)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if 1 < uint64(J+-1) {
		goto u
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+672))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto d
	}
	goto c
q:
	if G == 0 {
		goto d
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bm
	au = Fn10003(m, a+288)
	b = m.M
	if au == 0 {
		goto d
	}
	goto k
u:
	if J == 0 {
		goto c
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bu
	ay = Fn10003(m, a+208)
	b = m.M
	if ay == 0 {
		goto c
	}
	goto d
r:
	if h == 0 {
		goto c
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = by
	aA = Fn10003(m, a+176)
	b = m.M
	if aA != 0 {
		goto h
	}
	goto c
s:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bN
	Fn10157(m, a+800, a+160, 111680, 6234288)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bT
	Fn9870(m, a+768, a+144, a+128, a+112)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
t:
	aF = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	f = Fn10049(m, aF, 72)
	b = m.M
	g = d + f
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 2
	l = 16
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = f + l
	n = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = n
	bF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bG
	Fn10109(m, f, n, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(f)
	O = 72
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	bH = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a))) = bJ
	Fn9301(m, a+768, a+l, a)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bL
	goto b
}
func Fn8413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aw, b, ax, ay, B, c, f, az, g, q, aA, C, D, E, aB, aC int32
	var F, h, aD, i, r, aE, G, H, I, aF, aG, aH, aI, aJ, J, K int32
	var L, N, j, aK, k, s, aL, O, P, Q, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, R, l, aU, n, t, aV, S, T, U, aW, aX, aY, V, o int32
	var aZ, p, u, a0, W, X, Y, a1, a2, a3, a4, a5 int32
	var d, a6, a7, a8, a9, Z, aa, ba, bb, bc, bd, be, bf, bg, bh, v int64
	var w, ab, ac, bi, bj, ad, bk, bl, ae, af, ag, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, x, y, bw, bx, by, bz, bA, bB, ah, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ai, aj, bO, bP, ak, al int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, am, an, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, ao, ap, cm, e, aq, z, ar, as, A, at, cn, co float64
	var cp, au, av, cq, cr, cs, ct float64
	aw = m.G0
	b = aw - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+720)) < 131073 {
		goto d
	}
	Fn8678(m, b+720)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 7 {
		goto m
	}
	f = B
n:
	if f == 0 {
		g = B
		goto o
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = az
o:
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[67])))
	if int32(uint32(q)>>16) != g {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	C = c + aA
	D = q & 65535
	E = D << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a7
	cj = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cj
p:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	Fn9881(m, b+704, b+496, b+480)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bd
	F = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if be == 7 {
		goto q
	}
	h = F
r:
	if h == 0 {
		i = F
		goto s
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aD
s:
	if i == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[68])))
	if int32(uint32(r)>>16) != i {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	G = c + aE
	H = r & 65535
	I = H << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bf
	cl = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cl
t:
	v = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	ab = 4688377779098484736
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	Fn9870(m, b+576, b+448, b+432, b+416)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(ad+-1) {
		goto u
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto b
	}
g:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = br
	N = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bs == 7 {
		goto v
	}
	j = N
w:
	if j == 0 {
		k = N
		goto x
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aK
x:
	if k == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[69])))
	if int32(uint32(s)>>16) != k {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	O = c + aL
	P = s & 65535
	Q = P << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	co = *(*float64)(unsafe.Add(a, uint32(O+Q+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = co
y:
	x = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	Fn9870(m, b+592, b+320, b+304, b+288)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cp = *(*float64)(unsafe.Add(a, uint32(l3)))
	aP = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cp))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aP)
B:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ah+-1) {
		goto C
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+688))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto i
	}
c:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	V = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b2 == 7 {
		goto D
	}
	o = V
E:
	if o == 0 {
		p = V
		goto F
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aZ
F:
	if p == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[70])))
	if int32(uint32(u)>>16) != p {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	W = c + a0
	X = u & 65535
	Y = X << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b3
	ct = *(*float64)(unsafe.Add(a, uint32(W+Y+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ct
k:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	Fn10157(m, b+592, b+80, 128032, 3110136)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn10157(m, b+624, b+64, 128016, 3110208)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		m.G0 = b + 2768
		return
	}
a:
	return
m:
	f = base.I32_trunc_sat_f64_u(ci)
	goto n
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	Fn9162(m, b+592, b+512, 269984, 3109704)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto p
q:
	h = base.I32_trunc_sat_f64_u(ck)
	goto r
f:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	Fn9162(m, b+592, b+464, 245184, 3109776)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto t
b:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(ae) != 4 {
		goto G
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	ag = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	Fn9070(m, b+640, 6, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+640))
	A = cm
H:
	at = float64(0)
	if base.F64_gt(A, at)|base.F64_lt(A, at) != 1 {
		goto z
	}
	goto g
u:
	if ad == 0 {
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	aH = Fn10003(m, b+400)
	a = m.M
	if aH != 0 {
		goto g
	}
	goto b
G:
	if ae == 1 {
		J = l2
		goto I
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	Fn9067(m, b+592, b+384)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	J = b + 592
I:
	e = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
K:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	as = base.F64_convert_i32_u(L & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = as
	A = as
	goto H
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		K = 0
		goto L
	}
	aq = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aq)), e)
	if base.F64_lt(z, float64(0)) != 0 {
		goto M
	}
	ar = z
N:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
L:
	L = K
	goto K
M:
	ar = base.F64_add(z, aq)
	goto N
v:
	j = base.I32_trunc_sat_f64_u(cn)
	goto w
h:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bv
	Fn9162(m, b+592, b+336, 269752, 3109848)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto y
A:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	Fn9872(m, b+688, b+272)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto B
O:
	Fn10017(m, 42, 96824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if aS == 0 {
		goto O
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH
	Fn9166(m, b+672, b+240, 136208, b+224, 3109920, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	R = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bK == 7 {
		goto P
	}
	l = R
Q:
	if l == 0 {
		n = R
		goto R
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aU
R:
	if n == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[71])))
	if int32(uint32(t)>>16) != n {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	S = c + aV
	T = t & 65535
	U = T << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	cr = *(*float64)(unsafe.Add(a, uint32(S+U+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cr
S:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	bO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bP
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	Fn9878(m, b+608, b+192, b+176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	Fn9876(m, b+592, b+160, b+144, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto c
C:
	if ah == 0 {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	aR = Fn10003(m, b+256)
	a = m.M
	if aR == 0 {
		goto c
	}
	goto i
P:
	l = base.I32_trunc_sat_f64_u(cq)
	goto Q
l:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	Fn9162(m, b+592, b+208, 244976, 3109992)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto S
D:
	o = base.I32_trunc_sat_f64_u(cs)
	goto E
j:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	Fn9162(m, b+592, b+96, 269984, 3110064)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn9167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aT, dz, b, aU, g, aV, aW, dA, dB, aX, aY, aZ, a0, a1, dC, dD int32
	var dE, a2, dF, O, a3, d, ag, a4, a5, P, dG, a6, a7, ah, ai, dH int32
	var a8, aj, a9, ba, l, c, Q, w, bb, R, bc, dI, bd, x, ak, dJ int32
	var be, dK, bf, bg, dL, bh, S, dM, al, am, T, bi, bj, dN, U, an int32
	var V, dO, bk, y, bl, bm, dP, bn, bo, dQ, bp, ao, dR, dS, bq, ap int32
	var br, bs, z, bt, dT, dU, aq, ar, as, dV, bu, dW, A, dX, bv, bw int32
	var bx, by, n, dY, at, au, dZ, bz, o, av, bA, bB, W, X, aw, d0 int32
	var bC, Y, ax, p, d1, d2, d3, d4, d5, B, bD, Z, ay, d6, bE, bF int32
	var bG, bH, d7, az, bI, bJ, bK, bL, bM, bN, bO, d8, bP, bQ, bR, aA int32
	var d9, bS, bT, ea, bU, bV, eb, bW, aB, bX, aC, e, bY, bZ, q, b0 int32
	var aa, ec, r, b1, h, C, ed, b2, b3, ee, ef, b4, b5, eg, b6, b7 int32
	var eh, ei, ej, b8, aD, b9, ca, cb, cc, ab, ek, s, cd, i, D, el int32
	var ce, cf, em, en, cg, ch, eo, ci, cj, ep, eq, er, ck, aE, cl, cm int32
	var aF, es, cn, co, et, eu, cp, aG, aH, E, cq, ev, ew, cr, ex, cs int32
	var ey, ct, cu, t, cv, ez, eA, eB, eC, eD, f, eE, cw, eF, eG, eH int32
	var cx, cy, eI, cz, cA, eJ, eK, eL, eM, eN, eO, cB, ac, eP, u, cC int32
	var j, F, eQ, cD, cE, eR, eS, cF, cG, eT, cH, cI, eU, eV, eW, cJ int32
	var aI, cK, cL, eX, cM, cN, aJ, cO, cP, eY, aK, eZ, e0 int32
	var ad, G, ae, e1, e2, e3, cQ, cR, cS, cT, cU, cV, af, e4, e5, e6 int64
	var e7, e8, e9, cW, k, cX, cY, cZ, fa, fb, fc, c0, c1, c2, c3, fd int64
	var c4, c5, c6, fe, c7, H, ff, fg, fh, fi, c8, c9, da, db, fj, aL int64
	var dc, fk, fl, fm, fn, dd, fo, fp, fq, fr, de, df, dg, dh, fs, aM int64
	var di, ft, fu, fv, fw, dj, dk, dl, fx, fy, fz, fA, fB, fC, fD, fE int64
	var aN, fF, dm, dn, do, fG, aO, fH, fI, dp, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, dq, dr, ds, dt, fR, aP, du, fS, fT, fU, fV, dv, fW, dw int64
	var dx, dy, aQ, aR, fX, aS, fY, I, v, fZ, J, f0, f1, K, L, f2 float64
	var N float64
	_, _, _, _, _, _, _ = dA, dB, es, eu, ev, eA, eN
	aT = 0
	dz = m.G0
	b = dz - 816
	m.G0 = b
	aU = -1
	g = aT
	aV = aT
N:
	if aU == 1 {
		t = g
		cv = aV
		goto o
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e3
	aW = Fn10151(m, b+432, b+416)
	a = m.M
	if aW != 2 {
		a2 = aW
		goto p
	}
	dA = base.B2i32(base.I32_wrap_i64(ae) == 2)
	if base.I32_wrap_i64(ae) == 2 {
		goto O
	}
	aQ = dy
P:
	dB = base.B2i32(base.I32_wrap_i64(G) == 2)
	if base.I32_wrap_i64(G) == 2 {
		goto Q
	}
	aR = dx
R:
	if base.I32_wrap_i64(ae) == 2 {
		goto S
	}
	cQ = ae
T:
	aX = base.I32_wrap_i64(cQ)
	if base.I32_wrap_i64(G) == 2 {
		goto U
	}
	cR = G
V:
	aY = base.I32_wrap_i64(cR)
	if aY&-129 != 67 {
		goto q
	}
	if aX != 1 {
		goto q
	}
	if base.F64_ne(aQ, float64(0)) != 0 {
		goto b
	}
	aZ = base.I32_trunc_sat_f64_u(aR)
	if aZ != 0 {
		a1 = aZ
		goto r
	}
s:
	cS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cS
	cT = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cT
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cU
	cV = 4677722686791614464
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cV
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cT
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	Fn9125(m, b+664, b+224, b+208, b+192, b+176)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e9
	Fn9168(m, b+568, b+160, b+144)
	a = m.M
c:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
	m.G0 = b + 816
	return
t:
	eX = int32(m.ExcTag)
	fW = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eX == 0 {
		goto W
	}
	m.ExcPending = 1
X:
	return
o:
	if cv != 0 {
		goto Y
	}
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dk
	dl = 4677731482884636672
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = t
	fx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dk
	Fn9290(m, b+520, b+96, b+80)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto t
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = eB + -1
	fz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fA
	eC = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if eC != 6 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = t
	fB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fE
	eD = 0
	f = Fn9480(m, b+32, b+16, eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eE+f)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = t
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fF
	cw = b + 472
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	dm = aN + -1
	if 3 < uint64(dm) {
		goto i
	}
	switch base.I32_wrap_i64(dm) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	dn = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(dn) {
		goto ab
	}
	do = dn
ac:
	aO = do
u:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(eG+f)+16)) = aO
	if f == eF {
		goto j
	}
	eH = 0
	cx = *(*int32)(unsafe.Add(a, _consts[73]))
	if cx == eH {
		goto j
	}
	cy = int32(uint32(f) >> 4)
	if uint32(f) < uint32(cx) {
		goto ad
	}
	eI = *(*int32)(unsafe.Add(a, _consts[74]))
	cz = int32(uint32(f) >> 5)
	cA = eI + cz&134217472 + cz&224
	fH = *(*int64)(unsafe.Add(a, uint32(cA)))
	fI = *(*int64)(unsafe.Add(a, uint32(cA)+16))
	if fH&(int64(1)<<(uint(base.I64_extend_i32_u(cy))%64))&(fI^-1) == 0 {
		goto ae
	}
ad:
	eJ = *(*int32)(unsafe.Add(a, _consts[75]))
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(eJ+int32(uint32(f)>>9)))) = uint8(eK)
ae:
	eL = *(*int32)(unsafe.Add(a, _consts[76]))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL+cy))))
	switch eM + -246 {
	case 0, 2:
		goto j
	default:
	}
	Fn10053(m, f, 248)
	a = m.M
j:
	Fn10000(m, f)
	a = m.M
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = dp
	*(*int64)(unsafe.Add(a, uint32(cw))) = dp
	goto c
b:
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	O = base.I32_wrap_i64(cW)
	if O != 7 {
		goto af
	}
	a3 = 54560
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	a4 = ag + a3
	if ag < 4 {
		ah = 374761393
		ai = a3
		goto ag
	}
	a5 = 374761393
	P = 54564
ah:
	dG = *(*int32)(unsafe.Add(a, uint32(d+P)))
	a6 = base.I32_rotl(dG*-1028477379+a5, int32(17)) * 668265263
	a7 = P + 4
	if a7 <= a4 {
		a5 = a6
		P = a7
		goto ah
	}
	ah = a6
	ai = P
ag:
	if ai == a4 {
		aj = ah
		goto ai
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d+ai)+4))
	a8 = -1
	aj = base.I32_rotl(dH&int32(int64(a8<<(uint(ag<<3)%32))^int64(a8))*-1028477379+ah, int32(17)) * 668265263
ai:
	a9 = (int32(uint32(aj)>>15) ^ aj) * -2048144777
	ba = (int32(uint32(a9)>>13) ^ a9) * -1028477379
	l = int32(uint32(ba)>>16) ^ ba
	fX = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = g
	k = cW
	aS = fX
aj:
	if k&255 != 7 {
		q = c
		H = k
		goto d
	}
	Q = base.I32_trunc_sat_f64_u(aS)
	if Q == 0 {
		e = c
		goto a
	}
	w = d + Q
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(w)+6)))
	switch bb {
	case 0:
		goto ak
	case 1:
		e = c
		goto a
	default:
	}
	bv = *(*int32)(unsafe.Add(a, _consts[78]))
	bw = bb * 24
	bx = bv + bw
	by = d + bx
	n = int32(*(*uint16)(unsafe.Add(a, uint32(by)+6)))
	if 11 < uint32(n) {
		goto al
	}
	if n == 0 {
		e = c
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(by)+8))
	at = d + dY + 8
	au = 0
am:
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if dZ == l {
		goto an
	}
	bz = au + 1
	if n != bz {
		at = at + 12
		au = bz
		goto am
	}
	e = c
a:
	bY = d + Q
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+5)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if bZ != Q {
		c = e
		k = c7
		aS = base.F64_convert_i32_s(bZ)
		goto aj
	}
	q = e
	H = c7
d:
	if base.I32_wrap_i64(H) == 7 {
		aF = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = q
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fi
	b0 = b + 552
	aa = b + 240
	ec = m.G0
	r = ec - 32
	m.G0 = r
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	fZ = *(*float64)(unsafe.Add(a, uint32(b+256)))
	h = base.I32_trunc_sat_f64_u(fZ)
	C = b1 + h
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(C)+32)))
	if ed != 0 {
		goto w
	}
	b2 = C + 8
	J = *(*float64)(unsafe.Add(a, uint32(aa)))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	c9 = c8 + -1
	if 3 < uint64(c9) {
		goto k
	}
	switch base.I32_wrap_i64(c9) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ao
	}
	da = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(da) {
		goto ap
	}
	db = da
aq:
	aL = db
x:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(b2))) = dc
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = dc
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+32)) = uint8(ee)
	*(*int64)(unsafe.Add(a, uint32(C))) = aL
	if h == 0 {
		goto e
	}
	ef = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[73]))
	if b4 == ef {
		goto e
	}
	b5 = int32(uint32(h) >> 4)
	if uint32(h) < uint32(b4) {
		goto ar
	}
	eg = *(*int32)(unsafe.Add(a, _consts[74]))
	b6 = int32(uint32(h) >> 5)
	b7 = eg + b6&134217472 + b6&224
	fk = *(*int64)(unsafe.Add(a, uint32(b7)))
	fl = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if fk&(int64(1)<<(uint(base.I64_extend_i32_u(b5))%64))&(fl^-1) == 0 {
		goto as
	}
ar:
	eh = *(*int32)(unsafe.Add(a, _consts[75]))
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(h)>>9)))) = uint8(ei)
as:
	ej = *(*int32)(unsafe.Add(a, _consts[76]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ej+b5))))
	if b8 == 32 {
		goto e
	}
	if b8 == 246 {
		goto e
	}
	Fn10053(m, h, 32)
	a = m.M
e:
	if b3 == 0 {
		goto w
	}
	aD = b3
at:
	b9 = b1 + aD
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	*(*int32)(unsafe.Add(a, uint32(b9)+24)) = 0
	fm = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(r))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fn
	Fn9479(m, r+16, aD, r)
	a = m.M
	if ca != 0 {
		aD = ca
		goto at
	}
w:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = dd
	*(*int64)(unsafe.Add(a, uint32(b0))) = dd
	m.G0 = r + 32
	goto c
p:
	if a2 == 0 {
		goto b
	}
	goto s
O:
	aQ = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dy))
	goto P
Q:
	aR = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dx))
	goto R
S:
	cQ = 1
	goto T
r:
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+a1)))
	a2 = base.B2i32(dE == dC)
	goto p
q:
	if aY != 1 {
		goto b
	}
	if aX&-129 != 67 {
		goto b
	}
	if base.F64_ne(aR, float64(0)) != 0 {
		goto b
	}
	a0 = base.I32_trunc_sat_f64_u(aQ)
	if a0 == 0 {
		goto s
	}
	a1 = a0
	goto r
U:
	cR = 1
	goto V
v:
	es = 0
	cn = *(*int32)(unsafe.Add(a, _consts[72]))
	co = cn + 1
	*(*int32)(unsafe.Add(a, _consts[72])) = co
	et = *(*int32)(unsafe.Add(a, _consts[79]))
	if cn < et {
		cs = co
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = aF
	eu = 0
	cp = *(*int32)(unsafe.Add(a, _consts[72]))
	aG = *(*int32)(unsafe.Add(a, _consts[79]))
	if cp <= aG {
		cq = aG
		goto au
	}
	aH = aG
av:
	if aH != 0 {
		goto aw
	}
	E = 8
ax:
	if E < cp {
		aH = E
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = E
	cq = E
au:
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[80]))
	cr = Fn8674(m, ew, cq*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[80])) = cr
	if cr != 0 {
		goto ay
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if O&-129 == 67 {
		goto z
	}
	if O < 6 {
		goto z
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cb = 0
	if base.B2i32(O == 7)&base.B2i32(base.I32_trunc_sat_f64_u(f0) == cb) == cb {
		aF = g
		goto v
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = g
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fr
	cc = b + 536
	ab = b + 384
	ek = m.G0
	s = ek - 32
	m.G0 = s
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	f1 = *(*float64)(unsafe.Add(a, uint32(b+400)))
	i = base.I32_trunc_sat_f64_u(f1)
	D = cd + i
	el = int32(*(*uint8)(unsafe.Add(a, uint32(D)+32)))
	if el != 0 {
		goto A
	}
	ce = D + 8
	K = *(*float64)(unsafe.Add(a, uint32(ab)))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+8))
	de = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	df = de + -1
	if 3 < uint64(df) {
		goto l
	}
	switch base.I32_wrap_i64(df) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto az
	}
	dg = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(dg) {
		goto aA
	}
	dh = dg
aB:
	aM = dh
B:
	di = 0
	*(*int64)(unsafe.Add(a, uint32(ce))) = di
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = di
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+32)) = uint8(em)
	*(*int64)(unsafe.Add(a, uint32(D))) = aM
	if i == 0 {
		goto f
	}
	en = 0
	cg = *(*int32)(unsafe.Add(a, _consts[73]))
	if cg == en {
		goto f
	}
	ch = int32(uint32(i) >> 4)
	if uint32(i) < uint32(cg) {
		goto aC
	}
	eo = *(*int32)(unsafe.Add(a, _consts[74]))
	ci = int32(uint32(i) >> 5)
	cj = eo + ci&134217472 + ci&224
	ft = *(*int64)(unsafe.Add(a, uint32(cj)))
	fu = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	if ft&(int64(1)<<(uint(base.I64_extend_i32_u(ch))%64))&(fu^-1) == 0 {
		goto aD
	}
aC:
	ep = *(*int32)(unsafe.Add(a, _consts[75]))
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(ep+int32(uint32(i)>>9)))) = uint8(eq)
aD:
	er = *(*int32)(unsafe.Add(a, _consts[76]))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(er+ch))))
	if ck == 32 {
		goto f
	}
	if ck == 246 {
		goto f
	}
	Fn10053(m, i, 32)
	a = m.M
f:
	if cf == 0 {
		goto A
	}
	aE = cf
aE:
	cl = cd + aE
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	*(*int32)(unsafe.Add(a, uint32(cl)+24)) = 0
	fv = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fw
	Fn9479(m, s+16, aE, s)
	a = m.M
	if cm != 0 {
		aE = cm
		goto aE
	}
A:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(cc)+8)) = dj
	*(*int64)(unsafe.Add(a, uint32(cc))) = dj
	m.G0 = s + 32
	goto c
C:
	if bX != 0 {
		q = aC
		H = k
		goto d
	}
	e = aC
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	if base.F64_lt(v, float64(0)) != 0 {
		goto aF
	}
	bW = 2147483647
aG:
	if base.F64_ne(v, v) != 0 {
		goto aH
	}
	aB = bW
aI:
	bX = aB
	aC = aB
	goto C
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = aS
	R = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bc&8 != 0 {
		goto aJ
	}
	dI = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = dI * 20
	if bd < 1 {
		e = c
		goto a
	}
	x = R
aK:
	ak = d + x
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if dJ != l {
		goto aL
	}
	be = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if be == 54560 {
		A = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+18)))
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cY
	cZ = 4677731482884636672
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = base.F64_convert_i32_s(be)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	fa = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cX
	dK = Fn10130(m, b+320, b+304)
	a = m.M
	if dK != 0 {
		A = x
		goto g
	}
aL:
	bf = x + 20
	if bf < bd+R {
		x = bf
		goto aK
	}
	e = c
	goto a
g:
	if A == 0 {
		e = c
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	v = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-dX), float64(20)), float64(1))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto D
	}
	bX = base.I32_trunc_sat_f64_s(v)
	aC = c
	goto C
aJ:
	if bc&32 == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	fb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fc
	bg = b + 696
	dL = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	fY = *(*float64)(unsafe.Add(a, uint32(b+368)))
	S = bh + base.I32_trunc_sat_f64_u(fY)
	dM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	al = bh + dM
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+19)))
	T = am & 31
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	bj = int32(1) << (uint(am) % 32)
	if bj < 16 {
		U = dL
		goto E
	}
	if 15 < uint32(T) {
		goto aN
	}
	I = base.F64_convert_i32_u(int32(5) << (uint(T) % 32))
aO:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto F
	}
	U = base.I32_trunc_sat_f64_s(I)
E:
	an = int32(int64(al) + int64(int32(20)<<(uint(am)%32)))
	if U == 0 {
		goto aP
	}
	base.MemoryFill(m, an, int32(0), U)
aP:
	if bi < 1 {
		goto aQ
	}
	V = 0
aR:
	dO = *(*int32)(unsafe.Add(a, uint32(al+V*20)))
	bk = dO
aS:
	y = bk & int32(int64(int32(2)<<(uint(T)%32))+int64(int32(-1)))
	if bj < 32769 {
		goto aT
	}
	bl = 2
	bm = an + int32(uint32(y)>>(uint(bl)%32))*20 + y<<(uint(bl)%32)&12
	dP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dP != 0 {
		goto G
	}
	bn = V + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	ao = bn
aU:
	if ao != bi {
		V = ao
		goto aR
	}
aQ:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = c0
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = c0
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	dS = dR & 223
	*(*uint8)(unsafe.Add(a, uint32(S)+4)) = uint8(dS)
aM:
	bq = d + R
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+19)))
	br = int32(int64(bq) + int64(int32(20)<<(uint(ap)%32)))
	bs = l
aV:
	z = bs & int32(int64(int32(2)<<(uint(ap)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ap)%32) < 32769 {
		goto aW
	}
	bt = 2
	dT = *(*int32)(unsafe.Add(a, uint32(br+int32(uint32(z)>>(uint(bt)%32))*20+z<<(uint(bt)%32)&12)))
	aq = dT
aX:
	if aq == 0 {
		e = c
		goto a
	}
	ar = R + -20 + aq*20
	as = d + ar
	dV = *(*int32)(unsafe.Add(a, uint32(as)))
	if dV != l {
		goto aY
	}
	bu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bu == 54560 {
		A = ar
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(as)+18)))
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c2
	c3 = 4677731482884636672
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_s(bu)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c3
	fd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c1
	dW = Fn10130(m, b+352, b+336)
	a = m.M
	if dW != 0 {
		A = ar
		goto g
	}
aY:
	bs = z + 1
	goto aV
F:
	dN = Fn10005(m, I)
	a = m.M
	U = dN
	goto E
aN:
	I = base.F64_convert_i32_s(int32(10) << (uint(T) % 32))
	goto aO
aZ:
	bp = V + 1
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(bp)
	ao = bp
	goto aU
G:
	bk = y + 1
	goto aS
aT:
	bo = an + y>>3*20 + y<<1&14
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if dQ == 0 {
		goto aZ
	}
	goto G
aW:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(br+z>>3*20+z<<1&14))))
	aq = dU
	goto aX
H:
	ea = *(*int32)(unsafe.Add(a, uint32(d+bT+bw)+8))
	bU = d + ea + bS*12
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV == 54560 {
		q = c
		H = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(bU+5))))
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c5
	c6 = 4677731482884636672
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c4
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = base.F64_convert_i32_s(bV)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	fe = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c4
	eb = Fn10130(m, b+288, b+272)
	a = m.M
	if eb == 0 {
		e = c
		goto a
	}
	q = c
	H = k
	goto d
an:
	bS = au + 1
	bT = bv
	goto H
al:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	av = o + bx
	bA = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(av)+8))
	W = 32
a0:
	X = W << 1
	if W < n<<1 {
		W = X
		goto a0
	}
	aw = W + -1
	if bA != 0 {
		bI = bA
		goto a1
	}
	if uint32(X) < 8193 {
		goto a2
	}
	d0 = Fn10019(m, X, 0)
	a = m.M
	B = d0
m:
	bD = 2147483647
	if uint32(B) < uint32(bD) {
		goto a3
	}
	Z = bD
a4:
	if n < 1 {
		goto a5
	}
	ay = 0
a6:
	d6 = *(*int32)(unsafe.Add(a, uint32(o+bB+8+ay*12)))
	bE = d6
a7:
	bF = bE & aw
	bG = 1
	bH = o + Z + bF<<(uint(bG)%32)
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if d7 != 0 {
		bE = bF + bG
		goto a7
	}
	az = ay + 1
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(az)
	if az < n {
		ay = az
		goto a6
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = Z
	bI = Z
a1:
	bJ = o + bI
	bK = l & aw
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+bK<<1))))
	if bL == 0 {
		goto I
	}
	bM = bL
	bN = bK
a8:
	bO = bM & 65535
	d8 = *(*int32)(unsafe.Add(a, uint32(o+bB+-4+bO*12)))
	if d8 == l {
		goto a9
	}
	bP = 1
	bQ = (bN + bP) & aw
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+bQ<<(uint(bP)%32)))))
	if bR == 0 {
		goto I
	}
	bM = bR
	bN = bQ
	goto a8
J:
	if aA == 0 {
		e = c
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[78]))
	bS = aA
	bT = d9
	goto H
a2:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X)>>3))+uint32(_consts[81]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[82]))))
	ax = bC * 12
	p = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[84])))
	if uint32(d1) <= uint32(p) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83]))) = p + Y
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[76]))
	d4 = 254
	*(*uint8)(unsafe.Add(a, uint32(d3+int32(uint32(p)>>4)))) = uint8(d4)
	if Y == d2 {
		B = p
		goto m
	}
	base.MemoryFill(m, o+p, int32(0), Y)
	B = p
	goto m
ba:
	d5 = Fn10019(m, Y, 0)
	a = m.M
	B = d5
	goto m
a3:
	Z = B
	goto a4
I:
	aA = 0
	goto J
a9:
	aA = bO
	goto J
aF:
	bW = -2147483648
	goto aG
aH:
	aB = 0
	goto aI
k:
	aL = c8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto x
ao:
	if base.F64_ge(J, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto k
	}
bb:
	fj = Fn9997(m, J)
	a = m.M
	aL = fj
	goto x
ap:
	db = 9221120237041090560
	goto aq
l:
	aM = de<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto B
az:
	if base.F64_ge(K, float64(0)) == 0 {
		goto bc
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto l
	}
bc:
	fs = Fn9997(m, K)
	a = m.M
	aM = fs
	goto B
aA:
	dh = 9221120237041090560
	goto aB
y:
	ey = *(*int32)(unsafe.Add(a, _consts[80]))
	ct = ey + cs*164 + -164
	cu = b + 452
	if cu == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	t = aF
	cv = 0
	goto o
ay:
	ex = *(*int32)(unsafe.Add(a, _consts[72]))
	cs = ex
	goto y
aw:
	E = aH << 1
	goto ax
bd:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = t
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fQ
	cB = b + 456
	ac = b + 48
	eP = m.G0
	u = eP - 32
	m.G0 = u
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	f2 = *(*float64)(unsafe.Add(a, uint32(b+64)))
	j = base.I32_trunc_sat_f64_u(f2)
	F = cC + j
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+32)))
	if eQ != 0 {
		goto K
	}
	cD = F + 8
	N = *(*float64)(unsafe.Add(a, uint32(ac)))
	cE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	dr = dq + -1
	if 3 < uint64(dr) {
		goto n
	}
	switch base.I32_wrap_i64(dr) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto be
	}
	ds = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(ds) {
		goto bf
	}
	dt = ds
bg:
	aP = dt
L:
	du = 0
	*(*int64)(unsafe.Add(a, uint32(cD))) = du
	*(*int64)(unsafe.Add(a, uint32(cD)+8)) = du
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+32)) = uint8(eR)
	*(*int64)(unsafe.Add(a, uint32(F))) = aP
	if j == 0 {
		goto h
	}
	eS = 0
	cF = *(*int32)(unsafe.Add(a, _consts[73]))
	if cF == eS {
		goto h
	}
	cG = int32(uint32(j) >> 4)
	if uint32(j) < uint32(cF) {
		goto bh
	}
	eT = *(*int32)(unsafe.Add(a, _consts[74]))
	cH = int32(uint32(j) >> 5)
	cI = eT + cH&134217472 + cH&224
	fS = *(*int64)(unsafe.Add(a, uint32(cI)))
	fT = *(*int64)(unsafe.Add(a, uint32(cI)+16))
	if fS&(int64(1)<<(uint(base.I64_extend_i32_u(cG))%64))&(fT^-1) == 0 {
		goto bi
	}
bh:
	eU = *(*int32)(unsafe.Add(a, _consts[75]))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(j)>>9)))) = uint8(eV)
bi:
	eW = *(*int32)(unsafe.Add(a, _consts[76]))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(eW+cG))))
	if cJ == 32 {
		goto h
	}
	if cJ == 246 {
		goto h
	}
	Fn10053(m, j, 32)
	a = m.M
h:
	if cE == 0 {
		goto K
	}
	aI = cE
bj:
	cK = cC + aI
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+24))
	*(*int32)(unsafe.Add(a, uint32(cK)+24)) = 0
	fU = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(u))) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = fV
	Fn9479(m, u+16, aI, u)
	a = m.M
	if cL != 0 {
		aI = cL
		goto bj
	}
K:
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = dv
	*(*int64)(unsafe.Add(a, uint32(cB))) = dv
	m.G0 = u + 32
	goto c
Y:
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = eO + -1
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = t
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fK
	fL = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fL
	fM = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fM
	Fn9168(m, b+488, b+128, b+112)
	a = m.M
	goto c
i:
	aO = aN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto u
aa:
	if base.F64_ge(L, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto i
	}
bk:
	fG = Fn9997(m, L)
	a = m.M
	aO = fG
	goto u
ab:
	do = 9221120237041090560
	goto ac
n:
	aP = dq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto L
be:
	if base.F64_ge(N, float64(0)) == 0 {
		goto bl
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto n
	}
bl:
	fR = Fn9997(m, N)
	a = m.M
	aP = fR
	goto L
bf:
	dt = 9221120237041090560
	goto bg
W:
	cM = int32(fW)
	m.G0 = b
	cN = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = b + 452
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if cP == 0 {
		goto M
	}
	if cO == 0 {
		goto M
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eY == cO {
		goto bm
	}
	aK = 0
bn:
	if aK != 0 {
		eZ = *(*int32)(unsafe.Add(a, uint32(b)+812))
		aU = aK
		g = eZ
		aV = cN
		goto N
	}
	Fn66(m, aJ, cN)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	aK = cP
	goto bn
}
